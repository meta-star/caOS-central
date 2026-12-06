package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/meta-star/caOS-central/internal/caos"
)

func newTestClient(t *testing.T) (*httptest.Server, *caos.Client) {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"upstream":"` + r.URL.Path + `"}`))
	}))
	t.Cleanup(upstream.Close)
	return upstream, caos.New(upstream.URL, "k")
}

func TestStateRoute(t *testing.T) {
	_, client := newTestClient(t)
	srv := httptest.NewServer(Handler(client))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["state"] != "ok" {
		t.Fatalf("unexpected body: %v", body)
	}
}

func TestAutomateDeviceRoutes(t *testing.T) {
	upstream, client := newTestClient(t)
	_ = upstream
	srv := httptest.NewServer(Handler(client))
	defer srv.Close()

	// list devices
	resp, err := http.Get(srv.URL + "/api/automate/devices")
	if err != nil {
		t.Fatal(err)
	}
	var list map[string]any
	json.NewDecoder(resp.Body).Decode(&list)
	resp.Body.Close()
	if !strings.Contains(list["upstream"].(string), "automate/devices") {
		t.Fatalf("unexpected upstream path: %v", list)
	}

	// get device
	resp, err = http.Get(srv.URL + "/api/automate/device/abc")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get device status: %d", resp.StatusCode)
	}

	// put device state
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/automate/device/abc", strings.NewReader(`{"state":true}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("put device status: %d", resp.StatusCode)
	}

	// delete device
	req, _ = http.NewRequest(http.MethodDelete, srv.URL+"/api/automate/device/abc", nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete device status: %d", resp.StatusCode)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	_, client := newTestClient(t)
	srv := httptest.NewServer(Handler(client))
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/automate/devices", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", resp.StatusCode)
	}
}
