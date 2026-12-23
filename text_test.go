package cooklang_test

import (
	"encoding/json"
	"testing"

	"github.com/justintout/cooklang-go"
)

func TestText(t *testing.T) {
	txt := cooklang.NewText("asdf")
	if txt.Value != "asdf" {
		t.Errorf("expected Text with value %q, got %+v", "asdf", txt)
	}
	b, err := json.Marshal(txt)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	if string(b) != `{"type":"text","value":"asdf"}` {
		t.Errorf("unexpected JSON: %s", b)
	}
}
