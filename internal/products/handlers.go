// Package products where all products data is strored
package products

import (
	"log"
	"net/http"

	"github.com/odundlaw/go-ecommerce/internal/json"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println("an error occured")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// 1. call teh service to list the ListProducts()
	// 2. Return JSON in an HTTP Response

	products := struct {
		Products []string `json:"products"`
	}{
		Products: []string{"Hello", "world"},
	}

	json.WriteJSON(w, http.StatusOK, products)
}
