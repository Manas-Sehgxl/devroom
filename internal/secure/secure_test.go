package secure

import (
	"bytes"
	"context"
	"net/url"
	"strings"
	"testing"
	"time"
)

type pipe struct {
	out, in chan []byte
	change  func([]byte) [][]byte
}

func (p *pipe) Send(ctx context.Context, b []byte) error {
	all := [][]byte{b}
	if p.change != nil {
		all = p.change(b)
	}
	for _, f := range all {
		p.out <- f
	}
	return nil
}

func (p *pipe) Recv(ctx context.Context) ([]byte, error) {
	select {
	case b := <-p.in:
		return b, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *pipe) Close() {}

func setup(t *testing.T, edit func(*Invite)) (ctx context.Context, a, b *Channel, ap *pipe, errA, errB error) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	t.Cleanup(cancel)
	x, y := make(chan []byte, 99), make(chan []byte, 99)
	host, _ := NewKeypair()
	me, _ := NewKeypair()
	inv := Invite{"http://localhost", RoomID("t"), host.Public, NewSecret()}
	secret := inv.Secret
	if edit != nil {
		edit(&inv)
	}
	ap = &pipe{out: x, in: y}
	done := make(chan struct{})
	go func() { b, errB = Accept(ctx, &pipe{out: y, in: x}, RoomID("t"), host, secret); close(done) }()
	a, errA = Dial(ctx, ap, inv, me)
	<-done
	return
}

func TestInviteKeepsKeysInFragment(t *testing.T) {
	k, _ := NewKeypair()
	inv := Invite{"https://relay.example/x", RoomID("t"), k.Public, NewSecret()}
	got, err := ParseInvite(inv.String())
	if err != nil || got.Base != inv.Base || got.Room != inv.Room || !bytes.Equal(got.Secret, inv.Secret) || !bytes.Equal(got.HostKey, k.Public) {
		t.Fatal(got, err)
	}
	u, _ := url.Parse(inv.String())
	if u.RequestURI() != "/x/j/"+inv.Room {
		t.Fatal("the request shows more than the room:", u.RequestURI())
	}
	for _, s := range []string{"", "https://a/j/" + inv.Room, strings.TrimSuffix(inv.String(), "AAAA")[:80], "file:///j/x#y"} {
		if _, err := ParseInvite(s); err == nil {
			t.Error("accepted", s)
		}
	}
}

func TestChannel(t *testing.T) {
	ctx, a, b, _, errA, errB := setup(t, nil)
	if errA != nil || errB != nil {
		t.Fatal(errA, errB)
	}
	for _, m := range [][]byte{[]byte("hi"), {}, bytes.Repeat([]byte("x"), 3*chunk+1)} {
		if err := a.Send(ctx, m); err != nil {
			t.Fatal(err)
		}
		if got, err := b.Recv(ctx); err != nil || !bytes.Equal(got, m) {
			t.Fatal(len(got), err)
		}
	}
	if b.Send(ctx, []byte("back")); true {
		if got, err := a.Recv(ctx); err != nil || string(got) != "back" {
			t.Fatal(string(got), err)
		}
	}
	if a.Send(ctx, make([]byte, MaxMessage+1)) == nil {
		t.Fatal("sent a message that is too large")
	}
}

func TestWrongSecretOrHostFails(t *testing.T) {
	if _, _, b, _, _, errB := setup(t, func(i *Invite) { i.Secret = NewSecret() }); errB == nil || b != nil {
		t.Fatal("the host accepted a wrong secret")
	}
	if _, a, _, _, errA, _ := setup(t, func(i *Invite) { k, _ := NewKeypair(); i.HostKey = k.Public }); errA == nil || a != nil {
		t.Fatal("the teammate accepted a wrong host")
	}
}

func TestReplayAndChangeFail(t *testing.T) {
	ctx, a, b, p, _, _ := setup(t, nil)
	p.change = func(f []byte) [][]byte { return [][]byte{f, f} }
	a.Send(ctx, []byte("once"))
	if got, err := b.Recv(ctx); err != nil || string(got) != "once" {
		t.Fatal(err)
	}
	if _, err := b.Recv(ctx); err == nil {
		t.Fatal("accepted a repeated frame")
	}
	ctx, a, b, p, _, _ = setup(t, nil)
	p.change = func(f []byte) [][]byte { f[0] ^= 1; return [][]byte{f} }
	a.Send(ctx, []byte("x"))
	if _, err := b.Recv(ctx); err == nil {
		t.Fatal("accepted a changed frame")
	}
}
