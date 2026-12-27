package helper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/Manas-Sehgxl/devroom/internal/config"
	"github.com/Manas-Sehgxl/devroom/internal/detect"
	"github.com/Manas-Sehgxl/devroom/internal/sarvam"
	"github.com/Manas-Sehgxl/devroom/internal/secure"
)

// RunHome shows the start screen: open a project, join a room, add a key. It
// ends when nobody looks at it any more.
func (h *Helper) RunHome(ctx context.Context) {
	h.ctx = ctx
	last := ""
	h.win.left = time.Now().Add(time.Minute) // The browser can need some time to start.
	for ; ctx.Err() == nil; sleep(ctx, 2*time.Second) {
		h.win.mu.Lock()
		over := len(h.win.tabs) == 0 && time.Since(h.win.left) > 20*time.Second
		h.win.mu.Unlock()
		if over {
			break
		}
		if now := fmt.Sprint(h.rooms()); now != last {
			last = now
			h.win.changed()
		}
	}
	h.win.close()
}

func (h *Helper) homeState() []byte {
	home, _ := os.UserHomeDir()
	b, _ := json.Marshal(map[string]any{"type": "state", "home": true, "rooms": h.rooms(), "key": sarvam.Load() != nil, "version": config.Version(), "dir": home, "sep": string(filepath.Separator)})
	return b
}

func (h *Helper) fromHome(r request) (any, error) {
	switch r.Type {
	case "dirs":
		return dirs(r.Value)
	case "open":
		dir, err := folder(r.Value)
		if err != nil {
			return nil, err
		}
		if _, ok := detect.Find(dir); !ok {
			return nil, errors.New("this folder has no web project. Choose a folder with an index.html or a package.json")
		}
		return start(dir, "", "-dir", dir)
	case "join":
		return joinRoom(r.ID, r.Value, r.Text)
	case "key":
		if err := sarvam.Save(h.ctx, r.Text); err != nil {
			return nil, err
		}
		h.win.changed()
		return map[string]any{"type": "toast", "text": "The key works. Devroom saved it on this computer.", "for": "key"}, nil
	case "tree":
		return nil, nil
	}
	return nil, errBad
}

type dirView struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Project string `json:"project"`
}

// dirs lists the folders in a folder, and says which ones are web projects.
func dirs(dir string) (any, error) {
	out := []dirView{}
	if dir == "" && runtime.GOOS == "windows" { // the drives
		for c := 'A'; c <= 'Z'; c++ {
			d := string(c) + `:\`
			if _, err := os.Stat(d); err == nil {
				out = append(out, dirView{Name: d, Path: d})
			}
		}
		return map[string]any{"type": "dirs", "path": "", "parent": "", "items": out}, nil
	}
	dir, err := folder(dir)
	if err != nil {
		return nil, err
	}
	list, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.New("Devroom cannot read this folder")
	}
	for _, e := range list {
		if strings.HasPrefix(e.Name(), ".") || e.Name() == "node_modules" {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if i, err := os.Stat(p); err != nil || !i.IsDir() {
			continue
		}
		out = append(out, dirView{e.Name(), p, kindOf(p)})
	}
	slices.SortFunc(out, func(a, b dirView) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	parent := filepath.Dir(dir)
	if parent == dir {
		parent = ""
	}
	return map[string]any{"type": "dirs", "path": dir, "parent": parent, "project": kindOf(dir), "items": out[:min(len(out), 500)]}, nil
}

func kindOf(dir string) string {
	pr, ok := detect.Find(dir)
	if !ok || (pr.Framework == "" && pr.Script == "") {
		return ""
	}
	if pr.Framework == "" {
		return "Web project"
	}
	return pr.Framework
}

// folder makes the full path of a folder that exists.
func folder(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if home, err := os.UserHomeDir(); err == nil && (dir == "~" || strings.HasPrefix(dir, "~/") || strings.HasPrefix(dir, `~\`)) {
		dir = filepath.Join(home, dir[1:])
	}
	if !filepath.IsAbs(dir) {
		return "", errors.New("give the full path of the project folder")
	}
	if i, err := os.Stat(dir); err != nil || !i.IsDir() {
		return "", errors.New("this folder does not exist")
	}
	return filepath.EvalSymlinks(dir)
}

func joinRoom(invite, dir, password string) (any, error) {
	// People often paste the full command, not only the link.
	if i := strings.Index(invite, "http"); i >= 0 {
		invite = strings.Trim(strings.Fields(invite[i:])[0], `'"`)
	}
	inv, err := secure.ParseInvite(invite)
	if err != nil {
		return nil, err
	}
	if dir == "" { // A new folder. The project comes from the room.
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(home, "Devroom", "room-"+inv.Room[:6])
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	if dir, err = folder(dir); err != nil {
		return nil, err
	}
	args := []string{"join", inv.String(), "-dir", dir}
	if password != "" {
		args = append(args, "-password", "-")
	}
	return start(dir, password, args...)
}

// start runs a room in its own process, so it stays when this window closes.
// It returns the address of the new window.
func start(dir, password string, args ...string) (any, error) {
	find := func() any {
		for _, e := range Running() {
			if e.Dir == dir {
				return map[string]any{"type": "go", "url": e.URL}
			}
		}
		return nil
	}
	if e := find(); e != nil {
		return e, nil
	}
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	logs := filepath.Join(config.Dir(), "last-start.log") // A pipe would end the room together with this window.
	if err := os.MkdirAll(config.Dir(), 0o700); err != nil {
		return nil, err
	}
	out, err := os.OpenFile(logs, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	defer out.Close()
	c := exec.Command(self, append(args, "-no-open")...)
	c.Dir, c.Stderr = dir, out
	if password != "" {
		c.Stdin = strings.NewReader(password + "\n")
	}
	detach(c)
	if err := c.Start(); err != nil {
		return nil, err
	}
	ended := make(chan struct{})
	go func() { c.Wait(); close(ended) }()
	for end := time.Now().Add(25 * time.Second); time.Now().Before(end); {
		if e := find(); e != nil {
			return e, nil
		}
		select {
		case <-ended:
			b, _ := os.ReadFile(logs)
			why := strings.TrimPrefix(strings.TrimSpace(string(b)), "devroom: ")
			if why == "" {
				why = "the room did not open"
			}
			return nil, errors.New(why)
		case <-time.After(150 * time.Millisecond):
		}
	}
	c.Process.Kill()
	return nil, errors.New("the room did not answer. Ask the host if the room is open, and if the invite works on other computers")
}
