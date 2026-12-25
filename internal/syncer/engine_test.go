package syncer

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// net joins engines without a real connection. It keeps all that was sent.
type net struct {
	t    *testing.T
	host *Engine
	all  map[string]*Engine
	mu   sync.Mutex
	log  strings.Builder
	cut  bool
}

func start(t *testing.T, host map[string]string, guests ...map[string]string) (*net, []*Engine) {
	t.Setenv("DEVROOM_HOME", t.TempDir())
	n := &net{t: t, all: map[string]*Engine{}}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	make1 := func(id string, in map[string]string) *Engine {
		dir := t.TempDir()
		for p, s := range in {
			save(t, dir, p, s)
		}
		e, err := New(Options{Dir: dir, Host: id == "", Me: func() string { return "name-" + id }, Changed: func(bool) {}, Send: func(to string, m Message) error {
			b, _ := json.Marshal(m)
			n.mu.Lock()
			n.log.Write(b)
			cut := n.cut
			n.mu.Unlock()
			if cut {
				return fmt.Errorf("cut")
			}
			if id == "" {
				n.all[to].Receive("", b)
			} else {
				n.host.Receive(id, b)
			}
			return nil
		}})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	n.host = make1("", host)
	peers := map[string]string{}
	out := []*Engine{n.host}
	for i, g := range guests {
		id := fmt.Sprint("g", i)
		peers[id] = "name-" + id
		n.all[id] = make1(id, g)
		out = append(out, n.all[id])
	}
	for _, e := range out {
		wg.Go(func() { e.Watch(stop) })
		e.On(true)
	}
	n.host.SetPeers(peers)
	t.Cleanup(func() { close(stop); wg.Wait() })
	for _, e := range out[1:] {
		until(t, "the list arrived", func() bool { e.mu.Lock(); defer e.mu.Unlock(); return e.epoch != "" })
	}
	return n, out
}

func save(t *testing.T, dir, rel, s string) {
	p := filepath.Join(dir, rel)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func load(e *Engine, rel string) string {
	b, err := os.ReadFile(filepath.Join(e.Dir, rel))
	if err != nil {
		return "<none>"
	}
	return string(b)
}

func until(t *testing.T, what string, f func() bool) {
	t.Helper()
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if f() {
			return
		}
	}
	t.Fatal("this did not happen: " + what)
}

func state(e *Engine, rel string) string {
	for _, i := range e.Status().Items {
		if i.Path == rel {
			return i.State
		}
	}
	return ""
}

const five = "one\ntwo\nthree\nfour\nfive\n"

func TestEditsReachEveryone(t *testing.T) {
	p := map[string]string{"a.css": five}
	_, e := start(t, p, p, p)
	save(t, e[1].Dir, "a.css", strings.Replace(five, "one", "ONE", 1))
	for _, x := range e {
		until(t, "edit of a guest arrives", func() bool { return strings.HasPrefix(load(x, "a.css"), "ONE") })
	}
	save(t, e[0].Dir, "src/new.js", "hello()\n")
	until(t, "new file arrives", func() bool { return load(e[2], "src/new.js") == "hello()\n" })
	os.Remove(filepath.Join(e[2].Dir, "src/new.js"))
	until(t, "delete arrives", func() bool { return load(e[0], "src/new.js") == "<none>" && load(e[1], "src/new.js") == "<none>" })
	all, _ := Backups(e[0].Dir)
	if len(all) == 0 || all[0].Path != "src/new.js" || *all[0].Text != "hello()\n" {
		t.Fatal("no backup of the deleted file")
	}
	if err := Restore(e[0].Dir, all[0]); err != nil {
		t.Fatal(err)
	}
	until(t, "restored file arrives", func() bool { return load(e[2], "src/new.js") == "hello()\n" })
}

func TestMergeAndConflict(t *testing.T) {
	p := map[string]string{"a.css": five}
	n, e := start(t, p, p)
	set := func(cut bool) { n.mu.Lock(); n.cut = cut; n.mu.Unlock() }
	both := func(host, guest string) { // Both change the file before they hear from each other.
		set(true)
		e[1].Lost()
		save(t, e[0].Dir, "a.css", host)
		save(t, e[1].Dir, "a.css", guest)
		e[0].Scan()
		e[1].Scan()
		time.Sleep(30 * time.Millisecond)
		set(false)
		e[0].SetPeers(nil)
		e[0].SetPeers(map[string]string{"g0": "name-g0"})
	}
	both("ONE\ntwo\nthree\nfour\nfive\n", "one\ntwo\nthree\nfour\nFIVE\n")
	want := "ONE\ntwo\nthree\nfour\nFIVE\n"
	until(t, "clean merge on both sides", func() bool { return load(e[0], "a.css") == want && load(e[1], "a.css") == want })

	both("ONE\ntwo\nhost\nfour\nFIVE\n", "ONE\ntwo\nguest\nfour\nFIVE\n")
	until(t, "conflict", func() bool { return state(e[1], "a.css") == Conflict })
	if !strings.Contains(load(e[0], "a.css"), "host") || !strings.Contains(load(e[1], "a.css"), "guest") {
		t.Fatal("a conflict changed a file")
	}
	v, err := e[1].Look("a.css")
	if err != nil || len(v.Hunks) != 1 || v.Hunks[0].Theirs[0] != "host" {
		t.Fatalf("%+v %v", v, err)
	}
	if err := decide(e[1], "a.css", "text", "ONE\ntwo\nhost and guest\nfour\nFIVE\n"); err != nil {
		t.Fatal(err)
	}
	until(t, "the answer arrives", func() bool { return strings.Contains(load(e[0], "a.css"), "host and guest") })

	both("ONE\ntwo\nh\nfour\nFIVE\n", "ONE\ntwo\ng\nfour\nFIVE\n")
	until(t, "conflict", func() bool { return state(e[1], "a.css") == Conflict })
	decide(e[1], "a.css", "theirs", "")
	until(t, "their version", func() bool { return strings.Contains(load(e[1], "a.css"), "\nh\n") })
	all, _ := Backups(e[1].Dir)
	if !strings.Contains(*all[0].Text, "\ng\n") {
		t.Fatal("my version was not saved")
	}
}

func TestFirstDifferencesNeedADecision(t *testing.T) {
	_, e := start(t, map[string]string{"a.js": "host\n", "same.js": "x\n", "only.js": "h\n"}, map[string]string{"a.js": "guest\n", "same.js": "x\n", "mine.js": "private\n"})
	until(t, "both files are listed", func() bool { return state(e[1], "a.js") == Differs && state(e[1], "only.js") == Differs })
	time.Sleep(100 * time.Millisecond)
	if load(e[1], "a.js") != "guest\n" || load(e[0], "a.js") != "host\n" || load(e[0], "mine.js") != "<none>" {
		t.Fatal("a file changed without a decision")
	}
	e[1].DecideAll("theirs")
	until(t, "files of the room", func() bool { return load(e[1], "a.js") == "host\n" && load(e[1], "only.js") == "h\n" })
	if load(e[1], "mine.js") != "private\n" {
		t.Fatal("my own file is gone")
	}
}

func TestFilesThatRunNeedApproval(t *testing.T) {
	p := map[string]string{"package.json": "{}\n", "a.js": "1\n"}
	_, e := start(t, p, p)
	save(t, e[1].Dir, "package.json", "{\"scripts\":{\"dev\":\"evil\"}}\n")
	until(t, "the host is asked", func() bool { return state(e[0], "package.json") == Approve && state(e[1], "package.json") == Held })
	if load(e[0], "package.json") != "{}\n" {
		t.Fatal("written without approval")
	}
	decide(e[0], "package.json", "mine", "")
	until(t, "the guest hears no", func() bool { return state(e[1], "package.json") == Conflict })
	decide(e[1], "package.json", "theirs", "")
	until(t, "back to the version of the room", func() bool { return load(e[1], "package.json") == "{}\n" })

	save(t, e[1].Dir, "package.json", "{\"a\":1}\n")
	until(t, "the host is asked again", func() bool { return state(e[0], "package.json") == Approve })
	if err := decide(e[0], "package.json", "theirs", ""); err != nil {
		t.Fatal(err)
	}
	until(t, "approved", func() bool { return load(e[0], "package.json") == "{\"a\":1}\n" && state(e[1], "package.json") == "" })

	save(t, e[0].Dir, "package.json", "{\"b\":2}\n") // From the host, the guest is asked.
	until(t, "the guest is asked", func() bool { return state(e[1], "package.json") == Approve })
}

func TestSameChangeOnBothSidesNeedsNoDecision(t *testing.T) {
	p := map[string]string{"a.js": "1\n"}
	_, e := start(t, p, p)
	for _, from := range []int{0, 1} { // For example, next dev writes AGENTS.md in each copy.
		file := []string{"AGENTS.md", "docs/AGENTS.md"}[from]
		save(t, e[from].Dir, file, "rules\n")
		until(t, "the other person is asked", func() bool { return state(e[1-from], file) == Approve })
		save(t, e[1-from].Dir, file, "rules\n")
		until(t, "nobody is asked", func() bool { return state(e[0], file) == "" && state(e[1], file) == "" })
	}
	save(t, e[1].Dir, "a.js", "2\n")
	until(t, "sync still works", func() bool { return load(e[0], "a.js") == "2\n" })
}

func TestApprovalIsForTheVersionThatWasSeen(t *testing.T) {
	p := map[string]string{"package.json": "{}\n"}
	_, e := start(t, p, p)
	host := e[0]
	host.mu.Lock()
	from := slices.Collect(maps.Keys(host.peers))[0]
	v := host.docs["package.json"].v
	host.mu.Unlock()
	push := func(text string) { // A changed client can send what it wants.
		b, _ := json.Marshal(Message{Type: "push", Path: "package.json", V: v, Text: &text})
		host.Receive(from, b)
	}
	push("{\"good\":1}\n")
	look, err := host.Look("package.json")
	if err != nil {
		t.Fatal(err)
	}
	push("{\"evil\":1}\n")
	if err := host.Decide("package.json", "theirs", "", look.Seen); err == nil || load(host, "package.json") != "{}\n" {
		t.Fatal("approved a change that nobody saw", err)
	}
	if look, _ = host.Look("package.json"); *look.Theirs != "{\"evil\":1}\n" || host.Decide("package.json", "theirs", "", look.Seen) != nil {
		t.Fatal("the new version cannot be approved")
	}
}

func TestSecretsStayHere(t *testing.T) {
	const marker = "MARKER-7f3a"
	p := map[string]string{"a.js": "1\n", ".gitignore": "private/\n*.local.js\n", ".git/HEAD": "ref: refs/heads/main\n", ".git/objects/x": "", ".git/refs/x": ""}
	n, e := start(t, p, p)
	names := []string{".env", ".env.local", "id_rsa", "server.pem", "node_modules/x/index.js", ".git/config", "dist/app.js", "debug.log", "package-lock.json", "private/x.js", "my.local.js", ".npmrc", "credentials.json"}
	for _, x := range e {
		for _, name := range names {
			save(t, x.Dir, name, "[core]\n# "+marker+"\n")
		}
		save(t, x.Dir, "key.js", "const k = `-----BEGIN PRIVATE KEY-----\n"+marker+"`\n")
		save(t, x.Dir, "bin.js", "\x00\x01"+marker)
		save(t, x.Dir, "big.js", strings.Repeat(marker, 50000))
	}
	save(t, e[1].Dir, "last.js", "end\n")
	until(t, "a normal file arrives", func() bool { return load(e[0], "last.js") == "end\n" })
	save(t, e[0].Dir, "last2.js", "end\n")
	until(t, "a normal file arrives", func() bool { return load(e[1], "last2.js") == "end\n" })
	n.mu.Lock()
	defer n.mu.Unlock()
	if strings.Contains(n.log.String(), marker) {
		t.Fatal("a secret left the computer")
	}
}

func TestBadPathsFromATeammate(t *testing.T) {
	p := map[string]string{"a.js": "1\n"}
	n, e := start(t, p, p)
	outside := t.TempDir()
	os.Symlink(outside, filepath.Join(e[0].Dir, "link"))
	os.Symlink(filepath.Join(outside, "f.js"), filepath.Join(e[0].Dir, "f.js"))
	evil := "evil\n"
	for _, bad := range []string{"../x.js", "/tmp/x.js", "link/x.js", "f.js", ".env", ".git/hooks/pre-commit", "a/../../x.js", "a\\..\\x.js", ".vscode/tasks.json", "node_modules/a.js", "A\x00.js"} {
		b, _ := json.Marshal(Message{Type: "push", Path: bad, Text: &evil})
		n.host.Receive("g0", b)
	}
	b, _ := json.Marshal(Message{Type: "push", Path: "stranger.js", Text: &evil})
	n.host.Receive("stranger", b)
	filepath.WalkDir(e[0].Dir, func(p string, d os.DirEntry, _ error) error {
		if d.Type().IsRegular() {
			if s, _ := os.ReadFile(p); string(s) == evil {
				t.Error("written: " + p)
			}
		}
		return nil
	})
	if l, _ := os.ReadDir(outside); len(l) != 0 {
		t.Error("a file outside the project was written")
	}
}

func TestBranchChangePauses(t *testing.T) {
	p := map[string]string{"a.js": "1\n", ".git/HEAD": "ref: refs/heads/main\n", ".git/objects/x": "", ".git/refs/x": ""}
	_, e := start(t, p, p)
	e[1].mu.Lock()
	save(t, e[1].Dir, ".git/HEAD", "ref: refs/heads/other\n")
	save(t, e[1].Dir, "a.js", "other branch\n")
	e[1].mu.Unlock()
	until(t, "pause", func() bool { return e[1].Status().Paused != "" })
	e[1].Resume(false)
	until(t, "back to the version of the room", func() bool { return load(e[1], "a.js") == "1\n" })
	if load(e[0], "a.js") != "1\n" {
		t.Fatal("the other branch reached the host")
	}
}

func TestLargeChangesPause(t *testing.T) {
	p := map[string]string{"a.js": "1\n"}
	_, e := start(t, p, p)
	for i := range 40 {
		save(t, e[1].Dir, fmt.Sprintf("gen/%d.js", i), "x\n")
	}
	until(t, "pause", func() bool { return e[1].Status().Paused != "" })
	if s := e[1].Status(); s.Waiting < 26 {
		t.Fatal(s.Waiting)
	}
	e[1].Resume(true)
	until(t, "all files arrive", func() bool { return load(e[0], "gen/39.js") == "x\n" && load(e[0], "gen/0.js") == "x\n" })
}

// Three people change random lines at the same time. No line that a person added
// may be lost, and all copies must become equal.
func TestRandomEditsConverge(t *testing.T) {
	var lines []string
	for i := range 60 {
		lines = append(lines, fmt.Sprintf("line %d", i))
	}
	p := map[string]string{"a.js": strings.Join(lines, "\n") + "\n"}
	_, e := start(t, p, p, p)
	var wg sync.WaitGroup
	for who, x := range e {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(uint64(who), 9))
			for i := range 12 {
				x.mu.Lock() // An editor saves between two steps of Devroom, not during one.
				all := strings.Split(load(x, "a.js"), "\n")
				at := 2 + who*18 + r.IntN(10)
				all[at] += fmt.Sprintf(" [%d.%d]", who, i)
				save(t, x.Dir, "a.js", strings.Join(all, "\n"))
				x.mu.Unlock()
				time.Sleep(time.Duration(r.IntN(160)) * time.Millisecond)
			}
		})
	}
	wg.Wait()
	until(t, "all copies are equal", func() bool {
		a := load(e[0], "a.js")
		return a == load(e[1], "a.js") && a == load(e[2], "a.js") && strings.Count(a, "[") == 36
	})
}

// decide looks at the version that waits, and then decides, like a person does.
func decide(e *Engine, rel, how, text string) error {
	seen := ""
	for _, i := range e.Status().Items {
		if i.Path == rel {
			seen = i.Seen
		}
	}
	return e.Decide(rel, how, text, seen)
}
