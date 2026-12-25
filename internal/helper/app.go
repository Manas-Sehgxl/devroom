package helper

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Manas-Sehgxl/devroom/internal/detect"
	"github.com/Manas-Sehgxl/devroom/internal/files"
	"github.com/Manas-Sehgxl/devroom/web"
)

var errBad = errors.New("this command is not correct")

const prefix = "/__devroom/"

// app shows the team's app on its own port, and adds the layer with cursors and pins.
type app struct {
	h    *Helper
	Port int

	mu     sync.Mutex
	target *url.URL
	proxy  http.Handler
}

func newApp(h *Helper) *app { return &app{h: h} }

func (a *app) ready() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.proxy != nil || a.h.project().Static
}

// find looks for the dev server until there is one, and again when it stops.
func (a *app) find(ctx context.Context) {
	for ; ctx.Err() == nil; sleep(ctx, 2*time.Second) {
		a.mu.Lock()
		t := a.target
		a.mu.Unlock()
		if t != nil {
			// Only open a connection. A request can fill the log of the dev server.
			if c, err := net.DialTimeout("tcp", t.Host, 2*time.Second); err == nil {
				c.Close()
				continue
			}
			if a.h.App != "" {
				continue
			}
			a.set("")
		}
		if a.h.App != "" {
			a.set(a.h.App)
		} else if a.h.HasProject && !a.h.project().Static {
			if u := detect.Server(a.h.Project.Dir, map[int]bool{a.Port: true, a.h.win.Port: true}); u != "" {
				a.set(u)
			}
		}
	}
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func (a *app) set(address string) {
	a.mu.Lock()
	if address == "" {
		a.target, a.proxy = nil, nil
	} else if u, err := url.Parse(address); err == nil {
		a.target, a.proxy = u, a.newProxy(u)
	}
	a.mu.Unlock()
	a.h.win.changed()
}

func (a *app) newProxy(target *url.URL) http.Handler {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.Out.Host = target.Host
			// The page must arrive without compression, so that the script can go in.
			r.Out.Header.Del("Accept-Encoding")
			for _, k := range []string{"Origin", "Referer"} {
				if v := r.In.Header.Get(k); v != "" {
					r.Out.Header.Set(k, strings.Replace(v, "http://"+r.In.Host, target.Scheme+"://"+target.Host, 1))
				}
			}
		},
		ModifyResponse: func(r *http.Response) error {
			if l := r.Header.Get("Location"); l != "" {
				r.Header.Set("Location", strings.TrimPrefix(l, target.Scheme+"://"+target.Host))
			}
			r.Header.Del("X-Frame-Options")
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "text/html") || r.Request.Method == "HEAD" {
				return nil
			}
			// A policy of the app can stop the frame or the script. This copy of the page is only for this computer.
			r.Header.Del("Content-Security-Policy")
			b, err := io.ReadAll(io.LimitReader(r.Body, 20<<20))
			r.Body.Close()
			if err != nil {
				return err
			}
			b = a.inject(b)
			r.Body = io.NopCloser(bytes.NewReader(b))
			r.ContentLength = int64(len(b))
			r.Header.Set("Content-Length", strconv.Itoa(len(b)))
			r.Header.Del("ETag")
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) { a.wait(w) },
	}
}

var headTag = regexp.MustCompile(`(?i)<head(\s[^>]*)?>`)

func (a *app) inject(b []byte) []byte {
	tag := fmt.Sprintf(`<script src="%sprobe.js" data-window="%d"></script>`, prefix, a.h.win.Port)
	at := 0
	if m := headTag.FindIndex(b); m != nil {
		at = m[1]
	} else if m := regexp.MustCompile(`(?i)^\s*<!doctype[^>]*>`).FindIndex(b); m != nil {
		at = m[1]
	}
	return append(append(append(make([]byte, 0, len(b)+len(tag)), b[:at]...), tag...), b[at:]...)
}

func (a *app) wait(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusBadGateway)
	fmt.Fprintf(w, `<!doctype html><title>Waiting</title><meta http-equiv=refresh content=2><body style="font:16px system-ui;background:#111b20;color:#a9b9be;display:grid;place-items:center;height:90vh"><p>Waiting for your dev server. Start it with <b>%s</b>.`, html.EscapeString(cmp.Or(a.h.project().Script, "its usual command")))
}

func (a *app) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	if !local(q.Host, portOf(q)) {
		http.Error(w, "wrong host", http.StatusForbidden)
		return
	}
	if name, ok := strings.CutPrefix(q.URL.Path, prefix); ok {
		w.Header().Set("Cache-Control", "no-store")
		b, err := web.Files.ReadFile("dist/" + path.Base(name))
		if err != nil || path.Base(name) != "probe.js" {
			http.NotFound(w, q)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(b)
		return
	}
	a.mu.Lock()
	next := a.proxy
	a.mu.Unlock()
	switch {
	case next != nil:
		next.ServeHTTP(w, q)
	case a.h.project().Static:
		a.static(w, q)
	default:
		a.wait(w)
	}
}

// static serves a plain HTML project.
func (a *app) static(w http.ResponseWriter, q *http.Request) {
	root, err := os.OpenRoot(a.h.Project.Dir)
	if err != nil {
		http.Error(w, "cannot open the project", http.StatusInternalServerError)
		return
	}
	defer root.Close()
	rel := strings.TrimPrefix(path.Clean("/"+q.URL.Path), "/")
	if rel == "" {
		rel = "."
	}
	if i, err := root.Stat(rel); err == nil && i.IsDir() {
		rel = path.Join(rel, "index.html")
	} else if errors.Is(err, fs.ErrNotExist) && path.Ext(rel) == "" {
		rel += ".html"
	}
	for s := range strings.SplitSeq(rel, "/") {
		if strings.HasPrefix(s, ".") || files.Secret(s) {
			http.NotFound(w, q)
			return
		}
	}
	b, err := root.ReadFile(rel)
	if err != nil {
		http.NotFound(w, q)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if e := strings.ToLower(filepath.Ext(rel)); e == ".html" || e == ".htm" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(a.inject(b))
		return
	}
	http.ServeContent(w, q, rel, time.Time{}, bytes.NewReader(b))
}
