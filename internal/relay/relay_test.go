package relay

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Manas-Sehgxl/devroom/internal/secure"
)

// Someone who knows only the room ID cannot join the room or take it.
func TestRelayChecksTokens(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()
	inv := secure.Invite{Base: srv.URL, Room: secure.RoomID("host-token"), HostKey: make([]byte, 32), Secret: secure.NewSecret()}
	if _, err := Join(t.Context(), inv); err == nil || err.Error() != "the host is not online" {
		t.Fatal(err)
	}
	ready := make(chan struct{})
	go Host(t.Context(), inv, "host-token", func() { close(ready) }, nil)
	<-ready
	bad := inv
	bad.Secret = secure.NewSecret()
	if _, err := Join(t.Context(), bad); err == nil || err.Error() != "the invite is not valid" {
		t.Fatal(err)
	}
	if err := Host(t.Context(), inv, "other-token", func() {}, nil); err == nil || !strings.Contains(err.Error(), "invite is not valid") {
		t.Fatal(err)
	}
	if err := Host(t.Context(), inv, "host-token", func() {}, nil); err == nil || !strings.Contains(err.Error(), "already open") {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	New().ServeHTTP(w, httptest.NewRequest("GET", "/r/"+inv.Room, nil))
	if w.Code != http.StatusNotFound {
		t.Fatal(w.Code)
	}
}
