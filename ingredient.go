package cooklang

import (
	"encoding/json"
	"strings"
)

// Ingredient represents an ingredient used in a recipe.
type Ingredient struct {
	Name        string
	Quantity    Quantity
	Optional    bool
	Preparation string

	raw string
}

// NewIngredient parses a Cooklang ingredient definition.
func NewIngredient(source string) Ingredient {
	i := Ingredient{raw: source}
	s := strings.TrimSpace(strings.TrimPrefix(source, leftIngredient))
	if rest, ok := strings.CutPrefix(s, optionalMarker); ok {
		i.Optional = true
		s = rest
	}
	if strings.HasSuffix(s, rightPreparation) {
		if qe := strings.IndexRune(s, '}'); qe >= 0 && qe+1 < len(s) && strings.HasPrefix(s[qe+1:], leftPreparation) {
			i.Preparation = strings.TrimSpace(s[qe+2 : len(s)-1])
			s = s[:qe+1]
		} else if qe < 0 {
			if ps := strings.IndexRune(s, '('); ps >= 0 {
				i.Preparation = strings.TrimSpace(s[ps+1 : len(s)-1])
				s = s[:ps]
			}
		}
	}
	if qs := strings.IndexRune(s, '{'); qs >= 0 {
		i.Name = strings.TrimSpace(s[:qs])
		i.Quantity = parseQuantity(s[qs:], "some", 0, false)
	} else {
		i.Name = strings.TrimSpace(s)
		i.Quantity = Quantity{Raw: "some"}
	}
	return i
}

// IsReference reports whether the ingredient references another Cooklang
// recipe via a relative path ("./" or "../").
func (i Ingredient) IsReference() bool {
	return strings.HasPrefix(i.Name, "./") || strings.HasPrefix(i.Name, "../")
}

// ReferencePath returns the relative path for a recipe reference ingredient,
// or an empty string if the ingredient is not a recipe reference.
func (i Ingredient) ReferencePath() string {
	if !i.IsReference() {
		return ""
	}
	return i.Name
}

func (Ingredient) stepItem() {}

func (i Ingredient) String() string {
	return i.raw
}

// DirectionItem converts the ingredient to a DirectionItem.
func (i Ingredient) DirectionItem() DirectionItem {
	return DirectionItem{
		Type:        "ingredient",
		Name:        i.Name,
		Quantity:    i.Quantity.Canonical(),
		Units:       i.Quantity.Units,
		Optional:    i.Optional,
		Preparation: i.Preparation,
	}
}

// MarshalJSON implements json.Marshaler for Ingredient.
func (i Ingredient) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type        string `json:"type"`
		Name        string `json:"name"`
		Quantity    string `json:"quantity"`
		Units       string `json:"units"`
		Optional    bool   `json:"optional,omitempty"`
		Preparation string `json:"preparation,omitempty"`
	}{
		Type:        "ingredient",
		Name:        i.Name,
		Quantity:    i.Quantity.Raw,
		Units:       i.Quantity.Units,
		Optional:    i.Optional,
		Preparation: i.Preparation,
	})
}
