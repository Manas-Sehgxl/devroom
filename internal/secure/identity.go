package secure

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"

	"github.com/flynn/noise"
	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/curve25519"
)

// Identity loads the key pair of this computer, or makes it. A host uses it to
// recognize a person who returns.
func Identity(dir string) (noise.DHKey, error) {
	path := filepath.Join(dir, "identity")
	if b, err := os.ReadFile(path); err == nil {
		k, err := hex.DecodeString(string(b))
		if err != nil || len(k) != 32 {
			return noise.DHKey{}, errors.New("the file " + path + " is damaged. Delete it to make a new identity")
		}
		pub, err := curve25519.X25519(k, curve25519.Basepoint)
		return noise.DHKey{Private: k, Public: pub}, err
	}
	k, err := NewKeypair()
	if err != nil {
		return k, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return k, err
	}
	return k, os.WriteFile(path, []byte(hex.EncodeToString(k.Private)), 0o600)
}

// PersonID is a short name for a public key.
func PersonID(pub []byte) string {
	s := sha256.Sum256(append([]byte("devroom person "), pub...))
	return hex.EncodeToString(s[:8])
}

// Password is an Argon2id hash. The zero value means that there is no password.
type Password struct{ salt, hash []byte }

func derive(s string, salt []byte) []byte { return argon2.IDKey([]byte(s), salt, 2, 19<<10, 1, 32) }

func NewPassword(s string) Password {
	if s == "" {
		return Password{}
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	return Password{salt, derive(s, salt)}
}

func (p Password) Set() bool { return p.hash != nil }

func (p Password) Check(s string) bool {
	return !p.Set() || subtle.ConstantTimeCompare(derive(s, p.salt), p.hash) == 1
}
