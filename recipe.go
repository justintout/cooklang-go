// Package cooklang parses Cooklang recipes.
package cooklang

import "strings"

// Section represents a recipe section introduced by "=" headers.
type Section struct {
	Name  string `json:"name" yaml:"name"`
	Steps []Step `json:"steps,omitempty" yaml:"steps,omitempty"`
	Notes []Note `json:"notes,omitempty" yaml:"notes,omitempty"`
}

// NewSection creates a Section, trimming any leading or trailing "=" markers
// and whitespace from name.
func NewSection(name string) Section {
	name = strings.TrimSpace(name)
	name = strings.Trim(name, leftSection)
	name = strings.TrimSpace(name)
	return Section{Name: name}
}

func (s Section) String() string {
	return s.Name
}

// Note represents a recipe note or background block introduced by ">".
type Note struct {
	Value   string `json:"value" yaml:"value"`
	Section string `json:"section,omitempty" yaml:"section,omitempty"`
}

// NewNote creates a Note with the given text value.
func NewNote(value string) Note {
	return Note{Value: value}
}

func (n Note) String() string {
	return n.Value
}

// Recipe is a parsed Cooklang recipe.
type Recipe struct {
	Name     string    `json:"name,omitempty"`
	Metadata Metadata  `json:"metadata"`
	Steps    []Step    `json:"steps"`
	Sections []Section `json:"sections,omitempty"`
	Notes    []Note    `json:"notes,omitempty"`
}

// AddSection appends a section to the recipe.
func (r *Recipe) AddSection(sec Section) {
	r.Sections = append(r.Sections, sec)
}

// AddNote appends a note to the recipe and associates it with the active
// section, if any.
func (r *Recipe) AddNote(n Note) {
	if len(r.Sections) > 0 {
		cur := &r.Sections[len(r.Sections)-1]
		if n.Section == "" {
			n.Section = cur.Name
		}
		cur.Notes = append(cur.Notes, n)
	}
	r.Notes = append(r.Notes, n)
}

// AddStep appends a step to the recipe, sets its step number, and associates
// it with the active section, if any.
func (r *Recipe) AddStep(s Step) {
	s.Number = len(r.Steps)
	if len(r.Sections) > 0 {
		cur := &r.Sections[len(r.Sections)-1]
		if s.Section == "" {
			s.Section = cur.Name
		}
		cur.Steps = append(cur.Steps, s)
	}
	r.Steps = append(r.Steps, s)
}

// Ingredients returns all ingredients across the recipe in order of appearance.
func (r Recipe) Ingredients() []Ingredient {
	var out []Ingredient
	for _, s := range r.Steps {
		for _, it := range s.Items {
			if v, ok := it.(Ingredient); ok {
				out = append(out, v)
			}
		}
	}
	return out
}

// Cookware returns all cookware across the recipe in order of appearance.
func (r Recipe) Cookware() []Cookware {
	var out []Cookware
	for _, s := range r.Steps {
		for _, it := range s.Items {
			if v, ok := it.(Cookware); ok {
				out = append(out, v)
			}
		}
	}
	return out
}

// Timers returns all timers across the recipe in order of appearance.
func (r Recipe) Timers() []Timer {
	var out []Timer
	for _, s := range r.Steps {
		for _, it := range s.Items {
			if v, ok := it.(Timer); ok {
				out = append(out, v)
			}
		}
	}
	return out
}
