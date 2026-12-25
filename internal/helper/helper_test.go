package helper

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Manas-Sehgxl/devroom/internal/detect"
	p "github.com/Manas-Sehgxl/devroom/internal/protocol"
)

func fresh(t *testing.T) *Helper {
	t.Setenv("DEVROOM_HOME", t.TempDir())
	dir := t.TempDir()
	os.WriteFile(dir+"/index.html", []byte("<html><head></head><body>hi</body></html>"), 0o644)
	os.WriteFile(dir+"/.env", []byte("KEY=1"), 0o600)
	os.Symlink("/etc/passwd", dir+"/link.txt")
	pr, ok := detect.Find(dir)
	if !ok {
		t.Fatal("no project")
	}
	h := New(Options{Project: pr, HasProject: true, Me: p.Person{Name: "A", Lang: "en"}})
	t.Cleanup(func() { // Windows cannot delete a folder that is open.
		if h.sync != nil {
			stop := make(chan struct{})
			close(stop)
			h.sync.Watch(stop)
		}
	})
	return h
}

func TestCleanHidesPaths(t *testing.T) {
	h := fresh(t)
	home, _ := os.UserHomeDir()
	got := h.clean("Changed [style.css](" + h.Project.Dir + "/style.css), " + h.Project.Dir + "/a/b.js and " + home + "/x.")
	if s := h.clean(filepath.Join(h.Project.Dir, "c.js")); s != "c.js" {
		t.Fatal(s)
	}
	if strings.Contains(got, h.Project.Dir) || strings.Contains(got, home) || !strings.HasPrefix(got, "Changed style.css, a/b.js") {
		t.Fatal(got)
	}
}

// ask sends a request as a browser on this computer sends it.
func ask(t *testing.T, h http.Handler, path string, change func(*http.Request)) *http.Response {
	s := httptest.NewServer(h)
	defer s.Close()
	q, _ := http.NewRequest("GET", s.URL+path, nil)
	if change != nil {
		change(q)
	}
	res, err := http.DefaultTransport.RoundTrip(q)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

func TestWindowRefusesOtherSites(t *testing.T) {
	h := fresh(t)
	if r := ask(t, h.win, "/", nil); r.StatusCode != 200 || !strings.Contains(r.Header.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatal(r.Status)
	}
	for name, change := range map[string]func(*http.Request){
		"host of another site":   func(q *http.Request) { q.Host = "evil.example" },
		"origin of another site": func(q *http.Request) { q.Header.Set("Origin", "https://evil.example") },
		"origin of the app":      func(q *http.Request) { q.Header.Set("Origin", "http://localhost:3000") },
	} {
		if r := ask(t, h.win, "/ws", change); r.StatusCode != http.StatusForbidden {
			t.Error(name, r.Status)
		}
	}
	for _, path := range []string{"/agent", "/voice", "/brief"} {
		for _, token := range []string{"", "Bearer ", "Bearer wrong"} {
			if r := ask(t, h.win, path, func(q *http.Request) { q.Method = "POST"; q.Header.Set("Authorization", token) }); r.StatusCode != http.StatusForbidden {
				t.Error(path, token, r.Status)
			}
		}
	}
}

func TestStaticAppHidesPrivateFiles(t *testing.T) {
	h := fresh(t)
	if r := ask(t, h.app, "/", nil); r.StatusCode != 200 {
		t.Fatal(r.Status)
	}
	for _, path := range []string{"/.env", "/.git/config", "/link.txt", "/%2e%2e/%2e%2e/etc/passwd", "/__devroom/app.js", "/__devroom/../.env"} {
		if r := ask(t, h.app, path, nil); r.StatusCode == 200 {
			t.Error(path, "was served")
		}
	}
	if r := ask(t, h.app, "/", func(q *http.Request) { q.Host = "evil.example" }); r.StatusCode != http.StatusForbidden {
		t.Error(r.Status)
	}
}
