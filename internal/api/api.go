package api

import (
	"http-opt/internal/services"

	"github.com/go-chi/chi/v5"
)

type Api struct {
	Router       *chi.Mux
	ContaService services.ContaService
}
