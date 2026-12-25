// Package files decides which project files Devroom can touch. Code sync and
// the built-in agent both use these rules.
package files

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxSize = 384 << 10

var (
	skipDirs = []string{"node_modules", "bower_components", "vendor", "dist", "build", "out", "coverage", "target", "__pycache__", "venv", "tmp", "logs"}
	locks    = []string{"package-lock.json", "npm-shrinkwrap.json", "yarn.lock", "pnpm-lock.yaml", "bun.lock", "bun.lockb", "cargo.lock", "poetry.lock", "uv.lock", "composer.lock", "gemfile.lock", "pipfile.lock", "go.sum", "deno.lock"}
	secretX  = []string{".pem", ".key", ".p12", ".pfx", ".jks", ".keystore", ".crt", ".cer", ".der", ".kdbx", ".ppk", ".asc", ".gpg", ".tfvars", ".tfstate", ".sqlite", ".sqlite3", ".db", ".log", ".sql"}
	secretW  = regexp.MustCompile(`(?i)(secret|credential|service[-_.]?account|passw(or)?d|private[-_.]?key|api[-_.]?keys?([-_.]|$)|(^|[-_.])id_(rsa|dsa|ecdsa|ed25519)|firebase[-_.]?adminsdk)`)
	// Text types that Devroom shares. All other types stay on the computer.
	textX = []string{".html", ".htm", ".css", ".scss", ".sass", ".less", ".styl", ".pcss", ".js", ".mjs", ".cjs", ".jsx", ".ts", ".mts", ".cts", ".tsx",
		".vue", ".svelte", ".astro", ".mdx", ".md", ".txt", ".json", ".jsonc", ".yaml", ".yml", ".toml", ".xml", ".svg", ".graphql", ".gql", ".py", ".rb", ".go", ".rs",
		".java", ".kt", ".php", ".ex", ".exs", ".erb", ".hbs", ".ejs", ".pug", ".liquid", ".njk", ".twig", ".templ", ".csv", ".webmanifest"}
	// A change in one of these can run a program on the next start or reload, or gives orders to a coding agent.
	runs   = regexp.MustCompile(`(?i)(^|/)(package\.json|deno\.jsonc?|makefile|dockerfile|[^/]*\.config\.[cm]?[jt]s|[^/]*\.config\.json|tsconfig[^/]*\.json|middleware\.[jt]s|instrumentation\.[jt]s|conftest\.py|setup\.py|pyproject\.toml|cargo\.toml|build\.rs|gemfile|(gulp|grunt)file\.[cm]?[jt]s|(claude|agents|gemini)(\.local)?\.md|composer\.json|(docker-)?compose\.ya?ml)$`)
	tokens = regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY|\b(sk_[A-Za-z0-9_]{24,}|sk-[A-Za-z0-9_-]{24,}|sk_live_[A-Za-z0-9]{16,}|ghp_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,}|AKIA[0-9A-Z]{16}|AIza[0-9A-Za-z_-]{35}|xox[abpr]-[A-Za-z0-9-]{20,}|glpat-[A-Za-z0-9_-]{20,})`)
)

// Private explains why a path must stay on this computer. Empty means that it can be shared.
func Private(rel string) string {
	if !Safe(rel) {
		return "the path is not inside the project"
	}
	parts := strings.Split(rel, "/")
	for i, s := range parts {
		low := strings.ToLower(s)
		if strings.HasPrefix(s, ".") {
			return "names that start with a dot stay private"
		}
		if i < len(parts)-1 && slices.Contains(skipDirs, low) {
			return "the folder " + s + " is not source code"
		}
		if secretW.MatchString(s) {
			return "the name looks like a secret"
		}
	}
	low := strings.ToLower(parts[len(parts)-1])
	switch ext := path.Ext(low); {
	case slices.Contains(locks, low):
		return "lock files stay private"
	case slices.Contains(secretX, ext):
		return "the file type can hold private data"
	case !slices.Contains(textX, ext) && !Runs(rel):
		return "the file type is not source code"
	}
	return ""
}

// Safe tells if a path from another computer is a normal path inside the project.
func Safe(rel string) bool {
	return rel != "" && len(rel) <= 300 && utf8.ValidString(rel) && fs.ValidPath(rel) && rel != "." &&
		!strings.ContainsAny(rel, "\\:*?\"<>|") && !strings.ContainsFunc(rel, func(r rune) bool { return r < 32 || r == 127 })
}

// Runs tells if a change in this file can run a program or steer an agent.
func Runs(rel string) bool { return runs.MatchString(rel) }

// Secret tells if a file name looks like private data.
func Secret(name string) bool {
	return secretW.MatchString(name) || slices.Contains(secretX, strings.ToLower(path.Ext(name)))
}

// Unshareable explains why this content must stay on this computer.
func Unshareable(b []byte) string {
	switch {
	case len(b) > MaxSize:
		return "the file is larger than 384 KB"
	case bytes.IndexByte(b, 0) >= 0 || !utf8.Valid(b):
		return "the file is not text"
	case tokens.Match(b):
		return "the file has text that looks like a key or token"
	}
	return ""
}

// List finds the files in a project that can be shared, by path.
func List(root string) ([]string, error) {
	var all []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() && p != root {
				return fs.SkipDir
			}
			return err
		}
		if p == root {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if Private(rel+"/x.txt") != "" {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && Private(rel) == "" { // Links can point out of the project, so they are left out.
			all = append(all, rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	hidden := Ignored(root, all)
	return slices.DeleteFunc(all, func(s string) bool { return hidden[s] }), nil
}

// Ignored asks Git which paths .gitignore covers. If nobody can tell, all paths
// that a .gitignore could cover count as ignored.
func Ignored(root string, rels []string) map[string]bool {
	out := map[string]bool{}
	if len(rels) == 0 || (inRepository(root) && askGit(out, rels, "-C", root)) {
		return out
	}
	// The folder is not a repository, or Git does not trust it. The rules still count.
	var maybe []string
	rules := map[string]bool{}
	for _, rel := range rels {
		for d := path.Dir(rel); ; d = path.Dir(d) {
			has, known := rules[d]
			if !known {
				_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(d), ".gitignore"))
				has = !errors.Is(err, fs.ErrNotExist)
				rules[d] = has
			}
			if has {
				maybe = append(maybe, rel)
			}
			if has || d == "." {
				break
			}
		}
	}
	if len(maybe) == 0 {
		return out
	}
	if empty, err := emptyRepository(); err == nil {
		defer os.RemoveAll(empty)
		if askGit(out, maybe, "-C", root, "--git-dir="+empty, "--work-tree="+root) {
			return out
		}
	}
	for _, rel := range maybe {
		out[rel] = true
	}
	return out
}

func inRepository(dir string) bool {
	for {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return true
		}
		up := filepath.Dir(dir)
		if up == dir {
			return false
		}
		dir = up
	}
}

// emptyRepository makes the least that Git accepts, so that it reads the rules of any folder.
func emptyRepository() (string, error) {
	dir, err := os.MkdirTemp("", "devroom-git-")
	if err != nil {
		return "", err
	}
	return dir, errors.Join(os.Mkdir(filepath.Join(dir, "objects"), 0o700), os.Mkdir(filepath.Join(dir, "refs"), 0o700),
		os.WriteFile(filepath.Join(dir, "HEAD"), []byte("ref: refs/heads/main\n"), 0o600))
}

func askGit(out map[string]bool, rels []string, where ...string) bool {
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	c := exec.CommandContext(ctx, "git", append(where, "check-ignore", "--no-index", "-z", "--stdin")...)
	c.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	c.Stdin = strings.NewReader(strings.Join(rels, "\x00") + "\x00")
	b, err := c.Output()
	var end *exec.ExitError
	if err != nil && !(errors.As(err, &end) && end.ExitCode() == 1) { // Status 1 means that no path is ignored.
		return false
	}
	for s := range strings.SplitSeq(string(b), "\x00") {
		if s != "" {
			out[s] = true
		}
	}
	return true
}
