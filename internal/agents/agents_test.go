package agents

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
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
		{"read_file", `{"path":"index.html"}`}, {"replace_lines", `{"path":"index.html","first":1,"last":1,"text":"<button class=btn>Buy now< /button>"}`},
		{"done", `{"summary":"The button has more space."}`},
	})
	var log []string
	got, err := (&Sarvam{API: api}).Run(t.Context(), Job{Dir: dir, Task: "Make it bigger.", Report: func(s, f string) { log = append(log, s+" "+f) }})
	if err != nil || got != "The button has more space." {
		t.Fatal(got, err)
	}
	all := strings.Join(*seen, "\n===\n")
	for _, want := range []string{"read this file first", "stay private", "not inside the project", "No results", "style.css:2: .btn", "has 5 lines", "can run programs", "Changed."} {
		if !strings.Contains(all, want) {
			t.Error("no result with:", want)
		}
	}
	if strings.Contains(all, "TOPSECRET") {
		t.Fatal("the model saw a secret")
	}
	b, _ := os.ReadFile(filepath.Join(dir, "style.css"))
	if string(b) != "a { color: red }\n.btn {\n  padding: 12px;\n}\nb { color: red }\ni { color: blue }\n" {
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
