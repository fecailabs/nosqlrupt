package cli

import (
	"flag"
	"fmt"
	"strings"
)

type Config struct {
	Mode        string
	URLs        []string
	Body        string
	Params      string
	Headers     []string
	Cookie      string
	Marker      string
	Charset     string
	TrueStatus  int
	FalseStatus int
	TrueMarker  string
	FalseMarker string
	MaxChars    int
	Concurrency int
	Timeout     int
	Insecure    bool
	Proxy       string
	Agent       string
	JSON        bool
	Output      string
	NoColor     bool
	Quiet       bool
	QueryMode   bool
	Version     bool
}

type headerList struct{ values *[]string }

func (h headerList) String() string { return "" }
func (h headerList) Set(v string) error {
	*h.values = append(*h.values, v)
	return nil
}

func Parse(args []string) (*Config, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("no mode supplied: scan, bypass, extract, operators, help, version")
	}
	mode := args[0]
	switch mode {
	case "scan", "bypass", "extract", "operators", "help", "version":
	default:
		return nil, fmt.Errorf("unknown mode %q", mode)
	}
	config := &Config{Mode: mode}
	set := flag.NewFlagSet("nosqlrupt", flag.ContinueOnError)
	set.StringVar(&config.Body, "d", "", "request body, JSON object or form encoding")
	set.StringVar(&config.Params, "p", "", "comma-separated params to test (default: all)")
	set.Var(headerList{&config.Headers}, "H", "custom header, repeatable")
	set.StringVar(&config.Cookie, "b", "", "cookie header")
	set.StringVar(&config.Marker, "marker", "", "body marker that counts as success")
	set.StringVar(&config.Charset, "charset", "lowerdigits", "extraction charset preset or literal set")
	set.IntVar(&config.TrueStatus, "true-status", 0, "status code counting as a true answer")
	set.IntVar(&config.FalseStatus, "false-status", 0, "status code counting as a false answer")
	set.StringVar(&config.TrueMarker, "true-marker", "", "body marker for a true answer")
	set.StringVar(&config.FalseMarker, "false-marker", "", "body marker for a false answer")
	set.IntVar(&config.MaxChars, "max-chars", 64, "maximum characters to extract")
	set.IntVar(&config.Concurrency, "c", 8, "concurrent requests")
	set.IntVar(&config.Timeout, "t", 10, "per-request timeout in seconds")
	set.BoolVar(&config.Insecure, "k", false, "skip TLS certificate verification")
	set.StringVar(&config.Proxy, "proxy", "", "HTTP or SOCKS proxy URL")
	set.StringVar(&config.Agent, "a", "nosqlrupt", "User-Agent")
	set.BoolVar(&config.JSON, "json", false, "write results as JSON")
	set.StringVar(&config.Output, "o", "", "write output to a file")
	set.BoolVar(&config.NoColor, "nc", false, "disable coloured output")
	set.BoolVar(&config.Quiet, "q", false, "suppress the banner")
	set.BoolVar(&config.QueryMode, "query", false, "inject into URL query parameters instead of the body")
	set.BoolVar(&config.Version, "version", false, "print the version and exit")

	flagArgs, positional := partition(args[1:])
	if err := set.Parse(flagArgs); err != nil {
		return nil, err
	}
	config.URLs = append(positional, set.Args()...)
	if (config.Mode == "scan" || config.Mode == "bypass" || config.Mode == "extract") && len(config.URLs) == 0 {
		return nil, fmt.Errorf("no target supplied")
	}
	return config, nil
}

func Params(config *Config) []string {
	if strings.TrimSpace(config.Params) == "" {
		return nil
	}
	var names []string
	for _, part := range strings.Split(config.Params, ",") {
		name := strings.TrimSpace(part)
		if name != "" {
			names = append(names, name)
		}
	}
	return names
}

func partition(args []string) ([]string, []string) {
	valueFlags := map[string]bool{
		"d": true, "p": true, "H": true, "b": true, "marker": true, "charset": true,
		"true-status": true, "false-status": true, "true-marker": true, "false-marker": true,
		"max-chars": true, "c": true, "t": true, "proxy": true, "a": true, "o": true,
	}
	var flagArgs []string
	var positional []string
	for index := 0; index < len(args); index++ {
		token := args[index]
		if strings.HasPrefix(token, "-") && token != "-" {
			flagArgs = append(flagArgs, token)
			name := strings.TrimLeft(token, "-")
			if !strings.Contains(name, "=") && valueFlags[name] && index+1 < len(args) {
				index++
				flagArgs = append(flagArgs, args[index])
			}
			continue
		}
		positional = append(positional, token)
	}
	return flagArgs, positional
}
