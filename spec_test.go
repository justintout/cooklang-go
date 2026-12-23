package cooklang_test

import (
	"testing"

	"github.com/justintout/cooklang-go"
)

func TestDetect(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   cooklang.Spec
	}{
		{"front matter", "---\nsourced: babooshka\n---\n\nAdd @salt.", cooklang.SpecV7},
		{"a metadata line", ">> sourced: babooshka\nAdd @salt.", cooklang.SpecV5},
		{"neither signal", "Add @salt.", cooklang.SpecV7},
		{"a marker inside a comment", "[- >> sourced: babooshka -]\nAdd @salt.", cooklang.SpecV7},
		{"front matter holding a marker", "---\n>> note: keep the pan hot\n---\n\nAdd @salt.", cooklang.SpecV7},
		{"a dash line that is no fence", "--- see below\nAdd @salt.", cooklang.SpecV7},
		{"a marker with no colon", ">> see below\nAdd @salt.", cooklang.SpecV7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cooklang.Detect(tt.source); got != tt.want {
				t.Errorf("Detect(%q) = %s, want %s", tt.source, got, tt.want)
			}
		})
	}
}

func TestParseVersion(t *testing.T) {
	tests := []struct {
		in   string
		want cooklang.Spec
	}{
		{"5", cooklang.SpecV5},
		{"6", cooklang.SpecV5},
		{"7", cooklang.SpecV7},
		{"latest", cooklang.SpecV7},
		{"LATEST", cooklang.SpecV7},
	}
	for _, tt := range tests {
		got, err := cooklang.ParseVersion(tt.in)
		if err != nil {
			t.Errorf("ParseVersion(%q) returned error: %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseVersion(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
	if _, err := cooklang.ParseVersion("8"); err == nil {
		t.Error("expected error for unknown version")
	}
}

func TestSpecParseRejectsUnknownVersion(t *testing.T) {
	if _, err := cooklang.Spec(0).Parse("Add @salt."); err == nil {
		t.Error("expected an error for an unknown spec version")
	}
}
