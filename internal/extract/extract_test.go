package extract

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/fecailabs/nosqlrupt/internal/httpx"
)

const secret = "s3cr3t"

func gateServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		var doc map[string]any
		_ = json.Unmarshal(data, &doc)
		value := doc["user"]
		if operator, ok := value.(map[string]any); ok {
			pattern, has := operator["$regex"].(string)
			if has {
				matched, err := regexp.MatchString(pattern, secret)
				if err == nil && matched {
					_, _ = w.Write([]byte("granted"))
					return
				}
				w.WriteHeader(401)
				_, _ = w.Write([]byte("denied"))
				return
			}
		}
		if text, ok := value.(string); ok && text == secret {
			_, _ = w.Write([]byte("granted"))
			return
		}
		w.WriteHeader(401)
		_, _ = w.Write([]byte("denied"))
	}))
}

func TestExpandCharset(t *testing.T) {
	if ExpandCharset("digits") != "0123456789" {
		t.Fatal("digits preset wrong")
	}
	if ExpandCharset("abc") != "abc" {
		t.Fatal("literal charset should pass through")
	}
}

func TestRunRecoversSecret(t *testing.T) {
	server := gateServer()
	defer server.Close()
	client := httpx.New(httpx.Options{Timeout: 5 * time.Second, Agent: "nosqlrupt-test"})
	result, err := Run(client, server.URL, `{"user":"x"}`, "application/json", false, Options{
		Param:       "user",
		Method:      "POST",
		Charset:     ExpandCharset("lowerdigits"),
		TrueStatus:  200,
		FalseStatus: 401,
		MaxChars:    32,
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Secret != secret {
		t.Fatalf("recovered %q, want %q", result.Secret, secret)
	}
	if result.Requests > 300 {
		t.Fatalf("too many requests: %d", result.Requests)
	}
	if len(result.Log) == 0 {
		t.Fatal("evidence log empty")
	}
}

func TestRunFormBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		pattern := r.Form.Get("user[$regex]")
		if pattern != "" {
			matched, err := regexp.MatchString(pattern, secret)
			if err == nil && matched {
				_, _ = w.Write([]byte("granted"))
				return
			}
			w.WriteHeader(401)
			return
		}
		if r.Form.Get("user") == secret {
			_, _ = w.Write([]byte("granted"))
			return
		}
		w.WriteHeader(401)
	}))
	defer server.Close()
	client := httpx.New(httpx.Options{Timeout: 5 * time.Second, Agent: "nosqlrupt-test"})
	result, err := Run(client, server.URL, "user=x", "application/x-www-form-urlencoded", true, Options{
		Param:       "user",
		Method:      "POST",
		Charset:     ExpandCharset("lowerdigits"),
		TrueStatus:  200,
		FalseStatus: 401,
		MaxChars:    32,
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Secret != secret {
		t.Fatalf("form mode recovered %q", result.Secret)
	}
}

func TestRunRejectsAmbiguousSignals(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("always 200"))
	}))
	defer server.Close()
	client := httpx.New(httpx.Options{Timeout: 5 * time.Second, Agent: "nosqlrupt-test"})
	_, err := Run(client, server.URL, `{"user":"x"}`, "application/json", false, Options{
		Param:       "user",
		Method:      "POST",
		Charset:     "abc",
		TrueStatus:  200,
		FalseStatus: 401,
	})
	if err == nil || !strings.Contains(err.Error(), "indistinguishable") {
		t.Fatalf("expected indistinguishable signal error, got %v", err)
	}
}

func TestRunRequiresSignals(t *testing.T) {
	client := httpx.New(httpx.Options{Timeout: time.Second, Agent: "x"})
	if _, err := Run(client, "http://127.0.0.1:1/x", `{"user":"x"}`, "application/json", false, Options{Param: "user"}); err == nil {
		t.Fatal("expected missing signal error")
	}
	if _, err := Run(client, "http://127.0.0.1:1/x", `{"user":"x"}`, "application/json", false, Options{TrueStatus: 200}); err == nil {
		t.Fatal("expected missing false signal error")
	}
	if _, err := Run(client, "http://127.0.0.1:1/x", `{"user":"x"}`, "application/json", false, Options{TrueStatus: 200, FalseStatus: 401}); err == nil {
		t.Fatal("expected missing param error")
	}
}
