package version

import (
	"fmt"
	"runtime/debug"
)

// Version returns the module version recorded by the Go toolchain.
func Version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

func Print() string {
	text := "content-i18n " + Version()
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return text
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			text += fmt.Sprintf(" (commit: %s)", s.Value)
		case "vcs.time":
			text += fmt.Sprintf(" (committed: %s)", s.Value)
		}
	}
	return text
}
