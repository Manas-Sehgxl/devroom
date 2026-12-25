package secure

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"

	"github.com/flynn/noise"
)

const (
	chunk      = 60 << 10 // A Noise message can hold 65535 bytes.
	MaxMessage = 1 << 20
)

// Pipe carries sealed frames in order. The relay connection is a Pipe.
type Pipe interface {
	Send(context.Context, []byte) error
	Recv(context.Context) ([]byte, error)
	Close()
}

// Channel is an encrypted connection between two helpers. Each frame has a
// counter as its nonce, so a repeated, lost or reordered frame fails.
type Channel struct {
	p        Pipe
	Peer     []byte // public key of the other side
	wmu, rmu sync.Mutex
	out, in  *noise.CipherState
}

func config(room string, me noise.DHKey, secret []byte) noise.Config {
	return noise.Config{CipherSuite: suite, Random: rand.Reader, Pattern: noise.HandshakeXK,
		Prologue: []byte("devroom/1 " + room), StaticKeypair: me, PresharedKey: secret, PresharedKeyPlacement: 3}
}

// Dial opens a channel to the host. It fails if the host does not own the key in the invite.
func Dial(ctx context.Context, p Pipe, inv Invite, me noise.DHKey) (*Channel, error) {
	c := config(inv.Room, me, inv.Secret)
	c.Initiator, c.PeerStatic = true, inv.HostKey
	return shake(ctx, p, c)
}

// Accept opens a channel from a teammate. It fails if they do not have the invite secret.
func Accept(ctx context.Context, p Pipe, room string, me noise.DHKey, secret []byte) (*Channel, error) {
	return shake(ctx, p, config(room, me, secret))
}

func shake(ctx context.Context, p Pipe, c noise.Config) (*Channel, error) {
	hs, err := noise.NewHandshakeState(c)
	if err != nil {
		return nil, err
	}
	for turn := c.Initiator; ; turn = !turn {
		var a, b *noise.CipherState
		if turn {
			var m []byte
			if m, a, b, err = hs.WriteMessage(nil, nil); err != nil {
				return nil, err
			}
			if err = p.Send(ctx, m); err != nil {
				return nil, err
			}
		} else {
			m, err := p.Recv(ctx)
			if err != nil {
				return nil, err
			}
			if _, a, b, err = hs.ReadMessage(nil, m); err != nil {
				return nil, fmt.Errorf("the other side could not prove who it is: %w", err)
			}
		}
		if a != nil { // The handshake is complete. The first state is for the initiator.
			ch := &Channel{p: p, Peer: hs.PeerStatic(), out: a, in: b}
			if !c.Initiator {
				ch.out, ch.in = b, a
			}
			return ch, nil
		}
	}
}

func (c *Channel) Close() { c.p.Close() }

func (c *Channel) Send(ctx context.Context, msg []byte) error {
	if len(msg) > MaxMessage {
		return errors.New("message is too large")
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	for {
		n, more := min(len(msg), chunk), byte(0)
		if len(msg) > n {
			more = 1
		}
		f, err := c.out.Encrypt(nil, nil, append([]byte{more}, msg[:n]...))
		if err != nil {
			return err
		}
		if err := c.p.Send(ctx, f); err != nil {
			return err
		}
		if msg = msg[n:]; more == 0 {
			return nil
		}
	}
}

func (c *Channel) Recv(ctx context.Context) ([]byte, error) {
	c.rmu.Lock()
	defer c.rmu.Unlock()
	var msg []byte
	for {
		f, err := c.p.Recv(ctx)
		if err != nil {
			return nil, err
		}
		b, err := c.in.Decrypt(nil, nil, f)
		if err != nil || len(b) == 0 {
			return nil, errors.New("a frame was changed, repeated or lost")
		}
		if msg = append(msg, b[1:]...); len(msg) > MaxMessage {
			return nil, errors.New("message is too large")
		}
		if b[0] == 0 {
			return msg, nil
		}
	}
}
