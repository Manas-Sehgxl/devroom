package syncer

import (
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMerge(t *testing.T) {
	base := "a\nb\nc\nd\ne\n"
	for _, c := range []struct{ mine, theirs, want string }{
		{"A\nb\nc\nd\ne\n", "a\nb\nc\nd\nE\n", "A\nb\nc\nd\nE\n"},
		{"a\nb\nc\nd\ne\nf\n", "x\na\nb\nc\nd\ne\n", "x\na\nb\nc\nd\ne\nf\n"},
		{"a\nc\nd\ne\n", "a\nb\nc\nd\ne\nz", "a\nc\nd\ne\nz"},
		{"a\nB\nc\nd\ne\n", "a\nB\nc\nd\nE\n", "a\nB\nc\nd\nE\n"},
	} {
		if got, bad := Merge(base, c.mine, c.theirs); got != c.want || bad != nil {
			t.Errorf("%q %v", got, bad)
		}
	}
	got, bad := Merge(base, "a\nB1\nc\nd\ne\n", "a\nB2\nc\nd\nE\n")
	if len(bad) != 1 || bad[0].Line != 2 || bad[0].Mine[0] != "B1" || bad[0].Theirs[0] != "B2" || got != "a\nB1\nc\nd\nE\n" {
		t.Fatalf("%q %+v", got, bad)
	}
}

func TestFill(t *testing.T) {
	text, bad := Merge("a\nb\nc\nd\ne\nf\n", "a\nB1\nc\nd\nE1\nf\n", "a\nB2\nc\nd\nE2\nf\n")
	if len(bad) != 2 {
		t.Fatal(bad)
	}
	got, err := Fill(text, bad, func(before string, h Hunk, after string) (string, error) {
		return h.Mine[0] + "+" + h.Theirs[0], nil
	})
	if want := "a\nB1+B2\nc\nd\nE1+E2\nf\n"; got != want || err != nil {
		t.Fatalf("%q %v", got, err)
	}
}

// Git is the judge. These texts are hard on purpose: most lines occur many times.
func TestMergeAgreesWithGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	if n := compare(t, 9, 600); n != 0 {
		t.Error("Devroom merged, but Git did not agree:", n)
	}
	defer func(f func(a, b, c, d string) bool) { gitAgrees = f }(gitAgrees)
	gitAgrees = func(string, string, string, string) bool { return true }
	if n := compare(t, 9, 3000); n > 45 {
		t.Error("without Git, too many merges are different:", n)
	}
	if n := compare(t, 2000, 3000); n > 2 {
		t.Error("without Git, normal text merges in a different way:", n)
	}
}

func compare(t *testing.T, words, rounds int) (differ int) {
	dir := t.TempDir()
	r := rand.New(rand.NewPCG(1, 2))
	word := func() string { return fmt.Sprintf("w%d\n", r.IntN(words)) }
	edit := func(all []string) []string {
		out := append([]string{}, all...)
		for range 1 + r.IntN(4) {
			i := r.IntN(len(out) + 1)
			switch r.IntN(3) {
			case 0:
				out = append(out[:i:i], append([]string{word()}, out[i:]...)...)
			case 1:
				if i < len(out) {
					out = append(out[:i:i], out[i+1:]...)
				}
			default:
				if i < len(out) {
					out[i] = word()
				}
			}
		}
		return out
	}
	clean, asked, gitAsked := 0, 0, 0
	if runtime.GOOS == "windows" {
		rounds /= 10 // Windows needs long to start Git thousands of times.
	}
	for range rounds {
		var o []string
		for range 4 + r.IntN(25) {
			o = append(o, word())
		}
		in := map[string]string{"o": strings.Join(o, ""), "a": strings.Join(edit(o), ""), "b": strings.Join(edit(o), "")}
		for k, s := range in {
			os.WriteFile(filepath.Join(dir, k), []byte(s), 0o600)
		}
		c := exec.Command("git", "merge-file", "-p", "-q", "a", "o", "b")
		c.Dir = dir
		want, err := c.Output()
		got, bad := Merge(in["o"], in["a"], in["b"])
		if err != nil {
			gitAsked++
		}
		if len(bad) > 0 {
			asked++
			continue
		}
		clean++
		if err != nil || string(want) != got {
			differ++
		}
	}
	t.Logf("merged %d, asked %d, git asked %d, different %d", clean, asked, gitAsked, differ)
	return differ
}
