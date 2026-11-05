package middleware

import (
	"net/http"

	"github.com/RevanAdr/go-restful-api/internal/catalog"
)

func NewAuthMiddleware(services catalog.CatalogService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NewServeMux().ServeHTTP(w, r)
	})
}
