package syncer

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Hunk is one part of a merge where both people changed the same lines.
type Hunk struct {
	Line   int      `json:"line"` // first line in my version, from 1
	Mine   []string `json:"mine"`
	Theirs []string `json:"theirs"`
	at, n  int      // lines of the result that hold my version
}

// Merge combines two versions that started from base. If both changed the same
// lines, it returns the conflicts, and text has my version of those lines.
func Merge(base, mine, theirs string) (text string, conflicts []Hunk) {
	switch {
	case mine == theirs, theirs == base:
		return mine, nil
	case mine == base:
		return theirs, nil
	}
	o, a, b := strings.SplitAfter(base, "\n"), strings.SplitAfter(mine, "\n"), strings.SplitAfter(theirs, "\n")
	out, conflicts := merge(o, a, b)
	if len(conflicts) > 0 {
		return strings.Join(out, ""), conflicts
	}
	// When equal lines repeat, such as empty lines and brackets, it is not always
	// clear which one a person changed. Merge from the end too. If the results
	// are different, do not guess.
	back, unsure := merge(reverse(o), reverse(a), reverse(b))
	if text := strings.Join(out, ""); len(unsure) == 0 && slices.Equal(reverse(back), out) && gitAgrees(base, mine, theirs, text) {
		return text, nil
	}
	lo := 0
	for lo < len(a) && lo < len(b) && a[lo] == b[lo] {
		lo++
	}
	ea, eb := len(a), len(b)
	for ea > lo && eb > lo && a[ea-1] == b[eb-1] {
		ea, eb = ea-1, eb-1
	}
	return mine, []Hunk{{lo + 1, trim(a[lo:ea]), trim(b[lo:eb]), lo, ea - lo}}
}

// gitAgrees asks Git for a second opinion. It works on copies in a temporary
// folder, and never touches a repository. Without Git, the answer is yes.
var gitAgrees = func(base, mine, theirs, result string) bool {
	git, err := exec.LookPath("git")
	if err != nil {
		return true
	}
	dir, err := os.MkdirTemp("", "devroom-merge-") // Only this user can open it.
	if err != nil {
		return false
	}
	defer os.RemoveAll(dir)
	for name, s := range map[string]string{"base": base, "mine": mine, "theirs": theirs} {
		if os.WriteFile(filepath.Join(dir, name), []byte(s), 0o600) != nil {
			return false
		}
	}
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	c := exec.CommandContext(ctx, git, "merge-file", "-p", "-q", "mine", "base", "theirs")
	c.Dir = dir
	b, err := c.Output()
	return err == nil && string(b) == result
}

func reverse(all []string) []string {
	all = slices.Clone(all)
	slices.Reverse(all)
	return all
}

func merge(o, a, b []string) (out []string, conflicts []Hunk) {
	ma, mb := match(o, a), match(o, b)
	for i, x, y := 0, 0, 0; ; {
		for i < len(o) && ma[i] == x && mb[i] == y { // The same in all three.
			out = append(out, o[i])
			i, x, y = i+1, x+1, y+1
		}
		if i == len(o) && x == len(a) && y == len(b) {
			return out, conflicts
		}
		// Find the next line that is in all three.
		k := i
		for k < len(o) && (ma[k] < x || mb[k] < y) {
			k++
		}
		x2, y2 := len(a), len(b)
		if k < len(o) {
			x2, y2 = ma[k], mb[k]
		}
		po, pa, pb := o[i:k], a[x:x2], b[y:y2]
		switch {
		case slices.Equal(pa, po):
			out = append(out, pb...)
		case slices.Equal(pb, po), slices.Equal(pa, pb):
			out = append(out, pa...)
		default:
			conflicts = append(conflicts, Hunk{x + 1, trim(pa), trim(pb), len(out), len(pa)})
			out = append(out, pa...)
		}
		i, x, y = k, x2, y2
	}
}

func trim(all []string) []string {
	out := []string{}
	for _, l := range all {
		if l != "" {
			out = append(out, strings.TrimRight(l, "\r\n"))
		}
	}
	return out
}

// Fill puts one answer in the place of each conflict of a merged text.
func Fill(text string, conflicts []Hunk, answer func(before string, h Hunk, after string) (string, error)) (string, error) {
	all := strings.SplitAfter(text, "\n")
	var out strings.Builder
	last := 0
	for _, h := range conflicts {
		end := h.at + h.n
		out.WriteString(strings.Join(all[last:h.at], ""))
		s, err := answer(strings.Join(all[max(0, h.at-25):h.at], ""), h, strings.Join(all[end:min(len(all), end+25)], ""))
		if err != nil {
			return "", err
		}
		s = strings.Trim(s, "\n")
		if s != "" && end < len(all) {
			s += "\n"
		}
		out.WriteString(s)
		last = end
	}
	out.WriteString(strings.Join(all[last:], ""))
	return out.String(), nil
}

// Diff lists the parts that are different between two versions.
func Diff(mine, theirs string) []Hunk {
	a, b := strings.SplitAfter(mine, "\n"), strings.SplitAfter(theirs, "\n")
	m := match(a, b)
	out := []Hunk{}
	for x, y := 0, 0; x < len(a) || y < len(b); {
		if x < len(a) && m[x] == y {
			x, y = x+1, y+1
			continue
		}
		k := x
		for k < len(a) && m[k] < 0 {
			k++
		}
		y2 := len(b)
		if k < len(a) {
			y2 = m[k]
		}
		if h := (Hunk{x + 1, trim(a[x:k]), trim(b[y:y2]), x, k - x}); len(h.Mine)+len(h.Theirs) > 0 {
			out = append(out, h)
		}
		x, y = k, y2
	}
	return out
}

// match finds for each line of a the same line in b, or -1. The result is a
// longest common subsequence (Myers).
func match(a, b []string) []int {
	m := make([]int, len(a))
	for i := range m {
		m[i] = -1
	}
	lo := 0
	for lo < len(a) && lo < len(b) && a[lo] == b[lo] {
		m[lo] = lo
		lo++
	}
	ea, eb := len(a), len(b)
	for ea > lo && eb > lo && a[ea-1] == b[eb-1] {
		ea, eb = ea-1, eb-1
		m[ea] = eb
	}
	n, k := ea-lo, eb-lo
	if n == 0 || k == 0 {
		return m
	}
	const limit = 3000 // Files that differ more than this are one large change.
	size := min(n+k, limit)
	v := make([]int, 2*size+2)
	var steps [][]int
	for d := 0; d <= size; d++ {
		steps = append(steps, slices.Clone(v[size-d:size+d+2]))
		for q := -d; q <= d; q += 2 {
			var x int
			if q == -d || (q != d && v[size+q-1] < v[size+q+1]) {
				x = v[size+q+1]
			} else {
				x = v[size+q-1] + 1
			}
			y := x - q
			for x < n && y < k && a[lo+x] == b[lo+y] {
				x, y = x+1, y+1
			}
			v[size+q] = x
			if x < n || y < k {
				continue
			}
			for ; d >= 0; d-- { // Walk back along the path.
				old := steps[d]
				at := func(q int) int { return old[q+d] }
				q := x - y
				pq := q - 1
				if q == -d || (q != d && at(q-1) < at(q+1)) {
					pq = q + 1
				}
				px := 0
				if d > 0 {
					px = at(pq)
				}
				py := px - pq
				if d == 0 {
					px, py = 0, 0
				}
				for x > px && y > py {
					x, y = x-1, y-1
					m[lo+x] = lo + y
				}
				x, y = px, py
			}
			return m
		}
	}
	return m
}
