// Package server wires HTTP and gRPC handlers for the identity service.
package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sudocod/open-insurance-api/pkg/config"
	"github.com/sudocod/open-insurance-api/pkg/grpcutil"
	"github.com/sudocod/open-insurance-api/pkg/health"
	"github.com/sudocod/open-insurance-api/services/identity/authn"
	"github.com/sudocod/open-insurance-api/services/identity/authz"
	"github.com/sudocod/open-insurance-api/services/identity/migrate"
	"github.com/sudocod/open-insurance-api/services/identity/permissions"
	"github.com/sudocod/open-insurance-api/services/identity/sessions"
	"github.com/sudocod/open-insurance-api/services/identity/users"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// Server hosts the identity service HTTP and gRPC endpoints.
type Server struct {
	cfg  config.Service
	log  *zap.Logger
	http *http.Server
	grpc *grpc.Server
	pool *pgxpool.Pool
}

// New constructs an identity server with health and auth endpoints.
func New(cfg config.Service, pgCfg config.Postgres, jwtCfg config.JWT, log *zap.Logger) (*Server, error) {
	pool, err := pgxpool.New(context.Background(), pgCfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	if err := migrate.Up(context.Background(), pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	userRepo := authn.NewPostgresRepository(pool)
	permRepo := permissions.NewRepository(pool)
	tokens := sessions.NewIssuer(jwtCfg)
	logins := authn.NewLoginService(userRepo, permRepo, tokens)
	authEngine := authz.NewEngine()
	authMW := authz.NewMiddleware(tokens, authEngine, permRepo, log)

	usersRepo := users.NewRepository(pool)
	usersSvc := users.NewService(usersRepo, permRepo)
	usersHandler := users.NewHandler(usersSvc, log)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health.Handler(cfg.Name))
	mux.HandleFunc("GET /readyz", health.Handler(cfg.Name))
	mux.Handle("POST /auth/login", authn.NewLoginHandler(logins, log))
	mux.Handle("GET /auth/me", authMW.Require("", http.HandlerFunc(usersHandler.Me)))
	mux.Handle("GET /users", authMW.Require(permissions.UsersRead, http.HandlerFunc(usersHandler.List)))
	mux.Handle("POST /users", authMW.Require(permissions.UsersCreate, http.HandlerFunc(usersHandler.Create)))
	mux.Handle("GET /users/{id}", authMW.Require(permissions.UsersRead, http.HandlerFunc(usersHandler.Get)))
	mux.Handle("PATCH /users/{id}", authMW.Require(permissions.UsersUpdate, http.HandlerFunc(usersHandler.Update)))
	mux.Handle("DELETE /users/{id}", authMW.Require(permissions.UsersDelete, http.HandlerFunc(usersHandler.Delete)))

	return &Server{
		cfg:  cfg,
		log:  log,
		pool: pool,
		http: &http.Server{
			Addr:              fmt.Sprintf(":%d", cfg.HTTPPort),
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
		},
		grpc: grpcutil.NewServer(),
	}, nil
}

// Run starts HTTP and gRPC listeners until the context is cancelled.
func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 2)

	go func() {
		s.log.Info("identity HTTP listening", zap.String("addr", s.http.Addr))
		if err := s.http.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("http: %w", err)
		}
	}()

	go func() {
		s.log.Info("identity gRPC listening", zap.Int("port", s.cfg.GRPCPort))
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
		s.pool.Close()
		return nil
	case err := <-errCh:
		s.pool.Close()
		return err
	}
}
