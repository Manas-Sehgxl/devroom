package sarvam

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

var names = map[string]string{"en": "English", "hi": "Hindi", "ta": "Tamil"}

func TestTranslate(t *testing.T) {
	finish := "stop"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		var in map[string]any
		json.NewDecoder(q.Body).Decode(&in)
		switch {
		case q.Header.Get("api-subscription-key") != "secret-key":
			http.Error(w, "bad key", 403)
		case q.URL.Path == "/translate" && in["target_language_code"] == "ta-IN":
			w.Write([]byte(`{"translated_text":"fallback"}`))
		default:
			w.Write([]byte(`{"choices":[{"finish_reason":"` + finish + `","message":{"content":"\nவணக்கம்\n"}}]}`))
		}
	}))
	defer s.Close()
	c := &Client{"secret-key", s.URL}
	if got, err := c.Translate(t.Context(), "hello", "en", "ta", names); err != nil || got != "வணக்கம்" {
		t.Fatal(got, err)
	}
	finish = "length" // An incomplete answer must not reach the user.
	if got, err := c.Translate(t.Context(), "hello", "en", "ta", names); err != nil || got != "fallback" {
		t.Fatal(got, err)
	}
	c.Key = "other-key"
	if _, err := c.Translate(t.Context(), "hello", "en", "ta", names); err == nil || strings.Contains(err.Error(), "other-key") {
		t.Fatal(err)
	}
}

// This test uses the real API and a small number of credits.
func TestLive(t *testing.T) {
	c := Load()
	if os.Getenv("DEVROOM_LIVE") == "" || c == nil {
		t.Skip("set DEVROOM_LIVE=1 and add a key")
	}
	got, err := c.Translate(t.Context(), "इस button को थोड़ा बड़ा करो", "hi", "en", names)
	if err != nil || !strings.Contains(strings.ToLower(got), "button") {
		t.Fatal(got, err)
	}
	t.Log(got)
}
