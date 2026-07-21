// Package server wires HTTP and gRPC handlers for the application service.
package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/sudocod/open-insurance-api/pkg/config"
	"github.com/sudocod/open-insurance-api/pkg/grpcutil"
	"github.com/sudocod/open-insurance-api/pkg/health"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// Server hosts the application service HTTP and gRPC endpoints.
type Server struct {
	cfg  config.Service
	log  *zap.Logger
	http *http.Server
	grpc *grpc.Server
}

// New constructs an application server with health endpoints.
func New(cfg config.Service, log *zap.Logger) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health.Handler(cfg.Name))
	mux.HandleFunc("GET /readyz", health.Handler(cfg.Name))

	return &Server{
		cfg: cfg,
		log: log,
		http: &http.Server{
			Addr:              fmt.Sprintf(":%d", cfg.HTTPPort),
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
		},
		grpc: grpcutil.NewServer(),
	}
}

// Run starts HTTP and gRPC listeners until the context is cancelled.
func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 2)

	go func() {
		s.log.Info("application HTTP listening", zap.String("addr", s.http.Addr))
		if err := s.http.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("http: %w", err)
		}
	}()

	go func() {
		s.log.Info("application gRPC listening", zap.Int("port", s.cfg.GRPCPort))
		if err := grpcutil.ListenAndServe(s.grpc, s.cfg.GRPCPort); err != nil {
			errCh <- fmt.Errorf("grpc: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = s.http.Shutdown(shutdownCtx)
		s.grpc.GracefulStop()
		return nil
	case err := <-errCh:
		return err
	}
}
