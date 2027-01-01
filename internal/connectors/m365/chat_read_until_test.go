package m365

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/human-in-command/visum/internal/core"
)

type longChatWithOwner struct {
	chat  *longChat
	asked []string
}

func (w *longChatWithOwner) RoundTrip(request *http.Request) (*http.Response, error) {
	address := strings.TrimPrefix(request.URL.String(), graphRoot)
	w.asked = append(w.asked, address)
	if strings.HasPrefix(address, "/me?") {
		return (&microsoft{answers: []reply{answer(200, `{"id":"owner-1","displayName":"Owner","mail":"owner@example.com"}`)}}).RoundTrip(request)
	}
	return w.chat.RoundTrip(request)
}

func TestReadChatFindsAnOlderMessageWithUntil(t *testing.T) {
	w := &longChatWithOwner{chat: &longChat{count: 300}}
	got, err := openTeams(t, w).ReadChat(context.Background(), core.ChatQuery{
		Ref: "c", After: longChatAt(49), Until: longChatAt(51), Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	expectRefs(t, got, "50", "51")
	if w.chat.asked != 1 {
		t.Errorf("%d message requests, want 1", w.chat.asked)
	}
}

func TestReadChatWithoutUntilAsksAsBefore(t *testing.T) {
	w := &longChatWithOwner{chat: &longChat{count: 300}}
	_, err := openTeams(t, w).ReadChat(context.Background(), core.ChatQuery{Ref: "c", After: longChatAt(49), Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if w.chat.asked != maxChatPages {
		t.Errorf("%d message requests, want %d", w.chat.asked, maxChatPages)
	}
	for _, address := range w.asked {
		if strings.Contains(address, "$filter") {
			t.Errorf("a read without Until filters: %s", address)
		}
	}
}

type editedChat struct{}

func (*editedChat) RoundTrip(request *http.Request) (*http.Response, error) {
	address := strings.TrimPrefix(request.URL.String(), graphRoot)
	body := `{"value":[` + post("50", longChatAt(50), `"lastModifiedDateTime":"2027-01-01T00:00:00Z"`) + `]}`
	if strings.HasPrefix(address, "/me?") {
		body = `{"id":"owner-1","displayName":"Owner","mail":"owner@example.com"}`
	}
	return (&microsoft{answers: []reply{answer(200, body)}}).RoundTrip(request)
}

func TestReadChatKeepsAMessageEditedAfterUntil(t *testing.T) {
	got, err := openTeams(t, &editedChat{}).ReadChat(context.Background(), core.ChatQuery{
		Ref: "c", After: longChatAt(49), Until: longChatAt(51), Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	expectRefs(t, got, "50")
}
