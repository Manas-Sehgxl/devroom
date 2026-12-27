package helper

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/Manas-Sehgxl/devroom/internal/config"
	p "github.com/Manas-Sehgxl/devroom/internal/protocol"
	"github.com/Manas-Sehgxl/devroom/internal/secure"
	"github.com/Manas-Sehgxl/devroom/web"
)

// window serves the Devroom window. It has its own port, so the browser keeps
// it apart from the app that the team builds.
type window struct {
	h     *Helper
	Token string
	Port  int

	mu      sync.Mutex
	tabs    map[chan []byte]bool
	waiting bool
	left    time.Time // when a tab closed the last time
}

func newWindow(h *Helper) *window {
	return &window{h: h, Token: secure.Token(), tabs: map[chan []byte]bool{}}
}

// local accepts only the names of this computer. This stops a web page that
// points its own domain name at 127.0.0.1.
func local(host string, port string) bool {
	return host == "localhost:"+port || host == "127.0.0.1:"+port
}

func portOf(q *http.Request) string {
	a, _ := q.Context().Value(http.LocalAddrContextKey).(interface{ String() string })
	if a == nil {
		return ""
	}
	s := a.String()
	return s[strings.LastIndex(s, ":")+1:]
}

func (w *window) ServeHTTP(rw http.ResponseWriter, q *http.Request) {
	port := portOf(q)
	if !local(q.Host, port) {
		http.Error(rw, "wrong host", http.StatusForbidden)
		return
	}
	if o := q.Header.Get("Origin"); o != "" {
		if u, err := url.Parse(o); err != nil || u.Scheme != "http" || !local(u.Host, port) {
			http.Error(rw, "wrong origin", http.StatusForbidden)
			return
		}
	}
	hd := rw.Header()
	hd.Set("X-Content-Type-Options", "nosniff")
	hd.Set("Referrer-Policy", "no-referrer")
	hd.Set("Cache-Control", "no-store")
	// Frames can show any local port, because the app has its own port.
	hd.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; connect-src 'self'; media-src blob:; frame-src http://localhost:* http://127.0.0.1:*; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	if w.h.Home && q.URL.Path != "/ws" {
		static(rw, q)
		return
	}
	if q.URL.Path == "/quit" {
		if q.Method != "POST" || !w.allowed(q) || w.h.Quit == nil {
			http.Error(rw, "not allowed", http.StatusForbidden)
			return
		}
		rw.WriteHeader(http.StatusNoContent)
		w.h.Quit()
		return
	}
	if q.URL.Path == "/voice" {
		w.voice(rw, q)
		return
	}
	if q.URL.Path == "/brief" {
		w.brief(rw, q)
		return
	}
	if q.URL.Path == "/agent" {
		w.agentCall(rw, q)
		return
	}
	if q.URL.Path == "/ws" {
		w.socket(rw, q)
		return
	}
	static(rw, q)
}

func static(rw http.ResponseWriter, q *http.Request) {
	files, _ := fs.Sub(web.Files, "dist")
	http.FileServerFS(files).ServeHTTP(rw, q)
}

func (w *window) check(token string) bool {
	return subtle.ConstantTimeCompare([]byte(token), []byte(w.Token)) == 1
}

func (w *window) allowed(q *http.Request) bool {
	return w.check(strings.TrimPrefix(q.Header.Get("Authorization"), "Bearer "))
}

// open returns how many windows are open.
func (w *window) open() int { w.mu.Lock(); defer w.mu.Unlock(); return len(w.tabs) }

// sendOne sends to one window only, so a sound does not play two times.
func (w *window) sendOne(v any) {
	b, _ := json.Marshal(v)
	w.mu.Lock()
	defer w.mu.Unlock()
	for c := range w.tabs {
		select {
		case c <- b:
			return
		default:
		}
	}
}

// request is a command from the window.
type request struct {
	Type  string     `json:"type"`
	Token string     `json:"token"`
	ID    string     `json:"id"`
	Value string     `json:"value"`
	Text  string     `json:"text"`
	Seen  string     `json:"seen"`
	Base  string     `json:"base"`
	Do    *p.Message `json:"do"`
}

func (w *window) socket(rw http.ResponseWriter, q *http.Request) {
	ws, err := websocket.Accept(rw, q, nil)
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ws.SetReadLimit(64 << 10)
	ctx, cancel := context.WithCancel(q.Context())
	defer cancel()
	read := func(ctx context.Context) (r request, err error) {
		_, b, err := ws.Read(ctx)
		if err == nil {
			err = json.Unmarshal(b, &r)
		}
		return r, err
	}
	first, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	r, err := read(first)
	if err != nil || !w.check(r.Token) {
		ws.Close(4001, "wrong token")
		return
	}
	ws.SetReadLimit(4 << 20) // A saved file, with the text that it started from.
	out := make(chan []byte, 256)
	w.mu.Lock()
	w.tabs[out] = true
	w.mu.Unlock()
	defer func() { w.mu.Lock(); delete(w.tabs, out); w.left = time.Now(); w.mu.Unlock() }()
	out <- w.state()
	go func() {
		defer cancel()
		for {
			select {
			case b, ok := <-out:
				if !ok || ws.Write(ctx, websocket.MessageText, b) != nil {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	for {
		r, err := read(ctx)
		if err != nil {
			return
		}
		do := func() {
			answer, err := w.handle(r)
			if err != nil {
				answer = map[string]any{"type": "toast", "text": err.Error(), "bad": true, "for": r.Type, "id": r.ID}
			}
			if answer == nil {
				return
			}
			b, _ := json.Marshal(answer)
			w.mu.Lock()
			defer w.mu.Unlock()
			if w.tabs[out] { // A slow answer can come after the window closed.
				select {
				case out <- b:
				default:
				}
			}
		}
		if h := w.h; h.Home || r.Type == "suggest" || r.Type == "catchUp" || r.Type == "tunnel" {
			go do() // These need some seconds. Other commands must not wait.
		} else {
			do()
		}
	}
}

func (w *window) send(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for c := range w.tabs {
		select {
		case c <- b:
		default: // Too slow. The page connects again and gets the full state.
			delete(w.tabs, c)
			close(c)
		}
	}
}

func (w *window) toast(text string, bad bool) {
	w.send(map[string]any{"type": "toast", "text": text, "bad": bad})
}

// changed sends the state soon. Many changes together become one message.
func (w *window) changed() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.waiting {
		return
	}
	w.waiting = true
	time.AfterFunc(25*time.Millisecond, func() {
		w.mu.Lock()
		w.waiting = false
		w.mu.Unlock()
		b := w.state()
		w.send(json.RawMessage(b))
	})
}

func (w *window) close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	for c := range w.tabs {
		delete(w.tabs, c)
		close(c)
	}
}

func (w *window) state() []byte {
	h := w.h
	if h.Home {
		return h.homeState()
	}
	rooms := h.rooms()
	var code any
	if h.sync != nil {
		code = h.sync.Status()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	kinds := []map[string]string{}
	for _, a := range h.agents {
		kinds = append(kinds, map[string]string{"kind": a.Kind(), "name": a.Name()})
	}
	s := map[string]any{"type": "state", "room": h.room, "me": h.me, "people": h.people, "agents": h.theirs, "threads": h.threads, "tr": h.tr,
		"online": h.online, "problem": h.problem, "ended": h.ended, "host": h.Host != nil, "sarvam": h.Sarvam != nil, "myAgents": kinds, "undo": h.undo, "code": code, "asking": h.asking, "news": len(h.news), "summary": h.summary,
		"speak": h.Speak, "model": h.Model, "models": h.models,
		"app":       map[string]any{"url": h.appURL, "ready": h.app.ready(), "script": h.project().Script, "project": h.HasProject, "empty": h.empty(), "dir": h.Project.Dir},
		"languages": p.Languages, "rooms": rooms, "version": config.Version()}
	if h.Host != nil {
		s["tunnel"] = map[bool]string{true: "none"}[h.RelayPort == 0]
		if h.public != "" {
			s["tunnel"] = "on"
		}
		if h.public == "starting" {
			s["tunnel"] = "starting"
		}
		s["invite"], s["password"], s["joinRole"] = h.Invite, h.Host.HasPassword(), h.Host.Room.DefaultRole()
	}
	b, _ := json.Marshal(s)
	return b
}

// fromWindow are the room commands that the window can send as they are.
var fromWindow = map[string]bool{p.Cursor: true, p.New: true, p.Reply: true, p.Resolve: true, p.Edit: true, p.Dismiss: true, p.Role: true, p.Kick: true}

func (w *window) handle(r request) (any, error) {
	h := w.h
	if h.Home {
		return h.fromHome(r)
	}
	switch r.Type {
	case "quit":
		if h.Quit != nil {
			h.Quit()
		}
	case "do":
		if r.Do == nil || !fromWindow[r.Do.Type] {
			return nil, errBad
		}
		r.Do.State, r.Do.Agents = "", nil
		err := h.Room.Do(*r.Do)
		if r.Do.Type == p.Cursor {
			return nil, nil // The next position replaces a lost one.
		}
		return nil, err
	case "send":
		return nil, h.Send(r.ID, r.Value)
	case "stop":
		h.Stop(r.ID)
	case "undo":
		return nil, h.Undo(r.ID)
	case "lang", "name", "speak", "model":
		return nil, h.settings(r.Type, r.Value)
	case "tunnel":
		return nil, h.Tunnel(h.ctx)
	case "ask":
		return nil, h.Ask(r.ID)
	case "catchUp":
		return nil, h.catchUp()
	case "forgetNews":
		h.forgetNews()
	case "password", "joinRole":
		if h.Host == nil {
			return nil, errBad
		}
		if r.Type == "password" {
			if len(r.Value) > 200 {
				return nil, errBad
			}
			h.Host.SetPassword(r.Value)
		} else {
			if !p.Can(r.Value, p.View) || r.Value == p.Host {
				return nil, errBad
			}
			h.Host.Room.SetDefaultRole(r.Value)
		}
		w.changed()
	case "sync", "decide", "decideAll", "resume", "look", "suggest", "backups", "restore":
		return h.code(r)
	case "tree":
		return h.tree()
	case "file":
		return h.readFile(r.ID)
	case "save":
		return h.saveFile(r.ID, r.Base, r.Text)
	case "changes":
		return h.changes(r.ID)
	case "editor":
		return nil, h.openEditor(r.ID)
	case "open":
		return nil, h.openRoom(r.Value)
	default:
		return nil, errBad
	}
	return nil, nil
}
