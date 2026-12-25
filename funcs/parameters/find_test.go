package parameters

import (
	"reflect"
	"testing"
)

func TestQueryStringKey(t *testing.T) {
	tests := []struct {
		link string
		want []string
	}{
		{"https://example.com/a?x=1&y=2", []string{"x", "y"}},
		// Offline mode passes file names; one that is not a valid URL must
		// yield no keys instead of terminating the program.
		{"100%_done.txt", nil},
	}
	for _, tt := range tests {
		if got := QueryStringKey(tt.link); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("QueryStringKey(%q) = %q, want %q", tt.link, got, tt.want)
		}
	}
}
