// Package detect finds the project and its dev server.
package detect

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Project struct {
	Dir       string
	Name      string
	Framework string // Next.js, Vite, HTML or empty
	Static    bool   // plain HTML that Devroom can serve itself
	Script    string // command that starts the dev server
}

// Find looks at dir. ok is false if dir does not look like a project.
func Find(dir string) (pr Project, ok bool) {
	pr = Project{Dir: dir, Name: filepath.Base(dir)}
	b, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		_, noHTML := os.Stat(filepath.Join(dir, "index.html"))
		_, noGit := os.Stat(filepath.Join(dir, ".git"))
		if noHTML == nil {
			pr.Framework, pr.Static = "HTML", true
		}
		return pr, noHTML == nil || noGit == nil
	}
	var pkg struct {
		Name    string            `json:"name"`
		Scripts map[string]string `json:"scripts"`
		Deps    map[string]string `json:"dependencies"`
		Dev     map[string]string `json:"devDependencies"`
	}
	json.Unmarshal(b, &pkg) // A damaged package.json is still a project.
	if pkg.Name != "" {
		pr.Name = pkg.Name
	}
	for _, f := range [][2]string{{"next", "Next.js"}, {"vite", "Vite"}, {"react-scripts", "React"}} {
		if pkg.Deps[f[0]]+pkg.Dev[f[0]] != "" {
			pr.Framework = f[1]
			break
		}
	}
	for _, s := range []string{"dev", "start"} {
		if pkg.Scripts[s] != "" {
			pr.Script = "npm run " + s
			break
		}
	}
	if pr.Framework == "" && pr.Script == "" {
		if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
			pr.Framework, pr.Static = "HTML", true
		}
	}
	return pr, true
}

// Server finds a web server that a process in the project folder runs. It
// reads /proc, so it works only on Linux. On other systems it tries the usual
// ports, and it accepts one only if a single port answers.
func Server(dir string, not map[int]bool) string {
	if ports, ok := portsOf(dir); ok {
		for _, port := range ports {
			if !not[port] {
				if u := probe(port); u != "" {
					return u
				}
			}
		}
		return ""
	}
	found := ""
	for _, port := range []int{3000, 5173, 4321, 4200, 8080, 8000, 3001, 5174} {
		if u := probe(port); !not[port] && u != "" {
			if found != "" {
				return ""
			}
			found = u
		}
	}
	return found
}

func probe(port int) string {
	c := http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	// "localhost" comes first, because Next.js refuses hot reload for other names.
	for _, h := range []string{"localhost", "127.0.0.1"} {
		u := "http://" + net.JoinHostPort(h, strconv.Itoa(port))
		q, _ := http.NewRequest("GET", u, nil)
		q.Header.Set("Accept", "text/html")
		res, err := c.Do(q)
		if t, ok := err.(net.Error); ok && t.Timeout() {
			return "" // It builds the first page now. The caller asks again.
		}
		if err != nil {
			continue
		}
		res.Body.Close()
		if t := res.Header.Get("Content-Type"); strings.Contains(t, "text/html") || res.StatusCode/100 == 3 {
			return u
		}
	}
	return ""
}

var socket = regexp.MustCompile(`^socket:\[(\d+)\]$`)

func portsOf(dir string) (ports []int, ok bool) {
	open := map[string]int{} // socket inode to port
	for _, f := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		ok = true
		for _, line := range strings.Split(string(b), "\n")[1:] {
			c := strings.Fields(line)
			if len(c) < 10 || c[3] != "0A" { // 0A means listening.
				continue
			}
			_, hex, _ := strings.Cut(c[1], ":")
			if port, err := strconv.ParseInt(hex, 16, 32); err == nil {
				open[c[9]] = int(port)
			}
		}
	}
	if !ok {
		return nil, false
	}
	dir, _ = filepath.EvalSymlinks(dir)
	procs, _ := filepath.Glob("/proc/[0-9]*")
	for _, pr := range procs {
		cwd, err := os.Readlink(pr + "/cwd")
		if err != nil || (cwd != dir && !strings.HasPrefix(cwd, dir+"/")) {
			continue
		}
		fds, _ := os.ReadDir(pr + "/fd")
		for _, fd := range fds {
			l, _ := os.Readlink(pr + "/fd/" + fd.Name())
			if m := socket.FindStringSubmatch(l); m != nil && open[m[1]] != 0 {
				ports = append(ports, open[m[1]])
				delete(open, m[1])
			}
		}
	}
	return ports, true
}
