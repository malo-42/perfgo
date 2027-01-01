package main

import (
	"fmt"
	"runtime/debug"
)

// versionString returns "perfgo <version> (commit <7 chars>, <go version>)",
// with "commit unknown" if the vcs.revision setting is missing or shorter
// than 7 characters, and ", modified" after the commit if the working tree
// had uncommitted changes when perfgo was built. If ok is false:
// "perfgo (unknown version)".
func versionString(info *debug.BuildInfo, ok bool) string {
	if !ok || info == nil {
		return "perfgo (unknown version)"
	}
	commit := "commit unknown"
	modified := ""
	for _, s := range info.Settings {
		switch {
		case s.Key == "vcs.revision" && len(s.Value) >= 7:
			commit = "commit " + s.Value[:7]
		case s.Key == "vcs.modified" && s.Value == "true":
			modified = ", modified"
		}
	}
	return fmt.Sprintf("perfgo %s (%s%s, %s)", info.Main.Version, commit, modified, info.GoVersion)
}
