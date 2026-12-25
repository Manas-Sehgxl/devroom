// Package protocol has the messages that helpers send each other, and their limits.
package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Commands go from a member to the host. Events go from the host to the members.
const (
	Hello   = "hello"   // command: my name, language and the password
	Cursor  = "cursor"  // both: where a person points, and their cursor chat
	New     = "new"     // command: start a thread
	Reply   = "reply"   // command: add a note to a thread
	Resolve = "resolve" // command: close or reopen a thread
	Edit    = "edit"    // command: change the text of a task
	Claim   = "claim"   // command: my agent takes this task
	Update  = "update"  // command: progress of a task that my agent has
	Dismiss = "dismiss" // command: this is not a task
	Agents  = "agents"  // both: the agents that people have, and their state
	Role    = "role"    // command, host only: change what a person can do
	Kick    = "kick"    // command, host only: remove a person

	Welcome = "welcome" // event: the full state of the room
	People  = "people"  // event: who is in the room
	Changed = "thread"  // event: one thread is new or changed
	Refused = "refused" // event: the host did not do a command
	Closed  = "closed"  // event: the host removed you, or closed the room
)

// What a person can do. Each role includes the ones before it.
const (
	View    = "view"
	Comment = "comment"
	Editor  = "edit"
	Host    = "host"
)

var rank = map[string]int{View: 1, Comment: 2, Editor: 3, Host: 4}

// Can tells if a role includes another role.
func Can(have, need string) bool { return rank[have] >= rank[need] && rank[need] > 0 }

// States of a task.
const (
	Reading   = "reading" // Sarvam reads the comment
	Waiting   = "waiting" // a person must decide
	Working   = "working"
	Done      = "done"
	Failed    = "failed"
	Dismissed = "dismissed"
)

const (
	MaxText    = 1000 // characters
	maxName    = 40
	maxThreads = 1000
	maxNotes   = 200
)

// Languages that the room can translate between.
var Languages = map[string]string{
	"en": "English", "hi": "Hindi", "bn": "Bengali", "ta": "Tamil", "te": "Telugu", "mr": "Marathi",
	"gu": "Gujarati", "kn": "Kannada", "ml": "Malayalam", "pa": "Punjabi", "od": "Odia",
}

type Person struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Lang  string `json:"lang"`
	Role  string `json:"role"`
	Color string `json:"color"`
}

type Agent struct {
	ID     string `json:"id"`
	Owner  string `json:"owner"` // ID of the person
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	State  string `json:"state"` // idle, thinking or editing
	File   string `json:"file,omitempty"`
	Thread string `json:"thread,omitempty"`
}

// Target is an element in the app. The fields after Selector find it again
// when the page changes.
type Target struct {
	Page     string  `json:"page"`
	Selector string  `json:"selector"`
	Tag      string  `json:"tag,omitempty"`
	ElID     string  `json:"elId,omitempty"`
	TestID   string  `json:"testId,omitempty"`
	Text     string  `json:"text,omitempty"`
	Near     string  `json:"near,omitempty"` // heading before the element
	Source   string  `json:"source,omitempty"`
	X        float64 `json:"x"` // position inside the element, from 0 to 1
	Y        float64 `json:"y"`
}

type Note struct {
	ID    string `json:"id"`
	By    string `json:"by"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Lang  string `json:"lang"`
	Agent bool   `json:"agent,omitempty"`
	Text  string `json:"text"`
	At    int64  `json:"at"`
}

type Task struct {
	Kind   string `json:"kind"` // task, question or chat
	Text   string `json:"text"`
	Sarvam bool   `json:"sarvam"` // Sarvam wrote Text. If not, it is the original comment.
	State  string `json:"state"`
	Agent  string `json:"agent,omitempty"`
	AgentK string `json:"agentKind,omitempty"`
	Owner  string `json:"owner,omitempty"`
	File   string `json:"file,omitempty"`
	Result string `json:"result,omitempty"`
}

type Thread struct {
	ID       string  `json:"id"`
	Target   *Target `json:"target,omitempty"`
	Notes    []Note  `json:"notes"`
	Resolved bool    `json:"resolved,omitempty"`
	Task     *Task   `json:"task,omitempty"`
	At       int64   `json:"at"`
}

type Message struct {
	Type     string   `json:"type"`
	ID       string   `json:"id,omitempty"` // thread or person
	Text     string   `json:"text,omitempty"`
	Room     string   `json:"room,omitempty"`
	Password string   `json:"password,omitempty"`
	Role     string   `json:"role,omitempty"`
	State    string   `json:"state,omitempty"`
	File     string   `json:"file,omitempty"`
	Off      bool     `json:"off,omitempty"`
	Person   *Person  `json:"person,omitempty"`
	People   []Person `json:"people,omitempty"`
	Agents   []Agent  `json:"agents,omitempty"`
	Target   *Target  `json:"target,omitempty"`
	Thread   *Thread  `json:"thread,omitempty"`
	Threads  []Thread `json:"threads,omitempty"`
}

// Clean refuses control and direction characters. They can change what a screen shows.
func Clean(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, bad)
}

func bad(r rune) bool {
	return unicode.IsControl(r) || (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069)
}

// Tidy makes text safe to send: one line, no control characters, not too long.
func Tidy(s string, limit int) string {
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if bad(r) || r == utf8.RuneError {
			return ' '
		}
		return r
	}, s)), " ")
	if r := []rune(s); len(r) > limit {
		s = string(r[:limit-1]) + "…"
	}
	return s
}

func short(limit int, all ...string) error {
	for _, s := range all {
		if utf8.RuneCountInString(s) > limit || !Clean(s) {
			return fmt.Errorf("text is longer than %d characters, or has characters that are not permitted", limit)
		}
	}
	return nil
}

func (p Person) Validate() error {
	if strings.TrimSpace(p.Name) == "" || utf8.RuneCountInString(p.Name) > maxName || !Clean(p.Name) {
		return fmt.Errorf("a name must have 1 to %d characters", maxName)
	}
	if Languages[p.Lang] == "" {
		return errors.New("this language is not supported")
	}
	return short(64, p.ID, p.Role, p.Color)
}

func (t *Target) validate() error {
	if t == nil {
		return nil
	}
	for _, v := range []float64{t.X, t.Y} {
		if math.IsNaN(v) || v < -100 || v > 100 {
			return errors.New("a position is not correct")
		}
	}
	return errors.Join(short(600, t.Selector, t.Page), short(200, t.Tag, t.ElID, t.TestID, t.Text, t.Near, t.Source))
}

func (t Thread) validate() error {
	if len(t.Notes) == 0 || len(t.Notes) > maxNotes {
		return errors.New("a thread has too many notes, or none")
	}
	for _, n := range t.Notes {
		if err := errors.Join(short(64, n.ID, n.By, n.Name, n.Color, n.Lang), short(MaxText, n.Text)); err != nil {
			return err
		}
	}
	if k := t.Task; k != nil {
		if err := errors.Join(short(64, k.Kind, k.State, k.Agent, k.AgentK, k.Owner), short(300, k.File), short(MaxText, k.Text, k.Result)); err != nil {
			return err
		}
	}
	return errors.Join(short(64, t.ID), t.Target.validate())
}

func (m Message) Validate() error {
	if err := errors.Join(short(64, m.ID, m.Role, m.State), short(200, m.Password, m.Room), short(300, m.File), short(MaxText, m.Text), m.Target.validate()); err != nil {
		return err
	}
	if m.Person != nil {
		if err := m.Person.Validate(); err != nil {
			return err
		}
	}
	if len(m.People) > 100 || len(m.Agents) > 300 || len(m.Threads) > maxThreads {
		return errors.New("a list is too long")
	}
	for _, p := range m.People {
		if err := p.Validate(); err != nil {
			return err
		}
	}
	for _, a := range m.Agents {
		if err := errors.Join(short(64, a.ID, a.Owner, a.Kind, a.Name, a.State, a.Thread), short(300, a.File)); err != nil {
			return err
		}
	}
	if m.Thread != nil {
		if err := m.Thread.validate(); err != nil {
			return err
		}
	}
	for _, t := range m.Threads {
		if err := t.validate(); err != nil {
			return err
		}
	}
	missing := false
	switch m.Type {
	case Hello:
		missing = m.Person == nil
	case New, Reply, Edit:
		missing = strings.TrimSpace(m.Text) == "" || (m.Type != New && m.ID == "")
	case Resolve, Claim, Update, Dismiss, Kick:
		missing = m.ID == ""
	case Role:
		missing = m.ID == "" || rank[m.Role] == 0 || m.Role == Host
	case Changed:
		missing = m.Thread == nil
	case Welcome:
		missing = m.Person == nil
	case Cursor, Agents, People, Refused, Closed:
	default:
		return errors.New("unknown message type")
	}
	if missing {
		return fmt.Errorf("the %s message is not complete", m.Type)
	}
	return nil
}

func Encode(m Message) []byte {
	b, err := json.Marshal(m)
	if err != nil {
		panic(err) // Only a NaN can cause this, and Validate refuses it.
	}
	return b
}

// Decode refuses unknown fields, extra data and messages that break a limit.
func Decode(b []byte) (Message, error) {
	var m Message
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil {
		return m, err
	}
	if d.More() {
		return m, errors.New("extra data after the message")
	}
	return m, m.Validate()
}
