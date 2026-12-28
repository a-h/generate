package test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/a-h/generate/test/hyphenated_gen"
)

func TestRequiredHyphenatedProperty(t *testing.T) {
	var cert hyphenated.Certificate
	if err := json.Unmarshal([]byte(`{"key-url":"example"}`), &cert); err != nil {
		t.Fatal(err)
	}
	if cert.KeyUrl != "example" {
		t.Fatalf("key-url decoded as %q", cert.KeyUrl)
	}
	if err := json.Unmarshal([]byte(`{}`), &cert); err == nil || !strings.Contains(err.Error(), "key-url") {
		t.Fatalf("expected missing key-url error, got %v", err)
	}
}
