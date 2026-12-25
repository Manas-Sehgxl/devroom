// Package config finds and saves the settings of this user.
package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Dir is the folder for the settings. DEVROOM_HOME replaces it, for example in tests.
func Dir() string {
	if d := os.Getenv("DEVROOM_HOME"); d != "" {
		return d
	}
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "devroom")
}

// ProjectDir is the folder for the comments and backups of one project. It is
// outside the project, so it cannot get into Git.
func ProjectDir(project string) string {
	s := sha256.Sum256([]byte(project))
	return filepath.Join(Dir(), "projects", hex.EncodeToString(s[:8]))
}

// Write saves a private file. A reader sees the old content or the new content, never a part.
func Write(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*") // CreateTemp uses mode 0600.
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	err = errors.Join(err, f.Close())
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

func WriteJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return Write(path, b)
}

// ReadJSON leaves v as it is if the file does not exist.
func ReadJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// Settings are the defaults for each room. A flag replaces a setting.
type Settings struct {
	Name  string `json:"name,omitempty"`
	Lang  string `json:"lang,omitempty"`
	Role  string `json:"role,omitempty"`  // what a new person can do
	Relay string `json:"relay,omitempty"` // relay address
	Model string `json:"model,omitempty"` // model of the Sarvam agent
	Speak bool   `json:"speak,omitempty"` // read finished tasks aloud
}

func path() string { return filepath.Join(Dir(), "config.json") }

func Load() (s Settings, err error) { return s, ReadJSON(path(), &s) }
func (s Settings) Save() error      { return WriteJSON(path(), s) }
