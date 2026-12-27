package config

import (
	"runtime/debug"
	"strings"
)

// version is set by the release build.
var version string

// Version is the version of this program, such as 0.1.0, or "dev".
func Version() string {
	v := version
	if v == "" {
		if b, ok := debug.ReadBuildInfo(); ok && !strings.Contains(b.Main.Version, "-") {
			v = b.Main.Version // go install with a version tag
		}
	}
	if v = strings.TrimPrefix(v, "v"); v == "" || v == "(devel)" {
		return "dev"
	}
	return v
}
