package validate

import (
	"reflect"
	"testing"
)

func TestClear(t *testing.T) {
	links := []string{
		"https://example.com/a?x=1",
		"https://example.com/b?y=2\r", // CRLF line ending
		"  https://example.com/c  ",   // stray whitespace
		"http://bad host/",            // url.Parse fails: must be skipped, not crash
		":80",                         // url.Parse fails
		"https://example.com/logo.PNG",
		"not-a-url",
		"",
	}
	want := []string{
		"https://example.com/a?x=1",
		"https://example.com/b?y=2",
		"https://example.com/c",
	}
	if got := Clear(links); !reflect.DeepEqual(got, want) {
		t.Errorf("Clear() = %q, want %q", got, want)
	}
}

func TestSplitHeader(t *testing.T) {
	tests := []struct {
		header    string
		name      string
		value     string
		wantValid bool
	}{
		{"X-Test: 1", "X-Test", "1", true},
		{"Origin: https://a.example", "Origin", "https://a.example", true},
		{"Authorization: Bearer a:b", "Authorization", "Bearer a:b", true},
		{"X-NoSpace:value", "X-NoSpace", "value", true},
		{"X-Empty:", "X-Empty", "", true},
		{"NoColonHeader", "", "", false},
		{"My Header: x", "", "", false},              // not a valid field name
		{"X-Split: a\r\nInjected: b", "", "", false}, // no line breaks in values
		{": value", "", "", false},
		{"", "", "", false},
	}
	for _, tt := range tests {
		name, value, ok := SplitHeader(tt.header)
		if name != tt.name || value != tt.value || ok != tt.wantValid {
			t.Errorf("SplitHeader(%q) = (%q, %q, %v), want (%q, %q, %v)",
				tt.header, name, value, ok, tt.name, tt.value, tt.wantValid)
		}
	}
}
