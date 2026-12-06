// Package config loads caOS-central configuration from environment
// variables or a .env file (ported from call/src/kernel + call/src/config).
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds the runtime configuration.
type Config struct {
	// Base
	NodeEnv    string
	RuntimeEnv string
	CaosAPIKey string

	// Module toggles
	EnableServer  bool
	EnableDaemon  bool
	EnableBrowser bool // kept for compatibility; Wails provides the native window

	// HTTP server
	ServerHost string
	ServerPort string

	// Dev proxy
	CaosDev    bool
	ViewDevURL string

	// Daemon unix socket
	DaemonSocketPath   string
	DaemonSocketSecret string

	// caOS cloud API base URL
	CaosBaseURL string
}

// Load reads configuration from the environment, falling back to the .env
// file in the executable's directory (or the current working directory).
func Load() (*Config, error) {
	for _, dir := range []string{".", filepath.Dir(os.Args[0])} {
		p := filepath.Join(dir, ".env")
		if _, err := os.Stat(p); err == nil {
			_ = godotenv.Load(p)
			break
		}
	}
	if os.Getenv("APP_CONFIGURED") != "1" {
		if _, err := os.Stat(".env"); err != nil {
			return nil, fmt.Errorf(".env not exists (or set APP_CONFIGURED=1)")
		}
	}

	c := &Config{
		NodeEnv:    get("NODE_ENV", "development"),
		RuntimeEnv: get("RUNTIME_ENV", "native"),
		CaosAPIKey: getMust("CAOS_API_KEY"),

		EnableServer:  getEnabled("ENABLE_SERVER"),
		EnableDaemon:  getEnabled("ENABLE_DAEMON"),
		EnableBrowser: getEnabled("ENABLE_BROWSER"),

		ServerHost: get("SERVER_HOST", "localhost"),
		ServerPort: get("SERVER_PORT", "8000"),

		CaosDev:    get("CAOS_DEV", "") == "1",
		ViewDevURL: get("VIEW_DEV_URL", "http://localhost:5173"),

		DaemonSocketPath:   getMust("DAEMON_UNIX_SOCKET_PATH"),
		DaemonSocketSecret: getMust("DAEMON_UNIX_SOCKET_SECRET"),

		CaosBaseURL: get("CAOS_BASE_URL", "https://client.startw.cf/metastar_caos/cloud"),
	}
	return c, nil
}

// MustLoad is Load but panics on error (startup fails fast like the old kernel).
func MustLoad() *Config {
	c, err := Load()
	if err != nil {
		panic(err)
	}
	return c
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getMust(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("config key %s is undefined", key))
	}
	return v
}

func getEnabled(key string) bool {
	return os.Getenv(key) == "yes"
}

// Splited returns a trimmed, comma-separated env value as a slice.
func Splited(key string) []string {
	var out []string
	for _, s := range strings.Split(getMust(key), ",") {
		if t := strings.TrimSpace(s); t != "" {
			out = append(out, t)
		}
	}
	return out
}
