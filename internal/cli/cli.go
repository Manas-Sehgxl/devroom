// Package cli has the commands of Devroom.
package cli

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/Manas-Sehgxl/devroom/internal/config"
	"github.com/Manas-Sehgxl/devroom/internal/detect"
	"github.com/Manas-Sehgxl/devroom/internal/helper"
	"github.com/Manas-Sehgxl/devroom/internal/link"
	p "github.com/Manas-Sehgxl/devroom/internal/protocol"
	"github.com/Manas-Sehgxl/devroom/internal/relay"
	"github.com/Manas-Sehgxl/devroom/internal/room"
	"github.com/Manas-Sehgxl/devroom/internal/sarvam"
	"github.com/Manas-Sehgxl/devroom/internal/secure"
)

const usage = `Devroom: a shared room on top of the web app that your team builds.

  devroom                  open a room for the project in this folder
  devroom join <invite>    join a room
  devroom home             show the start screen: open a project or join a room
  devroom status           show the rooms that are open on this computer
  devroom restore          put back a file from before a change
  devroom agent add <name> connect your own Claude Code, Codex or Cursor
  devroom stop             close the rooms that are open on this computer
  devroom config           show or change your settings
  devroom key              add or replace your Sarvam API key
  devroom relay            run only the relay, for example on a server
  devroom version          show the version

Use "devroom <command> -h" to see the flags.
`

func Main(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if (len(args) == 0 || args[0] == "home" && len(args) == 1) && doubleClicked() {
		if err := hide("home", "-background"); err == nil {
			return 0
		}
	}
	cmd := "open"
	if len(args) > 0 && (!strings.HasPrefix(args[0], "-") || strings.HasSuffix(args[0], "-version")) {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "open":
		err = open(ctx, args)
	case "join":
		err = join(ctx, args)
	case "home":
		err = home(ctx, args)
	case "version", "-version", "--version":
		fmt.Println("devroom", config.Version())
	case "status":
		status()
	case "restore":
		err = restore(args)
	case "agent":
		err = agent(ctx, args)
	case "mcp":
		err = mcp(ctx, os.Stdin, os.Stdout)
	case "stop":
		err = stopAll()
	case "config":
		err = settings(args)
	case "key":
		err = key(ctx)
	case "relay":
		err = runRelay(ctx, args)
	case "help":
		fmt.Print(usage)
	default:
		err = fmt.Errorf("unknown command %q\n\n%s", cmd, usage)
	}
	if err != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, "devroom:", err)
		return 1
	}
	return 0
}

type common struct {
	dir, app, name, lang, password string
	port                           int
	noOpen                         bool
	set                            config.Settings
}

func flags(f *flag.FlagSet) *common {
	c := &common{}
	c.set, _ = config.Load()
	who := c.set.Name
	if who == "" {
		who = "guest"
		if u, err := user.Current(); err == nil {
			who = cmp.Or(strings.TrimSpace(u.Name), u.Username)
		}
	}
	f.StringVar(&c.dir, "dir", ".", "the project folder")
	f.StringVar(&c.app, "app", "", "address of your dev server. Devroom finds it if you leave this out")
	f.StringVar(&c.name, "name", who, "the name that others see")
	f.StringVar(&c.lang, "lang", cmp.Or(c.set.Lang, "en"), "your language: en, hi, bn, ta, te, mr, gu, kn, ml, pa or od")
	f.StringVar(&c.password, "password", "", "password of the room. Use - to type it")
	f.IntVar(&c.port, "port", 4100, "port of the Devroom window")
	f.BoolVar(&c.noOpen, "no-open", false, "do not open the browser")
	return c
}

func (c *common) options() (o helper.Options, err error) {
	o.Me = p.Person{Name: p.Tidy(c.name, 40), Lang: strings.ToLower(c.lang)}
	for code, full := range p.Languages {
		if strings.EqualFold(full, c.lang) {
			o.Me.Lang = code
		}
	}
	if err := o.Me.Validate(); err != nil {
		return o, err
	}
	if c.password == "-" {
		if c.password, err = ask("Password of the room: "); err != nil {
			return o, err
		}
	}
	dir, err := filepath.Abs(c.dir)
	if err == nil {
		dir, err = filepath.EvalSymlinks(dir)
	}
	if err != nil {
		return o, errors.New("cannot find the folder " + c.dir)
	}
	o.Project, o.HasProject = detect.Find(dir)
	if c.app != "" {
		u, err := url.Parse(c.app)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return o, errors.New("-app must be an address such as http://localhost:3000")
		}
		o.App, o.Project.Static = u.Scheme+"://"+u.Host, false
	}
	o.Sarvam, o.Model, o.Speak = sarvam.Load(), c.set.Model, c.set.Speak
	return o, nil
}

func ask(text string) (string, error) {
	fmt.Print(text)
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		s := bufio.NewScanner(os.Stdin)
		s.Scan()
		return s.Text(), s.Err()
	}
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	return string(b), err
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
		w.Header().Set("Referrer-Policy", "no-referrer")
		fmt.Fprintln(w, "This is a Devroom invite. Copy the full link from the address bar, then run this in your copy of the project:\n\n  devroom join '<link>'")
	})
	s := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go s.Serve(l)
	return l, s, nil
}

func runRelay(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("devroom relay", flag.ExitOnError)
	addr := f.String("listen", "127.0.0.1:4000", "address to listen on")
	f.Parse(args)
	l, s, err := serveRelay(*addr)
	if err != nil {
		return err
	}
	fmt.Println("The relay listens on", l.Addr())
	<-ctx.Done()
	return s.Close()
}

func open(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("devroom", flag.ExitOnError)
	c := flags(f)
	listen := f.String("listen", "127.0.0.1:0", "address of the built-in relay")
	public := f.String("public", "", "public address of the built-in relay, such as your tunnel")
	tunnel := f.Bool("tunnel", false, "make an invite for other computers with cloudflared")
	remote := f.String("relay", c.set.Relay, "use this relay, not the built-in one")
	role := f.String("role", cmp.Or(c.set.Role, p.Comment), "what a new person can do: view, comment or edit")
	f.Usage = func() { fmt.Fprint(f.Output(), usage, "\nFlags:\n"); f.PrintDefaults() }
	f.Parse(args)
	if f.NArg() > 0 {
		return fmt.Errorf("unknown argument %q", f.Arg(0))
	}
	o, err := c.options()
	if err != nil {
		return err
	}
	if !o.HasProject && o.App == "" && c.dir == "." {
		fmt.Println("This folder has no web project, so here is the start screen.")
		var a []string
		if c.noOpen {
			a = append(a, "-no-open")
		}
		return home(ctx, append(a, "-port", fmt.Sprint(c.port)))
	}
	if !o.HasProject && o.App == "" {
		return errors.New("this folder has no web project. Go to your project folder, or use -dir")
	}
	for _, e := range helper.Running() {
		if e.Dir == o.Project.Dir && e.Host {
			fmt.Println("This project already has an open room:\n\n  " + e.URL)
			browse(e.URL, c.noOpen)
			return nil
		}
	}
	if !p.Can(*role, p.View) || *role == p.Host {
		return errors.New("-role must be view, comment or edit")
	}
	if *public != "" || *tunnel {
		*remote = ""
	}
	base := *remote
	if base == "" {
		l, s, err := serveRelay(*listen)
		if err != nil {
			return err
		}
		defer s.Close()
		port := l.Addr().(*net.TCPAddr).Port
		base = fmt.Sprintf("http://127.0.0.1:%d", port)
		if *public == "" {
			o.RelayPort = port
		}
	}
	key, err := secure.Identity(config.Dir())
	if err != nil {
		return err
	}
	token := secure.Token()
	inv := secure.Invite{Base: base, Room: secure.RoomID(token), HostKey: key.Public, Secret: secure.NewSecret()}
	shown := inv
	shown.Base = cmp.Or(*public, base)
	if _, err := secure.ParseInvite(shown.String()); err != nil {
		return errors.New("a relay address must start with http:// or https://")
	}
	threads, err := helper.LoadThreads(o.Project.Dir)
	if err != nil {
		return fmt.Errorf("cannot read the saved comments: %w", err)
	}
	r := room.New(o.Project.Name, *role, threads)
	o.Host = &link.Host{Room: r, Key: key, Invite: inv, Token: token}
	o.Host.SetPassword(c.password)
	o.Invite = shown.String()
	h := helper.New(o)
	h.SendCode, o.Host.OnCode = o.Host.SendCode, h.OnCode
	if err := h.Listen(ctx, c.port); err != nil {
		return err
	}
	done := make(chan error, 1)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	h.Quit = cancel
	h.Start(ctx)
	if err := h.UseHostRoom(r); err != nil {
		return err
	}
	out, hangUp := context.WithCancel(context.Background()) // Ends after the goodbye.
	defer hangUp()
	go o.Host.Run(out, h.Online)
	if *tunnel {
		fmt.Println("Getting a public address…")
		if err := h.Tunnel(ctx); err != nil {
			return err
		}
	}
	fmt.Printf("\n  %s is open in Devroom.\n\n  Window   %s\n  Invite   devroom join '%s'\n\n", o.Project.Name, h.URL(), h.InviteLink())
	if *public == "" && *remote == "" && !*tunnel {
		fmt.Print("  The invite works only on this computer. For other computers, click Invite in the window, or use -tunnel.\n")
	}
	if o.Sarvam == nil {
		fmt.Print("  There is no Sarvam key. Run \"devroom key\" to get clear tasks, translation and the Sarvam agent.\n")
	}
	fmt.Print("  Press Ctrl+C to close the room.\n\n")
	browse(h.URL(), c.noOpen)
	go func() { done <- h.Wait() }()
	err = <-done
	r.Close()
	h.Save()
	time.Sleep(400 * time.Millisecond) // The people in the room get the last message.
	return err
}

func join(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("devroom join", flag.ExitOnError)
	c := flags(f)
	f.Parse(args)
	invite := f.Arg(0)
	if f.NArg() > 1 { // Flags can also come after the link.
		f.Parse(f.Args()[1:])
		if f.NArg() > 0 {
			return errors.New("give only one invite link")
		}
	}
	inv, err := secure.ParseInvite(invite)
	if err != nil {
		return err
	}
	o, err := c.options()
	if err != nil {
		return err
	}
	if list, err := os.ReadDir(o.Project.Dir); err == nil && len(list) == 0 {
		o.HasProject, o.Empty = true, true // The project can come from the room.
	}
	key, err := secure.Identity(config.Dir())
	if err != nil {
		return err
	}
	h := helper.New(o)
	if err := h.Listen(ctx, c.port); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	h.Quit = cancel
	g := &link.Guest{Invite: inv, Key: key, Me: o.Me, Password: c.password, OnEvent: h.OnEvent, OnCode: func(b []byte) { h.OnCode("", b) }, Online: h.Online}
	h.Room, h.SendCode = g, func(_ string, b []byte) error { return g.SendCode(b) }
	h.Start(ctx)
	fmt.Printf("\n  Window   %s\n\n  Press Ctrl+C to leave the room.\n\n", h.URL())
	browse(h.URL(), c.noOpen)
	err = g.Run(ctx)
	if ctx.Err() != nil {
		return nil // The person left.
	} else {
		h.Ended(err.Error())
		time.Sleep(500 * time.Millisecond)
	}
	return err
}

// home shows the start screen, for people who do not start in a project folder.
func home(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("devroom home", flag.ExitOnError)
	port := f.Int("port", 4100, "port of the Devroom window")
	noOpen := f.Bool("no-open", false, "do not open the browser")
	f.Bool("background", false, "Devroom uses this when it starts without a terminal")
	f.Parse(args)
	h := helper.New(helper.Options{Home: true})
	if err := h.Listen(ctx, *port); err != nil {
		return err
	}
	fmt.Printf("\n  Window   %s\n\n", h.URL())
	browse(h.URL(), *noOpen)
	h.RunHome(ctx)
	return nil
}

func browse(u string, no bool) {
	if no {
		return
	}
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", u)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	default:
		if c = appWindow(u); c == nil {
			c = exec.Command("xdg-open", u)
		}
	}
	if c.Start() == nil {
		go c.Wait()
	}
}

// appWindow opens the room in its own window, without tabs, if the default
// browser on Linux can do that. If not, it returns nil.
func appWindow(u string) *exec.Cmd {
	b, _ := exec.Command("xdg-settings", "get", "default-web-browser").Output()
	name, ok := strings.CutSuffix(strings.TrimSpace(string(b)), ".desktop")
	if !ok || !slices.Contains([]string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "brave-browser", "microsoft-edge"}, name) {
		return nil
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return nil
	}
	return exec.Command(path, "--app="+u)
}

func status() {
	all := helper.Running()
	if len(all) == 0 {
		fmt.Println("No room is open on this computer.")
	}
	for _, e := range all {
		kind := "joined"
		if e.Host {
			kind = "host"
		}
		fmt.Printf("%s (%s)\n  People %d, agents %d, tasks that wait %d\n  Window %s\n", e.Name, kind, e.People, e.Agents, e.Waiting, e.URL)
		if e.Invite != "" {
			fmt.Printf("  Invite devroom join '%s'\n", e.Invite)
		}
	}
}

func stopAll() error {
	all := helper.Running()
	if len(all) == 0 {
		fmt.Println("No room is open on this computer.")
	}
	for _, e := range all {
		if err := helper.Close(e); err != nil {
			return fmt.Errorf("cannot close %s: %w", e.Name, err)
		}
		fmt.Println("Closed", e.Name)
	}
	return nil
}

func settings(args []string) error {
	s, err := config.Load()
	if err != nil {
		return err
	}
	all := map[string]*string{"name": &s.Name, "lang": &s.Lang, "role": &s.Role, "relay": &s.Relay, "model": &s.Model}
	order := []string{"name", "lang", "role", "relay", "model"}
	switch len(args) {
	case 0:
		for _, k := range order {
			fmt.Printf("%-6s %s\n", k, cmp.Or(*all[k], "(default)"))
		}
		fmt.Println("\nChange one with: devroom config <name> <value>")
		return nil
	case 2:
	default:
		return errors.New("use: devroom config <name> <value>")
	}
	to, v := all[args[0]], args[1]
	switch {
	case to == nil:
		return errors.New("unknown setting. Use one of: " + strings.Join(order, ", "))
	case args[0] == "lang" && v != "" && p.Languages[v] == "":
		return errors.New("use a language code: en, hi, bn, ta, te, mr, gu, kn, ml, pa or od")
	case args[0] == "role" && v != "" && (!p.Can(v, p.View) || v == p.Host):
		return errors.New("role must be view, comment or edit")
	}
	*to = v
	return s.Save()
}
