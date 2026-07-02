package server

import (
	"context"
	"net/http"
	"time"

	authHandler "github.com/slodkiadrianek/Go-API-template/internal/auth/handler"
	"github.com/slodkiadrianek/Go-API-template/internal/auth/routes"
)

const defaultReadTimeout = 50 * time.Second
const defaultWriteTimeout = 50 * time.Second
const defaultIdleTimeout = 30 * time.Second

type DependencyConfig struct {
	port        string
	authHandler authHandler.AuthHandler
}

func NewDependencyConfig(port string, authHandler authHandler.AuthHandler) *DependencyConfig {
	return &DependencyConfig{
		port:        port,
		authHandler: authHandler,
	}
}

type Server struct {
	config *DependencyConfig
	server *http.Server
	router *http.ServeMux
}

func New(config *DependencyConfig) *Server {
	return &Server{
		config: config,
		router: http.NewServeMux(),
	}
}

func (s *Server) Start() error {
	s.SetupRoutes()
	s.server = &http.Server{
		Addr:         ":" + s.config.port,
		Handler:      s.router,
		ReadTimeout:  defaultReadTimeout,
		WriteTimeout: defaultWriteTimeout,
		IdleTimeout:  defaultIdleTimeout,
	}
	return s.server.ListenAndServe()
}

func (s *Server) SetupRoutes() {
	authRout := routes.New(&s.config.authHandler)
	authRout.SetupAuthRoutes(s.router)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
