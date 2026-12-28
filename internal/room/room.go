// Package room has the state that the host owns. Every change goes through Do,
// which checks what the person is permitted to do.
package room

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"slices"
	"sync"
	"time"

	p "github.com/Manas-Sehgxl/devroom/internal/protocol"
)

// The colors of people. The colors of agents are in web/src/ui.tsx, and no person gets one of them.
var colors = []string{"#2fc6b0", "#a996ff", "#ff8fb1", "#e58af0", "#d8c3a5", "#ff7a7a", "#b8c4ff", "#7fe3d4"}

const maxPeople = 50

type Room struct {
	Name string
	// OnText runs, without the lock, when a thread has new text from a person.
	OnText func(p.Thread)
	// OnChange runs, without the lock, when the threads must be saved.
	OnChange func()

	mu      sync.Mutex
	members []*Member
	roles   map[string]string // kept when a person leaves, so that they get the same role back
	colors  map[string]string
	banned  map[string]bool
	threads []p.Thread
	def     string // role of a new person
}

// Member is one person in the room. In carries the events for that person.
type Member struct {
	In     chan p.Message
	Gone   chan struct{}
	room   *Room
	person p.Person
	agents []p.Agent
	tokens float64
	last   time.Time
}

func New(name, role string, threads []p.Thread) *Room {
	for i := range threads { // A task cannot continue after a restart.
		if k := threads[i].Task; k != nil && (k.State == p.Working || k.State == p.Reading) {
			k.State = p.Waiting
		}
	}
	return &Room{Name: name, def: role, threads: threads, roles: map[string]string{}, colors: map[string]string{}, banned: map[string]bool{}}
}

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Enter adds a person. id comes from their key, so a person who returns is
// the same person, and nobody can take the ID of another.
func (r *Room) Enter(id string, who p.Person, host bool) (*Member, error) {
	if err := who.Validate(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.banned[id] {
		return nil, errors.New("the host removed you from this room")
	}
	if len(r.members) >= maxPeople {
		return nil, errors.New("this room is full")
	}
	for _, m := range r.members {
		if m.person.ID == id { // The old connection of the same person.
			r.remove(m, "")
			break
		}
	}
	who.ID, who.Role = id, r.def
	if v := r.roles[id]; v != "" {
		who.Role = v
	}
	if host {
		who.Role = p.Host
	}
	r.roles[id] = who.Role
	if r.colors[id] == "" {
		r.colors[id] = colors[len(r.colors)%len(colors)]
	}
	who.Color = r.colors[id]
	m := &Member{In: make(chan p.Message, 1024), Gone: make(chan struct{}), room: r, person: who, tokens: 60, last: time.Now()}
	r.members = append(r.members, m)
	m.push(p.Message{Type: p.Welcome, Room: r.Name, Person: &who, People: r.people(), Agents: r.agents(), Threads: r.copyThreads()})
	r.send(p.Message{Type: p.People, People: r.people()}, nil)
	return m, nil
}

func (r *Room) people() []p.Person {
	out := make([]p.Person, 0, len(r.members))
	for _, m := range r.members {
		out = append(out, m.person)
	}
	return out
}

func (r *Room) agents() []p.Agent {
	var out []p.Agent
	for _, m := range r.members {
		out = append(out, m.agents...)
	}
	return out
}

func clone(t p.Thread) p.Thread {
	t.Notes = slices.Clone(t.Notes)
	if t.Task != nil {
		k := *t.Task
		t.Task = &k
	}
	return t
}

func (r *Room) copyThreads() []p.Thread {
	out := make([]p.Thread, len(r.threads))
	for i, t := range r.threads {
		out[i] = clone(t)
	}
	return out
}

func (r *Room) Threads() []p.Thread { r.mu.Lock(); defer r.mu.Unlock(); return r.copyThreads() }

// send gives an event to all members but one. The room must be locked.
func (r *Room) send(e p.Message, not *Member) {
	for _, m := range slices.Clone(r.members) {
		if m != not {
			m.push(e)
		}
	}
}

func (m *Member) push(e p.Message) {
	if e.Type == p.Cursor && len(m.In) > cap(m.In)/4 {
		return // The next position replaces this one.
	}
	select {
	case m.In <- e:
	default: // Too slow. They can connect again.
		m.room.remove(m, "")
	}
}

// remove takes a member out. The room must be locked.
func (r *Room) remove(m *Member, reason string) {
	i := slices.Index(r.members, m)
	if i < 0 {
		return
	}
	if reason != "" {
		select {
		case m.In <- p.Message{Type: p.Closed, Text: reason}:
		default:
		}
	}
	r.members = slices.Delete(r.members, i, i+1)
	close(m.Gone)
	for i := range r.threads {
		if k := r.threads[i].Task; k != nil && k.State == p.Working && k.Owner == m.person.ID {
			k.State, k.Result = p.Failed, m.person.Name+" left before the agent finished."
			r.changed(i)
		}
	}
	r.send(p.Message{Type: p.People, People: r.people()}, nil)
	if len(m.agents) > 0 {
		r.send(p.Message{Type: p.Agents, Agents: r.agents()}, nil)
	}
}

func (m *Member) Leave() { m.room.mu.Lock(); defer m.room.mu.Unlock(); m.room.remove(m, "") }

func (m *Member) Role() string { m.room.mu.Lock(); defer m.room.mu.Unlock(); return m.person.Role }

// Close tells all the members that the room ended.
func (r *Room) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, m := range slices.Clone(r.members) {
		r.remove(m, "The host closed the room.")
	}
}

func (r *Room) changed(i int) {
	t := clone(r.threads[i])
	r.send(p.Message{Type: p.Changed, Thread: &t}, nil)
}

var need = map[string]string{
	p.Hello: p.View, p.Cursor: p.View, p.Agents: p.Comment, p.New: p.Comment, p.Reply: p.Comment, p.Resolve: p.Comment,
	p.Edit: p.Editor, p.Claim: p.Editor, p.Update: p.Editor, p.Dismiss: p.Editor, p.Role: p.Host, p.Kick: p.Host,
}

// Do runs one command from a member. It returns an error that the member can read.
func (m *Member) Do(c p.Message) error {
	if err := c.Validate(); err != nil {
		return err
	}
	r := m.room
	r.mu.Lock()
	text, save, err := r.do(m, c)
	r.mu.Unlock()
	if err == nil && text != nil && r.OnText != nil {
		r.OnText(*text)
	}
	if err == nil && save && r.OnChange != nil {
		r.OnChange()
	}
	return err
}

func (r *Room) do(m *Member, c p.Message) (text *p.Thread, save bool, err error) {
	if !slices.Contains(r.members, m) {
		return nil, false, errors.New("you are not in the room")
	}
	if need[c.Type] == "" {
		return nil, false, errors.New("this is not a command")
	}
	if !p.Can(m.person.Role, need[c.Type]) {
		return nil, false, errors.New("you do not have permission. Ask the host")
	}
	now, cost := time.Now(), 4.0
	if c.Type == p.Cursor {
		cost = 1
	}
	m.tokens = min(120, m.tokens+now.Sub(m.last).Seconds()*40)
	m.last = now
	if m.tokens < cost {
		if c.Type == p.Cursor {
			return nil, false, nil
		}
		return nil, false, errors.New("too many messages. Wait a moment")
	}
	m.tokens -= cost

	i := slices.IndexFunc(r.threads, func(t p.Thread) bool { return t.ID == c.ID })
	switch c.Type {
	case p.Reply, p.Resolve, p.Edit, p.Claim, p.Update, p.Dismiss:
		if i < 0 {
			return nil, false, errors.New("this comment does not exist")
		}
	}
	note := func(agent bool) p.Note {
		n := p.Note{ID: newID(), By: m.person.ID, Name: m.person.Name, Color: m.person.Color, Lang: m.person.Lang, Agent: agent, Text: c.Text, At: now.UnixMilli()}
		return n
	}
	switch c.Type {
	case p.Cursor:
		who := m.person
		r.send(p.Message{Type: p.Cursor, Person: &who, Target: c.Target, Text: c.Text}, m)
		return nil, false, nil
	case p.Hello: // A person changed their own name or language.
		m.person.Name, m.person.Lang = c.Person.Name, c.Person.Lang
		r.send(p.Message{Type: p.People, People: r.people()}, nil)
		return nil, false, nil
	case p.Agents:
		if len(c.Agents) > 6 {
			return nil, false, errors.New("too many agents")
		}
		m.agents = nil
		for _, a := range c.Agents {
			a.Owner = m.person.ID
			a.ID = m.person.ID + "/" + p.Tidy(a.Kind, 20)
			m.agents = append(m.agents, a)
		}
		r.send(p.Message{Type: p.Agents, Agents: r.agents()}, nil)
		return nil, false, nil
	case p.New:
		if len(r.threads) >= 1000 {
			return nil, false, errors.New("this room has too many comments")
		}
		r.threads = append(r.threads, p.Thread{ID: newID(), Target: c.Target, Notes: []p.Note{note(false)}, At: now.UnixMilli(),
			Task: &p.Task{Kind: "task", Text: c.Text, State: p.Reading}})
		i = len(r.threads) - 1
		t := clone(r.threads[i])
		text = &t
	case p.Reply:
		t := &r.threads[i]
		if len(t.Notes) >= 200 {
			return nil, false, errors.New("this comment has too many replies")
		}
		n := note(c.State == "agent")
		if n.Agent {
			n.Name, n.Lang = p.Tidy(c.Role, 40), "en"
			if n.Name == "" {
				n.Name = "Agent"
			}
		}
		t.Notes = append(t.Notes, n)
		if t.Task != nil && t.Task.State == p.Waiting && !n.Agent {
			c := clone(*t)
			text = &c
		}
	case p.Resolve:
		r.threads[i].Resolved = !c.Off
	case p.Edit:
		k := r.threads[i].Task
		if k == nil || k.State == p.Working {
			return nil, false, errors.New("an agent works on this task now")
		}
		k.Text, k.Sarvam, k.Kind, k.State = c.Text, false, "task", p.Waiting
	case p.Claim:
		k := r.threads[i].Task
		if k == nil || k.State == p.Working {
			return nil, false, errors.New("an agent already works on this task")
		}
		k.State, k.Agent, k.AgentK, k.Owner, k.Result, k.File, k.Kind = p.Working, p.Tidy(c.Text, 40), p.Tidy(c.State, 20), m.person.ID, "", "", "task"
	case p.Update:
		k := r.threads[i].Task
		if k == nil || k.Owner != m.person.ID {
			return nil, false, errors.New("your agent does not have this task")
		}
		if c.State == p.Waiting && (k.State == p.Done || k.State == p.Failed) { // Its owner undid the change.
			k.State, k.Agent, k.AgentK, k.Owner, k.Result, k.File = p.Waiting, "", "", "", "", ""
			break
		}
		if k.State != p.Working {
			return nil, false, errors.New("your agent does not have this task")
		}
		k.File = c.File
		if c.State == p.Done || c.State == p.Failed {
			k.State, k.Result = c.State, c.Text
		}
	case p.Dismiss:
		k := r.threads[i].Task
		if k == nil || k.State == p.Working {
			return nil, false, errors.New("an agent works on this task now")
		}
		k.State = p.Dismissed
	case p.Role, p.Kick:
		j := slices.IndexFunc(r.members, func(o *Member) bool { return o.person.ID == c.ID })
		if j < 0 || r.members[j] == m {
			return nil, false, errors.New("you cannot change this person")
		}
		if c.Type == p.Kick {
			r.banned[c.ID] = true
			r.remove(r.members[j], "The host removed you from the room.")
			return nil, false, nil
		}
		r.members[j].person.Role, r.roles[c.ID] = c.Role, c.Role
		r.send(p.Message{Type: p.People, People: r.people()}, nil)
		return nil, false, nil
	}
	r.changed(i)
	return text, true, nil
}

// SetTask saves what Sarvam understood. seen is the number of notes that Sarvam
// read, so an old answer cannot replace a newer one.
func (r *Room) SetTask(id string, seen int, kind, text string, sarvam bool) {
	r.mu.Lock()
	i := slices.IndexFunc(r.threads, func(t p.Thread) bool { return t.ID == id })
	ok := i >= 0 && len(r.threads[i].Notes) == seen && r.threads[i].Task != nil &&
		(r.threads[i].Task.State == p.Reading || r.threads[i].Task.State == p.Waiting)
	if ok {
		k := r.threads[i].Task
		k.Kind, k.Text, k.Sarvam, k.State = kind, p.Tidy(text, p.MaxText), sarvam, p.Waiting
		r.changed(i)
	}
	r.mu.Unlock()
	if ok && r.OnChange != nil {
		r.OnChange()
	}
}

// SetDefaultRole changes the role of people who join for the first time.
func (r *Room) SetDefaultRole(role string) { r.mu.Lock(); r.def = role; r.mu.Unlock() }
func (r *Room) DefaultRole() string        { r.mu.Lock(); defer r.mu.Unlock(); return r.def }
