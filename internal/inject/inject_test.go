package inject

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/fecailabs/nosqlrupt/internal/payload"
)

const body = `{"user":"admin","pass":"wrong","profile":{"email":"a@b.c"},"count":5,"tags":["a"]}`

func TestLeaves(t *testing.T) {
	names, err := Leaves(body)
	if err != nil {
		t.Fatalf("leaves: %v", err)
	}
	want := []string{"pass", "profile.email", "user"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("unexpected leaves %v", names)
	}
}

func TestJSONVariants(t *testing.T) {
	variants, err := JSONVariants(body, nil, payload.Operators())
	if err != nil {
		t.Fatalf("variants: %v", err)
	}
	leaves, _ := Leaves(body)
	if len(variants) != len(leaves)*len(payload.Operators()) {
		t.Fatalf("expected %d variants, got %d", len(leaves)*len(payload.Operators()), len(variants))
	}
	for _, variant := range variants {
		if !json.Valid([]byte(variant.Body)) {
			t.Fatalf("variant %s body invalid json", variant.Label)
		}
		var doc map[string]any
		if err := json.Unmarshal([]byte(variant.Body), &doc); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if _, ok := doc["count"].(float64); !ok {
			t.Fatalf("non-string leaf %s was mutated", "count")
		}
	}
	target := variants[0]
	var doc map[string]any
	_ = json.Unmarshal([]byte(target.Body), &doc)
	if _, ok := doc["count"].(map[string]any); ok {
		t.Fatal("count should never become an operator")
	}
}

func TestJSONVariantsSelectedParam(t *testing.T) {
	variants, err := JSONVariants(body, []string{"pass"}, payload.Operators())
	if err != nil {
		t.Fatalf("variants: %v", err)
	}
	if len(variants) != len(payload.Operators()) {
		t.Fatalf("expected only pass param variants")
	}
	for _, variant := range variants {
		if variant.Param != "pass" {
			t.Fatalf("unexpected param %s", variant.Param)
		}
	}
}

func TestApplyDottedPath(t *testing.T) {
	encoded, err := Apply(body, "profile.email", map[string]any{"$regex": "^a"})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(encoded), &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	profile := doc["profile"].(map[string]any)
	email := profile["email"].(map[string]any)
	if email["$regex"] != "^a" {
		t.Fatalf("operator not applied: %v", email)
	}
	if _, err := Apply(body, "missing", "x"); err == nil {
		t.Fatal("expected error for unknown param")
	}
}

func TestFormVariants(t *testing.T) {
	raw := "user=admin&pass=wrong&keep=1"
	variants, err := FormVariants(raw, nil, payload.Operators())
	if err != nil {
		t.Fatalf("variants: %v", err)
	}
	if len(variants) != 3*len(payload.Operators()) {
		t.Fatalf("expected %d variants, got %d", 3*len(payload.Operators()), len(variants))
	}
	replacedOwnValue := map[string]bool{}
	for _, variant := range variants {
		if !variant.Form {
			t.Fatal("form variant not marked")
		}
		if !strings.Contains(variant.Payload, "[") {
			t.Fatalf("payload %q missing bracket syntax", variant.Payload)
		}
		field := variant.Param
		original := map[string]string{"user": "user=admin", "pass": "pass=wrong", "keep": "keep=1"}
		if !strings.Contains(variant.Body, original[field]) {
			replacedOwnValue[field] = true
		}
		if !strings.Contains(variant.Body, "keep=1") && field != "keep" {
			t.Fatalf("sibling pair lost: %s", variant.Body)
		}
	}
	if !replacedOwnValue["user"] || !replacedOwnValue["pass"] || !replacedOwnValue["keep"] {
		t.Fatalf("not every field had its value replaced: %v", replacedOwnValue)
	}
}

func TestFormApply(t *testing.T) {
	encoded, err := FormApply("user=admin&pass=wrong", "pass", "$ne", "")
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if encoded != "user=admin&pass%5B%24ne%5D=" {
		t.Fatalf("unexpected encoding %s", encoded)
	}
	encoded, err = FormApply("", "user", "$ne", "")
	if err != nil {
		t.Fatalf("apply empty: %v", err)
	}
	if encoded != "user%5B%24ne%5D=" {
		t.Fatalf("unexpected appended form %s", encoded)
	}
}

func TestQueryVariants(t *testing.T) {
	target := "http://host/search?q=x&page=1"
	variants, err := QueryVariants(target, []string{"q"}, payload.Operators())
	if err != nil {
		t.Fatalf("variants: %v", err)
	}
	if len(variants) != len(payload.Operators()) {
		t.Fatalf("expected %d variants", len(payload.Operators()))
	}
	found := false
	for _, variant := range variants {
		if strings.Contains(variant.Target, "q%5B%24ne%5D=") && strings.Contains(variant.Target, "page=1") {
			found = true
		}
	}
	if !found {
		t.Fatal("bracket query param missing from variants")
	}
}
