package helper

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"time"

	"github.com/Manas-Sehgxl/devroom/internal/files"
	"github.com/Manas-Sehgxl/devroom/internal/syncer"
)

// The window shows and changes the files that can be shared. Secret and ignored
// files never get there.

var errNoFile = errors.New("this file is not in the project any more")

// editors are the programs that can open a file at a line, best known first.
var editors = [][2]string{{"code", "VS Code"}, {"cursor", "Cursor"}, {"windsurf", "Windsurf"}, {"codium", "VSCodium"}, {"zed", "Zed"}}

func editor() (cmd, name string) {
	for _, e := range editors {
		if p, err := exec.LookPath(e[0]); err == nil {
			return p, e[1]
		}
	}
	return "", ""
}

func (h *Helper) tree() (any, error) {
	if !h.HasProject {
		return map[string]any{"type": "tree", "items": []string{}}, nil
	}
	all, err := files.List(h.Project.Dir)
	_, name := editor()
	return map[string]any{"type": "tree", "items": append([]string{}, all[:min(len(all), 5000)]...), "editor": name}, err
}

// visible opens the project and checks that the window can use this file. A
// link cannot lead out of the project.
func (h *Helper) visible(rel string) (*os.Root, fs.FileInfo, error) {
	if !h.HasProject {
		return nil, nil, errNoSync
	}
	if why := files.Private(rel); why != "" {
		return nil, nil, errors.New("Devroom does not show this file: " + why)
	}
	if files.Ignored(h.Project.Dir, []string{rel})[rel] {
		return nil, nil, errors.New("Devroom does not show files that .gitignore covers")
	}
	root, err := os.OpenRoot(h.Project.Dir)
	if err != nil {
		return nil, nil, err
	}
	i, err := root.Lstat(rel)
	if err != nil || !i.Mode().IsRegular() {
		root.Close()
		return nil, nil, errNoFile
	}
	return root, i, nil
}

func (h *Helper) readFile(rel string) (any, error) {
	gone := map[string]any{"type": "file", "path": rel, "gone": true}
	root, _, err := h.visible(rel)
	if errors.Is(err, errNoFile) {
		return gone, nil // An open tab must show this.
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	b, err := root.ReadFile(rel)
	if err != nil {
		return gone, nil
	}
	if why := files.Unshareable(b); why != "" {
		return nil, fmt.Errorf("Devroom does not show %s: %s", rel, why)
	}
	return map[string]any{"type": "file", "path": rel, "text": string(b)}, nil
}

// saveFile writes the text of a person. base is the text that they started
// from. If the file has newer lines, those lines stay.
func (h *Helper) saveFile(rel, base, text string) (any, error) {
	if len(text) > files.MaxSize {
		return nil, errors.New("the file is larger than 384 KB")
	}
	root, info, err := h.visible(rel)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	b, err := root.ReadFile(rel)
	if err != nil {
		return nil, err
	}
	out := text
	if now := string(b); now != base && now != text {
		merged, bad := syncer.Merge(base, text, now)
		if len(bad) > 0 {
			return nil, fmt.Errorf("%s has a newer change in the same lines, so Devroom did not save. Copy your text, close the tab, and open the file again", path.Base(rel))
		}
		out = merged
	}
	tmp := path.Join(path.Dir(rel), fmt.Sprintf(".devroom-%d.tmp", time.Now().UnixNano()))
	if err := root.WriteFile(tmp, []byte(out), info.Mode().Perm()); err != nil {
		return nil, err
	}
	if err := root.Rename(tmp, rel); err != nil {
		root.Remove(tmp)
		return nil, err
	}
	if h.sync != nil {
		h.sync.Scan()
	}
	return map[string]any{"type": "file", "path": rel, "text": out, "sent": text}, nil
}

// changes shows what my agent did for one task.
func (h *Helper) changes(id string) (any, error) {
	b, err := os.ReadFile(h.undoPath(id))
	if err != nil {
		return nil, errors.New("this change is not saved on this computer")
	}
	var all []change
	if err := json.Unmarshal(b, &all); err != nil {
		return nil, err
	}
	return map[string]any{"type": "changes", "id": id, "files": all}, nil
}

// openEditor shows a file in the person's own editor.
func (h *Helper) openEditor(rel string) error {
	cmd, _ := editor()
	if cmd == "" {
		return errors.New("Devroom found no editor. Put the \"code\" command of VS Code in your PATH")
	}
	root, _, err := h.visible(rel)
	if err != nil {
		return err
	}
	root.Close()
	c := exec.Command(cmd, h.Project.Dir, filepath.Join(h.Project.Dir, filepath.FromSlash(rel)))
	if err := c.Start(); err != nil {
		return err
	}
	go c.Wait()
	return nil
}
