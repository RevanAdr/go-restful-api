package user

import (
	"net/http"
	"time"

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

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var request LoginRequest
	if err := httpx.ShouldBinJson(r, &request); err != nil {
		httpx.JSON(w, http.StatusBadRequest, nil)
		return
	}
	var token string
	if err := h.Service.Login(&request, &token); err != nil {
		httpx.JSON(w, http.StatusInternalServerError, nil)
		return
	}
	cookies := &http.Cookie{
		Name:        "access_token",
		Value:       token,
		HttpOnly:    true,
		Secure:      false,
		SameSite:    http.SameSiteLaxMode,
		Expires:     time.Now().Add(15 * time.Minute),
		Partitioned: true,
	}

	http.SetCookie(w, cookies)
	httpx.JSON(w, http.StatusOK, nil)
}
