package link

import (
	"bytes"
	"context"
	"net"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	p "github.com/Manas-Sehgxl/devroom/internal/protocol"
	"github.com/Manas-Sehgxl/devroom/internal/relay"
	"github.com/Manas-Sehgxl/devroom/internal/room"
	"github.com/Manas-Sehgxl/devroom/internal/secure"
)

type side struct {
	*Guest
	mu    sync.Mutex
	log   []p.Message
	code  bytes.Buffer
	ended chan error
	stop  context.CancelFunc
}

func (s *side) wait(t *testing.T, what string, ok func(p.Message) bool) p.Message {
	t.Helper()
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		s.mu.Lock()
		for i, m := range s.log {
			if ok(m) {
				s.log = s.log[i+1:]
				s.mu.Unlock()
				return m
			}
		}
		s.mu.Unlock()
	}
	t.Fatal("no event:", what)
	return p.Message{}
}

func is(kind string) func(p.Message) bool { return func(m p.Message) bool { return m.Type == kind } }

type world struct {
	t     *testing.T
	h     *Host
	relay *relay.Relay
	srv   *httptest.Server
	stop  context.CancelFunc
	got   chan string // code that the host received
	net   *conns
	seen  *recorder
}

// conns can cut all connections, as a network failure does.
type conns struct {
	net.Listener
	mu  sync.Mutex
	all []net.Conn
}

func (c *conns) Accept() (net.Conn, error) {
	n, err := c.Listener.Accept()
	c.mu.Lock()
	c.all = append(c.all, n)
	c.mu.Unlock()
	return n, err
}

func (c *conns) cut() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, n := range c.all {
		if n != nil {
			n.Close()
		}
	}
	c.all = nil
}

type recorder struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (r *recorder) add(b []byte) { r.mu.Lock(); r.buf.Write(b); r.mu.Unlock() }

func open(t *testing.T, role string) *world {
	key, _ := secure.NewKeypair()
	w := &world{t: t, relay: relay.New(), got: make(chan string, 99), seen: &recorder{}}
	w.relay.Tap(w.seen.add)
	w.srv = httptest.NewUnstartedServer(w.relay)
	w.net = &conns{Listener: w.srv.Listener}
	w.srv.Listener = w.net
	w.srv.Start()
	t.Cleanup(w.srv.Close)
	w.h = &Host{Room: room.New("Test", role, nil), Key: key, Token: "tok",
		Invite: secure.Invite{Base: w.srv.URL, Room: secure.RoomID("tok"), HostKey: key.Public, Secret: secure.NewSecret()},
		OnCode: func(_ string, b []byte) { w.got <- string(b) }}
	ctx, cancel := context.WithCancel(t.Context())
	w.stop = cancel
	ready := make(chan bool, 99)
	go w.h.Run(ctx, func(on bool, _ error) { ready <- on })
	if !<-ready {
		t.Fatal("the room did not open")
	}
	return w
}

func (w *world) join(name, password string) *side {
	k, _ := secure.NewKeypair()
	s := &side{ended: make(chan error, 1)}
	s.Guest = &Guest{Invite: w.h.Invite, Key: k, Me: p.Person{Name: name, Lang: "hi", Role: p.Host}, Password: password,
		OnEvent: func(m p.Message) { s.mu.Lock(); s.log = append(s.log, m); s.mu.Unlock() },
		OnCode:  func(b []byte) { s.mu.Lock(); s.code.Write(b); s.mu.Unlock() }, Online: func(bool, error) {}}
	ctx, cancel := context.WithCancel(w.t.Context())
	s.stop = cancel
	go func() { s.ended <- s.Run(ctx) }()
	return s
}

func TestRolesAreCheckedByTheHost(t *testing.T) {
	w := open(t, p.Comment)
	a, b := w.join("Asha", ""), w.join("Karthik", "")
	me := a.wait(t, "welcome", is(p.Welcome)).Person
	if me.Role != p.Comment {
		t.Fatal("a person chose their own role:", me.Role)
	}
	b.wait(t, "welcome", is(p.Welcome))
	if err := a.Do(p.Message{Type: p.New, Text: "yeh button bada karo", Target: &p.Target{Page: "/", Selector: "#x"}}); err != nil {
		t.Fatal(err)
	}
	th := b.wait(t, "thread", is(p.Changed)).Thread
	if th.Notes[0].Name != "Asha" || th.Task.State != p.Reading {
		t.Fatalf("%+v", th)
	}
	w.h.Room.SetTask(th.ID, 1, "task", "Make this button larger.", true)
	b.wait(t, "task", func(m p.Message) bool { return m.Type == p.Changed && m.Thread.Task.Sarvam })
	for _, c := range []p.Message{{Type: p.Claim, ID: th.ID}, {Type: p.Edit, ID: th.ID, Text: "x"}, {Type: p.Role, ID: me.ID, Role: p.Editor}, {Type: p.Kick, ID: me.ID}} {
		b.Do(c)
		if m := b.wait(t, "refused "+c.Type, is(p.Refused)); !strings.Contains(m.Text, "permission") {
			t.Fatal(c.Type, m.Text)
		}
	}
	// A person who cannot edit gets no code, and the host ignores their code.
	b.SendCode([]byte("evil"))
	b.Do(p.Message{Type: p.Dismiss, ID: th.ID})
	b.wait(t, "answer after the code", is(p.Refused))
	id := secure.PersonID(b.Key.Public)
	if w.h.SendCode(id, []byte("SECRET-SOURCE")) == nil {
		t.Fatal("sent code to a person who cannot edit")
	}
	host, _ := w.h.Room.Enter("host", p.Person{Name: "H", Lang: "en"}, true)
	if err := host.Do(p.Message{Type: p.Role, ID: id, Role: p.Editor}); err != nil {
		t.Fatal(err)
	}
	b.wait(t, "people", func(m p.Message) bool {
		for _, x := range m.People {
			if x.ID == id && x.Role == p.Editor {
				return m.Type == p.People
			}
		}
		return false
	})
	if err := w.h.SendCode(id, []byte("now")); err != nil {
		t.Fatal(err)
	}
	b.SendCode([]byte("fine"))
	if got := <-w.got; got != "fine" {
		t.Fatal("the host accepted code too early:", got)
	}
	// Only one agent can take a task, and only its owner can finish it.
	b.Do(p.Message{Type: p.Claim, ID: th.ID, Text: "Claude Code", State: "claude"})
	b.wait(t, "working", func(m p.Message) bool { return m.Type == p.Changed && m.Thread.Task.State == p.Working })
	if host.Do(p.Message{Type: p.Claim, ID: th.ID}) == nil || host.Do(p.Message{Type: p.Update, ID: th.ID, State: p.Done}) == nil {
		t.Fatal("two agents have one task")
	}
	b.Do(p.Message{Type: p.Update, ID: th.ID, State: p.Done, Text: "Done."})
	b.wait(t, "done", func(m p.Message) bool { return m.Type == p.Changed && m.Thread.Task.State == p.Done })
	if err := host.Do(p.Message{Type: p.Kick, ID: id}); err != nil {
		t.Fatal(err)
	}
	if err := <-b.ended; err == nil || !strings.Contains(err.Error(), "removed") {
		t.Fatal(err)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.code.String() != "now" {
		t.Fatalf("code: %q", b.code.String())
	}
}

func TestPassword(t *testing.T) {
	w := open(t, p.Comment)
	w.h.SetPassword("chai")
	for pw, want := range map[string]string{"": "needs a password", "coffee": "not correct"} {
		if err := <-w.join("A", pw).ended; err == nil || !strings.Contains(err.Error(), want) {
			t.Fatal(pw, err)
		}
	}
	w.join("A", "chai").wait(t, "welcome", is(p.Welcome))
	k, _ := secure.NewKeypair()
	for range 5 {
		w.h.admit(secure.PersonID(k.Public), "no")
	}
	if err := w.h.admit(secure.PersonID(k.Public), "chai"); err == nil || !strings.Contains(err.Error(), "too many") {
		t.Fatal(err)
	}
}

func TestReconnectKeepsPersonAndRole(t *testing.T) {
	w := open(t, p.Editor)
	a := w.join("Asha", "")
	first := a.wait(t, "welcome", is(p.Welcome)).Person
	w.net.cut()
	second := a.wait(t, "second welcome", is(p.Welcome)).Person
	if first.ID != second.ID || second.Role != p.Editor || first.Color != second.Color {
		t.Fatalf("%+v %+v", first, second)
	}
	if err := a.Do(p.Message{Type: p.New, Text: "still here"}); err != nil {
		t.Fatal(err)
	}
	a.wait(t, "thread", is(p.Changed))
	w.h.Room.Close()
	if err := <-a.ended; err == nil || !strings.Contains(err.Error(), "closed the room") {
		t.Fatal(err)
	}
}

func TestRelayCannotReadAnything(t *testing.T) {
	w := open(t, p.Editor)
	a := w.join("NAMEMARK", "")
	a.wait(t, "welcome", is(p.Welcome))
	a.Do(p.Message{Type: p.New, Text: "TEXTMARK"})
	a.wait(t, "thread", is(p.Changed))
	a.SendCode([]byte("CODEMARK"))
	if got := <-w.got; got != "CODEMARK" {
		t.Fatal(got)
	}
	w.seen.mu.Lock()
	defer w.seen.mu.Unlock()
	b := w.seen.buf.Bytes()
	if len(b) < 1000 || bytes.Contains(b, []byte("MARK")) || bytes.Contains(b, []byte(`"type"`)) || bytes.Contains(b, w.h.Invite.Secret) {
		t.Fatal("the relay saw nothing, or it saw readable content:", len(b))
	}
}
