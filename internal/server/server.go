package server

import (
	"fmt"
	"net/http"

	"github.com/FitzRoyHome/fitzroy-server/internal/config"
)

type Server struct {
	cfg *config.Config
}

func NewServer(
	cfg *config.Config,
) *http.Server {
	s := &Server{
		cfg: cfg,
	}

	router := s.RegisterRoutes()
	return &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		IdleTimeout:  cfg.Server.IdleTimeout,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}
}
