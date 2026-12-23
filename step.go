package cooklang

import (
	"encoding/json"
	"fmt"
)

// Step represents a single step of a recipe.
type Step struct {
	Number  int
	Section string
	Items   []Item
}

func (s Step) String() string {
	return fmt.Sprintf("#%d: %v", s.Number, s.Items)
}

// IsZero reports whether the step has no items.
func (s Step) IsZero() bool {
	return len(s.Items) == 0
}

// Add appends an item to the step.
func (s *Step) Add(item Item) {
	s.Items = append(s.Items, item)
}

// addJoinedText appends text that continues preceding text, such as across
// a soft or forced line break inside a paragraph step.
func (s *Step) addJoinedText(t Text) {
	if n := len(s.Items); n > 0 {
		if prev, ok := s.Items[n-1].(Text); ok {
			s.Items[n-1] = Text{Value: prev.Value + t.Value}
			return
		}
	}
	s.Items = append(s.Items, t)
}

// Ingredients returns the ingredients used in this step in order of appearance.
func (s Step) Ingredients() []Ingredient {
	var out []Ingredient
	for _, it := range s.Items {
		if v, ok := it.(Ingredient); ok {
			out = append(out, v)
		}
	}
	return out
}

// Cookware returns the cookware used in this step in order of appearance.
func (s Step) Cookware() []Cookware {
	var out []Cookware
	for _, it := range s.Items {
		if v, ok := it.(Cookware); ok {
			out = append(out, v)
		}
	}
	return out
}

// Timers returns the timers used in this step in order of appearance.
func (s Step) Timers() []Timer {
	var out []Timer
	for _, it := range s.Items {
		if v, ok := it.(Timer); ok {
			out = append(out, v)
		}
	}
	return out
}

// Text returns the plain text items in this step in order of appearance.
func (s Step) Text() []Text {
	var out []Text
	for _, it := range s.Items {
		if v, ok := it.(Text); ok {
			out = append(out, v)
		}
	}
	return out
}

// MarshalJSON implements json.Marshaler for Step.
func (s Step) MarshalJSON() ([]byte, error) {
	if s.Items == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(s.Items)
}
