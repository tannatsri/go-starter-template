package http

import (
	"encoding/json"
	"go-template/internal/logger"

	"net/http"

	"github.com/gorilla/mux"

	"go-template/internal/usecase"
)

type EnvHandler struct {
	useCase *usecase.EnvUseCase
	log     logger.Logger
}

func NewEnvHandler(u *usecase.EnvUseCase, log logger.Logger) *EnvHandler {
	return &EnvHandler{useCase: u, log: log}
}

func registerEnvRouter(parent *mux.Router, routeUC *usecase.EnvUseCase, log logger.Logger) {

	envRouter := parent.PathPrefix("/env").Subrouter()

	handler := NewEnvHandler(routeUC, log)

	envRouter.HandleFunc("/list", handler.List).Methods("GET")
}

func (h *EnvHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	h.log.Debug(ctx, "env list request received")

	routes, err := h.useCase.ListRoutes(ctx)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	err = json.NewEncoder(w).Encode(routes)
	if err != nil {
		return
	}
}
