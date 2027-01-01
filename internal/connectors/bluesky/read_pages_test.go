package bluesky

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/human-in-command/visum/internal/core"
)

func TestReadChatFollowsCursorToOlderMessage(t *testing.T) {
	page1 := make([]string, 0, 20)
	for i := range 20 {
		page1 = append(page1, syntheticMessage("newer"+string(rune('a'+i)), laterAt))
	}
	c := openRouted(t, func(path string) (int, string) {
		if strings.HasPrefix(path, "/xrpc/"+getConvoNSID+"?") {
			return http.StatusOK, `{"convo":` + syntheticConvo() + `}`
		}
		if strings.Contains(path, "cursor=p2") {
			return http.StatusOK, `{"messages":[` + syntheticMessage("target", targetAt) + `]}`
		}
		return http.StatusOK, `{"messages":[` + strings.Join(page1, ",") + `],"cursor":"p2"}`
	})
	got, err := c.ReadChat(context.Background(), core.ChatQuery{Ref: "bsky:c1", After: beforeTarget, Until: afterTarget})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(got) != 1 || !strings.HasSuffix(got[0].Ref, "target") {
		t.Fatalf("messages = %+v", got)
	}
}

func TestReadChatDoesNotPageWithoutUntil(t *testing.T) {
	calls := 0
	c := openRouted(t, func(path string) (int, string) {
		if strings.HasPrefix(path, "/xrpc/"+getConvoNSID+"?") {
			return http.StatusOK, `{"convo":` + syntheticConvo() + `}`
		}
		calls++
		return http.StatusOK, `{"messages":[` + syntheticMessage("newer", laterAt) + `],"cursor":"p2"}`
	})
	if _, err := c.ReadChat(context.Background(), core.ChatQuery{Ref: "bsky:c1"}); err != nil {
		t.Fatalf("read: %v", err)
	}
	if calls != 1 {
		t.Fatalf("getMessages calls = %d, want 1", calls)
	}
}

func TestReadChatStopsAfterFivePagesWithoutReachingTheWindow(t *testing.T) {
	calls := 0
	c := openRouted(t, func(path string) (int, string) {
		if strings.HasPrefix(path, "/xrpc/"+getConvoNSID+"?") {
			return http.StatusOK, `{"convo":` + syntheticConvo() + `}`
		}
		calls++
		page := strings.Repeat(syntheticMessage("m", laterAt)+",", 99) + syntheticMessage("last", laterAt)
		return http.StatusOK, `{"messages":[` + page + `],"cursor":"p` + string(rune('2'+calls%10)) + `"}`
	})
	if _, err := c.ReadChat(context.Background(), core.ChatQuery{Ref: "bsky:c1", After: beforeTarget, Until: afterTarget}); err != nil {
		t.Fatalf("read: %v", err)
	}
	if calls != maxReadChatPages {
		t.Fatalf("getMessages calls = %d, want %d", calls, maxReadChatPages)
	}
}
