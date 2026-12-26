package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/fecailabs/nosqlrupt/internal/extract"
	"github.com/fecailabs/nosqlrupt/internal/finding"
)

type Writer struct {
	target io.Writer
	color  bool
	json   bool
}

func New(target io.Writer, color, asJSON bool) *Writer {
	return &Writer{target: target, color: color, json: asJSON}
}

func (w *Writer) Report(findings []finding.Finding) error {
	if w.json {
		encoder := json.NewEncoder(w.target)
		encoder.SetIndent("", "  ")
		if findings == nil {
			findings = []finding.Finding{}
		}
		return encoder.Encode(findings)
	}
	for _, item := range findings {
		fmt.Fprintf(w.target, "%s %s %s %s\n", w.tag(item.Confidence), item.Kind, item.Param, item.Operator)
		fmt.Fprintf(w.target, "    payload %s\n", item.Payload)
		fmt.Fprintf(w.target, "    evidence %s\n", item.Evidence)
	}
	return nil
}

func (w *Writer) Extract(result extract.Result) error {
	if w.json {
		encoder := json.NewEncoder(w.target)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}
	fmt.Fprintf(w.target, "secret %s\n", result.Secret)
	fmt.Fprintf(w.target, "requests %d\n", result.Requests)
	for _, line := range result.Log {
		fmt.Fprintf(w.target, "    %s\n", line)
	}
	return nil
}

func (w *Writer) Summary(count, targets int) {
	fmt.Fprintf(w.target, "%d finding(s) across %d target(s)\n", count, targets)
}

func (w *Writer) tag(confidence string) string {
	label := strings.ToUpper(confidence)
	if !w.color {
		return "[" + label + "]"
	}
	code := "33"
	if confidence == "high" {
		code = "31"
	}
	return "\x1b[" + code + "m[" + label + "]\x1b[0m"
}
