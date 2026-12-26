package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/fecailabs/nosqlrupt/internal/extract"
	"github.com/fecailabs/nosqlrupt/internal/finding"
)

func TestReportText(t *testing.T) {
	buffer := &bytes.Buffer{}
	writer := New(buffer, false, false)
	findings := []finding.Finding{{
		Kind:       "access-improved",
		Param:      "pass",
		Operator:   "ne-empty",
		Payload:    `{"$ne": ""}`,
		Confidence: "high",
		Evidence:   "status 401 to 200",
	}}
	if err := writer.Report(findings); err != nil {
		t.Fatalf("report: %v", err)
	}
	text := buffer.String()
	if !strings.Contains(text, "[HIGH]") || !strings.Contains(text, "ne-empty") || !strings.Contains(text, "status 401 to 200") {
		t.Fatalf("unexpected text output:\n%s", text)
	}
}

func TestReportJSON(t *testing.T) {
	buffer := &bytes.Buffer{}
	writer := New(buffer, false, true)
	findings := []finding.Finding{{Kind: "marker", Param: "user", Operator: "gt-empty", Confidence: "medium"}}
	if err := writer.Report(findings); err != nil {
		t.Fatalf("report: %v", err)
	}
	var decoded []finding.Finding
	if err := json.Unmarshal(buffer.Bytes(), &decoded); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(decoded) != 1 || decoded[0].Param != "user" {
		t.Fatalf("unexpected decode %+v", decoded)
	}
	buffer.Reset()
	if err := New(buffer, false, true).Report(nil); err != nil {
		t.Fatalf("report nil: %v", err)
	}
	var empty []finding.Finding
	if err := json.Unmarshal(buffer.Bytes(), &empty); err != nil {
		t.Fatalf("nil findings must encode as empty list: %v", err)
	}
}

func TestExtractOutput(t *testing.T) {
	buffer := &bytes.Buffer{}
	writer := New(buffer, false, true)
	result := extract.Result{Secret: "s3cr3t", Requests: 42, Log: []string{"final confirmation ok"}}
	if err := writer.Extract(result); err != nil {
		t.Fatalf("extract: %v", err)
	}
	var decoded extract.Result
	if err := json.Unmarshal(buffer.Bytes(), &decoded); err != nil {
		t.Fatalf("json: %v", err)
	}
	if decoded.Secret != "s3cr3t" || decoded.Requests != 42 {
		t.Fatalf("unexpected decode %+v", decoded)
	}
	buffer.Reset()
	_ = New(buffer, false, false).Extract(result)
	text := buffer.String()
	if !strings.Contains(text, "secret s3cr3t") || !strings.Contains(text, "requests 42") {
		t.Fatalf("unexpected text output:\n%s", text)
	}
}
