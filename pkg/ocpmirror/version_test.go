package ocpmirror

import "testing"

func TestCompareVersions(t *testing.T) {
	for _, tt := range []struct {
		newer, older string
	}{
		{"4.20.10", "4.20.9"},
		{"4.20.0", "4.20.0-rc.1"},
		{"4.20.0-rc.10", "4.20.0-rc.2"},
		{"4.20.0", "4.20.0-ec.1"},
		{"4.20.0", "4.20.0-0.nightly-2026-01-01-120000"},
		{"4.20.0-0.nightly-2026-01-02-120000", "4.20.0-0.nightly-2026-01-01-120000"},
		{"4.20.0", "4.20.z"},
		{"4.20.z", "4.20.a"},
	} {
		if compareVersions(tt.newer, tt.older) <= 0 || compareVersions(tt.older, tt.newer) >= 0 {
			t.Errorf("expected %q to sort ahead of %q", tt.newer, tt.older)
		}
	}
	if compareVersions("4.20.0", "4.20.0+build") != 0 {
		t.Error("build metadata must not change precedence")
	}
}
