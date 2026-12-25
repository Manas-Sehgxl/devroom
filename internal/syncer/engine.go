// Package syncer shares source files between people who can edit.
//
// The host has one numbered version of each file. A teammate sends a change
// together with the number of the version that the change started from. If that
// is the newest version, the host takes the change. If not, the teammate gets
// the newest version, merges on their own computer, and sends the result. So a
// person never has to solve the conflict of two other people.
package syncer

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/Manas-Sehgxl/devroom/internal/files"
)

// Message is one code message. The channel between the helpers encrypts it.
type Message struct {
	Type  string           `json:"type"` // list, get, file, push, ack, stale, held, declined
	Epoch string           `json:"epoch,omitempty"`
	Path  string           `json:"path,omitempty"`
	V     int              `json:"v,omitempty"`
	Text  *string          `json:"text,omitempty"` // nil means deleted
	By    string           `json:"by,omitempty"`
	Files map[string]Known `json:"files,omitempty"`
	Why   string           `json:"why,omitempty"`
}

type Known struct {
	V    int    `json:"v"`
	Hash string `json:"hash"`
}

// States of a file that needs a person.
const (
	Conflict = "conflict" // both changed the same lines
	Differs  = "differs"  // different since before the sync started
	Approve  = "approve"  // a change that can run a program
	Held     = "held"     // the host must approve my change
)

type doc struct {
	v      int     // version that base belongs to. 0 means that the room does not have the file.
	base   *string // the version of the room that my file started from
	disk   *string // my file at the last scan
	by     string  // who made this version. Only the host uses this.
	first  *string // my file when Devroom started
	state  string
	theirs *string // the version that waits
	tv     int
	from   string
	sent   *string // my change that is on its way
	flying bool
	want   bool // take their version when it arrives
	edited bool // changed since Devroom started, so it may be shared
}

// Item is a file that needs a decision, for the window.
type Item struct {
	Path  string `json:"path"`
	State string `json:"state"`
	From  string `json:"from,omitempty"`
	Hunks []Hunk `json:"hunks,omitempty"`
	Gone  string `json:"gone,omitempty"` // mine or theirs, if one side deleted the file
	Seen  string `json:"seen"`           // names the version that waits
}

type Status struct {
	On       bool     `json:"on"`
	Paused   string   `json:"paused,omitempty"`
	Waiting  int      `json:"waiting"` // my changes that wait because of the pause
	Files    int      `json:"files"`
	Items    []Item   `json:"items"`
	Last     []Change `json:"last"`
	Problems []string `json:"problems,omitempty"`
}

type Change struct {
	Path string `json:"path"`
	By   string `json:"by"`
	At   int64  `json:"at"`
}

type Options struct {
	Dir  string
	Host bool
	Me   func() string // my name now
	// Send gives a message to one person, or to the host if to is empty.
	Send func(to string, m Message) error
	// Changed runs after each change of the status. disk is true if files changed.
	Changed func(disk bool)
}

type Engine struct {
	Options
	mu     sync.Mutex
	tree   *tree
	docs   map[string]*doc
	peers  map[string]string // people who get code, and their names. Only the host uses this.
	on     bool
	paused string
	epoch  string
	head   string
	last   []Change
	wrote  map[string]time.Time // when a change of another person was written
	rate   map[string][]time.Time
	probs  []string
	out    chan outgoing
	closed chan struct{}
	dirty  bool
}

type outgoing struct {
	to string
	m  Message
}

const (
	bulk    = 25
	settle  = 120 * time.Millisecond
	maxDocs = 5000
)

func New(o Options) (*Engine, error) {
	t, err := openTree(o.Dir)
	if err != nil {
		return nil, err
	}
	e := &Engine{Options: o, tree: t, docs: map[string]*doc{}, peers: map[string]string{}, wrote: map[string]time.Time{}, rate: map[string][]time.Time{},
		out: make(chan outgoing, 4096), closed: make(chan struct{})}
	if o.Host {
		e.epoch = fmt.Sprint(time.Now().UnixNano()) // A teammate gets it with the first list.
	}
	e.head = e.readHead()
	t.scan(func(rel string, text *string) {
		d := &doc{disk: text, first: text}
		if o.Host {
			d.v, d.base = 1, text
		}
		e.docs[rel] = d
	})
	go e.sender()
	return e, nil
}

// readHead finds the branch or commit that is checked out now.
func (e *Engine) readHead() string {
	b, _ := os.ReadFile(filepath.Join(e.Dir, ".git", "HEAD"))
	s := string(b)
	if ref, ok := strings.CutPrefix(strings.TrimSpace(s), "ref: "); ok && filepath.IsLocal(ref) {
		c, _ := os.ReadFile(filepath.Join(e.Dir, ".git", filepath.FromSlash(ref)))
		s += string(c)
	}
	return s
}

// Watch follows the files until stop is closed.
func (e *Engine) Watch(stop <-chan struct{}) {
	defer func() { close(e.closed); e.mu.Lock(); e.tree.root.Close(); e.mu.Unlock() }()
	w, err := fsnotify.NewWatcher()
	if err == nil {
		defer w.Close()
		e.watchDirs(w)
	} else {
		w = &fsnotify.Watcher{} // Without file events, the slow scan still works.
	}
	slow := time.NewTicker(4 * time.Second)
	defer slow.Stop()
	timer := time.NewTimer(time.Hour)
	for {
		select {
		case <-stop:
			return
		case ev := <-w.Events:
			if strings.HasPrefix(filepath.Base(ev.Name), ".devroom-") {
				continue
			}
			if ev.Op&fsnotify.Create != 0 {
				if i, err := os.Stat(ev.Name); err == nil && i.IsDir() {
					e.watchDirs(w)
				}
			}
			timer.Reset(settle)
		case <-timer.C:
			e.Scan()
		case <-slow.C:
			if w.Events != nil {
				e.watchDirs(w)
			}
			e.Scan()
		}
	}
}

func (e *Engine) watchDirs(w *fsnotify.Watcher) {
	have := w.WatchList()
	filepath.WalkDir(e.Dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(e.Dir, p)
		if p != e.Dir && files.Private(filepath.ToSlash(rel)+"/x.txt") != "" {
			return filepath.SkipDir
		}
		if !slices.Contains(have, p) {
			w.Add(p)
		}
		return nil
	})
}

func (e *Engine) sender() {
	for {
		select {
		case o := <-e.out:
			if err := e.Send(o.to, o.m); err != nil && o.m.Type == "push" {
				e.mu.Lock()
				if d := e.docs[o.m.Path]; d != nil {
					d.flying = false // The next connection sends it again.
				}
				e.mu.Unlock()
			}
		case <-e.closed:
			return
		}
	}
}

func (e *Engine) send(to string, m Message) {
	select {
	case e.out <- outgoing{to, m}:
	default:
		e.problem("Too many changes are waiting. Sync skipped " + m.Path)
		if d := e.docs[m.Path]; d != nil {
			d.flying = false
		}
	}
}

func (e *Engine) problem(s string) {
	if !slices.Contains(e.probs, s) {
		e.probs = append(e.probs[max(0, len(e.probs)-4):], s)
	}
}

// done unlocks the engine and tells the window.
func (e *Engine) done() {
	disk := e.dirty
	e.dirty = false
	e.mu.Unlock()
	e.Changed(disk)
}

// Scan looks for changes that this person, or their agent, made.
func (e *Engine) Scan() {
	e.mu.Lock()
	type edit struct {
		rel  string
		text *string
	}
	var all []edit
	e.tree.scan(func(rel string, text *string) {
		d := e.docs[rel]
		if d == nil {
			if len(e.docs) >= maxDocs {
				return
			}
			d = &doc{}
			e.docs[rel] = d
		}
		if !same(d.disk, text) {
			d.disk, d.edited = text, true
			all = append(all, edit{rel, text})
		}
	})
	head := e.readHead()
	moved := head != e.head
	e.head = head
	if len(all) == 0 && !moved {
		e.mu.Unlock()
		return
	}
	if len(all) > 0 {
		e.dirty = true
	}
	if e.on && e.paused == "" {
		if moved && len(all) > 0 {
			e.paused = "Git changed the branch or the commit"
		} else if len(all) > bulk {
			e.paused = fmt.Sprintf("%d files changed at the same time", len(all))
		}
	}
	for _, x := range all {
		e.settled(e.docs[x.rel])
		e.share(x.rel)
	}
	e.done()
}

// settled ends the wait for a decision if my file became the same as the version that waits.
func (e *Engine) settled(d *doc) {
	if d.state == "" || d.state == Held || (d.state == Differs && d.tv == 0) || !same(d.disk, d.theirs) {
		return
	}
	if !e.Host { // The host gives its own file a new version.
		d.v, d.base = d.tv, d.theirs
	}
	d.state, d.theirs = "", nil
}

// share sends my version of a file, if it is different from the room's version.
func (e *Engine) share(rel string) {
	d := e.docs[rel]
	if d == nil || !e.on || e.paused != "" || d.state != "" || same(d.disk, d.base) {
		return
	}
	if e.Host {
		d.v++
		d.base, d.by = d.disk, e.Me()
		e.note(rel, e.Me())
		e.all(rel, d, e.Me(), "")
		return
	}
	if d.flying || e.epoch == "" {
		return
	}
	d.flying, d.sent = true, d.disk
	e.send("", Message{Type: "push", Path: rel, V: d.v, Text: d.disk})
}

func (e *Engine) note(rel, by string) {
	e.last = append([]Change{{rel, by, time.Now().UnixMilli()}}, slices.DeleteFunc(e.last, func(c Change) bool { return c.Path == rel })...)
	e.last = e.last[:min(len(e.last), 12)]
}

func (e *Engine) all(rel string, d *doc, by, not string) {
	for id := range e.peers {
		if id != not {
			e.send(id, Message{Type: "file", Path: rel, V: d.v, Text: d.base, By: by})
		}
	}
}

// put writes a version from another person, and keeps my old one.
func (e *Engine) put(rel string, d *doc, text *string, by string) error {
	if err := e.tree.check(rel); err != nil {
		return err
	}
	if text != nil {
		if why := files.Unshareable([]byte(*text)); why != "" {
			return errors.New(rel + ": " + why)
		}
	}
	if err := Keep(e.Dir, rel, d.disk, "before a change by "+by); err != nil {
		return err
	}
	if err := e.tree.write(rel, text); err != nil {
		return err
	}
	d.disk = text
	e.wrote[rel] = time.Now()
	e.dirty = true
	return nil
}

// refresh reads the file again, because it can be newer than the last scan.
func (e *Engine) refresh(rel string, d *doc) string {
	text, why := e.tree.read(rel)
	if why == "" {
		d.disk = text
	}
	return why
}

// On starts or stops the sync on this computer.
func (e *Engine) On(on bool) {
	e.mu.Lock()
	if e.on == on {
		e.mu.Unlock()
		return
	}
	e.on = on
	if on {
		if e.Host {
			for rel := range e.docs { // Changes from the time without sync.
				e.share(rel)
			}
			for id := range e.peers {
				e.sendList(id)
			}
		} else {
			e.send("", Message{Type: "list"}) // Ask for the list of the host.
		}
	} else {
		for _, d := range e.docs {
			d.flying = false
		}
	}
	e.done()
}

// SetPeers tells the host who can edit now.
func (e *Engine) SetPeers(now map[string]string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for id := range e.peers {
		if _, ok := now[id]; !ok {
			delete(e.peers, id)
			for _, d := range e.docs { // Their waiting changes go away with them.
				if d.state == Approve && d.from == id {
					d.state, d.theirs = "", nil
				}
			}
		}
	}
	for id, name := range now {
		_, old := e.peers[id]
		e.peers[id] = name
		if !old && e.on {
			e.sendList(id)
		}
	}
}

func (e *Engine) sendList(id string) {
	all := map[string]Known{}
	for rel, d := range e.docs {
		if d.base != nil {
			all[rel] = Known{d.v, hash(d.base)}
		}
	}
	e.send(id, Message{Type: "list", Epoch: e.epoch, Files: all})
}

// Connected tells a teammate's engine that the channel to the host works.
func (e *Engine) Connected() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.Host && e.on {
		e.send("", Message{Type: "list"})
	}
}

// Lost tells a teammate's engine that the connection ended.
func (e *Engine) Lost() {
	e.mu.Lock()
	if !e.Host {
		e.epoch = ""
		for _, d := range e.docs {
			d.flying = false
		}
	}
	e.mu.Unlock()
}

// Receive handles a message. from is the person, or empty for the host.
func (e *Engine) Receive(from string, b []byte) {
	var m Message
	if json.Unmarshal(b, &m) != nil || (m.Path != "" && !files.Safe(m.Path)) {
		return
	}
	if m.Text != nil && len(*m.Text) > files.MaxSize {
		return
	}
	e.mu.Lock()
	defer e.done()
	if !e.on {
		return
	}
	if e.Host {
		name, ok := e.peers[from]
		if ok {
			e.asHost(from, name, m)
		}
		return
	}
	e.asGuest(m)
}

func (e *Engine) asHost(from, name string, m Message) {
	d := e.docs[m.Path]
	switch m.Type {
	case "list":
		e.sendList(from)
	case "get":
		if d != nil && d.v > 0 {
			e.send(from, Message{Type: "file", Path: m.Path, V: d.v, Text: d.base, By: cmp.Or(d.by, e.Me())})
		}
	case "push":
		if d == nil {
			if m.Text == nil || len(e.docs) >= maxDocs {
				return
			}
			d = &doc{}
			e.docs[m.Path] = d
		}
		no := func(why string) {
			e.send(from, Message{Type: "declined", Path: m.Path, V: d.v, Text: d.base, Why: why})
		}
		now := time.Now()
		recent := slices.DeleteFunc(e.rate[from], func(t time.Time) bool { return now.Sub(t) > 10*time.Second })
		if e.rate[from] = append(recent, now); len(recent) > 80 {
			e.problem(name + " sends too many changes. Some were not used.")
			no("too many changes in a short time")
			return
		}
		if err := e.tree.check(m.Path); err != nil {
			no(err.Error())
			return
		}
		if why := e.refresh(m.Path, d); why != "" {
			no(why)
			return
		}
		e.share(m.Path) // My own newer change comes first.
		if same(m.Text, d.base) {
			e.send(from, Message{Type: "ack", Path: m.Path, V: d.v, Text: m.Text})
			return
		}
		if m.V != d.v || !same(d.disk, d.base) {
			e.send(from, Message{Type: "stale", Path: m.Path, V: d.v, Text: d.base, By: cmp.Or(d.by, e.Me())})
			return
		}
		if files.Runs(m.Path) {
			d.state, d.theirs, d.tv, d.from = Approve, m.Text, m.V, from
			e.send(from, Message{Type: "held", Path: m.Path})
			return
		}
		e.accept(m.Path, d, m.Text, from, name)
	}
}

// accept makes a teammate's change the newest version.
func (e *Engine) accept(rel string, d *doc, text *string, from, name string) {
	if err := e.put(rel, d, text, name); err != nil {
		e.send(from, Message{Type: "declined", Path: rel, V: d.v, Text: d.base, Why: err.Error()})
		return
	}
	d.v++
	d.base, d.by = text, name
	e.note(rel, name)
	e.send(from, Message{Type: "ack", Path: rel, V: d.v, Text: text})
	e.all(rel, d, name, from)
}

func (e *Engine) asGuest(m Message) {
	if m.Type == "list" {
		e.gotList(m)
		return
	}
	if e.epoch == "" || m.Path == "" {
		return
	}
	d := e.docs[m.Path]
	if d == nil {
		if len(e.docs) >= maxDocs {
			return
		}
		d = &doc{}
		e.docs[m.Path] = d
		e.refresh(m.Path, d)
	}
	by := m.By
	if by == "" {
		by = "the room"
	}
	switch m.Type {
	case "ack":
		d.flying, d.v, d.base = false, m.V, m.Text
		if d.state == Held {
			d.state = ""
		}
		e.note(m.Path, e.Me())
		e.refresh(m.Path, d)
		e.share(m.Path) // I typed more while the change was on its way.
	case "held":
		d.flying, d.state = false, Held
	case "declined":
		d.flying = false
		d.state, d.theirs, d.tv, d.from = Conflict, m.Text, m.V, "the host"
		if m.Why != "" {
			e.problem(m.Path + ": the host did not take your change (" + m.Why + ")")
		}
	case "stale", "file":
		if m.Type == "stale" {
			d.flying = false
		}
		e.incoming(m.Path, d, m.V, m.Text, by)
	}
}

func (e *Engine) gotList(m Message) {
	if len(m.Files) > maxDocs {
		return
	}
	restarted := e.epoch != m.Epoch
	e.epoch = m.Epoch
	for rel, k := range m.Files {
		if !files.Safe(rel) || files.Private(rel) != "" {
			continue
		}
		d := e.docs[rel]
		if d == nil {
			d = &doc{}
			e.docs[rel] = d
		}
		e.refresh(rel, d)
		d.flying = false
		switch {
		case hash(d.disk) == k.Hash:
			d.v, d.base, d.state, d.theirs = k.V, d.disk, "", nil
		case d.v == 0 && d.first != nil && hash(d.first) == k.Hash: // I changed it while I joined.
			d.v, d.base, d.edited = k.V, d.first, true
			e.share(rel)
		case d.v > 0 && hash(d.base) == k.Hash: // Only I changed it, while I was away.
			d.v = k.V
			if d.state == Held {
				d.state = ""
			}
			e.share(rel)
		default:
			if d.v == 0 && d.state == "" {
				d.state = Differs // We never had the same version, so a person decides.
			}
			if restarted && d.v > 0 {
				d.v = 0
			}
			e.send("", Message{Type: "get", Path: rel})
		}
	}
	for rel, d := range e.docs {
		if _, ok := m.Files[rel]; ok || d.v == 0 {
			continue
		}
		e.incoming(rel, d, d.v+1, nil, "the room") // The room deleted it.
	}
}

// incoming handles a newer version from the room.
func (e *Engine) incoming(rel string, d *doc, v int, text *string, by string) {
	if d.state == Conflict || d.state == Differs || d.state == Approve || d.state == Held {
		d.theirs, d.tv, d.from = text, v, by
		if d.want {
			e.take(rel, d)
		} else if same(d.disk, text) {
			d.v, d.base, d.state, d.theirs = v, text, "", nil
		} else if d.state == Held {
			d.state = Conflict
		}
		return
	}
	if why := e.refresh(rel, d); why != "" {
		e.problem(rel + ": " + why)
		return
	}
	switch {
	case same(d.disk, text):
		d.v, d.base = v, text
	case same(d.disk, d.base):
		if files.Runs(rel) {
			d.state, d.theirs, d.tv, d.from = Approve, text, v, by
			return
		}
		if err := e.put(rel, d, text, by); err != nil {
			e.problem(err.Error())
			return
		}
		d.v, d.base = v, text
		e.note(rel, by)
	case d.base != nil && d.disk != nil && text != nil:
		if merged, bad := Merge(*d.base, *d.disk, *text); len(bad) == 0 && !files.Runs(rel) {
			if err := e.put(rel, d, &merged, by); err != nil {
				e.problem(err.Error())
				return
			}
			d.v, d.base = v, text
			e.note(rel, by)
			e.share(rel)
			return
		}
		fallthrough
	default:
		d.state, d.theirs, d.tv, d.from = Conflict, text, v, by
	}
}

func (e *Engine) take(rel string, d *doc) {
	d.want = false
	if err := e.put(rel, d, d.theirs, "the room"); err != nil {
		e.problem(err.Error())
		return
	}
	d.v, d.base, d.state, d.theirs = d.tv, d.theirs, "", nil
	e.note(rel, "the room")
}

// seen names the version that waits, so a decision cannot use another one.
func (d *doc) seen() string { return fmt.Sprint(d.tv, "-", hash(d.theirs)) }

// Decide ends the wait for one file. how is mine, theirs or text. seen comes
// from the version that the person looked at.
func (e *Engine) Decide(rel, how, text, seen string) error {
	e.mu.Lock()
	defer e.done()
	d := e.docs[rel]
	if d == nil || d.state == "" || d.state == Held {
		return errors.New("this file does not need a decision now")
	}
	if seen != d.seen() {
		return errors.New(rel + " changed again. Look at the new version first")
	}
	if e.Host { // The host only has changes to approve.
		from, theirs, tv := d.from, d.theirs, d.tv
		d.state, d.theirs = "", nil
		if how != "theirs" {
			e.send(from, Message{Type: "declined", Path: rel, V: d.v, Text: d.base})
			e.refresh(rel, d)
			e.share(rel)
			return nil
		}
		if e.refresh(rel, d); tv != d.v || !same(d.disk, d.base) {
			e.share(rel)
			e.send(from, Message{Type: "stale", Path: rel, V: d.v, Text: d.base, By: cmp.Or(d.by, e.Me())})
			return errors.New("the file changed. The teammate sends a new version")
		}
		e.accept(rel, d, theirs, from, e.peers[from])
		return nil
	}
	if d.tv == 0 && d.state == Differs && how != "mine" {
		d.want = how == "theirs"
		e.send("", Message{Type: "get", Path: rel})
		return nil
	}
	e.refresh(rel, d)
	switch how {
	case "theirs":
		e.take(rel, d)
	case "mine", "text":
		if how == "text" {
			if err := e.put(rel, d, &text, "you"); err != nil {
				return err
			}
		}
		if d.tv > 0 {
			d.v, d.base = d.tv, d.theirs
		}
		d.state, d.theirs = "", nil
		e.share(rel)
	default:
		return errors.New("unknown decision")
	}
	return nil
}

// DecideAll uses one side for all files that were different before the sync.
func (e *Engine) DecideAll(how string) {
	e.mu.Lock()
	all := map[string]string{}
	for rel, d := range e.docs {
		if d.state == Differs {
			all[rel] = d.seen()
		}
	}
	e.mu.Unlock()
	for _, rel := range slices.Sorted(maps.Keys(all)) {
		e.Decide(rel, how, "", all[rel])
	}
}

// Resume ends a pause. share sends my changes. If not, I get the room's versions.
func (e *Engine) Resume(share bool) {
	e.mu.Lock()
	defer e.done()
	if e.paused == "" {
		return
	}
	e.paused = ""
	for rel, d := range e.docs {
		if d.state != "" || same(d.disk, d.base) || (d.v == 0 && !d.edited) {
			continue
		}
		if share {
			e.share(rel)
		} else if d.v > 0 {
			if err := e.put(rel, d, d.base, "the room"); err != nil {
				e.problem(err.Error())
			}
		}
	}
}

// Versions returns both sides of a file that needs a decision.
type Versions struct {
	Path   string  `json:"path"`
	State  string  `json:"state"`
	Mine   *string `json:"mine"`
	Theirs *string `json:"theirs"`
	From   string  `json:"from"`
	Draft  string  `json:"draft"` // merged as far as possible, with my lines in the conflicts
	Hunks  []Hunk  `json:"hunks"`
	Seen   string  `json:"seen"`
}

func (e *Engine) name(id string) string {
	if n := e.peers[id]; n != "" {
		return n
	}
	return id
}

func (e *Engine) Look(rel string) (Versions, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	d := e.docs[rel]
	if d == nil || d.state == "" {
		return Versions{}, errors.New("this file does not need a decision now")
	}
	if d.tv == 0 && d.state == Differs {
		return Versions{}, errors.New("the version of the room did not arrive yet")
	}
	v := Versions{Path: rel, State: d.state, Mine: d.disk, Theirs: d.theirs, From: e.name(d.from), Seen: d.seen()}
	if d.disk != nil && d.theirs != nil {
		base := ""
		if d.base != nil {
			base = *d.base
		}
		if d.state == Conflict && d.base != nil {
			v.Draft, v.Hunks = Merge(base, *d.disk, *d.theirs)
		} else {
			v.Draft, v.Hunks = *d.disk, Diff(*d.disk, *d.theirs)
		}
	}
	return v, nil
}

// Suggest asks f for each conflict of a file, and returns the full text. It changes nothing.
func (e *Engine) Suggest(rel string, f func(before, mine, theirs, after string) (string, error)) (string, error) {
	v, err := e.Look(rel)
	if err != nil {
		return "", err
	}
	if v.State == Approve || v.Mine == nil || v.Theirs == nil {
		return "", errors.New("there is nothing to merge in this file")
	}
	return Fill(v.Draft, v.Hunks, func(before string, h Hunk, after string) (string, error) {
		return f(before, strings.Join(h.Mine, "\n"), strings.Join(h.Theirs, "\n"), after)
	})
}

func (e *Engine) Status() Status {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := Status{On: e.on, Paused: e.paused, Items: []Item{}, Last: slices.Clone(e.last), Problems: slices.Clone(e.probs)}
	for rel, d := range e.docs {
		if d.v > 0 && d.base != nil {
			s.Files++
		}
		if e.paused != "" && !same(d.disk, d.base) && d.state == "" {
			s.Waiting++
		}
		if d.state == "" {
			continue
		}
		it := Item{Path: rel, State: d.state, From: e.name(d.from), Seen: d.seen()}
		if d.disk == nil {
			it.Gone = "mine"
		} else if d.theirs == nil && d.tv > 0 {
			it.Gone = "theirs"
		}
		if d.state == Conflict && it.Gone == "" && d.base != nil && d.theirs != nil {
			_, it.Hunks = Merge(*d.base, *d.disk, *d.theirs)
			it.Hunks = it.Hunks[:min(len(it.Hunks), 3)]
		}
		s.Items = append(s.Items, it)
	}
	slices.SortFunc(s.Items, func(a, b Item) int { return strings.Compare(a.State+a.Path, b.State+b.Path) })
	s.Items = s.Items[:min(len(s.Items), 200)]
	return s
}

// WroteSince tells if another person's change was written to the file after t.
func (e *Engine) WroteSince(rel string, t time.Time) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.wrote[rel].After(t)
}
