// Package orders where all orders related items are stroed
package orders

import (
	"log"
	"net/http"

	"github.com/odundlaw/go-ecommerce/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service,
	}
}

func (h *handler) PlaceOrders(w http.ResponseWriter, r *http.Request) {
	var tempOrder createOrderItems

	if err := json.ReadJSON(r, &tempOrder); err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	createdOrder, err := h.service.PlaceOrder(r.Context(), tempOrder)
	if err != nil {
		log.Println(err)

		if err == ErrorProductNotFound {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.WriteJSON(w, http.StatusCreated, createdOrder)
}
