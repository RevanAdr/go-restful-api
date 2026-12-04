package tasks

import (
	"net/http"

	"github.com/RevanAdr/go-restful-api/internal/httpx"
)

type Handler struct {
	Service *Service
	Jwt     []byte
}

func NewHandler(service *Service, jwt []byte) *Handler {
	return &Handler{Service: service, Jwt: jwt}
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
	cookie, err := r.Cookie("access_token")
	if err != nil {
		httpx.JSON(w, http.StatusUnauthorized, nil)
		return
	}
	token := cookie.Value
	id := ParseTokenGetId(token, h.Jwt)

	responses, err := h.Service.List(&id)
	if err != nil {
		httpx.JSON(w, http.StatusInternalServerError, nil)
		return
	}

	httpx.JSON(w, http.StatusOK, responses)
}
