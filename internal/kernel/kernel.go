// Package kernel boots the caOS-central runtime modules
// (ported from call/src/kernel).
package kernel

import (
	"log"
	"net/http"
	"os"

	"github.com/meta-star/caOS-central/internal/api"
	"github.com/meta-star/caOS-central/internal/caos"
	"github.com/meta-star/caOS-central/internal/config"
	"github.com/meta-star/caOS-central/internal/daemon"
)

// Runtime holds the started modules.
type Runtime struct {
	Config *config.Config
	Caos   *caos.Client
	Daemon *daemon.Client
	Server *http.Server
}

// Start initializes and starts the enabled modules (old app.js behaviour).
func Start(cfg *config.Config) *Runtime {
	// The old kernel refused to run off Linux; Wails targets Linux natively.
	if os.Getenv("GOOS") != "" && os.Getenv("GOOS") != "linux" {
		log.Fatal("caOS only runs on Linux.")
	}

	rt := &Runtime{Config: cfg}
	rt.Caos = caos.New(cfg.CaosBaseURL, cfg.CaosAPIKey)

	if cfg.EnableServer {
		addr := cfg.ServerHost + ":" + cfg.ServerPort
		rt.Server = &http.Server{Addr: addr, Handler: api.Handler(rt.Caos)}
		go func() {
			log.Printf("UI Server is listening on http://%s", addr)
			if err := rt.Server.ListenAndServe(); err != http.ErrServerClosed {
				log.Printf("server error: %v", err)
			}
		}()
	}

	if cfg.EnableDaemon {
		c, err := daemon.Connect(cfg.DaemonSocketPath, cfg.DaemonSocketSecret)
		if err != nil {
			log.Printf("daemon connect failed: %v", err)
		} else {
			rt.Daemon = c
		}
	}

	log.Printf("caOS-central started (environment: %s, %s)", cfg.NodeEnv, cfg.RuntimeEnv)
	return rt
}
