package products

import (
	"context"

	repo "github.com/Oghene101/ecom/internal/adapters/postgresql/sqlc"
)

type Service interface {
	GetProductById(ctx context.Context, id int64) (repo.Product, error)
	ListProducts(ctx context.Context) ([]repo.Product, error)
}

type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{
		repo: repo,
	}
}

func (s *svc) GetProductById(ctx context.Context, id int64) (repo.Product, error) {
	return s.repo.GetProductById(ctx, id)
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}
