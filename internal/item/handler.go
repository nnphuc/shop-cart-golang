package item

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

func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		ShopID      string  `json:"shop_id"`
		Stock       int     `json:"stock"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

    if req.Name == "" || req.ShopID == "" || req.Price <= 0 {
        response.Error(w, http.StatusBadRequest, "name, shop_id and positive price required")
        return
    }

	item, err := h.service.CreateItem(r.Context(), req.Name, req.Description, req.ShopID, req.Price, req.Stock)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, item)
}

func (h *Handler) GetItem(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	item, err := h.service.GetItem(r.Context(), id)
	if err != nil {
		if err == ErrItemNotFound {
			response.Error(w, http.StatusNotFound, "item not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, item)
}

func (h *Handler) ListItems(w http.ResponseWriter, r *http.Request) {
    shopID := r.URL.Query().Get("shop_id")
    if shopID == "" {
        response.Error(w, http.StatusBadRequest, "shop_id query param required")
        return
    }

    items, err := h.service.ListItemsByShop(r.Context(), shopID)
    if err != nil {
        response.Error(w, http.StatusInternalServerError, err.Error())
        return
    }
    response.JSON(w, http.StatusOK, items)
}
