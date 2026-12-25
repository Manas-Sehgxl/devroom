package protocol

import (
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	for _, s := range []string{
		`{"type":"new","text":"इस button को बड़ा करो","target":{"page":"/","selector":"#a","x":0.5,"y":1}}`,
		`{"type":"role","id":"a","role":"edit"}`, `{"type":"cursor"}`,
	} {
		if _, err := Decode([]byte(s)); err != nil {
			t.Error(s, err)
		}
	}
	for _, s := range []string{
		``, `{}`, `null`, `{"type":"new"}`, `{"type":"new","text":" "}`, `{"type":"admin","text":"x"}`,
		`{"type":"new","text":"x","sudo":true}`, `{"type":"new","text":"x"}{}`,
		`{"type":"new","text":"\u001b[2J"}`, `{"type":"new","text":"\u202egnp"}`,
		`{"type":"new","text":"` + strings.Repeat("x", MaxText+1) + `"}`,
		`{"type":"new","text":"x","target":{"page":"/","selector":"` + strings.Repeat("x", 601) + `","x":0,"y":0}}`,
		`{"type":"cursor","target":{"page":"/","selector":"a","x":1e9,"y":0}}`,
		`{"type":"hello"}`, `{"type":"hello","person":{"name":"","lang":"en"}}`, `{"type":"hello","person":{"name":"A","lang":"xx"}}`,
		`{"type":"role","id":"a","role":"host"}`, `{"type":"role","id":"a","role":"root"}`, `{"type":"claim"}`,
		`{"type":"thread","thread":{"id":"a","notes":[]}}`,
	} {
		if _, err := Decode([]byte(s)); err == nil {
			t.Error("accepted", s)
		}
	}
}

func TestCanAndTidy(t *testing.T) {
	if !Can(Host, View) || !Can(Editor, Comment) || Can(Comment, Editor) || Can("", View) || Can(Host, "") {
		t.Fatal("roles are wrong")
	}
	if s := Tidy(" a\n\x1b[31mb\u202e  "+strings.Repeat("x", 50), 10); len([]rune(s)) != 10 || !Clean(s) {
		t.Fatalf("%q", s)
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{"type":"new","text":"x"}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		if m, err := Decode(b); err == nil {
			if _, err := Decode(Encode(m)); err != nil {
				t.Fatal(err)
			}
		}
	})
}
