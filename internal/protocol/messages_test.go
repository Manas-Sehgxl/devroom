package protocol

import (
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	if m, err := Decode([]byte(`{"type":"chat","text":"इस button को बड़ा करो"}`)); err != nil || m.Text == "" {
		t.Fatal(err)
	}
	for _, s := range []string{
		``, `{}`, `null`, `{"type":"chat"}`, `{"type":"chat","text":" "}`, `{"type":"admin","text":"x"}`,
		`{"type":"chat","text":"x","role":"host"}`, `{"type":"chat","text":"x"}{}`,
		`{"type":"chat","text":"\u001b[2J"}`, `{"type":"chat","text":"\u202egnp"}`,
		`{"type":"chat","text":"` + strings.Repeat("x", MaxText+1) + `"}`,
		`{"type":"hello"}`, `{"type":"hello","from":{"id":"","name":"","lang":"en"}}`,
		`{"type":"hello","from":{"id":"","name":"A","lang":"xx"}}`,
		`{"type":"people","people":[{"id":"1","name":"\u001b","lang":"en"}]}`,
	} {
		if _, err := Decode([]byte(s)); err == nil {
			t.Error("accepted", s)
		}
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{"type":"chat","text":"x"}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		if m, err := Decode(b); err == nil {
			if _, err := Decode(Encode(m)); err != nil {
				t.Fatal(err)
			}
		}
	})
}
