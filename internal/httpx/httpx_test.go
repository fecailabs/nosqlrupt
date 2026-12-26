package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSendGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method %s", r.Method)
		}
		w.WriteHeader(201)
		_, _ = w.Write([]byte("hello"))
	}))
	defer server.Close()

	client := New(Options{Timeout: 5 * time.Second, Agent: "nosqlrupt-test"})
	response, err := client.Send(http.MethodGet, server.URL, "", "")
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if response.Status != 201 {
		t.Fatalf("unexpected status %d", response.Status)
	}
	if response.Body != "hello" {
		t.Fatalf("unexpected body %q", response.Body)
	}
}

func TestSendPostCarriesBodyAndHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("missing content type")
		}
		if r.Header.Get("X-Probe") != "yes" {
			t.Errorf("missing custom header")
		}
		if r.Header.Get("Cookie") != "session=abc" {
			t.Errorf("missing cookie")
		}
		if r.Header.Get("User-Agent") != "nosqlrupt-test" {
			t.Errorf("missing agent")
		}
		buffer := make([]byte, 256)
		read, _ := r.Body.Read(buffer)
		if string(buffer[:read]) != `{"a":1}` {
			t.Errorf("unexpected body %q", string(buffer[:read]))
		}
	}))
	defer server.Close()

	client := New(Options{
		Timeout: 5 * time.Second,
		Agent:   "nosqlrupt-test",
		Headers: []string{"X-Probe: yes"},
		Cookie:  "session=abc",
	})
	response, err := client.Send(http.MethodPost, server.URL, `{"a":1}`, "application/json")
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if response.Status != 200 {
		t.Fatalf("unexpected status %d", response.Status)
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/next")
		w.WriteHeader(302)
	}))
	defer server.Close()

	client := New(Options{Timeout: 5 * time.Second, Agent: "nosqlrupt-test"})
	response, err := client.Send(http.MethodGet, server.URL, "", "")
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if response.Status != 302 {
		t.Fatalf("redirect was followed: %d", response.Status)
	}
	if response.Header.Get("Location") != "/next" {
		t.Fatal("missing location header")
	}
}
