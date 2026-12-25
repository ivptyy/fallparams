package utils

import "testing"

func TestVersionFromLocation(t *testing.T) {
	tests := []struct {
		location string
		want     string
		wantOK   bool
	}{
		{"https://github.com/ImAyrix/fallparams/releases/tag/v1.0.12", "1.0.12", true},
		{"/ImAyrix/fallparams/releases/tag/v2.10.3", "2.10.3", true},
		{"https://github.com/ImAyrix/fallparams/releases/tag/V1.0.12", "1.0.12", true},
		// A repository without releases redirects to the releases list.
		{"https://github.com/ImAyrix/fallparams/releases", "", false},
		{"https://github.com/ImAyrix/fallparams/releases/tag/nightly", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		got, ok := versionFromLocation(tt.location)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("versionFromLocation(%q) = (%q, %v), want (%q, %v)", tt.location, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestIsOlder(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"1.0.12", "1.0.12", false},
		{"1.0.12", "1.0.13", true},
		{"1.0.9", "1.0.12", true}, // numeric, not alphabetical
		{"1.0.12", "1.0.9", false},
		{"1.0.12", "1.1.0", true},
		{"2.0.0", "1.9.9", false},
		{"1.0", "1.0.1", true},
		{"dev", "1.0.12", true},
		{"dev", "dev", false},
	}
	for _, tt := range tests {
		if got := isOlder(tt.a, tt.b); got != tt.want {
			t.Errorf("isOlder(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}
