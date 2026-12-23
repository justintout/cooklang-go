package cooklang_test

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/justintout/cooklang-go"
)

func TestParseFileWrapsError(t *testing.T) {
	_, err := cooklang.ParseFile("does-not-exist.cook")
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist, got: %v", err)
	}
}

func TestParseReader(t *testing.T) {
	r, err := cooklang.ParseReader(strings.NewReader("---\ntitle: Soup\n---\n\nBoil @water{1%l} for ~{5%minutes}.\n"))
	if err != nil {
		t.Fatalf("ParseReader failed: %v", err)
	}
	if r.Metadata["title"] != "Soup" {
		t.Errorf("got title %q, want %q", r.Metadata["title"], "Soup")
	}
	if len(r.Ingredients()) != 1 || len(r.Timers()) != 1 {
		t.Errorf("got %d ingredients and %d timers, want 1 each", len(r.Ingredients()), len(r.Timers()))
	}
}

func TestParseEdgeCases(t *testing.T) {
	t.Run("CRLF front matter and steps", func(t *testing.T) {
		r, err := cooklang.Parse("---\r\ntitle: Toast\r\n\r\nauthor: Bob\r\n---\r\n\r\nToast @bread{2}.\r\n\r\nServe.\r\n")
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		wantMeta := map[string]string{"title": "Toast", "author": "Bob"}
		if !reflect.DeepEqual(map[string]string(r.Metadata), wantMeta) {
			t.Errorf("got metadata %v, want %v", r.Metadata, wantMeta)
		}
		if len(r.Steps) != 2 {
			t.Errorf("got %d steps, want 2", len(r.Steps))
		}
	})

	t.Run("NUL byte does not truncate input", func(t *testing.T) {
		r, err := cooklang.Parse("before\x00 @salt{1%tsp}")
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if len(r.Ingredients()) != 1 || r.Ingredients()[0].Name != "salt" {
			t.Errorf("got ingredients %+v, want salt", r.Ingredients())
		}
	})

	t.Run("JSON includes timer type and lowercase keys", func(t *testing.T) {
		r, err := cooklang.Parse("Boil @water{1%l} in #pot for ~boil{5%minutes}.")
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatalf("json.Marshal failed: %v", err)
		}
		var out struct {
			Metadata map[string]string  `json:"metadata"`
			Steps    [][]map[string]any `json:"steps"`
		}
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		foundTimer := false
		for _, item := range out.Steps[0] {
			if item["type"] == "timer" && item["name"] == "boil" {
				foundTimer = true
			}
		}
		if !foundTimer {
			t.Errorf("timer missing type field in JSON: %s", b)
		}
	})
}

func TestSections(t *testing.T) {
	src := `= Dough
Mix @flour{200%g} and @water{100%ml}.

== Filling ==
Slice @apples{4}.

=== Assembly ===
Combine dough and filling.

==
Serve warm.
`
	r, err := cooklang.Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(r.Sections) != 4 {
		t.Fatalf("got %d sections, want 4", len(r.Sections))
	}
	wantNames := []string{"Dough", "Filling", "Assembly", ""}
	for i, want := range wantNames {
		if r.Sections[i].Name != want {
			t.Errorf("section[%d].Name = %q, want %q", i, r.Sections[i].Name, want)
		}
		if len(r.Sections[i].Steps) != 1 {
			t.Errorf("section[%d] step count = %d, want 1", i, len(r.Sections[i].Steps))
		}
	}
	if len(r.Steps) != 4 {
		t.Fatalf("got %d steps, want 4", len(r.Steps))
	}
	for i, want := range wantNames {
		if r.Steps[i].Section != want {
			t.Errorf("step[%d].Section = %q, want %q", i, r.Steps[i].Section, want)
		}
		if r.Steps[i].Number != i {
			t.Errorf("step[%d].Number = %d, want %d", i, r.Steps[i].Number, i)
		}
	}
}

func TestNotes(t *testing.T) {
	src := `> A single-line background note.

= Dough
> Keep the butter cold
and work quickly.

> First blockquote line.
> Second blockquote line.

Mix @flour{200%g} and @butter{100%g}.
`
	r, err := cooklang.Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(r.Notes) != 3 {
		t.Fatalf("got %d notes, want 3: %+v", len(r.Notes), r.Notes)
	}
	wantNotes := []struct {
		value   string
		section string
	}{
		{"A single-line background note.", ""},
		{"Keep the butter cold and work quickly.", "Dough"},
		{"First blockquote line. Second blockquote line.", "Dough"},
	}
	for i, want := range wantNotes {
		if r.Notes[i].Value != want.value {
			t.Errorf("note[%d].Value = %q, want %q", i, r.Notes[i].Value, want.value)
		}
		if r.Notes[i].Section != want.section {
			t.Errorf("note[%d].Section = %q, want %q", i, r.Notes[i].Section, want.section)
		}
	}
	if len(r.Steps) != 1 {
		t.Fatalf("got %d steps, want 1", len(r.Steps))
	}
}

func TestForcedLineBreaks(t *testing.T) {
	src := "Mix the dry ingredients:\\\n- @flour{200%g}\\\n- @sugar{50%g}\nand stir well.\n"
	r, err := cooklang.Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(r.Steps) != 1 {
		t.Fatalf("got %d steps, want 1", len(r.Steps))
	}
	want := []cooklang.DirectionItem{
		{Type: "text", Value: "Mix the dry ingredients:\n- "},
		{Type: "ingredient", Name: "flour", Quantity: "200", Units: "g"},
		{Type: "text", Value: "\n- "},
		{Type: "ingredient", Name: "sugar", Quantity: "50", Units: "g"},
		{Type: "text", Value: " and stir well."},
	}
	got := make([]cooklang.DirectionItem, 0, len(r.Steps[0].Items))
	for _, d := range r.Steps[0].Items {
		got = append(got, d.DirectionItem())
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got items:\n%+v\nwant:\n%+v", got, want)
	}
}

func TestOptionalAndPreparationInSteps(t *testing.T) {
	src := "Add @onion{1}(peeled and finely chopped), @garlic{}(minced), @?chives, and @?chilli flakes{1%pinch} into a #?splatter guard{}. Do not parse @? spaced or #? spaced as items.\n"
	r, err := cooklang.Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(r.Steps) != 1 {
		t.Fatalf("got %d steps, want 1", len(r.Steps))
	}
	s := r.Steps[0]
	ings := s.Ingredients()
	if len(ings) != 4 {
		t.Fatalf("got %d ingredients, want 4: %+v", len(ings), ings)
	}
	if ings[0].Name != "onion" || ings[0].Preparation != "peeled and finely chopped" || ings[0].Optional {
		t.Errorf("unexpected first ingredient: %+v", ings[0])
	}
	if ings[1].Name != "garlic" || ings[1].Preparation != "minced" || ings[1].Optional {
		t.Errorf("unexpected second ingredient: %+v", ings[1])
	}
	if ings[2].Name != "chives" || !ings[2].Optional {
		t.Errorf("unexpected third ingredient: %+v", ings[2])
	}
	if ings[3].Name != "chilli flakes" || !ings[3].Optional || ings[3].Quantity.Units != "pinch" {
		t.Errorf("unexpected fourth ingredient: %+v", ings[3])
	}
	cw := s.Cookware()
	if len(cw) != 1 {
		t.Fatalf("got %d cookware, want 1: %+v", len(cw), cw)
	}
	if cw[0].Name != "splatter guard" || !cw[0].Optional {
		t.Errorf("unexpected cookware: %+v", cw[0])
	}
	texts := s.Text()
	lastText := texts[len(texts)-1].Value
	if lastText != ". Do not parse @? spaced or #? spaced as items." {
		t.Errorf("unexpected trailing text: %q", lastText)
	}
}

func TestRecipeReferences(t *testing.T) {
	src := "Pour @./sauces/hollandaise{150%g} and @?./garnish/herbs{} over @./base.\n"
	r, err := cooklang.Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(r.Steps) != 1 {
		t.Fatalf("got %d steps, want 1", len(r.Steps))
	}
	ings := r.Steps[0].Ingredients()
	if len(ings) != 3 {
		t.Fatalf("got %d ingredients, want 3: %+v", len(ings), ings)
	}
	if ings[0].Name != "./sauces/hollandaise" || !ings[0].IsReference() || ings[0].ReferencePath() != "./sauces/hollandaise" || ings[0].Optional {
		t.Errorf("unexpected ref 0: %+v", ings[0])
	}
	if ings[1].Name != "./garnish/herbs" || !ings[1].IsReference() || !ings[1].Optional {
		t.Errorf("unexpected ref 1: %+v", ings[1])
	}
	if ings[2].Name != "./base" || !ings[2].IsReference() || ings[2].Optional {
		t.Errorf("unexpected ref 2: %+v", ings[2])
	}
}

// TestMetadataLines covers what the version 5 suites have nothing to say
// about: the marker counts only at a line start, an empty one is no entry,
// and a marker that is comment text or mid-line keeps its text.
func TestMetadataLines(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		metadata map[string]string
		steps    []string
	}{
		{
			"an entry holds the text after the marker",
			">> sourced: babooshka\nAdd @salt.",
			map[string]string{"sourced": "babooshka"},
			[]string{"Add ."},
		},
		{
			"the last line needs no newline",
			">> sourced: babooshka",
			map[string]string{"sourced": "babooshka"},
			nil,
		},
		{
			"the marker counts only at a line start",
			"hello >> sourced: babooshka",
			map[string]string{},
			[]string{"hello >> sourced: babooshka"},
		},
		{
			"a bare marker is no entry",
			">>\nAdd @salt.",
			map[string]string{},
			[]string{"Add ."},
		},
		{
			"a marker inside a comment is comment text",
			"[- >> sourced: babooshka -]\nAdd @salt.",
			map[string]string{},
			[]string{"Add ."},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := cooklang.SpecV5.Parse(tt.source)
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}
			if !reflect.DeepEqual(map[string]string(r.Metadata), tt.metadata) {
				t.Errorf("wrong metadata for %q: got: %v, want: %v", tt.source, r.Metadata, tt.metadata)
			}
			var steps []string
			for _, s := range r.Steps {
				var text string
				for _, txt := range s.Text() {
					text += txt.Value
				}
				steps = append(steps, text)
			}
			if !reflect.DeepEqual(steps, tt.steps) {
				t.Errorf("wrong steps for %q: got: %q, want: %q", tt.source, steps, tt.steps)
			}
		})
	}
}

// TestEmptyFrontMatter covers a front matter block holding nothing, where the
// closing fence follows the opening one.
func TestEmptyFrontMatter(t *testing.T) {
	r, err := cooklang.Parse("---\n---\nAdd @salt.")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(r.Metadata) != 0 {
		t.Errorf("empty front matter produced metadata: %v", r.Metadata)
	}
	if len(r.Steps) != 1 {
		t.Errorf("got %d steps, want 1", len(r.Steps))
	}
}
