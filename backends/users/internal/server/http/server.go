package httpserver

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/chishkin-afk/ripped/backends/users/internal/config"
)

type Server struct {
	cfg *config.Server
	log *slog.Logger
	srv *http.Server
}

func New(cfg *config.Server, log *slog.Logger, handler http.Handler) *Server {
	return &Server{
		cfg: cfg,
		log: log,
		srv: &http.Server{
			Addr: fmt.Sprintf("%s:%d",
				cfg.HTTP.Host,
				cfg.HTTP.Port,
			),
			Handler:      handler,
			ReadTimeout:  cfg.Timeouts.Read,
			WriteTimeout: cfg.Timeouts.Write,
			IdleTimeout:  cfg.Timeouts.Idle,
		},
	}
}

func (s *Server) Start() error {
	s.log.Info("server is starting...")
	if s.cfg.HTTP.TLS.Enable {
		return s.srv.ListenAndServeTLS(
			s.cfg.HTTP.TLS.CertPath,
			s.cfg.HTTP.TLS.KeyPath,
		)
	}

	return s.srv.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.log.Info("server shutdown")
	return s.srv.Shutdown(ctx)
}
