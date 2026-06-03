package service

import (
	"context"
	"strings"

	"github.com/microservices-platform/product-service/internal/entity"
	"github.com/microservices-platform/product-service/internal/repository"
	"github.com/microservices-platform/shared/errors"
)

type ProductService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) Create(ctx context.Context, name, description string, price float64) (*entity.Product, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.NewInvalidInput("name is required")
	}
	if price <= 0 {
		return nil, errors.NewInvalidInput("price must be greater than zero")
	}
	product := &entity.Product{Name: name, Description: description, Price: price}
	if err := s.repo.Create(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *ProductService) GetByID(ctx context.Context, id string) (*entity.Product, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.NewInvalidInput("id is required")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *ProductService) Update(ctx context.Context, id, name, description string, price float64) (*entity.Product, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.NewInvalidInput("id is required")
	}
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) != "" {
		product.Name = name
	}
	if strings.TrimSpace(description) != "" {
		product.Description = description
	}
	if price > 0 {
		product.Price = price
	}
	if err := s.repo.Update(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *ProductService) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.NewInvalidInput("id is required")
	}
	return s.repo.Delete(ctx, id)
}

func (s *ProductService) List(ctx context.Context) ([]*entity.Product, error) {
	return s.repo.List(ctx)
}
