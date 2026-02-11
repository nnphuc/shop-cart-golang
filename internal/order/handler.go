package order

import (
	"encoding/json"
	"net/http"

	"shop-cart-golang/pkg/response"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CartID        string `json:"cart_id"`
		UserID        string `json:"user_id"`
		OfferCode     string `json:"offer_code"`
		PaymentMethod string `json:"payment_method"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

    if req.CartID == "" || req.UserID == "" {
        response.Error(w, http.StatusBadRequest, "cart_id and user_id required")
        return
    }

	order, err := h.service.CreateOrder(r.Context(), req.CartID, req.UserID, req.OfferCode, req.PaymentMethod)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, order)
}
