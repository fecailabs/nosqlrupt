package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fecailabs/nosqlrupt/internal/banner"
	"github.com/fecailabs/nosqlrupt/internal/cli"
	"github.com/fecailabs/nosqlrupt/internal/extract"
	"github.com/fecailabs/nosqlrupt/internal/httpx"
	"github.com/fecailabs/nosqlrupt/internal/inject"
	"github.com/fecailabs/nosqlrupt/internal/output"
	"github.com/fecailabs/nosqlrupt/internal/payload"
	"github.com/fecailabs/nosqlrupt/internal/scan"
)

const version = "0.1.0"

func main() {
	config, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if config.Version {
		fmt.Println(version)
		return
	}
	color := !config.NoColor && isTerminal(os.Stderr)
	if !config.Quiet {
		fmt.Fprint(os.Stderr, banner.Render(version, color))
	}
	client := httpx.New(httpx.Options{
		Timeout:  seconds(config.Timeout),
		Insecure: config.Insecure,
		Proxy:    config.Proxy,
		Agent:    config.Agent,
		Headers:  config.Headers,
		Cookie:   config.Cookie,
	})
	switch config.Mode {
	case "operators":
		for _, operator := range payload.Operators() {
			fmt.Printf("%-16s %s\n", operator.Label, operator.Literal())
		}
	case "scan", "bypass":
		runScan(client, config)
	case "extract":
		runExtract(client, config)
	}
}

func runScan(client *httpx.Client, config *cli.Config) {
	target := config.URLs[0]
	params := cli.Params(config)
	operators := payload.Operators()
	contentType := ""
	var variants []inject.Variant
	var err error
	switch {
	case config.QueryMode:
		variants, err = inject.QueryVariants(target, params, operators)
	case isJSONBody(config.Body):
		variants, err = inject.JSONVariants(config.Body, params, operators)
		contentType = "application/json"
	case config.Body != "":
		variants, err = inject.FormVariants(config.Body, params, operators)
		contentType = "application/x-www-form-urlencoded"
	default:
		fmt.Fprintln(os.Stderr, "no injection point: pass -d JSON object, form encoding, or --query")
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "variants:", err)
		os.Exit(1)
	}
	method := methodFor(config)
	findings := scan.Run(client, target, config.Body, contentType, variants, scan.Options{
		Method:      method,
		Marker:      config.Marker,
		StopOnHigh:  config.Mode == "bypass",
		Concurrency: config.Concurrency,
	})
	sink := sinkFor(config)
	writer := output.New(sink, colorEnabled(config) && config.Output == "", config.JSON)
	if err := writer.Report(findings); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		os.Exit(1)
	}
	if !config.JSON && !config.Quiet && sink == os.Stdout {
		output.New(os.Stderr, colorEnabled(config), false).Summary(len(findings), 1)
	}
	if len(findings) == 0 {
		os.Exit(1)
	}
}

func runExtract(client *httpx.Client, config *cli.Config) {
	params := cli.Params(config)
	if len(params) != 1 {
		fmt.Fprintln(os.Stderr, "extract needs exactly one param via -p")
		os.Exit(2)
	}
	if config.QueryMode {
		fmt.Fprintln(os.Stderr, "extract needs a body param, query mode is not supported")
		os.Exit(2)
	}
	target := config.URLs[0]
	isForm := !isJSONBody(config.Body)
	if config.Body == "" {
		fmt.Fprintln(os.Stderr, "extract needs -d body")
		os.Exit(2)
	}
	contentType := "application/json"
	if isForm {
		contentType = "application/x-www-form-urlencoded"
	}
	result, err := extract.Run(client, target, config.Body, contentType, isForm, extract.Options{
		Param:       params[0],
		Method:      methodFor(config),
		Charset:     extract.ExpandCharset(config.Charset),
		TrueStatus:  config.TrueStatus,
		FalseStatus: config.FalseStatus,
		TrueMarker:  config.TrueMarker,
		FalseMarker: config.FalseMarker,
		MaxChars:    config.MaxChars,
	})
	if err != nil {
		if result.Requests > 0 {
			sink := sinkFor(config)
			writer := output.New(sink, colorEnabled(config) && config.Output == "", config.JSON)
			_ = writer.Extract(result)
		}
		fmt.Fprintln(os.Stderr, "extract:", err)
		os.Exit(1)
	}
	sink := sinkFor(config)
	writer := output.New(sink, colorEnabled(config) && config.Output == "", config.JSON)
	if err := writer.Extract(result); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		os.Exit(1)
	}
	if !config.JSON && !config.Quiet && sink == os.Stdout {
		fmt.Fprintf(os.Stderr, "%d requests, %d characters recovered\n", result.Requests, len(result.Secret))
	}
	if result.Secret == "" {
		os.Exit(1)
	}
}

func methodFor(config *cli.Config) string {
	if config.Body != "" || config.QueryMode {
		return "POST"
	}
	return "GET"
}

func isJSONBody(body string) bool {
	trimmed := strings.TrimSpace(body)
	return strings.HasPrefix(trimmed, "{")
}

func sinkFor(config *cli.Config) *os.File {
	if config.Output == "" {
		return os.Stdout
	}
	file, err := os.Create(config.Output)
	if err != nil {
		fmt.Fprintln(os.Stderr, "output file:", err)
		os.Exit(1)
	}
	return file
}

func colorEnabled(config *cli.Config) bool {
	return !config.NoColor && isTerminal(os.Stderr)
}

func seconds(count int) time.Duration {
	return time.Duration(count) * time.Second
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
