package sarvam

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestBrief(t *testing.T) {
	asked, answer := 0, "1 | make it big\n 0 | add a PDF\n9 | not in the list\nno line\n2 |\n**2** | red please"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Path == "/" {
			return // A Devroom that runs on this computer looks for web servers.
		}
		if q.Header.Get("api-subscription-key") != "k" {
			t.Error("no key")
		}
		switch {
		case strings.HasSuffix(q.URL.Path, "/parse"):
			b, _ := io.ReadAll(q.Body)
			if !strings.Contains(string(b), "mixed") || !strings.Contains(string(b), "PICTURE") {
				t.Error("the form is wrong")
			}
			w.WriteHeader(http.StatusAccepted)
			io.WriteString(w, `{"job_id":"j1","status":"pending"}`)
		case strings.HasSuffix(q.URL.Path, "/j1/status"):
			asked++
			io.WriteString(w, `{"status":"completed"}`)
		case strings.HasSuffix(q.URL.Path, "/j1/results"):
			io.WriteString(w, `{"documents":[{"pages":[{"blocks":[{"text":"second","reading_order":2},{"text":"first","reading_order":1}]}]}]}`)
		default:
			io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":`+quote(answer)+`}}]}`)
		}
	}))
	defer s.Close()
	c := &Client{Key: "k", Base: s.URL}
	if text, err := c.Read(t.Context(), "a.png", "image/png", []byte("PICTURE")); err != nil || text != "first\nsecond\n" || asked != 1 {
		t.Fatal(text, err, asked)
	}
	got, err := c.Points(t.Context(), "x", []string{"a", "b"})
	if err != nil || !slices.Equal(got, []Point{{"make it big", 0}, {"add a PDF", -1}, {"not in the list", -1}, {"red please", 1}}) {
		t.Fatal(got, err)
	}
	answer = "NONE"
	if got, err := c.Points(t.Context(), "x", nil); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
}

func quote(s string) string { return `"` + strings.ReplaceAll(s, "\n", `\n`) + `"` }
