package catalog

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"
)

type CatalogHandler interface {
	List(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	Create(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
}

type CatalogHandlerImpl struct {
	Service CatalogService
}

func NewCatalogHandler(service CatalogService) CatalogHandler {
	return &CatalogHandlerImpl{Service: service}
}

func (h *CatalogHandlerImpl) List(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	responses, err := h.Service.List(ctx)

	if err != nil {
		WriteJson(w, http.StatusInternalServerError, WebResponse{
			Code:   500,
			Status: "Internal Server Error",
		})
		return
	}

	WriteJson(w, http.StatusOK, WebResponse{
		Code:   200,
		Status: "OK",
		Data:   responses,
	})
}

func (h *CatalogHandlerImpl) Get(w http.ResponseWriter, r *http.Request) {
	strId := r.PathValue("id")

	id, err := strconv.Atoi(strId)

	if err != nil {
		WriteJson(w, http.StatusBadRequest, WebResponse{
			Code:   400,
			Status: "Bad Request",
			Data:   CatalogResponse{},
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := h.Service.Get(ctx, id)

	switch {
	case errors.Is(err, ErrNotFound):
		WriteJson(w, http.StatusNotFound, WebResponse{
			Code:   404,
			Status: "Not Found",
			Data:   CatalogResponse{},
		})
	case err != nil:
		WriteJson(w, http.StatusInternalServerError, WebResponse{
			Code:   500,
			Status: "Internal Server Error",
			Data:   CatalogResponse{},
		})
	default:
		WriteJson(w, http.StatusOK, WebResponse{
			Code:   200,
			Status: "OK",
			Data:   result,
		})
	}
}

func (h *CatalogHandlerImpl) Create(w http.ResponseWriter, r *http.Request) {
	request := CatalogCreateRequest{}
	ReadBody(r, &request)
	catalog := CatalogResponse{

		Name: request.Name,
	}

	response, err := h.Service.Create(r.Context(), catalog)

	if err != nil {
		WriteJson(w, http.StatusInternalServerError, WebResponse{
			Code:   500,
			Status: "Internal Server Error",
		})
		return
	}

	WriteJson(w, http.StatusCreated, WebResponse{
		Code:   200,
		Status: "OK",
		Data:   response,
	})
}

func (h *CatalogHandlerImpl) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		WriteJson(w, http.StatusBadRequest, WebResponse{
			Code:   400,
			Status: "Bad Request",
		})
		return
	}

	rErr := h.Service.Delete(r.Context(), id)

	switch {
	case errors.Is(rErr, ErrNotFound):
		WriteJson(w, http.StatusNotFound, WebResponse{
			Code:   404,
			Status: "Not Found",
		})
		return
	case rErr != nil:
		WriteJson(w, http.StatusInternalServerError, WebResponse{
			Code:   500,
			Status: "Internal Server Error",
		})
		return
	default:
		WriteJson(w, http.StatusNoContent, WebResponse{})
	}
}
