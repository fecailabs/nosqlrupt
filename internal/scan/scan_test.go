package scan

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fecailabs/nosqlrupt/internal/httpx"
	"github.com/fecailabs/nosqlrupt/internal/inject"
	"github.com/fecailabs/nosqlrupt/internal/payload"
)

const loginBody = `{"user":"admin","pass":"wrong"}`

func authServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		var doc map[string]any
		_ = json.Unmarshal(data, &doc)
		user, _ := doc["user"].(string)
		pass := doc["pass"]
		if operator, ok := pass.(map[string]any); ok {
			if _, has := operator["$ne"]; has && user != "" {
				_, _ = w.Write([]byte("session-token-1234"))
				return
			}
		}
		if user == "admin" && pass == "hunter2" {
			_, _ = w.Write([]byte("session-token-1234"))
			return
		}
		w.WriteHeader(401)
		_, _ = w.Write([]byte("denied"))
	}))
}

func TestScanFindsAuthenticationBypass(t *testing.T) {
	server := authServer()
	defer server.Close()
	client := httpx.New(httpx.Options{Timeout: 5 * time.Second, Agent: "nosqlrupt-test"})
	variants, err := inject.JSONVariants(loginBody, nil, payload.Operators())
	if err != nil {
		t.Fatalf("variants: %v", err)
	}
	findings := Run(client, server.URL, loginBody, "application/json", variants, Options{
		Method:      "POST",
		Marker:      "session-token",
		Concurrency: 8,
	})
	if len(findings) == 0 {
		t.Fatal("no findings against vulnerable server")
	}
	top := findings[0]
	if top.Confidence != "high" {
		t.Fatalf("expected high confidence, got %s", top.Confidence)
	}
	if top.Param != "pass" {
		t.Fatalf("expected pass param, got %s", top.Param)
	}
	if top.Operator != "ne-empty" {
		t.Fatalf("expected ne-empty operator, got %s", top.Operator)
	}
}

func TestScanSilentOnStaticServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()
	client := httpx.New(httpx.Options{Timeout: 5 * time.Second, Agent: "nosqlrupt-test"})
	variants, _ := inject.JSONVariants(loginBody, nil, payload.Operators())
	findings := Run(client, server.URL, loginBody, "application/json", variants, Options{Method: "POST", Concurrency: 8})
	if len(findings) != 0 {
		t.Fatalf("false positives on static server: %+v", findings)
	}
}

func TestScanStopOnHighCapsWork(t *testing.T) {
	server := authServer()
	defer server.Close()
	var hits int64
	counting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		authServerHandler(w, r)
	}))
	defer counting.Close()
	_ = server
	client := httpx.New(httpx.Options{Timeout: 5 * time.Second, Agent: "nosqlrupt-test"})
	variants, _ := inject.JSONVariants(loginBody, nil, payload.Operators())
	findings := Run(client, counting.URL, loginBody, "application/json", variants, Options{
		Method:      "POST",
		Marker:      "session-token",
		StopOnHigh:  true,
		Concurrency: 8,
	})
	if len(findings) == 0 {
		t.Fatal("expected findings")
	}
	if hits >= int64(len(variants)) {
		t.Fatalf("stop on high did not reduce work: %d hits of %d variants", hits, len(variants))
	}
}

func TestScanQueryMode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.RawQuery, "user%5B%24ne%5D=") {
			w.Header().Set("Location", "/dashboard")
			w.WriteHeader(302)
			return
		}
		w.WriteHeader(401)
	}))
	defer server.Close()
	client := httpx.New(httpx.Options{Timeout: 5 * time.Second, Agent: "nosqlrupt-test"})
	target := server.URL + "/login?user=x&pass=y"
	variants, err := inject.QueryVariants(target, nil, payload.Operators())
	if err != nil {
		t.Fatalf("variants: %v", err)
	}
	findings := Run(client, target, "", "", variants, Options{Method: "GET", Concurrency: 8})
	if len(findings) == 0 || findings[0].Confidence != "high" {
		t.Fatalf("query bypass not detected: %+v", findings)
	}
}

func authServerHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := io.ReadAll(r.Body)
	var doc map[string]any
	_ = json.Unmarshal(data, &doc)
	user, _ := doc["user"].(string)
	pass := doc["pass"]
	if operator, ok := pass.(map[string]any); ok {
		if _, has := operator["$ne"]; has && user != "" {
			_, _ = w.Write([]byte("session-token-1234"))
			return
		}
	}
	w.WriteHeader(401)
	_, _ = w.Write([]byte("denied"))
}
