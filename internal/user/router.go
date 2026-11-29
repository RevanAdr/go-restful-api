package user

import "github.com/go-chi/chi/v5"

type Router struct {
	Handler *Handler
}

func NewRouter(handler *Handler) *Router {
	return &Router{Handler: handler}
}

func (rt *Router) Routes() *chi.Mux {
	r := chi.NewRouter()

	r.Use()
	r.Post("/api/register", rt.Handler.Register)
	r.Post("/api/login", rt.Handler.Login)

	return r
}
