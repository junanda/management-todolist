// Command api is the entrypoint for the TaskFlow HTTP API server.
//
// Phase 0 ships a minimal, buildable placeholder. The chi server, config
// loading, database/Redis wiring, and graceful shutdown are implemented in
// Phase 1 (Backend Foundation).
package main

import (
	"log/slog"
	"os"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("taskflow api: scaffold ready", "phase", 0)
}
