package relay

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Manas-Sehgxl/devroom/internal/protocol"
	"github.com/Manas-Sehgxl/devroom/internal/room"
	"github.com/Manas-Sehgxl/devroom/internal/secure"
)

func waitFor(t *testing.T, in <-chan protocol.Message, ok func(protocol.Message) bool) protocol.Message {
	t.Helper()
	for end := time.After(5 * time.Second); ; {
		select {
		case m, open := <-in:
			if !open {
				t.Fatal("the room closed")
			}
			if ok(m) {
				return m
			}
		case <-end:
			t.Fatal("no message")
		}
	}
}

func TestRoomThroughRelay(t *testing.T) {
	const marker = "MARKER-the-relay-must-not-read-this"
	var mu sync.Mutex
	var seen bytes.Buffer
	rl := New()
	rl.tap = func(b []byte) { mu.Lock(); seen.Write(b); mu.Unlock() }
	srv := httptest.NewServer(rl)
	defer srv.Close()
	key, _ := secure.NewKeypair()
	inv := secure.Invite{Base: srv.URL, Room: secure.RoomID("host-token"), HostKey: key.Public, Secret: secure.NewSecret()}
	if _, err := Join(t.Context(), inv); err == nil || err.Error() != "the host is not online" {
		t.Fatal(err)
	}
	r := room.New()
	me, _ := r.Enter(protocol.Person{Name: "Host", Lang: "en"})
	ctx, closeRoom := context.WithCancel(t.Context())
	ready := make(chan struct{})
	go Host(ctx, inv, "host-token", func() { close(ready) }, func(ctx context.Context, p secure.Pipe) { r.Serve(ctx, p, inv.Room, key, inv.Secret) })
	<-ready

	enter := func(name string) (*room.Guest, context.CancelFunc) {
		ctx, leave := context.WithCancel(t.Context())
		p, err := Join(ctx, inv)
		if err != nil {
			t.Fatal(err)
		}
		g, err := room.Join(ctx, p, inv, protocol.Person{ID: "1", Name: name, Lang: "ta"})
		if err != nil {
			t.Fatal(err)
		}
		return g, leave
	}
	people := func(n int) func(protocol.Message) bool {
		return func(m protocol.Message) bool { return len(m.People) == n }
	}
	chat := func(m protocol.Message) bool { return m.Type == protocol.Chat }
	a, _ := enter("Asha-MARKER")
	b, leaveB := enter("Karthik")
	waitFor(t, me.In, people(3))
	waitFor(t, b.In, people(3))
	if err := a.Say(t.Context(), marker); err != nil {
		t.Fatal(err)
	}
	for _, in := range []<-chan protocol.Message{me.In, b.In} {
		if m := waitFor(t, in, chat); m.Text != marker || m.From.Name != "Asha-MARKER" || m.From.ID == "1" {
			t.Fatalf("%+v %+v", m, m.From)
		}
	}
	me.Say(marker)
	if m := waitFor(t, a.In, chat); m.Text != marker || m.From.Name != "Host" {
		t.Fatal(m)
	}
	leaveB()
	waitFor(t, me.In, people(2))

	mu.Lock()
	if seen.Len() < 1000 || bytes.Contains(seen.Bytes(), []byte("MARKER")) || bytes.Contains(seen.Bytes(), inv.Secret) {
		t.Fatal("the relay saw nothing, or it saw readable content:", seen.Len())
	}
	mu.Unlock()

	// Someone who knows only the room ID cannot join it or take it.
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
	closeRoom()
	for range a.In { // ends when the host closes the room
	}
}

func TestRelayNeedsToken(t *testing.T) {
	w := httptest.NewRecorder()
	New().ServeHTTP(w, httptest.NewRequest("GET", "/r/"+secure.RoomID("x"), nil))
	if w.Code != http.StatusNotFound {
		t.Fatal(w.Code)
	}
}
