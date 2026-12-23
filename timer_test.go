package cooklang_test

import (
	"encoding/json"
	"io"
	"os"
	"testing"

	"github.com/justintout/cooklang-go"
)

func TestNewTimer(t *testing.T) {
	tests := []struct {
		source string
		name   string
		raw    string
		units  string
	}{
		{"~{10%minutes}", "", "10", "minutes"},
		{"~potato{42%minutes}", "potato", "42", "minutes"},
		{"~rest", "rest", "", ""},
		// no "%" divider: the duration is kept as written
		{"~steep{5}", "steep", "5", ""},
		// unclosed brace does not panic
		{"~foo{", "foo", "", ""},
	}
	for _, tt := range tests {
		timer := cooklang.NewTimer(tt.source)
		if timer.Name != tt.name {
			t.Errorf("wrong name for %q: got: %q, want: %q", tt.source, timer.Name, tt.name)
		}
		if timer.Quantity.Raw != tt.raw {
			t.Errorf("wrong raw quantity for %q: got: %q, want: %q", tt.source, timer.Quantity.Raw, tt.raw)
		}
		if timer.Quantity.Units != tt.units {
			t.Errorf("wrong units for %q: got: %q, want: %q", tt.source, timer.Quantity.Units, tt.units)
		}
	}
}

// TestLibraryIsQuiet guards the contract that parsing and marshaling never
// write to stdout.
func TestLibraryIsQuiet(t *testing.T) {
	out := captureStdout(t, func() {
		cooklang.NewTimer("~steep{5}")
		r, err := cooklang.Parse("Add @salt.\n")
		if err != nil {
			t.Errorf("Parse failed: %v", err)
		}
		if _, err := json.Marshal(r); err != nil {
			t.Errorf("json.Marshal failed: %v", err)
		}
	})
	if out != "" {
		t.Errorf("library wrote to stdout: %q", out)
	}
}

func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	defer r.Close()

	os.Stdout = w
	defer func() {
		os.Stdout = orig
	}()

	func() {
		defer w.Close()
		f()
	}()

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("failed to read pipe: %v", err)
	}
	return string(out)
}
