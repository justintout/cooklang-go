package main

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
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

func TestResizePreservesScroll(t *testing.T) {
	r, err := load("../pcook/example.cook", "latest")
	if err != nil {
		t.Fatal(err)
	}
	m := newModel([]list.Item{r})
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 60, Height: 6})
	m = updated.(model)
	m.page.ScrollDown(3)
	before := m.page.YOffset()
	if before == 0 {
		t.Fatal("expected viewport to scroll down")
	}
	updated, _ = m.Update(tea.WindowSizeMsg{Width: 60, Height: 6})
	m = updated.(model)
	if got := m.page.YOffset(); got != before {
		t.Errorf("resize reset scroll offset: got %d, want %d", got, before)
	}
}
