// Package secure makes invites and the encrypted channel between two helpers.
package secure

import (
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"

	"github.com/flynn/noise"
)

var suite = noise.NewCipherSuite(noise.DH25519, noise.CipherAESGCM, noise.HashSHA256)

// Invite is all that a teammate needs to join. HostKey and Secret go in the
// URL fragment, so a browser does not send them to a server.
type Invite struct {
	Base    string // address of the relay, such as https://relay.example
	Room    string
	HostKey []byte
	Secret  []byte
}

func NewKeypair() (noise.DHKey, error) { return suite.GenerateKeypair(rand.Reader) }

func NewSecret() []byte {
	b := make([]byte, 32)
	rand.Read(b) // crypto/rand.Read does not return an error since Go 1.24.
	return b
}

// Token is a random text for a private link.
func Token() string { return hex.EncodeToString(NewSecret()) }

// RoomID is the hash of a token that only the host has. The relay can then
// check that a connection owns the room, without an account or a database.
func RoomID(hostToken string) string {
	s := sha256.Sum256([]byte("devroom room " + hostToken))
	return hex.EncodeToString(s[:16])
}

// JoinToken lets a teammate through the relay. It is derived one way, so the
// relay cannot find the secret from it.
func (i Invite) JoinToken() string {
	b, err := hkdf.Key(sha256.New, i.Secret, []byte(i.Room), "devroom relay join", 32)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func (i Invite) String() string {
	return strings.TrimRight(i.Base, "/") + "/j/" + i.Room + "#" +
		base64.RawURLEncoding.EncodeToString(append(append([]byte{}, i.HostKey...), i.Secret...))
}

func ParseInvite(s string) (Invite, error) {
	bad := errors.New("this is not a complete Devroom invite. Copy the full link, with the part after #")
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return Invite{}, bad
	}
	base, room, ok := strings.Cut(u.Path, "/j/")
	id, err := hex.DecodeString(room)
	key, err2 := base64.RawURLEncoding.DecodeString(u.Fragment)
	if !ok || err != nil || err2 != nil || len(id) != 16 || len(key) != 64 {
		return Invite{}, bad
	}
	return Invite{Base: u.Scheme + "://" + u.Host + base, Room: room, HostKey: key[:32], Secret: key[32:]}, nil
}
