package ocpmirror

import (
	"strings"

	"golang.org/x/mod/semver"
)

func compareVersions(a, b string) int {
	// Semver ranks GA above rc, ec and nightly builds. It also orders
	// invalid versions below valid ones, treating all invalid versions as
	// equal. Use lexical order only within that group to stay transitive.
	va, vb := "v"+a, "v"+b
	if !semver.IsValid(va) && !semver.IsValid(vb) {
		return strings.Compare(a, b)
	}
	return semver.Compare(va, vb)
}
