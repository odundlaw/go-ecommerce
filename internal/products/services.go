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
	repo *repo.Queries
}

func NewService(repo *repo.Queries) Service {
	return &svc{repo: repo}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *svc) GetProductByID(ctx context.Context, ID int64) (repo.Product, error) {
	return s.repo.FindProductByID(ctx, ID)
}
