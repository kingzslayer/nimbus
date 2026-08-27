package server

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nimbus.ai/pkg/logger"
)

type Server struct {
	sc   *ServerConfig
	http *http.Server
}

func NewServer(sc *ServerConfig, h *gin.Engine) *Server {
	return &Server{
		sc: sc,
		http: &http.Server{
			Handler:      h,
			Addr:         sc.Addr(),
			ReadTimeout:  sc.ReadTimeout(),
			WriteTimeout: sc.WriteTimeout(),
			IdleTimeout:  sc.IdleTimeout(),
		},
	}
}

func (s *Server) Run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() {
		logger.Info(ctx, "server started", zap.String("addr", s.sc.Addr()))
		if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errc <- err
		}
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	logger.Info(ctx, "server stopping")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.sc.ShutdownTimeout())
	defer cancel()
	if err := s.http.Shutdown(shutdownCtx); err != nil {
		logger.Error(ctx, "server shutdown failed", zap.Error(err))
		return err
	}
	logger.Info(ctx, "server stopped")
	return nil
}
