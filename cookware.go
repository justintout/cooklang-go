package cooklang

import (
	"encoding/json"
	"strings"
)

// Cookware represents a tool used in a recipe.
type Cookware struct {
	Name     string
	Quantity Quantity
	Optional bool

	raw string
}

// NewCookware parses a Cooklang cookware definition. Default quantity is 1.
func NewCookware(source string) Cookware {
	c := Cookware{raw: source}
	s := strings.TrimSpace(strings.TrimPrefix(source, leftCookware))
	if rest, ok := strings.CutPrefix(s, optionalMarker); ok {
		c.Optional = true
		s = rest
	}
	qs := strings.IndexRune(s, '{')
	if qs == -1 {
		c.Name = strings.TrimSpace(s)
		c.Quantity = Quantity{Value: 1, HasValue: true, Raw: "1"}
		return c
	}
	c.Name = strings.TrimSpace(s[:qs])
	c.Quantity = parseQuantity(s[qs:], "1", 1, true)
	return c
}

func (Cookware) stepItem() {}

func (c Cookware) String() string {
	return c.raw
}

// DirectionItem converts the cookware to a DirectionItem.
func (c Cookware) DirectionItem() DirectionItem {
	return DirectionItem{
		Type:     "cookware",
		Name:     c.Name,
		Quantity: c.Quantity.Canonical(),
		Optional: c.Optional,
	}
}

// MarshalJSON implements json.Marshaler for Cookware.
func (c Cookware) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type     string `json:"type"`
		Name     string `json:"name"`
		Quantity string `json:"quantity"`
		Optional bool   `json:"optional,omitempty"`
	}{
		Type:     "cookware",
		Name:     c.Name,
		Quantity: c.Quantity.Raw,
		Optional: c.Optional,
	})
}
