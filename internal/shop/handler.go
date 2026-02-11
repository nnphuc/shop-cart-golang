package shop

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"shop-cart-golang/pkg/response"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateShop(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string `json:"name"`
		OwnerID string `json:"owner_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

    if req.Name == "" || req.OwnerID == "" {
        response.Error(w, http.StatusBadRequest, "name and owner_id required")
        return
    }

	shop, err := h.service.CreateShop(r.Context(), req.Name, req.OwnerID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, shop)
}

func (h *Handler) GetShop(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	shop, err := h.service.GetShop(r.Context(), id)
	if err != nil {
		if err == ErrShopNotFound {
			response.Error(w, http.StatusNotFound, "shop not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, shop)
}

func (h *Handler) ListShops(w http.ResponseWriter, r *http.Request) {
    shops, err := h.service.ListShops(r.Context())
    if err != nil {
        response.Error(w, http.StatusInternalServerError, err.Error())
        return
    }
    response.JSON(w, http.StatusOK, shops)
}
