// Package api implements the caOS-central HTTP API routes
// (ported from call/src/server/api.js) using only the standard library.
package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/meta-star/caOS-central/internal/caos"
)

// Handler returns an http.Handler serving the /api/* routes.
func Handler(client *caos.Client) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"state": "ok"})
	})

	mux.HandleFunc("/api/weather", func(w http.ResponseWriter, r *http.Request) {
		online, err := client.Get("weather/ip")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		offline := map[string]any{"humidity": -1, "temperature": -1}
		writeJSON(w, map[string]any{"online": json.RawMessage(online), "offline": offline})
	})

	mux.HandleFunc("/api/automate/devices", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		data, err := client.Get("automate/devices")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	})

	mux.HandleFunc("/api/automate/device", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			MachineID  string `json:"machine_id"`
			AssignCode string `json:"assign_code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		data, err := client.Post("automate/device", map[string]any{
			"machine_id":  body.MachineID,
			"assign_code": body.AssignCode,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	})

	mux.HandleFunc("/api/automate/device/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/api/automate/device/")
		if id == "" {
			http.Error(w, "missing device id", http.StatusBadRequest)
			return
		}
		path := "automate/device/" + id
		switch r.Method {
		case http.MethodGet:
			data, err := client.Get(path)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
		case http.MethodPut:
			var body struct {
				State bool `json:"state"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			msg := "OFF"
			if body.State {
				msg = "ON"
			}
			data, err := client.Put(path, map[string]any{"message": msg})
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
		case http.MethodDelete:
			data, err := client.Delete(path)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
