// Live chat, conversation, and member reads for Bluesky.
package bluesky

import (
	"context"
	"strings"

	"github.com/human-in-command/visum/internal/connectors/wire"
	"github.com/human-in-command/visum/internal/core"
)

const (
	defaultReadChatLimit = 50
	maxReadChatLimit     = 100
	maxReadChatPages     = 5
)

func (c *Connector) ReadChat(ctx context.Context, query core.ChatQuery) ([]core.SourceMessage, error) {
	convoID, ok := parseChatRef(query.Ref)
	if !ok {
		return nil, c.invalidTarget(query.Ref)
	}
	limit := query.Limit
	if limit <= 0 {
		limit = defaultReadChatLimit
	}
	limit = min(limit, maxReadChatLimit)

	sess, err := c.ensureSession(ctx)
	if err != nil {
		return nil, err
	}
	if _, cached := c.cachedConvo(convoID); !cached {
		if _, err := c.fetchConvo(ctx, convoID); err != nil {
			return nil, err
		}
	}

	after := normalizeAfterISO(query.After)
	resp, err := c.readChatMessages(ctx, convoID, limit, after, query.Until)
	if err != nil {
		return nil, err
	}
	c.cacheProfiles(resp.RelatedProfiles)

	msgs := make([]core.SourceMessage, 0, len(resp.Messages))
	for _, raw := range chronological(resp.Messages) {
		msg, valid := parseMessage(raw, convoID, sess.did, c.cachedProfile)
		if !valid {
			continue
		}
		if after != "" && msg.ReceivedAt <= after {
			continue
		}
		msgs = append(msgs, msg)
	}
	msgs = wire.NotAfter(msgs, query.Until)
	if len(msgs) > limit {
		msgs = msgs[len(msgs)-limit:]
	}
	return msgs, nil
}

func (c *Connector) readChatMessages(ctx context.Context, convoID string, limit int, after, until string) (getMessagesResponse, error) {
	pageLimit := limit
	if strings.TrimSpace(until) != "" {
		pageLimit = maxReadChatLimit
	}
	resp, err := c.fetchMessages(ctx, convoID, pageLimit, "")
	if err != nil || strings.TrimSpace(until) == "" {
		return resp, err
	}
	cursor := strings.TrimSpace(resp.Cursor)
	for range maxReadChatPages - 1 {
		if cursor == "" || reachedAfter(resp.Messages, after) {
			break
		}
		next, err := c.fetchMessages(ctx, convoID, pageLimit, cursor)
		if err != nil {
			return resp, err
		}
		resp.Messages = append(resp.Messages, next.Messages...)
		resp.RelatedProfiles = append(resp.RelatedProfiles, next.RelatedProfiles...)
		if strings.TrimSpace(next.Cursor) == cursor {
			break
		}
		cursor = strings.TrimSpace(next.Cursor)
	}
	return resp, nil
}

func reachedAfter(msgs []atMessageView, after string) bool {
	if after == "" {
		return false
	}
	bound, err := parseInstant(after)
	if err != nil {
		return false
	}
	for _, msg := range msgs {
		if at, perr := parseInstant(msg.SentAt); perr == nil && !at.After(bound) {
			return true
		}
	}
	return false
}

func (c *Connector) ReadConversation(ctx context.Context, query core.ChatQuery) ([]core.SourceMessage, error) {
	return c.ReadChat(ctx, query)
}

func (c *Connector) ChatMembers(ctx context.Context, chatRef string) ([]core.SourcePerson, error) {
	convoID, ok := parseChatRef(chatRef)
	if !ok {
		return nil, c.invalidTarget(chatRef)
	}
	convo, err := c.fetchConvo(ctx, convoID)
	if err != nil {
		return nil, err
	}
	return convoMembers(convo), nil
}

func normalizeAfterISO(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if t, err := core.ParseUTC(trimmed); err == nil {
		return core.ToUTCISO(t)
	}
	return ""
}
