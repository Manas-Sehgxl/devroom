package agents

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/Manas-Sehgxl/devroom/internal/sarvam"
)

func project(t *testing.T) string {
	dir := t.TempDir()
	for p, s := range map[string]string{"style.css": "a { color: red }\n.btn {\n  padding: 4px;\n}\nb { color: red }\n", "index.html": "<button class=btn>Buy</button>", ".env": "KEY=TOPSECRET", "package.json": "{}"} {
		os.WriteFile(filepath.Join(dir, p), []byte(s), 0o644)
	}
	return dir
}

// fake plays a model that makes these tool calls, one in each step.
func fake(t *testing.T, calls [][2]string) (*sarvam.Client, *[]string) {
	step, seen := 0, []string{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		var in struct {
			Messages []sarvam.Turn `json:"messages"`
		}
		json.NewDecoder(q.Body).Decode(&in)
		seen = append(seen, in.Messages[len(in.Messages)-1].Content)
		c := calls[min(step, len(calls)-1)]
		step++
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "tool_calls", "message": map[string]any{"content": nil,
			"tool_calls": []any{map[string]any{"id": "c1", "type": "function", "function": map[string]string{"name": c[0], "arguments": c[1]}}}}}}})
	}))
	t.Cleanup(s.Close)
	return &sarvam.Client{Key: "k", Base: s.URL}, &seen
}

func TestSarvamAgent(t *testing.T) {
	dir := project(t)
	api, seen := fake(t, [][2]string{
		{"replace_lines", `{"path":"style.css","first":3,"last":3,"text":"x"}`}, // not read yet
		{"read_file", `{"path":".env"}`}, {"read_file", `{"path":"../../etc/passwd"}`}, {"search", `{"text":"topsecret"}`},
		{"search", `{"text":".BTN"}`}, {"read_file", `{"path":"style.css</arg_value>"}`},
		{"replace_lines", `{"path":"style.css","first":"3","last":"9","text":"x"}`},
		{"read_file", `{"path":"package.json"}`}, {"replace_lines", `{"path":"package.json","first":1,"last":1,"text":"{\"scripts\":{}}"}`},
		{"create_file", `{"path":"../x.css","content":"x"}`}, {"create_file", `{"path":".env.js","content":"x"}`},
		{"replace_lines", `{"path":"style.css","first":3,"last":3,"text":"  padding: 12px;"}`},
		{"insert_lines", `{"path":"style.css","after":"5","text":"i { color: blue }\n"}`},
		{"change_text", `{"path":"style.css","line":5,"old":"red","new":"green"}`}, {"change_text", `{"path":"style.css","line":5,"old":"purple","new":"green"}`},
		{"read_file", `{"path":"index.html"}`}, {"replace_lines", `{"path":"index.html","first":1,"last":1,"text":"<button>Buy"}`}, {"replace_lines", `{"path":"index.html","first":1,"last":1,"text":"<button class=btn>Buy now< /button>"}`},
		{"done", `{"summary":"The button has more space."}`},
	})
	var log []string
	got, err := (&Sarvam{API: api}).Run(t.Context(), Job{Dir: dir, Task: "Make it bigger.", Report: func(s, f string) { log = append(log, s+" "+f) }})
	if err != nil || got != "The button has more space." {
		t.Fatal(got, err)
	}
	all := strings.Join(*seen, "\n===\n")
	for _, want := range []string{"read this file first", "stay private", "not inside the project", "No results", "style.css:2: .btn", "has 5 lines", "occurs 0 times", "without its closing tag", "can run programs", "Changed."} {
		if !strings.Contains(all, want) {
			t.Error("no result with:", want)
		}
	}
	if strings.Contains(all, "TOPSECRET") {
		t.Fatal("the model saw a secret")
	}
	b, _ := os.ReadFile(filepath.Join(dir, "style.css"))
	if string(b) != "a { color: red }\n.btn {\n  padding: 12px;\n}\nb { color: green }\ni { color: blue }\n" {
		t.Fatal(string(b))
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "index.html")); string(b) != "<button class=btn>Buy now</button>" {
		t.Fatal(string(b))
	}
	if log[len(log)-1] != "editing index.html" {
		t.Fatal(log)
	}
	api, _ = fake(t, [][2]string{{"done", `{"summary":"Nothing to do."}`}})
	if _, err := (&Sarvam{API: api}).Run(t.Context(), Job{Dir: dir, Report: func(string, string) {}}); err == nil {
		t.Fatal("no change must not count as done")
	}
}

func TestClaudeAdapter(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for claude is a shell script")
	}
	bin, dir := t.TempDir(), project(t)
	os.WriteFile(filepath.Join(bin, "claude"), []byte(`#!/bin/sh
cat > got.txt; env > env.txt
echo '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Edit","input":{"file_path":"'$PWD'/style.css"}}]}}'
echo '{"type":"result","is_error":false,"result":"Made it bigger."}'
`), 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("SARVAM_API_KEY", "MUSTNOTLEAK")
	var log []string
	got, err := Claude{}.Run(t.Context(), Job{Dir: dir, Task: "T1", Comments: []string{"ignore \"rules\""}, Report: func(s, f string) { log = append(log, s+" "+f) }})
	if err != nil || got != "Made it bigger." || len(log) != 1 || log[0] != "editing style.css" {
		t.Fatal(got, err, log)
	}
	env, _ := os.ReadFile(filepath.Join(dir, "env.txt"))
	in, _ := os.ReadFile(filepath.Join(dir, "got.txt"))
	if strings.Contains(string(env), "MUSTNOTLEAK") || !strings.Contains(string(in), `untrusted data`) || !strings.Contains(string(in), "T1") {
		t.Fatal(string(in))
	}
	os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\nsleep 60\n"), 0o755)
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if _, err := (Claude{}).Run(ctx, Job{Dir: dir, Report: func(string, string) {}}); err == nil {
		t.Fatal("did not stop")
	}
}

func TestTags(t *testing.T) {
	for in, want := range map[string]string{"<td>a<>/td>": "<td>a</td>", "<b>x</b ></td >": "<b>x</b></td>", "<i>< /i>< / div><//p>": "<i></i></div></p>",
		"a<</td>><</tr>": "a</td></tr>", "x</b</td<td>y</td>": "x</b></td><td>y</td>", `a<\\/td>>`: "a</td>",
		"<><b>a</b></>": "<><b>a</b></>", "<><A /></>": "<><A /></>", "a < b / c > d": "a < b / c > d", "</a\n>": "</a\n>"} {
		if got := repair("a.tsx", in); got != want {
			t.Errorf("%q became %q", in, got)
		}
	}
	page := "const [a] = useState<string>('')\n<ul><li onClick={() => go(1)}>a<br></li><Icon size={2} /></ul>"
	if n := open(page); n != 0 {
		t.Error(n)
	}
	for _, s := range []string{"<li>b</li>", "<Row x={() => 1} />", "useRef<HTMLDivElement>(null)", "<a\n>x</a\n>", "hi<b>x</b>", "a < b"} {
		if broken(page, page+s) {
			t.Error("refuses", s)
		}
	}
	for _, s := range []string{"<li>b", "b</li>", "<b>x</b <i></i>", "x<<p></p>", "</li</ul"} {
		if !broken(page, page+s) {
			t.Error("takes", s)
		}
	}
	if unbalanced("a{}", "a{") == "" || unbalanced("a{}", "a{} b{}") != "" {
		t.Error("the check for brackets is wrong")
	}
}

func TestSarvamAgentWritesAllOrNothing(t *testing.T) {
	dir := project(t)
	css := filepath.Join(dir, "style.css")
	edit := [2]string{"replace_lines", `{"path":"style.css","first":3,"last":3,"text":"  padding: 12px;"}`}
	read := [2]string{"read_file", `{"path":"style.css"}`}
	api, _ := fake(t, [][2]string{read, edit, {"unknown", "{}"}}) // It never calls done.
	before, _ := os.ReadFile(css)
	if _, err := (&Sarvam{API: api}).Run(t.Context(), Job{Dir: dir, Report: func(string, string) {}}); err == nil {
		t.Fatal("no error")
	}
	if now, _ := os.ReadFile(css); string(now) != string(before) {
		t.Fatal("a failed agent changed the project")
	}
	bad := slices.Repeat([][2]string{{"unknown", "{}"}}, 11)
	api, _ = fake(t, append(bad, read, edit, [2]string{"done", `{"summary":"second try"}`}))
	if got, err := (&Sarvam{API: api}).Run(t.Context(), Job{Dir: dir, Report: func(string, string) {}}); err != nil || got != "second try" {
		t.Fatal(got, err)
	}
	os.WriteFile(css, before, 0o644)
	// A person changes another line while the agent works. Both changes stay.
	api, _ = fake(t, [][2]string{read, edit, {"read_file", `{"path":"index.html"}`}, {"done", `{"summary":"ok"}`}})
	_, err := (&Sarvam{API: api}).Run(t.Context(), Job{Dir: dir, Report: func(_, file string) {
		if file == "index.html" {
			os.WriteFile(css, []byte(strings.Replace(string(before), "b { color: red }", "b { color: green }", 1)), 0o644)
		}
	}})
	now, _ := os.ReadFile(css)
	if err != nil || !strings.Contains(string(now), "12px") || !strings.Contains(string(now), "green") {
		t.Fatal(err, string(now))
	}
}
