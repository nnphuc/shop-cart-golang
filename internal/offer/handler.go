package offer

import (
	"encoding/json"
	"net/http"
    "time"

	"shop-cart-golang/pkg/response"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateOffer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code           string    `json:"code"`
		DiscountAmount float64   `json:"discount_amount"`
        IsPercentage   bool      `json:"is_percentage"`
		ValidTo        time.Time `json:"valid_to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

    if req.Code == "" || req.DiscountAmount <= 0 {
        response.Error(w, http.StatusBadRequest, "code and positive discount required")
        return
    }

	offer, err := h.service.CreateOffer(r.Context(), req.Code, req.DiscountAmount, req.IsPercentage, req.ValidTo)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, offer)
}

func (h *Handler) Validate(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Code string `json:"code"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        response.Error(w, http.StatusBadRequest, "invalid request body")
        return
    }

    offer, err := h.service.ValidateOffer(r.Context(), req.Code)
    if err != nil {
        if err == ErrOfferNotFound {
            response.Error(w, http.StatusNotFound, "offer not found")
            return
        }
        if err == ErrOfferExpired {
            response.Error(w, http.StatusBadRequest, "offer expired")
            return
        }
        response.Error(w, http.StatusInternalServerError, err.Error())
        return
    }
    response.JSON(w, http.StatusOK, offer)
}
