package sarvam

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The first request to 105B, or each request to Prism, never gets an answer.
func TestSlow(t *testing.T) {
	oldSecond, oldPatience := second, patience
	defer func() { second, patience = oldSecond, oldPatience }()
	var n atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		io.Copy(io.Discard, q.Body) // The server sees the end of a request only after it reads the body.
		if q.Method != "POST" {
			return // A Devroom that runs on this computer looks for web servers.
		}
		if strings.HasSuffix(q.URL.Path, "/systemone") || n.Add(1) == 1 {
			<-q.Context().Done()
			return
		}
		w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"Make it bigger."}}]}`))
	}))
	defer s.Close()
	c := &Client{"key", s.URL}

	second = 50 * time.Millisecond
	start := time.Now()
	u, err := c.Understand(t.Context(), "button", []string{"bada karo"})
	if err != nil || u.Kind != "task" || u.Text != "Make it bigger." {
		t.Fatal(u, err)
	}
	if d := time.Since(start); d > 9*time.Second {
		t.Fatal("too slow:", d)
	}

	n.Store(0)
	patience = 300 * time.Millisecond
	a, err := c.Chat(t.Context(), "sarvam-105b", "", nil, nil)
	if err != nil || a.Content != "Make it bigger." || n.Load() != 2 {
		t.Fatal(a, err, n.Load())
	}
}
