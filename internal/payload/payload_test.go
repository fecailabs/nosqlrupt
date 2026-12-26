package payload

import (
	"encoding/json"
	"testing"
)

func TestOperatorsCorpus(t *testing.T) {
	operators := Operators()
	if len(operators) < 10 {
		t.Fatalf("expected at least 10 operators, got %d", len(operators))
	}
	seen := map[string]bool{}
	for _, operator := range operators {
		if seen[operator.Label] {
			t.Fatalf("duplicate operator label %s", operator.Label)
		}
		seen[operator.Label] = true
		if operator.Key == "" {
			t.Fatalf("operator %s has empty key", operator.Label)
		}
	}
}

func TestOperatorLiteralIsValidJSON(t *testing.T) {
	for _, operator := range Operators() {
		literal := operator.Literal()
		if !json.Valid([]byte(literal)) {
			t.Fatalf("operator %s literal is not valid JSON: %s", operator.Label, literal)
		}
	}
}

func TestByLabel(t *testing.T) {
	operator, found := ByLabel("regex-all")
	if !found {
		t.Fatal("regex-all operator not found")
	}
	if operator.Key != "$regex" {
		t.Fatalf("unexpected key %s", operator.Key)
	}
	if _, found := ByLabel("missing"); found {
		t.Fatal("unknown label should not be found")
	}
}
