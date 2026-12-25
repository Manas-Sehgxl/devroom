// Package relay forwards sealed frames between a host and its teammates.
// It keeps no data on disk and has no key that opens a frame.
package relay

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/Manas-Sehgxl/devroom/internal/secure"
)

const (
	maxFrame = 64 << 10
	maxPeers = 50
	maxRooms = 10000

	kindOpen, kindData, kindClose = 1, 2, 3
)

type Relay struct {
	mu    sync.Mutex
	rooms map[string]*session
	tap   func([]byte)
}

type session struct {
	host  *conn
	join  [32]byte // hash of the join token
	next  uint64
	peers map[uint64]*conn
}

type conn struct {
	out  chan []byte
	stop context.CancelFunc
}

func (c *conn) push(b []byte) {
	select {
	case c.out <- b:
	default:
		c.stop() // Too slow. Frames must not get lost, so close the connection.
	}
}

// Tap records all that the relay receives. Tests use it to prove that the relay
// cannot read the content. Call it before people connect.
func (r *Relay) Tap(f func([]byte)) { r.mu.Lock(); r.tap = f; r.mu.Unlock() }

func New() *Relay { return &Relay{rooms: map[string]*session{}} }

func frame(kind byte, id uint64, b []byte) []byte {
	return append(binary.BigEndian.AppendUint64([]byte{kind}, id), b...)
}

func (r *Relay) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	id, ok := strings.CutPrefix(q.URL.Path, "/r/")
	token, _ := strings.CutPrefix(q.Header.Get("Authorization"), "Bearer ")
	if !ok || len(id) != 32 || token == "" {
		http.NotFound(w, q)
		return
	}
	isHost := subtle.ConstantTimeCompare([]byte(secure.RoomID(token)), []byte(id)) == 1
	ctx, stop := context.WithCancel(q.Context())
	defer stop()
	r.mu.Lock()
	tap := r.tap
	r.mu.Unlock()
	c := &conn{out: make(chan []byte, 512), stop: stop}

	r.mu.Lock()
	rm, peer := r.rooms[id], uint64(0)
	status, msg := 0, ""
	switch {
	case isHost && rm != nil:
		status, msg = http.StatusConflict, "this room is already open"
	case isHost && len(r.rooms) >= maxRooms:
		status, msg = http.StatusServiceUnavailable, "this relay is full"
	case isHost:
		rm = &session{host: c, peers: map[uint64]*conn{}, join: sha256.Sum256([]byte(q.Header.Get("X-Devroom-Join")))}
		r.rooms[id] = rm
	case rm == nil:
		status, msg = http.StatusNotFound, "the host is not online"
	default:
		if h := sha256.Sum256([]byte(token)); subtle.ConstantTimeCompare(h[:], rm.join[:]) != 1 {
			status, msg = http.StatusForbidden, "the invite is not valid"
		} else if len(rm.peers) >= maxPeers {
			status, msg = http.StatusServiceUnavailable, "this room is full"
		} else {
			rm.next++
			peer = rm.next
			rm.peers[peer] = c
			rm.host.push(frame(kindOpen, peer, nil))
		}
	}
	r.mu.Unlock()
	if status != 0 {
		http.Error(w, msg, status)
		return
	}
	defer func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if isHost {
			delete(r.rooms, id)
			for _, p := range rm.peers {
				p.stop()
			}
			return
		}
		delete(rm.peers, peer)
		rm.host.push(frame(kindClose, peer, nil))
	}()
	ws, err := websocket.Accept(w, q, nil)
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ws.SetReadLimit(maxFrame + 9)
	go func() { defer stop(); write(ctx, ws, c.out) }()
	for {
		_, b, err := ws.Read(ctx)
		if err != nil {
			return
		}
		if tap != nil {
			tap(b)
		}
		if !isHost {
			rm.host.push(frame(kindData, peer, b))
			continue
		}
		if len(b) < 9 {
			return
		}
		r.mu.Lock()
		p := rm.peers[binary.BigEndian.Uint64(b[1:9])]
		r.mu.Unlock()
		if p != nil && b[0] == kindData {
			p.push(b[9:])
		} else if p != nil && b[0] == kindClose {
			p.stop()
		}
	}
}

func write(ctx context.Context, ws *websocket.Conn, out <-chan []byte) {
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	for {
		var err error
		select {
		case <-ctx.Done():
			return
		case b := <-out:
			err = ws.Write(ctx, websocket.MessageBinary, b)
		case <-ping.C:
			err = ws.Ping(ctx)
		}
		if err != nil {
			return
		}
	}
}

func dial(ctx context.Context, base, room string, h http.Header) (*websocket.Conn, error) {
	ws, res, err := websocket.Dial(ctx, strings.TrimRight(base, "/")+"/r/"+room, &websocket.DialOptions{HTTPHeader: h})
	if err != nil {
		if res != nil {
			b := make([]byte, 200)
			n, _ := res.Body.Read(b)
			if s := strings.TrimSpace(string(b[:n])); s != "" {
				return nil, errors.New(s)
			}
		}
		return nil, err
	}
	ws.SetReadLimit(maxFrame + 9)
	return ws, nil
}

type wsPipe struct{ ws *websocket.Conn }

func (p wsPipe) Send(ctx context.Context, b []byte) error {
	return p.ws.Write(ctx, websocket.MessageBinary, b)
}
func (p wsPipe) Recv(ctx context.Context) ([]byte, error) {
	_, b, err := p.ws.Read(ctx)
	return b, err
}

func (p wsPipe) Close() { p.ws.CloseNow() }

// Join connects a teammate to the relay.
func Join(ctx context.Context, inv secure.Invite) (secure.Pipe, error) {
	ws, err := dial(ctx, inv.Base, inv.Room, http.Header{"Authorization": {"Bearer " + inv.JoinToken()}})
	if err != nil {
		return nil, err
	}
	return wsPipe{ws}, nil
}

type hostPipe struct {
	ws *websocket.Conn
	id uint64
	in chan []byte
}

func (p *hostPipe) Send(ctx context.Context, b []byte) error {
	return p.ws.Write(ctx, websocket.MessageBinary, frame(kindData, p.id, b))
}

func (p *hostPipe) Recv(ctx context.Context) ([]byte, error) {
	select {
	case b, ok := <-p.in:
		if !ok {
			return nil, errors.New("the teammate left")
		}
		return b, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Close tells the relay to disconnect this teammate.
func (p *hostPipe) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	p.ws.Write(ctx, websocket.MessageBinary, frame(kindClose, p.id, nil))
}

// Host opens the room and calls onPeer for each teammate. It returns when the connection ends.
func Host(ctx context.Context, inv secure.Invite, hostToken string, ready func(), onPeer func(context.Context, secure.Pipe)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ws, err := dial(ctx, inv.Base, inv.Room, http.Header{"Authorization": {"Bearer " + hostToken}, "X-Devroom-Join": {inv.JoinToken()}})
	if err != nil {
		return err
	}
	defer ws.CloseNow()
	ready()
	peers := map[uint64]*hostPipe{}
	for {
		_, b, err := ws.Read(ctx)
		if err != nil {
			return err
		}
		if len(b) < 9 {
			return errors.New("the relay sent a bad frame")
		}
		id := binary.BigEndian.Uint64(b[1:9])
		p := peers[id]
		switch {
		case b[0] == kindOpen && p == nil:
			p = &hostPipe{ws, id, make(chan []byte, 512)}
			peers[id] = p
			go func() {
				defer p.Close()
				onPeer(ctx, p)
			}()
		case b[0] == kindData && p != nil:
			select {
			case p.in <- b[9:]:
			default: // Too slow. End this teammate only.
				close(p.in)
				delete(peers, id)
			}
		case b[0] == kindClose && p != nil:
			close(p.in)
			delete(peers, id)
		}
	}
}
