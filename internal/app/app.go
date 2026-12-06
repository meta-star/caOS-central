// Package app exposes the caOS-central backend to the Wails frontend
// as bound service methods (replaces the old HTTP round-trip from view/).
package app

import (
	"encoding/json"

	"github.com/meta-star/caOS-central/internal/caos"
	"github.com/meta-star/caOS-central/internal/config"
)

// App is the Wails-bound service.
type App struct {
	cfg    *config.Config
	client *caos.Client
}

// New creates the bound App service.
func New(cfg *config.Config) *App {
	return &App{cfg: cfg, client: caos.New(cfg.CaosBaseURL, cfg.CaosAPIKey)}
}

// GetState returns the current UI state.
func (a *App) GetState() map[string]any {
	return map[string]any{"state": "ok"}
}

// GetWeather proxies the caOS weather endpoint.
func (a *App) GetWeather() (map[string]any, error) {
	online, err := a.client.Get("weather/ip")
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"online":  json.RawMessage(online),
		"offline": map[string]any{"humidity": -1, "temperature": -1},
	}, nil
}

// ListDevices returns all paired automate devices.
func (a *App) ListDevices() (json.RawMessage, error) {
	return a.client.Get("automate/devices")
}

// PairDevice registers a new automate device with machine_id + assign_code.
func (a *App) PairDevice(machineID, assignCode string) (json.RawMessage, error) {
	return a.client.Post("automate/device", map[string]any{
		"machine_id":  machineID,
		"assign_code": assignCode,
	})
}

// GetDevice returns a single device by id.
func (a *App) GetDevice(deviceID string) (json.RawMessage, error) {
	return a.client.Get("automate/device/" + deviceID)
}

// SetDeviceState turns a device ON or OFF.
func (a *App) SetDeviceState(deviceID string, state bool) (json.RawMessage, error) {
	msg := "OFF"
	if state {
		msg = "ON"
	}
	return a.client.Put("automate/device/"+deviceID, map[string]any{"message": msg})
}

// DeleteDevice removes a device by id.
func (a *App) DeleteDevice(deviceID string) (json.RawMessage, error) {
	return a.client.Delete("automate/device/" + deviceID)
}
