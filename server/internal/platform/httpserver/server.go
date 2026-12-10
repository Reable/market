package httpserver

import (
	"context"
	"errors"
	"net/http"

	"github.com/Reable/market/internal/config"
)

type Server struct {
	srv *http.Server
	cfg config.HTTPConfig
}

func New(cfg config.HTTPConfig, handler http.Handler) *Server {
	var protocols http.Protocols
	protocols.SetHTTP1(true)
	protocols.SetHTTP2(true)
	protocols.SetUnencryptedHTTP2(true)

	return &Server{
		srv: &http.Server{
			Addr:         cfg.Addr,
			Handler:      handler,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
			Protocols:    &protocols,
		},
		cfg: cfg,
	}
}

func (s *Server) Start() error {
	var err error

	if s.cfg.TLSCert != "" && s.cfg.TLSKey != "" {
		err = s.srv.ListenAndServeTLS(s.cfg.TLSCert, s.cfg.TLSKey)
	} else {
		err = s.srv.ListenAndServe()
	}

	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}
