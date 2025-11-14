// Package products where all products data is strored
package products

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/odundlaw/go-ecommerce/internal/helpers"
	"github.com/odundlaw/go-ecommerce/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println("an error occured")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.WriteJSON(w, http.StatusOK, products)
}

func (h *handler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	requestID := chi.URLParam(r, "productID")
	productID := helpers.ParseParams(requestID, 0)

	product, err := h.service.GetProductByID(r.Context(), int64(productID))
	if err != nil {
		log.Printf("cannot get product with the specified ID %s\n", requestID)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.WriteJSON(w, http.StatusOK, product)
}
