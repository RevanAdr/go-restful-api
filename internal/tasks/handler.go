package tasks

import (
	"net/http"
	"strconv"

	"github.com/RevanAdr/go-restful-api/internal/httpx"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	Service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{Service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var request Request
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

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	uId, err := strconv.Atoi(idParam)
	if err != nil {
		httpx.JSON(w, http.StatusBadRequest, nil)
		return
	}
	responses, err := h.Service.List(&uId)
	if err != nil {
		httpx.JSON(w, http.StatusInternalServerError, nil)
		return
	}

	httpx.JSON(w, http.StatusOK, responses)
}
