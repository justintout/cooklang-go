package cooklang

// Item is a single element in a recipe step: Text, Ingredient, Cookware, or
// Timer.
type Item interface {
	DirectionItem() DirectionItem
	stepItem()
}

// DirectionItem is the flattened canonical representation of a step item.
type DirectionItem struct {
	Type        string `json:"type" yaml:"type"`
	Name        string `json:"name,omitempty" yaml:"name,omitempty"`
	Quantity    string `json:"quantity,omitempty" yaml:"quantity,omitempty"`
	Units       string `json:"units,omitempty" yaml:"units,omitempty"`
	Value       string `json:"value,omitempty" yaml:"value,omitempty"`
	Optional    bool   `json:"optional,omitempty" yaml:"optional,omitempty"`
	Preparation string `json:"preparation,omitempty" yaml:"preparation,omitempty"`
}
