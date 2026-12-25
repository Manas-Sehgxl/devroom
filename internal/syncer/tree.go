package syncer

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Manas-Sehgxl/devroom/internal/config"
	"github.com/Manas-Sehgxl/devroom/internal/files"
)

// tree reads and writes the project files. All paths go through os.Root, so a
// link cannot lead out of the project.
type tree struct {
	dir     string
	root    *os.Root
	stamps  map[string]stamp
	ignored map[string]bool
	rules   string // content of .gitignore files, to see when they change
}

type stamp struct {
	mod  time.Time
	size int64
}

func openTree(dir string) (*tree, error) {
	r, err := os.OpenRoot(dir)
	return &tree{dir: dir, root: r, stamps: map[string]stamp{}, ignored: map[string]bool{}}, err
}

func hash(s *string) string {
	if s == nil {
		return ""
	}
	h := sha256.Sum256([]byte(*s))
	return hex.EncodeToString(h[:])
}

func same(a, b *string) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }

// scan calls each for all files that are new, changed or deleted since the last scan.
func (t *tree) scan(each func(rel string, text *string)) {
	now := map[string]stamp{}
	var fresh []string
	rules := ""
	filepath.WalkDir(t.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == t.dir {
			if err != nil && d != nil && d.IsDir() && p != t.dir {
				return fs.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(t.dir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if files.Private(rel+"/x.txt") != "" {
				return fs.SkipDir
			}
			return nil
		}
		if d.Name() == ".gitignore" {
			if i, err := d.Info(); err == nil {
				rules += fmt.Sprintln(rel, i.ModTime(), i.Size())
			}
		}
		if !d.Type().IsRegular() || files.Private(rel) != "" {
			return nil
		}
		i, err := d.Info()
		if err != nil {
			return nil
		}
		now[rel] = stamp{i.ModTime(), i.Size()}
		if _, known := t.ignored[rel]; !known {
			fresh = append(fresh, rel)
		}
		return nil
	})
	if rules != t.rules {
		t.rules, t.ignored, fresh = rules, map[string]bool{}, nil
		for rel := range now {
			fresh = append(fresh, rel)
		}
	}
	hidden := files.Ignored(t.dir, fresh)
	for _, rel := range fresh {
		t.ignored[rel] = hidden[rel]
	}
	var changed []string
	for rel, s := range now {
		if t.ignored[rel] {
			delete(now, rel)
		} else if t.stamps[rel] != s {
			changed = append(changed, rel)
		}
	}
	for rel := range t.stamps {
		if _, ok := now[rel]; !ok && !t.ignored[rel] {
			changed = append(changed, rel)
		}
	}
	t.stamps = now
	slices.Sort(changed)
	for _, rel := range changed {
		text, why := t.read(rel)
		if why == "" {
			each(rel, text)
		}
	}
}

// read returns nil if the file does not exist. why is set if the file cannot be shared.
func (t *tree) read(rel string) (text *string, why string) {
	if why = files.Private(rel); why != "" {
		return nil, why
	}
	i, err := t.root.Lstat(rel)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ""
	}
	if err != nil || !i.Mode().IsRegular() {
		return nil, "it is not a normal file"
	}
	if i.Size() > files.MaxSize {
		return nil, "the file is larger than 384 KB"
	}
	b, err := t.root.ReadFile(rel)
	if err != nil {
		return nil, "cannot read the file"
	}
	if why = files.Unshareable(b); why != "" {
		return nil, why
	}
	s := string(b)
	return &s, ""
}

// check tells why a path from another person cannot be written here.
func (t *tree) check(rel string) error {
	if why := files.Private(rel); why != "" {
		return fmt.Errorf("%s: %s", rel, why)
	}
	parts := strings.Split(rel, "/")
	for i := range parts { // A link inside the project can lead to a private folder.
		s, err := t.root.Lstat(path.Join(parts[:i+1]...))
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil || (i < len(parts)-1 && !s.IsDir()) || (i == len(parts)-1 && !s.Mode().IsRegular()) {
			return fmt.Errorf("%s: a link or a folder is in the way", rel)
		}
	}
	if files.Ignored(t.dir, []string{rel})[rel] {
		return fmt.Errorf("%s: .gitignore covers this file on this computer", rel)
	}
	return nil
}

// write replaces a file in one step, so the dev server never reads a part of it.
func (t *tree) write(rel string, text *string) error {
	if err := t.check(rel); err != nil {
		return err
	}
	if text == nil {
		err := t.root.Remove(rel)
		delete(t.stamps, rel)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	mode := fs.FileMode(0o644)
	if i, err := t.root.Lstat(rel); err == nil {
		mode = i.Mode().Perm()
	}
	if d := path.Dir(rel); d != "." {
		if err := t.root.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	tmp := path.Join(path.Dir(rel), fmt.Sprintf(".devroom-%d.tmp", time.Now().UnixNano()))
	if err := t.root.WriteFile(tmp, []byte(*text), mode); err != nil {
		return err
	}
	i, err := t.root.Lstat(tmp)
	if err == nil {
		err = t.root.Rename(tmp, rel)
	}
	if err != nil {
		t.root.Remove(tmp)
		return err
	}
	t.stamps[rel] = stamp{i.ModTime(), i.Size()} // So the next scan sees only newer changes.
	t.ignored[rel] = false
	return nil
}

// Backup is an old version of a file, from before Devroom replaced it.
type Backup struct {
	Path string  `json:"path"`
	Text *string `json:"text"` // nil means that the file did not exist
	Why  string  `json:"why"`
	At   int64   `json:"at"`
	ID   string  `json:"-"`
}

const keepBackups = 1000

var count atomic.Int64

func backupDir(project string) string {
	return filepath.Join(config.ProjectDir(project), "backups")
}

// Keep saves the present version of a file. Call it before the file changes.
func Keep(project, rel string, text *string, why string) error {
	at := time.Now().UnixMilli()
	name := fmt.Sprintf("%014d-%06d.json", at, count.Add(1)%1e6)
	return config.WriteJSON(filepath.Join(backupDir(project), name), Backup{Path: rel, Text: text, Why: why, At: at})
}

// Backups returns the old versions, the newest one first.
func Backups(project string) ([]Backup, error) {
	list, err := filepath.Glob(filepath.Join(backupDir(project), "*.json"))
	if err != nil {
		return nil, err
	}
	slices.Sort(list)
	for len(list) > keepBackups {
		os.Remove(list[0])
		list = list[1:]
	}
	slices.Reverse(list)
	var all []Backup
	for _, f := range list {
		var b Backup
		if config.ReadJSON(f, &b) == nil && b.Path != "" {
			b.ID = strings.TrimSuffix(filepath.Base(f), ".json")
			all = append(all, b)
		}
	}
	return all, nil
}

// Restore puts an old version back. It saves the present version first.
func Restore(project string, b Backup) error {
	t, err := openTree(project)
	if err != nil {
		return err
	}
	defer t.root.Close()
	now, why := t.read(b.Path)
	if why != "" {
		return errors.New(why)
	}
	if same(now, b.Text) {
		return errors.New("the file already has this version")
	}
	if err := Keep(project, b.Path, now, "before a restore"); err != nil {
		return err
	}
	return t.write(b.Path, b.Text)
}
