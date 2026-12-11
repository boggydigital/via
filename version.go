package via

import (
	"runtime/debug"
)

// Version is the app's release version, printed by the version command.
// Consuming apps should inject it at build time via -X so it flows into
// the binary, using the full import path of this variable:
//
//	go build -ldflags "-X 'github.com/boggydigital/via.Version=`git describe --tags --abbrev=0`'" ./...
//
// git describe --tags --abbrev=0 captures the latest release tag (e.g. v1.2.3).
// Alternatively, pass the version as a plain string literal.
var Version = ""

// versionLine returns the line printed by the version command:
// the app name, the injected version, and the build's vcs revision.
func versionLine(appName string) string {

	line := appName

	if Version != "" {
		line += " " + Version
	}

	if rev := vcsRevision(); rev != "" {
		line += " (" + rev + ")"
	}

	return line
}

// vcsRevision returns the build's vcs revision, or "" when unavailable.
func vcsRevision() string {

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}

	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			return s.Value
		}
	}

	return ""
}
