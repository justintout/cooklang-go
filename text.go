package cooklang

import "encoding/json"

// Text represents plain text in a recipe step.
type Text struct {
	Value string
}

// NewText creates a Text item with the given value.
func NewText(value string) Text {
	return Text{Value: value}
}

func (Text) stepItem() {}

func (t Text) String() string {
	return t.Value
}

// DirectionItem converts the text to a DirectionItem.
func (t Text) DirectionItem() DirectionItem {
	return DirectionItem{
		Type:  "text",
		Value: t.Value,
	}
}

// MarshalJSON implements json.Marshaler for Text.
func (t Text) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}{
		Type:  "text",
		Value: t.Value,
	})
}
