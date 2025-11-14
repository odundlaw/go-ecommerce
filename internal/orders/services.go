package orders

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	repo "github.com/odundlaw/go-ecommerce/internal/adapters/postgresql/sqlc"
)

type svc struct {
	repo repo.Queries
	db   *pgx.Conn
}

func NewService(repo repo.Queries, db *pgx.Conn) *svc {
	return &svc{
		repo,
		db,
	}
}

func (s *svc) PlaceOrder(ctx context.Context, tempOrder createOrderItems) (repo.Order, error) {
	if tempOrder.CustomerID == 0 {
		return repo.Order{}, fmt.Errorf("customer with CustomerID: %d does not exist", tempOrder.CustomerID)
	}

	if len(tempOrder.Items) == 0 {
		return repo.Order{}, fmt.Errorf("there should be at least one order item")
	}

	var pIDS []int64
	var orderItemMap map[int64]orderItems
	for _, items := range tempOrder.Items {
		pIDS = append(pIDS, items.ProductID)
		orderItemMap[items.ProductID] = items
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Order{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.repo.WithTx(tx)

	if len(pIDS) < 1 {
		return repo.Order{}, nil
	}

	order, err := qtx.CreateOrder(ctx, int64(tempOrder.CustomerID))
	if err != nil {
		return repo.Order{}, nil
	}

	products, err := qtx.FindProductsByID(ctx, pIDS)
	if err != nil {
		return repo.Order{}, nil
	}

	if len(products) != len(pIDS) {
		found := make(map[int64]bool)
		for _, p := range products {
			found[p.ID] = true
		}

		var missing []int64
		for _, id := range pIDS {
			if !found[id] {
				missing = append(missing, id)
			}
		}

		return repo.Order{}, nil
	}

	for _, p := range products {
		item, found := orderItemMap[p.ID]
		if !found {
			return repo.Order{}, nil
		}

		if p.Quantity < item.Quantity {
			return repo.Order{}, nil
		}

		_, err := qtx.CreateOrderItems(ctx, repo.CreateOrderItemsParams{
			OrderID:    int64(order.ID),
			ProductID:  p.ID,
			Quantity:   item.Quantity,
			PriceCents: p.PriceInCenters,
		})
		if err != nil {
			return repo.Order{}, nil
		}

	}

	return order, nil
}
