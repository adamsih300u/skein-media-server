package native

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/catalog"
)

// TestEditorBodyListsFileFields checks the fields owned by files reach the
// client, and that none is an empty list rather than null.
func TestEditorBodyListsFileFields(t *testing.T) {
	for want, ed := range map[string]catalog.ItemEditor{
		`"fromFiles":["genres","name"]`: {FromFiles: []string{"genres", "name"}},
		`"fromFiles":[]`:                {},
	} {
		b, err := json.Marshal(editorBody(ed))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("body %s lacks %s", b, want)
		}
	}
}
