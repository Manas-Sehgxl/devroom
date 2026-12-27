// Package helper runs on each person's computer. It connects the window in the
// browser, the app, the project, the agents and the room.
package helper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Manas-Sehgxl/devroom/internal/agents"
	"github.com/Manas-Sehgxl/devroom/internal/config"
	"github.com/Manas-Sehgxl/devroom/internal/detect"
	"github.com/Manas-Sehgxl/devroom/internal/files"
	"github.com/Manas-Sehgxl/devroom/internal/link"
	p "github.com/Manas-Sehgxl/devroom/internal/protocol"
	"github.com/Manas-Sehgxl/devroom/internal/room"
	"github.com/Manas-Sehgxl/devroom/internal/sarvam"
	"github.com/Manas-Sehgxl/devroom/internal/syncer"
)

// Room is the connection to the room. A host and a teammate have different ones.
type Room interface {
	Do(p.Message) error
}

type Options struct {
	Project    detect.Project
	HasProject bool
	Empty      bool   // the folder is empty, and the project can come from the room
	App        string // address of the dev server. Empty means: find it.
	Me         p.Person
	Sarvam     *sarvam.Client
	Model      string
	Speak      bool
	Invite     string     // shown to the host
	RelayPort  int        // port of the built-in relay, or 0
	Host       *link.Host // nil for a teammate
	Home       bool       // only the start screen, without a room
	Quit       func()     // closes the room, or leaves it
}

type Helper struct {
	Options
	Room   Room
	agents []agents.Agent
	win    *window
	app    *app
	store  string         // folder for comments and undo data
	sync   *syncer.Engine // nil without a project

	SendCode func(person string, b []byte) error

	kind struct { // Project, when it is not known at the start
		sync.Mutex
		pr    detect.Project
		empty bool
	}

	mu       sync.Mutex
	me       p.Person
	room     string
	people   []p.Person
	theirs   []p.Agent
	threads  []p.Thread
	online   bool
	problem  string // why the room is not online
	ended    string
	tr       map[string]string // translations: note ID, or "task:"+thread ID+state
	trBusy   map[string]bool
	mine     map[string]p.Agent // state of my agents, by kind
	running  map[string]context.CancelFunc
	undo     map[string]bool
	appURL   string
	outside  map[string]*outside // tasks that an agent in the terminal has
	asking   map[string]bool     // questions that Sarvam reads now
	news     []string            // what others did while this person was away
	summary  string              // the news in a few sentences, from Sarvam
	lastSeen string
	met      bool // the first state of the room arrived
	models   []string
	public   string // address of the tunnel, or "starting"
	noSync   bool   // this person switched the code sync off
	saveWait *time.Timer
	ctx      context.Context
}

func New(o Options) *Helper {
	h := &Helper{Options: o, me: o.Me, tr: map[string]string{}, trBusy: map[string]bool{}, mine: map[string]p.Agent{},
		running: map[string]context.CancelFunc{}, undo: map[string]bool{}, asking: map[string]bool{}, outside: map[string]*outside{}, store: config.ProjectDir(o.Project.Dir)}
	if o.HasProject {
		h.agents = agents.Find(o.Sarvam, o.Model)
	}
	for _, a := range h.agents {
		h.mine[a.Kind()] = p.Agent{Kind: a.Kind(), Name: a.Name(), State: "idle"}
	}
	h.kind.pr, h.kind.empty = o.Project, o.Empty
	if o.HasProject {
		e, err := syncer.New(syncer.Options{Dir: o.Project.Dir, Host: o.Host != nil, Send: h.sendCode, Changed: h.codeChanged, Me: func() string {
			h.mu.Lock()
			defer h.mu.Unlock()
			return h.me.Name
		}})
		if err != nil {
			h.problem = "cannot read the project: " + err.Error()
		}
		h.sync = e
	}
	h.win = newWindow(h)
	h.app = newApp(h)
	return h
}

func (h *Helper) project() detect.Project {
	h.kind.Lock()
	defer h.kind.Unlock()
	return h.kind.pr
}

// empty is true until the project arrives from the room.
func (h *Helper) empty() bool { h.kind.Lock(); defer h.kind.Unlock(); return h.kind.empty }

// arrived looks at the folder again after files came in.
func (h *Helper) arrived() {
	h.kind.Lock()
	defer h.kind.Unlock()
	if !h.kind.empty {
		return
	}
	if pr, ok := detect.Find(h.Project.Dir); ok {
		h.kind.pr, h.kind.empty = pr, false
	}
}

// LoadThreads reads the comments of the last time that this project was open.
func LoadThreads(dir string) ([]p.Thread, error) {
	var all []p.Thread
	err := config.ReadJSON(filepath.Join(config.ProjectDir(dir), "threads.json"), &all)
	return all, err
}

// UseHostRoom connects the helper to a room on this computer.
func (h *Helper) UseHostRoom(r *room.Room) error {
	r.OnText = func(t p.Thread) { go h.understand(r, t) }
	r.OnChange = func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.saveWait == nil {
			h.saveWait = time.AfterFunc(300*time.Millisecond, func() { h.save(r) })
		}
	}
	m, err := r.Enter("host", h.Me, true)
	if err != nil {
		return err
	}
	h.Room = m
	go func() {
		for {
			select {
			case e := <-m.In:
				h.OnEvent(e)
			case <-m.Gone:
				return
			}
		}
	}()
	return nil
}

func (h *Helper) save(r *room.Room) {
	h.mu.Lock()
	h.saveWait = nil
	h.mu.Unlock()
	if err := config.WriteJSON(filepath.Join(h.store, "threads.json"), r.Threads()); err != nil {
		h.win.toast("Cannot save the comments: "+err.Error(), true)
	}
}

// Save writes the comments now. Call it before the program ends.
func (h *Helper) Save() {
	if h.Host != nil {
		h.save(h.Host.Room)
	}
}

func (h *Helper) understand(r *room.Room, t p.Thread) {
	var said []string
	for _, n := range t.Notes {
		if !n.Agent {
			said = append(said, n.Text)
		}
	}
	last := said[len(said)-1]
	if h.Sarvam == nil {
		r.SetTask(t.ID, len(t.Notes), "task", last, false)
		return
	}
	u, err := h.Sarvam.Understand(h.ctx, brief(t.Target), said)
	if err != nil {
		h.win.toast("Sarvam could not read the comment: "+err.Error(), true)
		r.SetTask(t.ID, len(t.Notes), "task", last, false)
		return
	}
	if u.Text == "" {
		u.Text = last
	}
	r.SetTask(t.ID, len(t.Notes), u.Kind, u.Text, true)
}

// brief names an element, for the model that writes the task.
func brief(t *p.Target) string {
	switch {
	case t == nil:
		return "none, the comment is about the full page"
	case t.Text != "" && len([]rune(t.Text)) < 60:
		return fmt.Sprintf("%s %q", role(t.Tag), t.Text)
	case t.Near != "":
		return fmt.Sprintf("%s in the part of the page with the heading %q", role(t.Tag), t.Near)
	}
	return role(t.Tag) + fmt.Sprintf(" that starts with %q", t.Text)
}

func role(tag string) string {
	switch tag {
	case "button":
		return "button"
	case "a": // It often looks like a button.
		return "button or link"
	case "h1", "h2", "h3", "h4":
		return "heading"
	case "img", "svg", "path", "canvas":
		return "picture"
	case "p", "span", "b", "strong", "em", "small", "li", "td", "th":
		return "text"
	case "input", "textarea", "select":
		return "form field"
	}
	return "part of the page"
}

// about describes an element with all details, for a coding agent.
func about(t *p.Target) string {
	if t == nil {
		return "none, the comment is about the full page"
	}
	s := "<" + t.Tag + ">"
	if t.Text != "" {
		s += fmt.Sprintf(" with the text %q", t.Text)
	}
	if t.Near != "" {
		s += fmt.Sprintf(", near the heading %q", t.Near)
	}
	if t.ElID != "" {
		s += ", id " + t.ElID
	}
	if t.TestID != "" {
		s += ", test id " + t.TestID
	}
	s += ", on the page " + t.Page
	if t.Source != "" {
		s += ", source " + t.Source
	}
	return s + ", CSS path " + t.Selector
}

// OnEvent gets each event from the room.
func (h *Helper) OnEvent(e p.Message) {
	h.mu.Lock()
	switch e.Type {
	case p.Cursor:
		h.mu.Unlock()
		if e.Person != nil {
			h.win.send(map[string]any{"type": "cursor", "person": e.Person, "target": e.Target, "text": e.Text})
		}
		return
	case p.Refused:
		h.mu.Unlock()
		h.win.toast(e.Text, true)
		return
	case p.Welcome:
		h.me, h.room, h.people, h.theirs, h.threads = *e.Person, e.Room, e.People, e.Agents, e.Threads
		if !h.met {
			h.met, h.news = true, h.missed()
		}
		defer h.tellAgents()
		defer h.syncNow()
	case p.People:
		h.people = e.People
		for _, x := range e.People {
			if x.ID == h.me.ID {
				h.me = x
			}
		}
		defer h.syncNow()
	case p.Agents:
		h.theirs = e.Agents
	case p.Changed:
		i := slices.IndexFunc(h.threads, func(t p.Thread) bool { return t.ID == e.Thread.ID })
		if i < 0 {
			h.threads = append(h.threads, *e.Thread)
		} else {
			if was, now := h.threads[i].Task, e.Thread.Task; was != nil && now != nil && was.State == p.Working && now.State == p.Done && (now.Owner == h.me.ID || e.Thread.Notes[0].By == h.me.ID) {
				go h.speak(*e.Thread)
			}
			h.threads[i] = *e.Thread
		}
	}
	h.translate()
	h.markSeen()
	h.mu.Unlock()
	h.win.changed()
}

// Online reports the connection between this helper and the room.
func (h *Helper) Online(on bool, err error) {
	h.mu.Lock()
	h.online, h.problem = on, ""
	if err != nil {
		h.problem = err.Error()
	}
	h.mu.Unlock()
	if h.sync != nil {
		if on {
			h.sync.Connected()
		} else {
			h.sync.Lost()
		}
	}
	h.win.changed()
}

// Ended tells the window that this room is over.
func (h *Helper) Ended(why string) {
	h.mu.Lock()
	h.ended, h.online = why, false
	for _, stop := range h.running {
		stop()
	}
	h.mu.Unlock()
	h.win.changed()
}

// translate asks Sarvam for the texts that are in another language than mine.
// The helper must be locked.
func (h *Helper) translate() {
	if h.Sarvam == nil {
		return
	}
	want := func(key, text, from string) {
		if text == "" || from == h.me.Lang || p.Languages[from] == "" || h.tr[key] != "" || h.trBusy[key] || len(h.trBusy) > 8 {
			return
		}
		h.trBusy[key] = true
		to := h.me.Lang
		go func() {
			s, err := h.Sarvam.Translate(h.ctx, text, from, to, p.Languages)
			h.mu.Lock()
			if delete(h.trBusy, key); err == nil && to == h.me.Lang {
				h.tr[key] = p.Tidy(s, 2*p.MaxText)
			} else if err != nil {
				h.tr[key] = text // Show the original. Do not try again and again.
			}
			h.translate()
			h.mu.Unlock()
			h.win.changed()
		}()
	}
	for i := len(h.threads) - 1; i >= max(0, len(h.threads)-60); i-- { // New comments first.
		t := h.threads[i]
		for _, n := range t.Notes {
			want(n.ID, n.Text, n.Lang)
		}
		if k := t.Task; k != nil && k.Sarvam && k.Kind == "task" {
			want("task:"+t.ID+":"+k.Text, k.Text, "en")
		}
		if t.Task != nil {
			want("result:"+t.ID+":"+t.Task.Result, t.Task.Result, "en")
		}
	}
}

// tellAgents sends the state of my agents to the room.
func (h *Helper) tellAgents() {
	h.mu.Lock()
	all := make([]p.Agent, 0, len(h.mine))
	for _, a := range h.mine {
		all = append(all, a)
	}
	slices.SortFunc(all, func(a, b p.Agent) int { return strings.Compare(b.Kind, a.Kind) })
	h.mu.Unlock()
	if len(all) > 0 {
		go h.Room.Do(p.Message{Type: p.Agents, Agents: all})
	}
}

// Send gives a task to one of my agents. Only the owner of the agent can do
// this, so text from the room never starts work by itself.
func (h *Helper) Send(id, kind string) error {
	h.mu.Lock()
	i := slices.IndexFunc(h.agents, func(a agents.Agent) bool { return kind == "" || a.Kind() == kind })
	j := slices.IndexFunc(h.threads, func(t p.Thread) bool { return t.ID == id })
	if i < 0 || j < 0 || h.threads[j].Task == nil {
		h.mu.Unlock()
		if i < 0 {
			return errors.New("this computer has no agent for the project. Run \"devroom key\" to use the Sarvam agent, or install Claude Code or Codex")
		}
		return errors.New("this task does not exist")
	}
	a, t := h.agents[i], h.threads[j]
	if len(h.running) > 0 {
		h.mu.Unlock()
		return errors.New("one of your agents works now. Two agents in one folder can damage each other's changes")
	}
	ctx, cancel := context.WithTimeout(h.ctx, agents.Limit)
	h.running[id] = cancel
	h.mu.Unlock()
	done := func() { cancel(); h.mu.Lock(); delete(h.running, id); h.mu.Unlock() }
	if err := h.Room.Do(p.Message{Type: p.Claim, ID: id, Text: a.Name(), State: a.Kind()}); err != nil {
		done()
		return err
	}
	go func() {
		defer done()
		h.work(ctx, a, t)
	}()
	return nil
}

// claimed waits until the room gives a task to this person. Another agent can be faster.
func (h *Helper) claimed(id string) (t p.Thread, ok bool) {
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(30 * time.Millisecond) {
		h.mu.Lock()
		i := slices.IndexFunc(h.threads, func(x p.Thread) bool { return x.ID == id })
		if i < 0 || h.threads[i].Task == nil {
			h.mu.Unlock()
			return t, false
		}
		t = h.threads[i]
		k, me := *t.Task, h.me.ID
		h.mu.Unlock()
		if k.State == p.Working {
			return t, k.Owner == me
		}
	}
	return t, false
}

func (h *Helper) work(ctx context.Context, a agents.Agent, t p.Thread) {
	if _, ok := h.claimed(t.ID); !ok {
		return
	}
	before, began := h.snapshot(), time.Now()
	set := func(state, file string) {
		h.mu.Lock()
		h.mine[a.Kind()] = p.Agent{Kind: a.Kind(), Name: a.Name(), State: state, File: file, Thread: t.ID}
		h.mu.Unlock()
		h.tellAgents()
	}
	set("thinking", "")
	var said []string
	for _, n := range t.Notes {
		said = append(said, n.Name+": "+n.Text)
	}
	last := ""
	summary, err := a.Run(ctx, agents.Job{Dir: h.Project.Dir, Task: t.Task.Text, Element: about(t.Target), Comments: said, Report: func(state, file string) {
		file = p.Tidy(file, 200)
		if s := state + file; s != last && (file != "" || last == "") {
			last = s
			set(state, file)
			if state == "editing" {
				h.Room.Do(p.Message{Type: p.Update, ID: t.ID, File: file})
			}
		}
	}})
	if h.sync != nil {
		h.sync.Scan() // Share the changes now, before the task is done.
	}
	changed := h.keepUndo(t.ID, before, began)
	m := p.Message{Type: p.Update, ID: t.ID, State: p.Done, Text: h.clean(summary), File: first(changed)}
	if err != nil {
		m.State, m.Text = p.Failed, h.clean(err.Error())
	}
	h.mu.Lock()
	h.mine[a.Kind()] = p.Agent{Kind: a.Kind(), Name: a.Name(), State: "idle"}
	h.mu.Unlock()
	h.tellAgents()
	for range 20 { // The connection can be away for a moment.
		if e := h.Room.Do(m); e == nil || h.ctx.Err() != nil {
			break
		}
		time.Sleep(time.Second)
	}
	h.win.changed()
}

var mdLink = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)

// clean removes the paths of this computer from the text of an agent.
func (h *Helper) clean(s string) string {
	s = mdLink.ReplaceAllString(s, "$1")
	hide := func(dir, inside, itself string) {
		real, _ := filepath.EvalSymlinks(dir)
		for _, d := range []string{real, dir, filepath.ToSlash(real), filepath.ToSlash(dir)} {
			if len(d) > 3 {
				s = strings.NewReplacer(d+"/", inside, d+`\`, inside, d, itself).Replace(s)
			}
		}
	}
	hide(h.Project.Dir, "", "the project")
	if home, err := os.UserHomeDir(); err == nil {
		hide(home, "~/", "~")
	}
	return p.Tidy(s, p.MaxText)
}

func first(all []string) string {
	if len(all) == 0 {
		return ""
	}
	return all[0]
}

// Stop ends the agent that works on a task.
func (h *Helper) Stop(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if stop := h.running[id]; stop != nil {
		stop()
	}
}

func (h *Helper) snapshot() map[string]string {
	out := map[string]string{}
	list, _ := files.List(h.Project.Dir)
	for _, rel := range list {
		if b, err := os.ReadFile(filepath.Join(h.Project.Dir, rel)); err == nil && len(b) <= files.MaxSize {
			out[rel] = string(b)
		}
	}
	return out
}

// Undo data for one task: the text before and after the agent.
type change struct {
	Path   string  `json:"path"`
	Before *string `json:"before"` // nil means that the file is new
	After  *string `json:"after"`
}

func (h *Helper) undoPath(id string) string {
	return filepath.Join(h.store, "undo", filepath.Base(id)+".json")
}

func (h *Helper) keepUndo(id string, before map[string]string, began time.Time) (paths []string) {
	after := h.snapshot()
	var all []change
	for rel, s := range after {
		if old, ok := before[rel]; !ok {
			all = append(all, change{rel, nil, &s})
		} else if old != s {
			all = append(all, change{rel, &old, &s})
		}
	}
	for rel, s := range before {
		if _, ok := after[rel]; !ok {
			all = append(all, change{rel, &s, nil})
		}
	}
	if h.sync != nil { // A teammate can change files while my agent works.
		all = slices.DeleteFunc(all, func(c change) bool { return h.sync.WroteSince(c.Path, began) })
	}
	slices.SortFunc(all, func(a, b change) int { return strings.Compare(a.Path, b.Path) })
	for _, c := range all {
		paths = append(paths, c.Path)
	}
	if len(all) > 0 && config.WriteJSON(h.undoPath(id), all) == nil {
		h.mu.Lock()
		h.undo[id] = true
		h.mu.Unlock()
	}
	return paths
}

// Undo takes back the lines that my agent changed. Later changes in other lines stay.
func (h *Helper) Undo(id string) error {
	b, err := os.ReadFile(h.undoPath(id))
	if err != nil {
		return errors.New("there is nothing to undo on this computer")
	}
	var all []change
	if err := json.Unmarshal(b, &all); err != nil {
		return err
	}
	root, err := os.OpenRoot(h.Project.Dir)
	if err != nil {
		return err
	}
	defer root.Close()
	back := map[string]*string{}
	for _, c := range all {
		b, err := root.ReadFile(c.Path)
		now := string(b)
		switch {
		case (c.After == nil) != errors.Is(err, os.ErrNotExist):
			return fmt.Errorf("%s changed after the agent finished, so Devroom did not undo the task", c.Path)
		case c.After == nil || now == *c.After:
			back[c.Path] = c.Before
		case c.Before != nil: // Later changes in other lines stay.
			text, bad := syncer.Merge(*c.After, now, *c.Before)
			if len(bad) > 0 {
				return fmt.Errorf("a later change in %s is in the same lines, so Devroom did not undo the task", c.Path)
			}
			back[c.Path] = &text
		default:
			return fmt.Errorf("the agent made %s, and it changed after that. Devroom did not undo the task", c.Path)
		}
	}
	for rel, text := range back {
		if text == nil {
			err = root.Remove(rel)
		} else {
			mode := os.FileMode(0o644)
			if i, e := root.Stat(rel); e == nil {
				mode = i.Mode().Perm()
			}
			err = root.WriteFile(rel, []byte(*text), mode)
		}
		if err != nil {
			return err
		}
	}
	if h.sync != nil {
		h.sync.Scan()
	}
	os.Remove(h.undoPath(id))
	h.mu.Lock()
	delete(h.undo, id)
	h.mu.Unlock()
	h.win.changed()
	return h.Room.Do(p.Message{Type: p.Update, ID: id, State: p.Waiting}) // It is a task again.
}

// Start begins the work in the background. It ends with ctx.
func (h *Helper) Start(ctx context.Context) {
	h.ctx = ctx
	go h.app.find(ctx)
	if h.sync != nil {
		go h.sync.Watch(ctx.Done())
	}
	go h.announce(ctx)
	if h.Sarvam != nil {
		go func() {
			if all, err := h.Sarvam.Models(ctx); err == nil {
				h.mu.Lock()
				h.models = all
				h.mu.Unlock()
				h.win.changed()
			}
		}()
	}
}

// Wait returns when the helper must stop.
func (h *Helper) Wait() error {
	<-h.ctx.Done()
	h.win.close()
	return nil
}
