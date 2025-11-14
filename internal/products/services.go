package products

import (
	"context"

	repo "github.com/odundlaw/go-ecommerce/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	GetProductByID(ctx context.Context, ID int64) (repo.Product, error)
}

type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{repo}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return repo.Querier.ListProducts(s.repo, ctx)
}

func (s *svc) GetProductByID(ctx context.Context, ID int64) (repo.Product, error) {
	return repo.Querier.FindProductByID(s.repo, ctx, ID)
}
