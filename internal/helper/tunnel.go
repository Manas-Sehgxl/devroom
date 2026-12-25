package helper

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var tunnelName = regexp.MustCompile(`https://[a-z0-9-]+\.trycloudflare\.com`)

// Tunnel gives the built-in relay a public address with a free Cloudflare quick
// tunnel. It ends with ctx. Cloudflare sees only sealed frames, like each relay.
func (h *Helper) Tunnel(ctx context.Context) error {
	h.mu.Lock()
	if h.Host == nil || h.RelayPort == 0 {
		h.mu.Unlock()
		return errors.New("this room already uses another relay")
	}
	if h.public != "" {
		h.mu.Unlock()
		return nil
	}
	h.public = "starting"
	h.mu.Unlock()
	h.win.changed()
	address, err := h.startTunnel(ctx)
	h.mu.Lock()
	h.public = address
	if err == nil {
		inv := h.Host.Invite
		inv.Base = address
		h.Invite = inv.String()
	}
	h.mu.Unlock()
	h.win.changed()
	return err
}

func (h *Helper) startTunnel(ctx context.Context) (string, error) {
	path, err := exec.LookPath("cloudflared")
	if err != nil {
		return "", errors.New("install cloudflared first: https://github.com/cloudflare/cloudflared/releases. Or start Devroom with -public and your own tunnel")
	}
	c := exec.CommandContext(ctx, path, "tunnel", "--no-autoupdate", "--url", fmt.Sprintf("http://127.0.0.1:%d", h.RelayPort))
	out, err := c.StderrPipe()
	if err != nil {
		return "", err
	}
	if err := c.Start(); err != nil {
		return "", err
	}
	found := make(chan string, 1)
	go func() {
		for s := bufio.NewScanner(out); s.Scan(); {
			if u := tunnelName.FindString(s.Text()); u != "" && !strings.Contains(u, "//api.") {
				select {
				case found <- u:
				default:
				}
			}
		}
		io.Copy(io.Discard, out)
		c.Wait()
		close(found)
		if ctx.Err() == nil {
			h.mu.Lock()
			had := h.public != "" && h.public != "starting"
			h.public, h.Invite = "", h.Host.Invite.String()
			h.mu.Unlock()
			if had {
				h.win.toast("The public address stopped. Make a new link in Invite.", true)
			}
			h.win.changed()
		}
	}()
	var address string
	select {
	case address = <-found:
	case <-time.After(30 * time.Second):
	}
	if address == "" {
		c.Process.Kill()
		return "", errors.New("cloudflared gave no public address. Check the internet connection")
	}
	// The name needs some seconds. Do not look it up with the normal resolver before
	// it exists, because many resolvers remember "not found" for a minute.
	for range 40 {
		if known(ctx, strings.TrimPrefix(address, "https://")) {
			break
		}
		sleep(ctx, 500*time.Millisecond)
	}
	return address, nil
}

// known asks the DNS service of Cloudflare if a name exists.
func known(ctx context.Context, name string) bool {
	ctx, stop := context.WithTimeout(ctx, 5*time.Second)
	defer stop()
	q, err := http.NewRequestWithContext(ctx, "GET", "https://1.1.1.1/dns-query?type=A&name="+name, nil)
	if err != nil {
		return false
	}
	q.Header.Set("Accept", "application/dns-json")
	res, err := http.DefaultClient.Do(q)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	var out struct {
		Answer []any `json:"Answer"`
	}
	return json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&out) == nil && len(out.Answer) > 0
}
