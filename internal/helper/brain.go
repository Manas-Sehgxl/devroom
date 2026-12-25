package helper

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Manas-Sehgxl/devroom/internal/agents"
	"github.com/Manas-Sehgxl/devroom/internal/config"
	p "github.com/Manas-Sehgxl/devroom/internal/protocol"
)

var errNoKey = errors.New("this needs a Sarvam key. Run \"devroom key\" and start Devroom again")

// Ask lets Sarvam read the project and answer a question in a comment.
func (h *Helper) Ask(id string) error {
	if h.Sarvam == nil {
		return errNoKey
	}
	if !h.HasProject {
		return errNoSync
	}
	h.mu.Lock()
	i := slices.IndexFunc(h.threads, func(t p.Thread) bool { return t.ID == id })
	busy := h.asking[id]
	if i >= 0 && !busy {
		h.asking[id] = true
	}
	h.mu.Unlock()
	if i < 0 || busy {
		return errors.New("Sarvam already reads this question")
	}
	h.mu.Lock()
	t := h.threads[i]
	model := h.Model
	h.mu.Unlock()
	h.win.changed()
	go func() {
		ctx, stop := context.WithTimeout(h.ctx, 2*time.Minute)
		defer stop()
		var said []string
		for _, n := range t.Notes {
			said = append(said, n.Name+": "+n.Text)
		}
		a := &agents.Sarvam{API: h.Sarvam, Model: model}
		s, err := a.Answer(ctx, agents.Job{Dir: h.Project.Dir, Element: about(t.Target), Comments: said, Report: func(string, string) {}})
		if err == nil {
			err = h.Room.Do(p.Message{Type: p.Reply, ID: id, State: "agent", Role: "Sarvam", Text: h.clean(s)})
		}
		h.mu.Lock()
		delete(h.asking, id)
		h.mu.Unlock()
		if err != nil {
			h.win.toast("Sarvam could not answer: "+err.Error(), true)
		}
		h.win.changed()
	}()
	return nil
}

// suggest asks Sarvam to merge a conflict. The person sees the result before it is used.
func (h *Helper) suggest(rel string) (any, error) {
	if h.Sarvam == nil {
		return nil, errNoKey
	}
	s, err := h.sync.Suggest(rel, func(before, mine, theirs, after string) (string, error) {
		return h.Sarvam.Merge(h.ctx, rel, before, mine, theirs, after)
	})
	return map[string]any{"type": "suggestion", "path": rel, "text": s}, err
}

// seen is the state of a thread when this person last had the window open.
type seen struct {
	Notes int    `json:"notes"`
	State string `json:"state"`
}

func (h *Helper) seenPath() string { return filepath.Join(h.store, "seen.json") }

// markSeen remembers the state of the room, if a window is open. The helper must be locked.
func (h *Helper) markSeen() {
	if h.win.open() == 0 || !h.online {
		return
	}
	now := map[string]seen{}
	for _, t := range h.threads {
		s := seen{Notes: len(t.Notes)}
		if t.Task != nil {
			s.State = t.Task.State
		}
		now[t.ID] = s
	}
	b, _ := json.Marshal(now)
	if string(b) != h.lastSeen {
		h.lastSeen = string(b)
		config.WriteJSON(h.seenPath(), now)
	}
}

// missed lists what others did since the last time. The helper must be locked.
func (h *Helper) missed() (facts []string) {
	var old map[string]seen
	if config.ReadJSON(h.seenPath(), &old) != nil || old == nil {
		return nil
	}
	for _, t := range h.threads {
		was, known := old[t.ID]
		var said []string
		for _, n := range t.Notes[min(was.Notes, len(t.Notes)):] {
			if n.By != h.me.ID || n.Agent {
				said = append(said, fmt.Sprintf("%s wrote: %q.", n.Name, n.Text))
			}
		}
		if k := t.Task; k != nil && !(known && k.State == was.State) {
			switch {
			case k.State == p.Done:
				said = append(said, fmt.Sprintf("DONE by %s: %q.", k.Agent, k.Text))
			case k.State == p.Failed:
				said = append(said, fmt.Sprintf("FAILED, %s could not do it: %q.", k.Agent, k.Text))
			case k.State == p.Waiting && k.Kind == "task" && t.Notes[0].By != h.me.ID:
				said = append(said, fmt.Sprintf("NOT DONE YET, someone must approve the task: %q.", k.Text))
			}
		}
		if len(said) == 0 {
			continue
		}
		where := "the page"
		if t.Target != nil && t.Target.Text != "" {
			where = fmt.Sprintf("%q", t.Target.Text)
		}
		facts = append(facts, "About "+where+". "+strings.Join(said, " "))
	}
	return facts[max(0, len(facts)-40):]
}

func (h *Helper) catchUp() error {
	if h.Sarvam == nil {
		return errNoKey
	}
	h.mu.Lock()
	facts, lang, name := h.news, h.me.Lang, h.me.Name
	h.mu.Unlock()
	if len(facts) == 0 {
		return errors.New("nothing changed while you were away")
	}
	s, err := h.Sarvam.CatchUp(h.ctx, p.Languages[lang], name, facts)
	if err != nil {
		return err
	}
	h.mu.Lock()
	h.summary, h.news = s, nil
	h.mu.Unlock()
	h.win.changed()
	return nil
}

func (h *Helper) forgetNews() {
	h.mu.Lock()
	h.summary, h.news = "", nil
	h.mu.Unlock()
	h.win.changed()
}

// speak reads a finished task aloud, if this person wants that.
func (h *Helper) speak(t p.Thread) {
	h.mu.Lock()
	lang, text := h.me.Lang, t.Task.Result
	on := h.Speak && h.Sarvam != nil && h.win.open() > 0 && text != ""
	h.mu.Unlock()
	if !on {
		return
	}
	text = t.Task.Agent + ": " + text
	if lang != "en" {
		s, err := h.Sarvam.Translate(h.ctx, text, "en", lang, p.Languages)
		if err != nil {
			return
		}
		text = s
	}
	b, err := h.Sarvam.Speak(h.ctx, p.Tidy(text, 600), lang)
	if err != nil {
		h.win.toast("Sarvam could not read the result aloud: "+err.Error(), true)
		return
	}
	h.win.sendOne(map[string]string{"type": "audio", "data": base64.StdEncoding.EncodeToString(b)})
}

// settings changes the settings of this person.
func (h *Helper) settings(what, value string) error {
	s, err := config.Load()
	if err != nil {
		return err
	}
	h.mu.Lock()
	tell := false
	switch what {
	case "lang":
		if p.Languages[value] == "" {
			err = errBad
			break
		}
		h.me.Lang, h.tr, tell = value, map[string]string{}, true
		h.translate()
		s.Lang = value
	case "name":
		value = p.Tidy(value, 40)
		if value == "" {
			err = errors.New("the name is empty")
			break
		}
		h.me.Name, s.Name, tell = value, value, true
	case "speak":
		h.Speak, s.Speak = value == "on", value == "on"
	case "model":
		if !slices.Contains(h.models, value) {
			err = errBad
			break
		}
		if value == h.models[0] {
			value = ""
		}
		h.Model, s.Model = value, value
		for i, a := range h.agents {
			if x, ok := a.(*agents.Sarvam); ok {
				h.agents[i] = &agents.Sarvam{API: x.API, Model: value}
			}
		}
	}
	me := h.me
	h.mu.Unlock()
	if err != nil {
		return err
	}
	h.win.changed()
	if tell {
		if err := h.Room.Do(p.Message{Type: p.Hello, Person: &me}); err != nil {
			return err
		}
	}
	return s.Save()
}

// voice turns a recording from the window into text.
func (w *window) voice(rw http.ResponseWriter, q *http.Request) {
	h := w.h
	fail := func(code int, err error) {
		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(code)
		json.NewEncoder(rw).Encode(map[string]string{"error": err.Error()})
	}
	if q.Method != "POST" || !w.allowed(q) {
		fail(http.StatusForbidden, errBad)
		return
	}
	if h.Sarvam == nil {
		fail(http.StatusBadRequest, errNoKey)
		return
	}
	kind, _, _ := strings.Cut(q.Header.Get("Content-Type"), ";")
	if !strings.HasPrefix(kind, "audio/") {
		fail(http.StatusBadRequest, errBad)
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(rw, q.Body, 8<<20))
	if err != nil {
		fail(http.StatusBadRequest, errors.New("the recording is too long"))
		return
	}
	var words []string
	if s := p.Tidy(q.URL.Query().Get("near"), 60); s != "" {
		words = append(words, s)
	}
	s, _, err := h.Sarvam.Dictate(q.Context(), b, kind, words)
	if err != nil {
		fail(http.StatusBadGateway, err)
		return
	}
	rw.Header().Set("Content-Type", "application/json")
	json.NewEncoder(rw).Encode(map[string]string{"text": p.Tidy(s, p.MaxText)})
}
