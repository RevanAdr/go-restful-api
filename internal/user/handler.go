package user

import (
	"errors"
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
	var token string
	err := h.Service.Create(&request, &token)
	switch {
	case errors.Is(err, ErrEmailTaken):
		httpx.JSON(w, http.StatusConflict, nil)
		return
	case err != nil:
		httpx.JSON(w, http.StatusInternalServerError, nil)
		return
	}
	cookies := &http.Cookie{
		Name:     "access_token",
		Value:    token,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(15 * time.Minute),
	}

	http.SetCookie(w, cookies)
	httpx.JSON(w, http.StatusCreated, nil)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var request LoginRequest
	if err := httpx.ShouldBinJson(r, &request); err != nil {
		httpx.JSON(w, http.StatusBadRequest, nil)
		return
	}
	var token string
	err := h.Service.Login(&request, &token)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.JSON(w, http.StatusNotFound, nil)
		return
	case errors.Is(err, ErrWrongPassword):
		httpx.JSON(w, http.StatusUnauthorized, nil)
		return
	case err != nil:
		httpx.JSON(w, http.StatusInternalServerError, nil)
		return
	}
	cookies := &http.Cookie{
		Name:     "access_token",
		Value:    token,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(15 * time.Minute),
	}

	http.SetCookie(w, cookies)
	httpx.JSON(w, http.StatusOK, nil)
}
