package helper

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Manas-Sehgxl/devroom/internal/config"
	p "github.com/Manas-Sehgxl/devroom/internal/protocol"
)

// Entry describes a helper that runs on this computer, or a project that was open before.
type Entry struct {
	Name    string `json:"name"`
	Dir     string `json:"dir,omitempty"`
	URL     string `json:"url,omitempty"` // has the private token of the window
	Pid     int    `json:"pid,omitempty"`
	People  int    `json:"people"`
	Agents  int    `json:"agents"`
	Working int    `json:"working"`
	Waiting int    `json:"waiting"`
	Host    bool   `json:"host"`
	Invite  string `json:"invite,omitempty"`
	At      int64  `json:"at"`
}

func roomsDir() string { return filepath.Join(config.Dir(), "rooms") }

// Running returns the helpers that run now.
func Running() []Entry {
	var all []Entry
	list, _ := filepath.Glob(filepath.Join(roomsDir(), "*.json"))
	for _, f := range list {
		var e Entry
		if config.ReadJSON(f, &e) != nil || e.Pid == 0 {
			continue
		}
		if !alive(e.Pid) || time.Since(time.UnixMilli(e.At)) > 15*time.Second {
			if !alive(e.Pid) {
				os.Remove(f)
			}
			continue
		}
		all = append(all, e)
	}
	slices.SortFunc(all, func(a, b Entry) int { return strings.Compare(a.Name+a.Dir, b.Name+b.Dir) })
	return all
}

func recent() []Entry {
	var all []Entry
	list, _ := filepath.Glob(filepath.Join(config.Dir(), "projects", "*", "room.json"))
	for _, f := range list {
		var e Entry
		if config.ReadJSON(f, &e) == nil && e.Dir != "" {
			if _, err := os.Stat(e.Dir); err == nil {
				all = append(all, e)
			}
		}
	}
	slices.SortFunc(all, func(a, b Entry) int { return int(min(1, max(-1, b.At-a.At))) })
	return all[:min(len(all), 6)]
}

// InviteLink is the link that the host can send.
func (h *Helper) InviteLink() string { h.mu.Lock(); defer h.mu.Unlock(); return h.Invite }

// URL is the private address of the window.
func (h *Helper) URL() string {
	return fmt.Sprintf("http://localhost:%d/#%s", h.win.Port, h.win.Token)
}

func (h *Helper) entry() Entry {
	h.mu.Lock()
	defer h.mu.Unlock()
	e := Entry{Name: h.room, Dir: h.Project.Dir, URL: h.URL(), Pid: os.Getpid(), People: len(h.people), Agents: len(h.theirs), Host: h.Host != nil, Invite: h.Invite, At: time.Now().UnixMilli()}
	for _, t := range h.threads {
		if t.Task == nil || t.Resolved {
			continue
		}
		switch {
		case t.Task.State == p.Working:
			e.Working++
		case t.Task.State == p.Waiting && t.Task.Kind == "task":
			e.Waiting++
		}
	}
	return e
}

// announce keeps the entry of this helper fresh, and watches the other rooms.
func (h *Helper) announce(ctx context.Context) {
	path := filepath.Join(roomsDir(), fmt.Sprintf("%d.json", h.win.Port))
	defer os.Remove(path)
	var last string
	for ; ctx.Err() == nil; sleep(ctx, 2*time.Second) {
		h.mu.Lock()
		h.markSeen()
		h.mu.Unlock()
		e := h.entry()
		if e.Name == "" {
			continue
		}
		config.WriteJSON(path, e)
		if h.HasProject && h.Host != nil {
			old := e
			old.URL, old.Pid, old.Invite = "", 0, ""
			config.WriteJSON(filepath.Join(h.store, "room.json"), old)
		}
		if now := fmt.Sprint(h.rooms()); now != last {
			last = now
			h.win.changed()
		}
	}
}

type roomView struct {
	Entry
	Open bool `json:"open"`
	Here bool `json:"here"`
}

func (h *Helper) rooms() []roomView {
	out := []roomView{}
	var dirs []string
	open := Running()
	if me := h.entry(); me.Name != "" { // The file on disk can be some seconds old.
		open = slices.DeleteFunc(open, func(e Entry) bool { return e.Pid == me.Pid })
		open = append(open, me)
		slices.SortFunc(open, func(a, b Entry) int { return strings.Compare(a.Name+a.Dir, b.Name+b.Dir) })
	}
	for _, e := range open {
		here := e.Pid == os.Getpid()
		dirs = append(dirs, e.Dir)
		e.At, e.Pid, e.Invite = 0, 0, ""
		out = append(out, roomView{e, true, here})
	}
	for _, e := range recent() {
		if !slices.Contains(dirs, e.Dir) {
			e.At, e.People, e.Agents, e.Working = 0, 0, 0, 0
			out = append(out, roomView{Entry: e})
		}
	}
	return out
}

// openRoom starts another helper for a project folder on this computer. Its
// window opens in the browser.
func (h *Helper) openRoom(dir string) error {
	dir, err := folder(dir)
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.Command(self, "-dir", dir)
	c.Dir = dir
	detach(c)
	if err := c.Start(); err != nil {
		return err
	}
	go c.Wait()
	return nil
}

// Close ends another helper on this computer, and waits until it is gone.
func Close(e Entry) error {
	at, token, _ := strings.Cut(e.URL, "#")
	q, err := http.NewRequest("POST", at+"quit", nil)
	if err != nil {
		return err
	}
	q.Header.Set("Authorization", "Bearer "+token)
	c := http.Client{Timeout: 5 * time.Second}
	res, err := c.Do(q)
	if err != nil {
		return errors.New("the room does not answer")
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		return errors.New("the room refused")
	}
	for end := time.Now().Add(5 * time.Second); alive(e.Pid) && time.Now().Before(end); {
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}
