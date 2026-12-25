// Package room has the state that the host owns: who is in, and who gets each message.
package room

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/flynn/noise"

	"github.com/Manas-Sehgxl/devroom/internal/protocol"
	"github.com/Manas-Sehgxl/devroom/internal/secure"
)

type Room struct {
	mu      sync.Mutex
	next    int
	members map[string]*Member
}

// Member is one person in the room. In carries the messages for that person.
type Member struct {
	protocol.Person
	In   chan protocol.Message
	room *Room
	gone chan struct{}
}

func New() *Room { return &Room{members: map[string]*Member{}} }

// Enter adds a person. The room gives the ID, so a person cannot take the ID of another.
func (r *Room) Enter(p protocol.Person) (*Member, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	p.ID = strconv.Itoa(r.next)
	m := &Member{Person: p, In: make(chan protocol.Message, 256), room: r, gone: make(chan struct{})}
	r.members[p.ID] = m
	r.tellPeople()
	return m, nil
}

func (r *Room) tellPeople() {
	all := make([]protocol.Person, 0, len(r.members))
	for _, m := range r.members {
		all = append(all, m.Person)
	}
	sort.Slice(all, func(i, j int) bool {
		return len(all[i].ID) < len(all[j].ID) || len(all[i].ID) == len(all[j].ID) && all[i].ID < all[j].ID
	})
	for _, m := range r.members {
		m.push(protocol.Message{Type: protocol.People, People: all})
	}
}

// push is called with the room locked.
func (m *Member) push(msg protocol.Message) {
	select {
	case m.In <- msg:
	case <-m.gone:
	default: // Too slow. Remove this person so that the others do not wait.
		delete(m.room.members, m.ID)
		close(m.gone)
	}
}

func (m *Member) Leave() {
	m.room.mu.Lock()
	defer m.room.mu.Unlock()
	if m.room.members[m.ID] == m {
		delete(m.room.members, m.ID)
		close(m.gone)
		m.room.tellPeople()
	}
}

// Say sends a message to all the others. The sender comes from the room, not from the message.
func (m *Member) Say(text string) error {
	from := m.Person
	msg := protocol.Message{Type: protocol.Chat, From: &from, Text: text}
	if err := msg.Validate(); err != nil {
		return err
	}
	m.room.mu.Lock()
	defer m.room.mu.Unlock()
	for id, o := range m.room.members {
		if id != m.ID {
			o.push(msg)
		}
	}
	return nil
}

// Serve does the handshake with one teammate and keeps them in the room until they leave.
func (r *Room) Serve(ctx context.Context, p secure.Pipe, roomID string, me noise.DHKey, secret []byte) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	first, stop := context.WithTimeout(ctx, 15*time.Second)
	defer stop()
	ch, err := secure.Accept(first, p, roomID, me, secret)
	if err != nil {
		return err
	}
	b, err := ch.Recv(first)
	if err != nil {
		return err
	}
	hi, err := protocol.Decode(b)
	if err != nil || hi.Type != protocol.Hello {
		return errors.New("the teammate did not send a correct hello")
	}
	m, err := r.Enter(*hi.From)
	if err != nil {
		return err
	}
	defer m.Leave()
	go func() {
		defer cancel()
		for {
			select {
			case msg := <-m.In:
				if ch.Send(ctx, protocol.Encode(msg)) != nil {
					return
				}
			case <-m.gone:
				return
			case <-ctx.Done():
				return
			}
		}
	}()
	for {
		b, err := ch.Recv(ctx)
		if err != nil {
			return err
		}
		msg, err := protocol.Decode(b)
		if err != nil {
			return err
		}
		if msg.Type != protocol.Chat {
			return errors.New("a teammate can only send chat messages")
		}
		if err := m.Say(msg.Text); err != nil {
			return err
		}
	}
}

// Guest is the teammate's side of the room.
type Guest struct {
	ch *secure.Channel
	In chan protocol.Message // closed when the room ends
}

func Join(ctx context.Context, p secure.Pipe, inv secure.Invite, me protocol.Person) (*Guest, error) {
	k, err := secure.NewKeypair()
	if err != nil {
		return nil, err
	}
	ch, err := secure.Dial(ctx, p, inv, k)
	if err != nil {
		return nil, err
	}
	if err := ch.Send(ctx, protocol.Encode(protocol.Message{Type: protocol.Hello, From: &me})); err != nil {
		return nil, err
	}
	g := &Guest{ch, make(chan protocol.Message, 256)}
	go func() {
		defer close(g.In)
		defer ch.Close() // The host must always see that this person left.
		for {
			b, err := ch.Recv(ctx)
			if err != nil {
				return
			}
			m, err := protocol.Decode(b)
			if err != nil {
				return
			}
			select {
			case g.In <- m:
			case <-ctx.Done():
				return
			}
		}
	}()
	return g, nil
}

func (g *Guest) Say(ctx context.Context, text string) error {
	m := protocol.Message{Type: protocol.Chat, Text: text}
	if err := m.Validate(); err != nil {
		return err
	}
	return g.ch.Send(ctx, protocol.Encode(m))
}
