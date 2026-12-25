// Package protocol has the messages that helpers send each other, and their limits.
package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	Hello  = "hello"  // teammate to host: my name and language
	People = "people" // host to all: who is in the room
	Chat   = "chat"   // a message from a person

	MaxText = 1000 // characters, which is also the limit of Mayura
	maxName = 40
)

// Languages that the room can translate between.
var Languages = map[string]string{
	"en": "English", "hi": "Hindi", "bn": "Bengali", "ta": "Tamil", "te": "Telugu", "mr": "Marathi",
	"gu": "Gujarati", "kn": "Kannada", "ml": "Malayalam", "pa": "Punjabi", "od": "Odia",
}

type Person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Lang string `json:"lang"`
}

type Message struct {
	Type   string   `json:"type"`
	From   *Person  `json:"from,omitempty"`
	Text   string   `json:"text,omitempty"`
	People []Person `json:"people,omitempty"`
}

// clean refuses control and direction characters. They can change what a terminal shows.
func clean(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsControl(r) || (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069)
	})
}

func (p Person) Validate() error {
	if strings.TrimSpace(p.Name) == "" || utf8.RuneCountInString(p.Name) > maxName || !clean(p.Name) {
		return fmt.Errorf("a name must have 1 to %d characters", maxName)
	}
	if Languages[p.Lang] == "" {
		return errors.New("this language is not supported")
	}
	return nil
}

func (m Message) Validate() error {
	if m.From != nil {
		if err := m.From.Validate(); err != nil {
			return err
		}
	}
	for _, p := range m.People {
		if err := p.Validate(); err != nil {
			return err
		}
	}
	switch {
	case m.Type == Hello && m.From != nil, m.Type == People && len(m.People) > 0:
		return nil
	case m.Type == Chat:
		if strings.TrimSpace(m.Text) == "" || utf8.RuneCountInString(m.Text) > MaxText || !clean(m.Text) {
			return fmt.Errorf("a message must have 1 to %d characters", MaxText)
		}
		return nil
	}
	return errors.New("unknown or incomplete message")
}

func Encode(m Message) []byte {
	b, err := json.Marshal(m)
	if err != nil {
		panic(err) // Message has no type that can fail.
	}
	return b
}

// Decode refuses unknown fields, extra data and messages that break a limit.
func Decode(b []byte) (Message, error) {
	var m Message
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil {
		return m, err
	}
	if d.More() {
		return m, errors.New("extra data after the message")
	}
	return m, m.Validate()
}
