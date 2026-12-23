package cooklang

import "testing"

func TestParseQuantity(t *testing.T) {
	tests := []struct {
		source     string
		defaultRaw string
		defaultVal float64
		hasDefault bool

		value    float64
		hasValue bool
		raw      string
		units    string
	}{
		{"{}", "some", 0, false, 0, false, "some", ""},
		{"", "some", 0, false, 0, false, "some", ""},
		{"{3}", "some", 0, false, 3, true, "3", ""},
		{"{3.5%cups}", "some", 0, false, 3.5, true, "3.5", "cups"},
		{"{1 1/2%oz.}", "some", 0, false, 1.5, true, "1 1/2", "oz."},
		{"{a few%sprigs}", "some", 0, false, 0, false, "a few", "sprigs"},
		{"{%pounds}", "some", 0, false, 0, false, "some", "pounds"},
		{"{10%minutes}", "some", 0, false, 10, true, "10", "minutes"},
		{"{01/2%cup}", "some", 0, false, 0, false, "01/2", "cup"},
		{"{1 / 2%cup}", "some", 0, false, 0.5, true, "1 / 2", "cup"},
	}
	for _, tt := range tests {
		q := parseQuantity(tt.source, tt.defaultRaw, tt.defaultVal, tt.hasDefault)
		if q.Value != tt.value || q.HasValue != tt.hasValue {
			t.Errorf("numeric quantity for %q incorrect: got (%.2f, %v), want (%.2f, %v)", tt.source, q.Value, q.HasValue, tt.value, tt.hasValue)
		}
		if q.Raw != tt.raw {
			t.Errorf("raw quantity for %q incorrect: got %q, want %q", tt.source, q.Raw, tt.raw)
		}
		if q.Units != tt.units {
			t.Errorf("units for %q incorrect: got %q, want %q", tt.source, q.Units, tt.units)
		}
	}
}
