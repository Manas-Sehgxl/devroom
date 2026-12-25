// Package link connects helpers: it lets teammates into the host's room, and
// keeps a teammate connected to it.
package link

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/flynn/noise"

	p "github.com/Manas-Sehgxl/devroom/internal/protocol"
	"github.com/Manas-Sehgxl/devroom/internal/relay"
	"github.com/Manas-Sehgxl/devroom/internal/room"
	"github.com/Manas-Sehgxl/devroom/internal/secure"
)

// The first byte of each message in the encrypted channel.
const (
	roomMessage = 'r'
	codeMessage = 'c'
)

// Host serves the room to teammates.
type Host struct {
	Room   *room.Room
	Key    noise.DHKey
	Invite secure.Invite // Base is the address that this helper dials
	Token  string
	// OnCode gets a code message from a person who can edit.
	OnCode func(person string, b []byte)

	mu       sync.Mutex
	password secure.Password
	fails    map[string]int
	peers    map[string]*peer
}

type peer struct {
	member *room.Member
	code   chan []byte
}

func (h *Host) SetPassword(s string) {
	h.mu.Lock()
	h.password, h.fails = secure.NewPassword(s), nil
	h.mu.Unlock()
}
func (h *Host) HasPassword() bool { h.mu.Lock(); defer h.mu.Unlock(); return h.password.Set() }

// Run keeps the room open on the relay until ctx ends. online reports each change.
func (h *Host) Run(ctx context.Context, online func(bool, error)) {
	for wait := time.Second; ctx.Err() == nil; {
		err := relay.Host(ctx, h.Invite, h.Token, func() { wait = time.Second; online(true, nil) }, func(ctx context.Context, pipe secure.Pipe) { h.serve(ctx, pipe) })
		if ctx.Err() != nil {
			return
		}
		online(false, err)
		pause(ctx, wait)
		wait = min(wait*2, 15*time.Second)
	}
}

func pause(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func (h *Host) admit(id, password string) error {
	h.mu.Lock()
	pw := h.password
	if h.fails == nil {
		h.fails = map[string]int{}
	}
	// A person can make new keys, so there is also a limit for all people together.
	blocked := pw.Set() && (h.fails[id] >= 5 || h.fails[""] >= 50)
	h.mu.Unlock()
	if blocked {
		return errors.New("too many wrong passwords. Ask the host to set the password again")
	}
	if pw.Check(password) {
		return nil
	}
	h.mu.Lock()
	h.fails[id]++
	h.fails[""]++
	h.mu.Unlock()
	if password == "" {
		return errors.New("this room needs a password")
	}
	return errors.New("the password is not correct")
}

func (h *Host) serve(ctx context.Context, pipe secure.Pipe) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	first, stop := context.WithTimeout(ctx, 15*time.Second)
	defer stop()
	ch, err := secure.Accept(first, pipe, h.Invite.Room, h.Key, h.Invite.Secret)
	if err != nil {
		return err
	}
	hi, err := recvRoom(first, ch)
	if err != nil || hi.Type != p.Hello {
		return errors.New("the teammate did not send a correct hello")
	}
	id := secure.PersonID(ch.Peer)
	refuse := func(err error) error {
		sendRoom(ctx, ch, p.Message{Type: p.Closed, Text: err.Error()})
		time.Sleep(200 * time.Millisecond) // Let the message go out before the connection ends.
		return err
	}
	if err := h.admit(id, hi.Password); err != nil {
		return refuse(err)
	}
	m, err := h.Room.Enter(id, *hi.Person, false)
	if err != nil {
		return refuse(err)
	}
	me := &peer{m, make(chan []byte, 256)}
	h.mu.Lock()
	if h.peers == nil {
		h.peers = map[string]*peer{}
	}
	h.peers[id] = me
	h.mu.Unlock()
	defer func() {
		m.Leave()
		h.mu.Lock()
		if h.peers[id] == me {
			delete(h.peers, id)
		}
		h.mu.Unlock()
	}()
	go func() {
		defer cancel()
		for {
			var err error
			select {
			case e := <-m.In:
				err = sendRoom(ctx, ch, e)
			case b := <-me.code:
				// The role can change after the message was queued.
				if p.Can(m.Role(), p.Editor) {
					err = ch.Send(ctx, append([]byte{codeMessage}, b...))
				}
			case <-m.Gone:
				for len(m.In) > 0 {
					sendRoom(ctx, ch, <-m.In)
				}
				time.Sleep(200 * time.Millisecond)
				return
			case <-ctx.Done():
				return
			}
			if err != nil {
				return
			}
		}
	}()
	for {
		b, err := ch.Recv(ctx)
		if err != nil {
			return err
		}
		if len(b) > 0 && b[0] == codeMessage {
			if p.Can(m.Role(), p.Editor) && h.OnCode != nil {
				h.OnCode(id, b[1:])
			}
			continue
		}
		c, err := decode(b)
		if err != nil {
			return err // A correct helper does not send this.
		}
		if err := m.Do(c); err != nil {
			sendRoom(ctx, ch, p.Message{Type: p.Refused, Text: err.Error(), ID: c.ID})
		}
	}
}

// SendCode gives a code message to one person, if that person can edit.
func (h *Host) SendCode(person string, b []byte) error {
	h.mu.Lock()
	to := h.peers[person]
	h.mu.Unlock()
	if to == nil || !p.Can(to.member.Role(), p.Editor) {
		return errors.New("this person cannot receive code")
	}
	select {
	case to.code <- b:
		return nil
	case <-to.member.Gone:
		return errors.New("this person left")
	case <-time.After(20 * time.Second):
		to.member.Leave()
		return errors.New("this person is too slow")
	}
}

func sendRoom(ctx context.Context, ch *secure.Channel, m p.Message) error {
	return ch.Send(ctx, append([]byte{roomMessage}, p.Encode(m)...))
}

func decode(b []byte) (p.Message, error) {
	if len(b) == 0 || b[0] != roomMessage {
		return p.Message{}, errors.New("unknown kind of message")
	}
	return p.Decode(b[1:])
}

func recvRoom(ctx context.Context, ch *secure.Channel) (p.Message, error) {
	b, err := ch.Recv(ctx)
	if err != nil {
		return p.Message{}, err
	}
	return decode(b)
}

// Guest keeps one teammate connected to a room.
type Guest struct {
	Invite   secure.Invite
	Key      noise.DHKey
	Me       p.Person
	Password string
	OnEvent  func(p.Message)
	OnCode   func([]byte)
	Online   func(bool, error)

	mu sync.Mutex
	ch *secure.Channel
}

// Run connects, and connects again after a failure. It returns when ctx ends
// or when the host says that this person must not return.
func (g *Guest) Run(ctx context.Context) error {
	for wait := time.Second; ctx.Err() == nil; {
		ended, err := g.once(ctx, func() { wait = time.Second })
		if ended {
			return err
		}
		if ctx.Err() == nil {
			g.Online(false, err)
			pause(ctx, wait)
			wait = min(wait*2, 15*time.Second)
		}
	}
	return ctx.Err()
}

func (g *Guest) once(ctx context.Context, joined func()) (ended bool, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	first, stop := context.WithTimeout(ctx, 20*time.Second)
	defer stop()
	pipe, err := relay.Join(first, g.Invite)
	if err != nil {
		return false, err
	}
	defer pipe.Close()
	ch, err := secure.Dial(first, pipe, g.Invite, g.Key)
	if err != nil {
		return false, err
	}
	g.mu.Lock()
	me := g.Me
	g.mu.Unlock()
	if err := sendRoom(first, ch, p.Message{Type: p.Hello, Person: &me, Password: g.Password}); err != nil {
		return false, err
	}
	defer func() { g.mu.Lock(); g.ch = nil; g.mu.Unlock() }()
	for {
		b, err := ch.Recv(ctx)
		if err != nil {
			return false, err
		}
		if len(b) > 0 && b[0] == codeMessage {
			g.OnCode(b[1:])
			continue
		}
		m, err := decode(b)
		if err != nil {
			return false, err
		}
		switch m.Type {
		case p.Closed:
			return true, errors.New(m.Text)
		case p.Welcome:
			g.mu.Lock()
			g.ch = ch
			g.mu.Unlock()
			joined()
			g.OnEvent(m)
			g.Online(true, nil)
			continue
		}
		g.OnEvent(m)
	}
}

var errOffline = errors.New("you are not connected to the room now")

func (g *Guest) send(kind byte, b []byte) error {
	g.mu.Lock()
	ch := g.ch
	g.mu.Unlock()
	if ch == nil {
		return errOffline
	}
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	return ch.Send(ctx, append([]byte{kind}, b...))
}

func (g *Guest) Do(m p.Message) error {
	if err := m.Validate(); err != nil {
		return err
	}
	if m.Type == p.Hello { // Keep the new name and language for the next connection.
		g.mu.Lock()
		g.Me.Name, g.Me.Lang = m.Person.Name, m.Person.Lang
		g.mu.Unlock()
	}
	return g.send(roomMessage, p.Encode(m))
}

func (g *Guest) SendCode(b []byte) error { return g.send(codeMessage, b) }
