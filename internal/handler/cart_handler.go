package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"shop-cart-golang/internal/domain"
	"shop-cart-golang/pkg/response"
)

type CartHandler struct {
	service domain.CartService
}

func NewCartHandler(service domain.CartService) *CartHandler {
	return &CartHandler{
		service: service,
	}
}

// CreateCart creates a new empty cart.
func (h *CartHandler) CreateCart(w http.ResponseWriter, r *http.Request) {
	cart, err := h.service.Create(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, cart)
}

// AddItem handles adding an item to the cart.
func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	cartID := chi.URLParam(r, "cart_id")
	if cartID == "" {
		response.Error(w, http.StatusBadRequest, "cart_id is required")
		return
	}

	var item domain.Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

    if item.ID == "" || item.Quantity <= 0 {
         response.Error(w, http.StatusBadRequest, "invalid item details: id and positive quantity required")
         return
    }

	cart, err := h.service.AddItem(r.Context(), cartID, item)
	if err != nil {
		if err == domain.ErrCartNotFound {
			response.Error(w, http.StatusNotFound, "cart not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, cart)
}

// GetCart retrieves a cart by ID.
func (h *CartHandler) GetCart(w http.ResponseWriter, r *http.Request) {
	cartID := chi.URLParam(r, "cart_id")
	if cartID == "" {
		response.Error(w, http.StatusBadRequest, "cart_id is required")
		return
	}

	cart, err := h.service.GetCart(r.Context(), cartID)
	if err != nil {
		if err == domain.ErrCartNotFound {
			response.Error(w, http.StatusNotFound, "cart not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, cart)
}

// RemoveItem removes an item from the cart.
func (h *CartHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	cartID := chi.URLParam(r, "cart_id")
	itemID := chi.URLParam(r, "item_id")

	if cartID == "" || itemID == "" {
		response.Error(w, http.StatusBadRequest, "cart_id and item_id are required")
		return
	}

	cart, err := h.service.RemoveItem(r.Context(), cartID, itemID)
	if err != nil {
		if err == domain.ErrCartNotFound {
			response.Error(w, http.StatusNotFound, "cart not found")
			return
		}
		// Check for item not found error string or better, define strictly.
		// For now generic error or 500 is fine, but 404 is better for "item not found".
		// In domain/errors.go we have ErrItemNotFound? No, I defined `ErrCartNotFound` and `ErrItemNotFound` but didn't use `ErrItemNotFound` in `cart.go`.
		// Let's assume 500 or specifically check error string if I really want to be precise, 
        // but `cart.RemoveItem` returns `errors.New("item not found in cart")`.
        if err.Error() == "item not found in cart" {
            response.Error(w, http.StatusNotFound, "item not found in cart")
            return
        }

		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, cart)
}
