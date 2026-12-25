// Command devroom opens an encrypted room for people who build together.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"os/user"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/Manas-Sehgxl/devroom/internal/protocol"
	"github.com/Manas-Sehgxl/devroom/internal/relay"
	"github.com/Manas-Sehgxl/devroom/internal/room"
	"github.com/Manas-Sehgxl/devroom/internal/sarvam"
	"github.com/Manas-Sehgxl/devroom/internal/secure"
)

const usage = `Devroom: an encrypted room for people who build together.

  devroom [flags]                 open a room and get an invite link
  devroom join [flags] <invite>   join a room
  devroom relay [flags]           run only the relay

Use "devroom <command> -h" to see the flags. In a room, type a message and
press Enter. /people shows who is here. /quit leaves.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	args, cmd := os.Args[1:], "host"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "host":
		err = host(ctx, args)
	case "join":
		err = join(ctx, args)
	case "relay":
		err = runRelay(ctx, args)
	case "help":
		fmt.Print(usage)
	default:
		err = fmt.Errorf("unknown command %q\n\n%s", cmd, usage)
	}
	if err != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, "devroom:", err)
		os.Exit(1)
	}
}

func personFlags(f *flag.FlagSet) func() (protocol.Person, error) {
	def := "guest"
	if u, err := user.Current(); err == nil {
		def = u.Username
	}
	name := f.String("name", def, "the name that others see")
	lang := f.String("lang", "en", "your language: en, hi, bn, ta, te, mr, gu, kn, ml, pa or od")
	return func() (protocol.Person, error) {
		p := protocol.Person{Name: *name, Lang: strings.ToLower(*lang)}
		for code, full := range protocol.Languages {
			if strings.EqualFold(full, *lang) {
				p.Lang = code
			}
		}
		return p, p.Validate()
	}
}

func serveRelay(addr string) (net.Listener, *http.Server, error) {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/r/", relay.New())
	mux.HandleFunc("/j/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "This is a Devroom invite. Copy the full link from the address bar, then run:\n\n  devroom join '<link>'")
	})
	s := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go s.Serve(l)
	return l, s, nil
}

func runRelay(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("relay", flag.ExitOnError)
	addr := f.String("listen", "127.0.0.1:4100", "address to listen on")
	f.Parse(args)
	l, s, err := serveRelay(*addr)
	if err != nil {
		return err
	}
	fmt.Println("The relay listens on", l.Addr())
	<-ctx.Done()
	return s.Close()
}

func host(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("devroom", flag.ExitOnError)
	person := personFlags(f)
	addr := f.String("listen", "127.0.0.1:4100", "address of the built-in relay")
	public := f.String("public", "", "public address of the built-in relay, such as your tunnel URL")
	remote := f.String("relay", "", "use this relay, not the built-in one")
	f.Usage = func() { fmt.Fprint(f.Output(), usage, "\nFlags:\n"); f.PrintDefaults() }
	f.Parse(args)
	me, err := person()
	if err != nil {
		return err
	}
	if *remote != "" && *public != "" {
		return errors.New("use -relay or -public, not both")
	}
	dial := *remote
	if dial == "" {
		l, s, err := serveRelay(*addr)
		if err != nil {
			return err
		}
		defer s.Close()
		dial = fmt.Sprintf("http://127.0.0.1:%d", l.Addr().(*net.TCPAddr).Port)
	}
	key, err := secure.NewKeypair()
	if err != nil {
		return err
	}
	token := fmt.Sprintf("%x", secure.NewSecret())
	inv := secure.Invite{Base: dial, Room: secure.RoomID(token), HostKey: key.Public, Secret: secure.NewSecret()}
	shown := inv
	if *public != "" {
		shown.Base = *public
	}
	if _, err := secure.ParseInvite(shown.String()); err != nil {
		return errors.New("the relay address must start with http:// or https://")
	}
	r := room.New()
	m, err := r.Enter(me)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ended := make(chan error, 1)
	ready := make(chan struct{})
	go func() {
		ended <- relay.Host(ctx, inv, token, func() { close(ready) }, func(ctx context.Context, p secure.Pipe) {
			r.Serve(ctx, p, inv.Room, key, inv.Secret)
		})
	}()
	select {
	case err := <-ended:
		return fmt.Errorf("cannot open the room: %w", err)
	case <-ready:
	}
	fmt.Printf("\n  The room is open. Send this link only to people that you trust:\n\n  devroom join '%s'\n\n", shown)
	if *public == "" && *remote == "" {
		fmt.Print("  This link works only on this computer. For other computers, use -public or -relay.\n\n")
	}
	return talk(ctx, me, m.In, ended, m.Say)
}

func join(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("join", flag.ExitOnError)
	person := personFlags(f)
	f.Parse(args)
	if f.NArg() != 1 {
		return errors.New("give one invite link, after the flags, in quotes")
	}
	inv, err := secure.ParseInvite(f.Arg(0))
	if err != nil {
		return err
	}
	me, err := person()
	if err != nil {
		return err
	}
	first, stop := context.WithTimeout(ctx, 20*time.Second)
	defer stop()
	p, err := relay.Join(first, inv)
	if err != nil {
		return fmt.Errorf("cannot join: %w", err)
	}
	g, err := room.Join(ctx, p, inv, me)
	if err != nil {
		return fmt.Errorf("cannot join: %w", err)
	}
	return talk(ctx, me, g.In, nil, func(s string) error { return g.Say(ctx, s) })
}

// printable removes control characters from text that did not come through the room's checks.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

func talk(ctx context.Context, me protocol.Person, in <-chan protocol.Message, ended <-chan error, say func(string) error) error {
	api := sarvam.Load()
	if api == nil {
		fmt.Println("  No Sarvam key found, so messages stay in their original language.")
	}
	lines := make(chan string)
	go func() {
		defer close(lines)
		for s := bufio.NewScanner(os.Stdin); s.Scan(); {
			lines <- strings.TrimSpace(s.Text())
		}
	}()
	incoming := make(chan protocol.Message)
	go func() { // A slow translation must not block typing.
		defer close(incoming)
		for m := range in {
			if m.Type == protocol.Chat {
				show(ctx, api, me, m)
			}
			incoming <- m
		}
	}()
	var people []protocol.Person
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-ended:
			return fmt.Errorf("the room closed: %w", err)
		case m, ok := <-incoming:
			if !ok {
				return errors.New("the room closed, or the connection ended")
			}
			if m.Type == protocol.People {
				people = m.People
				showPeople(people)
			}
		case s, ok := <-lines:
			switch {
			case !ok || s == "/quit":
				return nil
			case s == "":
			case s == "/people":
				showPeople(people)
			case strings.HasPrefix(s, "/"):
				fmt.Println("  Unknown command. Use /people or /quit.")
			default:
				if err := say(s); err != nil {
					fmt.Println("  Not sent:", err)
				}
			}
		}
	}
}

func showPeople(all []protocol.Person) {
	var s []string
	for _, p := range all {
		s = append(s, p.Name+" ("+protocol.Languages[p.Lang]+")")
	}
	fmt.Println("  In the room:", strings.Join(s, ", "))
}

func show(ctx context.Context, api *sarvam.Client, me protocol.Person, m protocol.Message) {
	if m.From == nil {
		return
	}
	if api != nil && m.From.Lang != me.Lang {
		t, err := api.Translate(ctx, m.Text, m.From.Lang, me.Lang, protocol.Languages)
		if t = printable(t); err == nil && t != m.Text {
			fmt.Printf("%s: %s\n    original: %s\n", m.From.Name, t, m.Text)
			return
		}
		if err != nil {
			fmt.Printf("%s: %s\n    not translated: %v\n", m.From.Name, m.Text, err)
			return
		}
	}
	fmt.Printf("%s: %s\n", m.From.Name, m.Text)
}
