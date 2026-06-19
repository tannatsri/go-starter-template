package http

import (
	"go-template/internal/delivery/http/middlewear"
	"go-template/internal/logger"
	"net/http"

	"go-template/internal/usecase"

	"github.com/gorilla/mux"
)

func NewRouter(envUC *usecase.EnvUseCase, logger logger.Logger) http.Handler {
	r := mux.NewRouter()

	// Global middleware
	r.Use(middlewear.Recovery)
	r.Use(middlewear.RequestIDMiddleware)

	api := r.PathPrefix("/api/v1").Subrouter()

	registerEnvRouter(api, envUC, logger)

	return r
}
