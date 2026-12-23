package cooklang

import (
	"encoding/json"
	"strings"
)

// Timer represents a timer used in a recipe.
type Timer struct {
	Name     string
	Quantity Quantity

	raw string
}

// NewTimer parses a Cooklang timer definition. A timer without a duration,
// such as "~rest", has an empty quantity.
func NewTimer(source string) Timer {
	t := Timer{raw: source}
	s := strings.TrimPrefix(source, leftTimer)
	qs := strings.IndexRune(s, '{')
	if qs == -1 {
		t.Name = strings.TrimSpace(s)
		return t
	}
	t.Name = strings.TrimSpace(s[:qs])
	if q, err := strictParseQuantity(s[qs:]); err == nil {
		t.Quantity = q
	} else {
		t.Quantity = parseQuantity(s[qs:], "", 0, false)
	}
	return t
}

func (Timer) stepItem() {}

func (t Timer) String() string {
	return t.raw
}

// DirectionItem converts the timer to a DirectionItem.
func (t Timer) DirectionItem() DirectionItem {
	return DirectionItem{
		Type:     "timer",
		Name:     t.Name,
		Quantity: t.Quantity.Canonical(),
		Units:    t.Quantity.Units,
	}
}

// MarshalJSON implements json.Marshaler for Timer.
func (t Timer) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type     string `json:"type"`
		Name     string `json:"name,omitempty"`
		Quantity string `json:"quantity"`
		Units    string `json:"units"`
	}{
		Type:     "timer",
		Name:     t.Name,
		Quantity: t.Quantity.Raw,
		Units:    t.Quantity.Units,
	})
}
