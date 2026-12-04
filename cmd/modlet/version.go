package main

import "runtime/debug"

// version is set at build time with -ldflags "-X main.version=<version>", as
// the Nix package does, since its builds carry no version control information.
var version string

// buildVersion falls back to the module version Go records, such as the tag of
// a go install, for builds that don't set one.
func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		return info.Main.Version
	}
	return "(devel)"
}
