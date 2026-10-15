package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestRender(t *testing.T) {
	r, err := load("../pcook/example.cook", "latest")
	if err != nil {
		t.Fatal(err)
	}
	got := ansi.Strip(render(r.Recipe, 80))
	for _, want := range []string{
		"example\n",
		"  • flour  125 g\n",
		"  • large non-stick frying pan  1\n",
		"\n 2. Pour into a bowl and leave to stand for 15 minutes.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("render is missing %q:\n%s", want, got)
		}
	}
}
