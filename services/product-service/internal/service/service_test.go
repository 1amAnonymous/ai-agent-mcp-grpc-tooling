package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/microservices-platform/product-service/internal/entity"
	"github.com/microservices-platform/shared/errors"
)

type mockProductRepo struct {
	products map[string]*entity.Product
	counter  int
}

func newMockProductRepo() *mockProductRepo {
	return &mockProductRepo{products: make(map[string]*entity.Product), counter: 0}
}

func (m *mockProductRepo) Create(ctx context.Context, p *entity.Product) error {
	m.counter++
	p.ID = fmt.Sprintf("mock-id-%d", m.counter)
	m.products[p.ID] = p
	return nil
}

func (m *mockProductRepo) GetByID(ctx context.Context, id string) (*entity.Product, error) {
	p, ok := m.products[id]
	if !ok {
		return nil, errors.NewNotFound("product not found")
	}
	return p, nil
}

func (m *mockProductRepo) Update(ctx context.Context, p *entity.Product) error {
	_, ok := m.products[p.ID]
	if !ok {
		return errors.NewNotFound("product not found")
	}
	m.products[p.ID] = p
	return nil
}

func (m *mockProductRepo) Delete(ctx context.Context, id string) error {
	_, ok := m.products[id]
	if !ok {
		return errors.NewNotFound("product not found")
	}
	delete(m.products, id)
	return nil
}

func (m *mockProductRepo) List(ctx context.Context) ([]*entity.Product, error) {
	var products []*entity.Product
	for _, p := range m.products {
		products = append(products, p)
	}
	return products, nil
}

func TestCreateProduct_Success(t *testing.T) {
	svc := NewProductService(newMockProductRepo())
	p, err := svc.Create(context.Background(), "Laptop", "Gaming laptop", 999.99)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p.Name != "Laptop" {
		t.Fatalf("expected name Laptop, got %s", p.Name)
	}
	if p.Price != 999.99 {
		t.Fatalf("expected price 999.99, got %f", p.Price)
	}
}

func TestCreateProduct_EmptyName(t *testing.T) {
	svc := NewProductService(newMockProductRepo())
	_, err := svc.Create(context.Background(), "", "desc", 10.0)
	if err == nil {
		t.Fatal("expected error for empty name")
	}
}

func TestCreateProduct_InvalidPrice(t *testing.T) {
	svc := NewProductService(newMockProductRepo())
	_, err := svc.Create(context.Background(), "Product", "desc", -1)
	if err == nil {
		t.Fatal("expected error for negative price")
	}
}

func TestGetProduct_Success(t *testing.T) {
	svc := NewProductService(newMockProductRepo())
	created, _ := svc.Create(context.Background(), "Laptop", "Gaming", 999.99)
	fetched, err := svc.GetByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fetched.ID != created.ID {
		t.Fatalf("expected id %s, got %s", created.ID, fetched.ID)
	}
}

func TestGetProduct_NotFound(t *testing.T) {
	svc := NewProductService(newMockProductRepo())
	_, err := svc.GetByID(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent product")
	}
}

func TestUpdateProduct_Success(t *testing.T) {
	svc := NewProductService(newMockProductRepo())
	created, _ := svc.Create(context.Background(), "Laptop", "Gaming", 999.99)
	updated, err := svc.Update(context.Background(), created.ID, "Desktop", "Workstation", 1499.99)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.Name != "Desktop" {
		t.Fatalf("expected name Desktop, got %s", updated.Name)
	}
}

func TestDeleteProduct_Success(t *testing.T) {
	svc := NewProductService(newMockProductRepo())
	created, _ := svc.Create(context.Background(), "Laptop", "Gaming", 999.99)
	err := svc.Delete(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	_, err = svc.GetByID(context.Background(), created.ID)
	if err == nil {
		t.Fatal("expected error after deletion")
	}
}

func TestListProducts(t *testing.T) {
	svc := NewProductService(newMockProductRepo())
	svc.Create(context.Background(), "Laptop", "Gaming", 999.99)
	svc.Create(context.Background(), "Phone", "Mobile", 699.99)
	products, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(products) != 2 {
		t.Fatalf("expected 2 products, got %d", len(products))
	}
}
