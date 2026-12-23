package cooklang

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
)

// Quantity represents an amount for an ingredient or cookware, or a duration
// for a timer in Cooklang.
type Quantity struct {
	Value    float64
	HasValue bool
	Raw      string
	Units    string
}

func (q Quantity) String() string {
	if q.Units == "" {
		return q.Raw
	}
	if q.Raw == "" {
		return q.Units
	}
	return q.Raw + " " + q.Units
}

// Canonical renders the quantity as the canonical test format does: as the
// numeric value when one is present, and as written otherwise.
func (q Quantity) Canonical() string {
	if !q.HasValue {
		return q.Raw
	}
	return strconv.FormatFloat(q.Value, 'f', -1, 64)
}

func (q Quantity) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Quantity string `json:"quantity"`
		Units    string `json:"units"`
	}{
		Quantity: q.Raw,
		Units:    q.Units,
	})
}

func parseQuantity(source, defaultRaw string, defaultValue float64, hasDefault bool) Quantity {
	q := Quantity{
		Value:    defaultValue,
		HasValue: hasDefault,
		Raw:      defaultRaw,
	}

	inner := strings.TrimPrefix(source, leftQuantity)
	inner = strings.TrimSuffix(inner, rightQuantity)

	amount, units, _ := strings.Cut(inner, dividerQuantity)
	q.Units = strings.TrimSpace(units)

	amount = strings.TrimSpace(amount)
	if amount == "" {
		return q
	}

	if v, err := strconv.ParseFloat(amount, 64); err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
		q.Value = v
		q.HasValue = true
		q.Raw = amount
		return q
	}

	if v, ok := parseFraction(amount); ok {
		q.Value = v
		q.HasValue = true
		q.Raw = amount
		return q
	}

	q.Value = 0
	q.HasValue = false
	q.Raw = amount
	return q
}

// parseFraction parses "n/d" or "w n/d", tolerating spaces around the slash.
// Leading zeros on the numerator or denominator are rejected so values like
// "01/2" remain verbatim text.
func parseFraction(s string) (float64, bool) {
	left, right, ok := strings.Cut(s, "/")
	if !ok {
		return 0, false
	}

	denStr := strings.TrimSpace(right)
	if !isPositiveDigits(denStr) {
		return 0, false
	}
	den, err := strconv.ParseUint(denStr, 10, 64)
	if err != nil {
		return 0, false
	}

	parts := strings.Fields(left)
	var whole uint64
	var numStr string
	switch len(parts) {
	case 1:
		numStr = parts[0]
	case 2:
		if !isAllDigits(parts[0]) {
			return 0, false
		}
		whole, err = strconv.ParseUint(parts[0], 10, 64)
		if err != nil {
			return 0, false
		}
		numStr = parts[1]
	default:
		return 0, false
	}

	if !isPositiveDigits(numStr) {
		return 0, false
	}
	num, err := strconv.ParseUint(numStr, 10, 64)
	if err != nil {
		return 0, false
	}

	return float64(whole) + float64(num)/float64(den), true
}

func isPositiveDigits(s string) bool {
	if len(s) == 0 || s[0] < '1' || s[0] > '9' {
		return false
	}
	return isAllDigits(s)
}

func isAllDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func strictParseQuantity(source string) (Quantity, error) {
	if len(source) < 2 || source[0] != '{' || source[len(source)-1] != '}' {
		return Quantity{}, errors.New("quantity must be enclosed in braces")
	}
	inner := source[1 : len(source)-1]
	if inner == "" {
		return Quantity{}, errors.New("empty quantity not allowed in this context")
	}
	if !strings.Contains(inner, dividerQuantity) {
		return Quantity{}, errors.New("must have a quantity and unit in this context")
	}
	return parseQuantity(source, "", 0, false), nil
}
