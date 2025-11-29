package httpserver

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/artech-git/go-svc-template/internal/config"
	"github.com/artech-git/go-svc-template/internal/logging"
)

type Server struct {
	httpServer *http.Server
	logger     *logging.Logger
}

func New(cfg config.Config, logger *logging.Logger, handler http.Handler) *Server {
	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &Server{
		httpServer: srv,
		logger:     logger,
	}
}

func (s *Server) Start() error {
	s.logger.Info("starting http server", "addr", s.httpServer.Addr)

	ln, err := net.Listen("tcp", s.httpServer.Addr)
	if err != nil {
		return err
	}

	return s.httpServer.Serve(ln)
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down http server")
	return s.httpServer.Shutdown(ctx)
}
