package api

import (
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gorilla/csrf"
)

func (api *Api) BindRoutes() {
	api.Router.Use(middleware.RequestID, middleware.Recoverer, middleware.Logger)

	csrfMiddleware := csrf.Protect(
		[]byte(os.Getenv("OPT_CSRF_KEY")),
		csrf.Secure(false),
		csrf.Path("/"),
	)
	api.Router.Use(csrfMiddleware)

	api.Router.Get("/csrf/token", api.handleGetCsrfToken)

	api.Router.Route("/conta", func(r chi.Router) {
		r.Post("/", api.handleCriarConta)
		r.Post("/transferencia", api.handleTransferencia)
		r.Get("/{id}/saldo", api.handleConsultarSaldo)
		r.Post("/{id}/deposito", api.handleDepositar)
		r.Post("/{id}/saque", api.handleSacar)
		r.Delete("/{id}", api.handleFecharConta)
	})
}

func (api *Api) handleGetCsrfToken(w http.ResponseWriter, r *http.Request) {
	token := csrf.Token(r)
	encodeJSON(w, http.StatusOK, map[string]any{
		"csrf_token": token,
	})
}
