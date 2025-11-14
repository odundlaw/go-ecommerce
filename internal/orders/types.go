package orders

import (
	"context"

	repo "github.com/odundlaw/go-ecommerce/internal/adapters/postgresql/sqlc"
)

type orderItems struct {
	ProductID int64 `json:"productId"`
	Quantity  int32 `json:"quantity"`
}

type createOrderItems struct {
	CustomerID int64        `json:"customerId"`
	Items      []orderItems `json:"items"`
}

type Service interface {
	PlaceOrder(ctx context.Context, tempOrder createOrderItems) (repo.Order, error)
}
