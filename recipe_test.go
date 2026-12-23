package cooklang_test

import (
	"testing"

	"github.com/justintout/cooklang-go"
)

// A symbol at the start of a line introduces its construct wherever the line
// falls in the file, not only on the first line, and a file without a
// trailing newline keeps its last step.
func TestSymbolsAtLineStart(t *testing.T) {
	tests := []struct {
		name   string
		source string
		check  func(cooklang.Recipe) bool
	}{
		{
			"ingredient",
			"some text\n@salt{1%tsp}\n",
			func(r cooklang.Recipe) bool {
				ings := r.Ingredients()
				return len(ings) == 1 && ings[0].Name == "salt"
			},
		},
		{
			"cookware",
			"some text\n#bowl{2}\n",
			func(r cooklang.Recipe) bool {
				cw := r.Cookware()
				return len(cw) == 1 && cw[0].Name == "bowl"
			},
		},
		{
			"timer",
			"some text\n~{5%minutes}\n",
			func(r cooklang.Recipe) bool { return len(r.Timers()) == 1 },
		},
		{
			"line comment",
			"some text\n-- a comment\n",
			func(r cooklang.Recipe) bool { return len(r.Steps) == 1 },
		},
		{
			"block comment",
			"some text\n[- a comment -]\n",
			func(r cooklang.Recipe) bool { return len(r.Steps) == 1 },
		},
		{
			"last step without a trailing newline",
			"first\n\nAdd @salt.",
			func(r cooklang.Recipe) bool { return len(r.Steps) == 2 },
		},
		{
			"section header at line start",
			"first\n== Filling ==\nAdd @salt.",
			func(r cooklang.Recipe) bool {
				return len(r.Sections) == 1 && r.Sections[0].Name == "Filling" && len(r.Steps) == 2
			},
		},
		{
			"note at line start",
			"first\n\n> Keep warm.\n\nAdd @salt.",
			func(r cooklang.Recipe) bool {
				return len(r.Notes) == 1 && r.Notes[0].Value == "Keep warm." && len(r.Steps) == 2
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := cooklang.Parse(tt.source)
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}
			if !tt.check(r) {
				t.Errorf("%q did not parse as expected: %+v", tt.source, r)
			}
		})
	}
}

func TestNewIngredient(t *testing.T) {
	tests := []struct {
		source string
		want   cooklang.Ingredient
	}{
		{
			"@eggs",
			cooklang.Ingredient{Name: "eggs", Quantity: cooklang.Quantity{Raw: "some"}},
		},
		{
			"@whole milk{1 1/2%cup}",
			cooklang.Ingredient{Name: "whole milk", Quantity: cooklang.Quantity{Value: 1.5, HasValue: true, Raw: "1 1/2", Units: "cup"}},
		},
		{
			"@?chives",
			cooklang.Ingredient{Name: "chives", Optional: true, Quantity: cooklang.Quantity{Raw: "some"}},
		},
		{
			"@?chilli flakes{1%pinch}",
			cooklang.Ingredient{Name: "chilli flakes", Optional: true, Quantity: cooklang.Quantity{Value: 1, HasValue: true, Raw: "1", Units: "pinch"}},
		},
		{
			"@onion{1}(peeled and finely chopped)",
			cooklang.Ingredient{Name: "onion", Preparation: "peeled and finely chopped", Quantity: cooklang.Quantity{Value: 1, HasValue: true, Raw: "1"}},
		},
		{
			"@garlic{}(minced)",
			cooklang.Ingredient{Name: "garlic", Preparation: "minced", Quantity: cooklang.Quantity{Raw: "some"}},
		},
		{
			"@?./sauces/tomato sauce{200%g}",
			cooklang.Ingredient{Name: "./sauces/tomato sauce", Optional: true, Quantity: cooklang.Quantity{Value: 200, HasValue: true, Raw: "200", Units: "g"}},
		},
	}
	for _, tt := range tests {
		i := cooklang.NewIngredient(tt.source)
		if i.Name != tt.want.Name || i.Quantity != tt.want.Quantity || i.Optional != tt.want.Optional || i.Preparation != tt.want.Preparation {
			t.Errorf("NewIngredient(%q) = %+v, want %+v", tt.source, i, tt.want)
		}
	}
}

func TestNewCookware(t *testing.T) {
	tests := []struct {
		source string
		want   cooklang.Cookware
	}{
		{
			"#frying pan{}",
			cooklang.Cookware{Name: "frying pan", Quantity: cooklang.Quantity{Value: 1, HasValue: true, Raw: "1"}},
		},
		{
			"#Oven",
			cooklang.Cookware{Name: "Oven", Quantity: cooklang.Quantity{Value: 1, HasValue: true, Raw: "1"}},
		},
		{
			"#bowls{3}",
			cooklang.Cookware{Name: "bowls", Quantity: cooklang.Quantity{Value: 3, HasValue: true, Raw: "3"}},
		},
		{
			"#?splatter guard{}",
			cooklang.Cookware{Name: "splatter guard", Optional: true, Quantity: cooklang.Quantity{Value: 1, HasValue: true, Raw: "1"}},
		},
		{
			"#?lid",
			cooklang.Cookware{Name: "lid", Optional: true, Quantity: cooklang.Quantity{Value: 1, HasValue: true, Raw: "1"}},
		},
	}
	for _, tt := range tests {
		c := cooklang.NewCookware(tt.source)
		if c.Name != tt.want.Name || c.Quantity != tt.want.Quantity || c.Optional != tt.want.Optional {
			t.Errorf("NewCookware(%q) = %+v, want %+v", tt.source, c, tt.want)
		}
	}
}
