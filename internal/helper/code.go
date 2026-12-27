package helper

import (
	"bytes"
	"encoding/json"
	"errors"

	p "github.com/Manas-Sehgxl/devroom/internal/protocol"
	"github.com/Manas-Sehgxl/devroom/internal/syncer"
)

var errNoSync = errors.New("this folder has no project, so there is no code to share")

func (h *Helper) sendCode(to string, m syncer.Message) error {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false) // HTML files must not become larger.
	if err := e.Encode(m); err != nil {
		return err
	}
	return h.SendCode(to, b.Bytes())
}

// OnCode gets a code message. from is empty if it comes from the host.
func (h *Helper) OnCode(from string, b []byte) {
	if h.sync != nil {
		h.sync.Receive(from, b)
	}
}

func (h *Helper) codeChanged(disk bool) {
	if disk {
		h.arrived()
		h.win.send(map[string]string{"type": "disk"})
	}
	if disk && h.project().Static && h.App == "" {
		h.win.send(map[string]string{"type": "reload"})
	}
	h.win.changed()
}

// syncNow starts or stops the code sync when a role or the people change. The
// host also checks the role for each message.
func (h *Helper) syncNow() {
	if h.sync == nil {
		return
	}
	h.mu.Lock()
	on := !h.noSync && p.Can(h.me.Role, p.Editor)
	peers := map[string]string{}
	for _, x := range h.people {
		if x.ID != h.me.ID && p.Can(x.Role, p.Editor) {
			peers[x.ID] = x.Name
		}
	}
	h.mu.Unlock()
	h.sync.On(on)
	if h.Host != nil {
		h.sync.SetPeers(peers)
	}
}

func (h *Helper) setSync(on bool) {
	h.mu.Lock()
	h.noSync = !on
	h.mu.Unlock()
	h.syncNow()
	h.win.changed()
}

type saved struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	Why  string `json:"why"`
	At   int64  `json:"at"`
	New  bool   `json:"new"` // the file did not exist
}

func (h *Helper) backups() (any, error) {
	all, err := syncer.Backups(h.Project.Dir)
	out := []saved{}
	for _, b := range all[:min(len(all), 100)] {
		out = append(out, saved{b.ID, b.Path, b.Why, b.At, b.Text == nil})
	}
	return map[string]any{"type": "backups", "items": out}, err
}

func (h *Helper) restore(id string) error {
	all, err := syncer.Backups(h.Project.Dir)
	if err != nil {
		return err
	}
	for _, b := range all {
		if b.ID == id {
			if err := syncer.Restore(h.Project.Dir, b); err != nil {
				return err
			}
			h.sync.Scan()
			h.win.toast("Restored "+b.Path, false)
			return nil
		}
	}
	return errors.New("this version is not saved any more")
}

// code handles the window commands for the code sync.
func (h *Helper) code(r request) (any, error) {
	if h.sync == nil {
		return nil, errNoSync
	}
	switch r.Type {
	case "sync":
		h.setSync(r.Value == "on")
	case "decide":
		return nil, h.sync.Decide(r.ID, r.Value, r.Text, r.Seen)
	case "decideAll":
		if r.Value != "mine" && r.Value != "theirs" {
			return nil, errBad
		}
		h.sync.DecideAll(r.Value)
	case "resume":
		h.sync.Resume(r.Value == "share")
	case "look":
		v, err := h.sync.Look(r.ID)
		return map[string]any{"type": "versions", "versions": v}, err
	case "suggest":
		return h.suggest(r.ID)
	case "backups":
		return h.backups()
	case "restore":
		return nil, h.restore(r.ID)
	}
	return nil, nil
}
