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

// render lays out a recipe as text wrapped to width.
func render(r cooklang.Recipe, width int) string {
	var b strings.Builder
	b.WriteString(heading.Render(r.Name) + "\n")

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

	// The recipe keeps its totals in maps, so the steps give the order.
	var ingredients, tools []string
	for _, s := range r.Steps {
		for _, i := range s.Ingredients {
			if !slices.Contains(ingredients, i.Name) {
				ingredients = append(ingredients, i.Name)
			}
		}
		for _, c := range s.Cookware {
			if !slices.Contains(tools, c.Name) {
				tools = append(tools, c.Name)
			}
		}
	}
	section(&b, "Ingredients", ingredients, r.Ingredients)
	section(&b, "Cookware", tools, r.Cookware)

	b.WriteString("\n" + heading.Render("Steps") + "\n")
	for _, s := range r.Steps {
		var line strings.Builder
		for _, d := range s.DirectionItems {
			switch d := d.(type) {
			case *cooklang.Text:
				line.WriteString(d.Value)
			case *cooklang.Ingredient:
				line.WriteString(ingredient.Render(d.Name))
			case *cooklang.Cookware:
				line.WriteString(cookware.Render(d.Name))
			case *cooklang.Timer:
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

func section(b *strings.Builder, title string, names []string, amounts map[string][]string) {
	if len(names) == 0 {
		return
	}
	b.WriteString("\n" + heading.Render(title) + "\n")
	for _, n := range names {
		fmt.Fprintf(b, "  • %s  %s\n", n, help.Render(strings.Join(amounts[n], " + ")))
	}
}
