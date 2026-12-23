package main

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/justintout/cooklang-go"
)

var (
	heading    = lipgloss.NewStyle().Bold(true)
	ingredient = lipgloss.NewStyle().Bold(true)
	cookware   = lipgloss.NewStyle().Underline(true)
	timer      = lipgloss.NewStyle().Italic(true)
	help       = lipgloss.NewStyle().Faint(true)
)

type summaryItem struct {
	name    string
	amounts []string
}

// render lays out a recipe as text wrapped to width.
func render(r cooklang.Recipe, width int) string {
	var b strings.Builder
	b.WriteString(heading.Render(r.Name))
	b.WriteByte('\n')

	keys := make([]string, 0, len(r.Metadata))
	for k := range r.Metadata {
		if k != "title" {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "%s: %s\n", k, r.Metadata[k])
	}

	section(&b, "Ingredients", groupIngredients(r.Ingredients()))
	section(&b, "Cookware", groupCookware(r.Cookware()))

	b.WriteByte('\n')
	b.WriteString(heading.Render("Steps"))
	b.WriteByte('\n')
	for _, s := range r.Steps {
		var line strings.Builder
		for _, d := range s.Items {
			switch d := d.(type) {
			case cooklang.Text:
				line.WriteString(d.Value)
			case cooklang.Ingredient:
				line.WriteString(ingredient.Render(d.Name))
			case cooklang.Cookware:
				line.WriteString(cookware.Render(d.Name))
			case cooklang.Timer:
				line.WriteString(timer.Render(strings.TrimSpace(d.Name + " " + d.Quantity.String())))
			}
		}
		text := ansi.Wordwrap(strings.TrimSpace(line.String()), max(width-4, 20), "")
		// Indent continuation lines under the step's text.
		text = strings.ReplaceAll(text, "\n", "\n    ")
		fmt.Fprintf(&b, "\n%2d. %s\n", s.Number+1, text)
	}
	return b.String()
}

func groupIngredients(items []cooklang.Ingredient) []summaryItem {
	var out []summaryItem
	index := make(map[string]int, len(items))
	for _, it := range items {
		if idx, ok := index[it.Name]; ok {
			out[idx].amounts = append(out[idx].amounts, it.Quantity.String())
			continue
		}
		index[it.Name] = len(out)
		out = append(out, summaryItem{name: it.Name, amounts: []string{it.Quantity.String()}})
	}
	return out
}

func groupCookware(items []cooklang.Cookware) []summaryItem {
	var out []summaryItem
	index := make(map[string]int, len(items))
	for _, it := range items {
		if idx, ok := index[it.Name]; ok {
			out[idx].amounts = append(out[idx].amounts, it.Quantity.String())
			continue
		}
		index[it.Name] = len(out)
		out = append(out, summaryItem{name: it.Name, amounts: []string{it.Quantity.String()}})
	}
	return out
}

func section(b *strings.Builder, title string, items []summaryItem) {
	if len(items) == 0 {
		return
	}
	b.WriteByte('\n')
	b.WriteString(heading.Render(title))
	b.WriteByte('\n')
	for _, it := range items {
		fmt.Fprintf(b, "  • %s  %s\n", it.name, help.Render(strings.Join(it.amounts, " + ")))
	}
}
