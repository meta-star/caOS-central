package caos

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientGetPostPutDelete(t *testing.T) {
	var lastMethod, lastPath, lastAuth string
	var lastBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastMethod, lastPath, lastAuth = r.Method, r.URL.Path, r.Header.Get("Authorization")
		if r.Body != nil {
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &lastBody)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := New(srv.URL, "test-key")

	if _, err := c.Get("a/b"); err != nil {
		t.Fatal(err)
	}
	if lastMethod != http.MethodGet || lastPath != "/a/b" {
		t.Fatalf("GET mismatch: %s %s", lastMethod, lastPath)
	}
	if lastAuth != "Bearer test-key" {
		t.Fatalf("auth header mismatch: %q", lastAuth)
	}

	if _, err := c.Post("a/b", map[string]any{"x": 1}); err != nil {
		t.Fatal(err)
	}
	if lastMethod != http.MethodPost || lastBody["x"] != float64(1) {
		t.Fatalf("POST mismatch: %s %v", lastMethod, lastBody)
	}

	if _, err := c.Put("a/b", map[string]any{"y": true}); err != nil {
		t.Fatal(err)
	}
	if lastMethod != http.MethodPut {
		t.Fatalf("PUT mismatch: %s", lastMethod)
	}

	if _, err := c.Delete("a/b"); err != nil {
		t.Fatal(err)
	}
	if lastMethod != http.MethodDelete {
		t.Fatalf("DELETE mismatch: %s", lastMethod)
	}
}

func TestClientErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := New(srv.URL, "")
	if _, err := c.Get("x"); err == nil {
		t.Fatal("expected error on 500")
	}
}
