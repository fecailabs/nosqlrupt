package cli

import "testing"

func TestParseScan(t *testing.T) {
	config, err := Parse([]string{"scan", "-d", `{"user":"x"}`, "-p", "user,pass", "--json", "http://host/api"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if config.Mode != "scan" || config.Body != `{"user":"x"}` || !config.JSON {
		t.Fatalf("unexpected config %+v", config)
	}
	if len(config.URLs) != 1 || config.URLs[0] != "http://host/api" {
		t.Fatalf("unexpected urls %v", config.URLs)
	}
	params := Params(config)
	if len(params) != 2 || params[0] != "user" || params[1] != "pass" {
		t.Fatalf("unexpected params %v", params)
	}
}

func TestParseModes(t *testing.T) {
	if _, err := Parse([]string{"bypass", "http://h"}); err != nil {
		t.Fatalf("bypass: %v", err)
	}
	if _, err := Parse([]string{"operators"}); err != nil {
		t.Fatalf("operators: %v", err)
	}
	if _, err := Parse([]string{"nope"}); err == nil {
		t.Fatal("unknown mode accepted")
	}
	if _, err := Parse([]string{}); err == nil {
		t.Fatal("empty args accepted")
	}
	if _, err := Parse([]string{"scan"}); err == nil {
		t.Fatal("scan without target accepted")
	}
}

func TestParseExtractFlags(t *testing.T) {
	config, err := Parse([]string{"extract", "-p", "user", "-true-status", "200", "-false-status", "401",
		"-charset", "lowerdigits", "-max-chars", "32", "-d", `{"user":"x"}`, "http://h"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if config.TrueStatus != 200 || config.FalseStatus != 401 || config.MaxChars != 32 {
		t.Fatalf("unexpected config %+v", config)
	}
	if Params(config)[0] != "user" {
		t.Fatal("param lost")
	}
}

func TestPartitionMixed(t *testing.T) {
	config, err := Parse([]string{"scan", "http://first", "-d", "a=b", "http://second", "-t", "5"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if config.Timeout != 5 || config.Body != "a=b" {
		t.Fatalf("unexpected config %+v", config)
	}
	if len(config.URLs) != 2 || config.URLs[0] != "http://first" || config.URLs[1] != "http://second" {
		t.Fatalf("unexpected urls %v", config.URLs)
	}
}
