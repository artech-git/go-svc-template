package app

import (
	"net/http"

	"github.com/artech-git/go-svc-template/internal/config"
	"github.com/artech-git/go-svc-template/internal/logging"
)

type App struct {
	cfg    config.Config
	logger *logging.Logger
}

func New(cfg config.Config, logger *logging.Logger) *App {
	return &App{
		cfg:    cfg,
		logger: logger,
	}
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()

	// New-style patterns: "METHOD /path" (Go 1.22+)
	mux.HandleFunc("GET /healthz", a.handleHealth())
	mux.HandleFunc("GET /version", a.handleVersion())

	// add your own:
	// mux.HandleFunc("POST /api/things", a.handleCreateThing())

	return mux
}
