package files

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPrivate(t *testing.T) {
	for _, s := range []string{".env", ".env.local", "a/.env", ".git/config", ".github/workflows/x.yml", "node_modules/a/i.js", "a/node_modules/b.js", "package-lock.json", "pnpm-lock.yaml",
		"server.pem", "tls/a.key", "my-secret.json", "secrets/a.ts", "credentials.json", "serviceAccount.json", "service-account.json", "service_account_key.json", "dist/a.js", "build/x.css", "x.log", "a.png",
		"a.zip", "noext", "../a.js", "/etc/passwd.txt", "a/../../b.js", "C:\\a.js", "a\\b.js", "a\x00.js", "", ".", "a//b.js", "id_rsa.txt", "data.sqlite", "firebase-adminsdk-x.json", "passwords.txt", "api_keys.ts"} {
		if Private(s) == "" {
			t.Errorf("%q can leave the computer", s)
		}
	}
	for _, s := range []string{"index.html", "src/App.tsx", "app/page.tsx", "styles/a.css", "package.json", "vite.config.ts", "src/keyboard.ts", "src/monkey.tsx", "src/tokens.css", "कहानी.md", "src/KeyCap.tsx", "Makefile"} {
		if why := Private(s); why != "" {
			t.Errorf("%q stays private: %s", s, why)
		}
	}
	for _, s := range []string{"package.json", "a/vite.config.ts", "next.config.mjs", "Makefile", "CLAUDE.md", "docs/AGENTS.md", "gulpfile.js"} {
		if !Runs(s) {
			t.Error("does not ask for", s)
		}
	}
	if Runs("src/config.ts") || Runs("src/App.tsx") {
		t.Error("asks for normal files")
	}
}

func TestUnshareable(t *testing.T) {
	for _, s := range []string{"a\x00b", "\xff\xfe", strings.Repeat("x", MaxSize+1), "-----BEGIN RSA PRIVATE KEY-----", `k="sk_` + strings.Repeat("a1", 16) + `"`, "AKIA" + strings.Repeat("A", 16)} {
		if Unshareable([]byte(s)) == "" {
			t.Errorf("shares %.30q", s)
		}
	}
	if s := Unshareable([]byte("const task_id = 'नमस्ते'")); s != "" {
		t.Error(s)
	}
}

func TestList(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	w := func(p, s string) {
		p = filepath.Join(dir, p)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(s), 0o644)
	}
	for _, p := range []string{"src/a.ts", "index.html", ".env", "node_modules/x/i.js", "generated/g.ts", "notes.txt"} {
		w(p, "x")
	}
	w(".gitignore", "generated\nnotes.txt\n")
	os.WriteFile(filepath.Join(out, "o.ts"), []byte("outside"), 0o644)
	os.Symlink(filepath.Join(out, "o.ts"), filepath.Join(dir, "link.ts"))
	os.Symlink(out, filepath.Join(dir, "linkdir"))
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	want := func(when string, all ...string) {
		t.Helper()
		got, err := List(dir)
		slices.Sort(got)
		if err != nil || !slices.Equal(got, all) {
			t.Error(when, got, err)
		}
	}
	want("not a repository", "index.html", "src/a.ts")
	exec.Command("git", "init", "-q", dir).Run()
	want("a repository", "index.html", "src/a.ts")
	os.WriteFile(filepath.Join(dir, ".git", "config"), []byte("[broken"), 0o644)
	want("a broken repository", "index.html", "src/a.ts")
	t.Setenv("PATH", "")
	want("no Git, but there are rules")
	os.Remove(filepath.Join(dir, ".gitignore"))
	want("no Git and no rules", "generated/g.ts", "index.html", "notes.txt", "src/a.ts")
}
