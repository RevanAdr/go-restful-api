package user

import (
	"net/http"

	"github.com/RevanAdr/go-restful-api/internal/httpx"
)

type Handler struct {
	Service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{Service: service}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var request RegisterRequest
	if err := httpx.ShouldBinJson(r, &request); err != nil {
		httpx.JSON(w, http.StatusBadRequest, nil)
		return
	}
	if err := h.Service.Create(&request); err != nil {
		httpx.JSON(w, http.StatusInternalServerError, nil)
		return
	}
	httpx.JSON(w, http.StatusCreated, nil)
}
