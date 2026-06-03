package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/microservices-platform/shared/errors"
	"github.com/microservices-platform/user-service/internal/entity"
)

type mockUserRepo struct {
	users  map[string]*entity.User
	counter int
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]*entity.User), counter: 0}
}

func (m *mockUserRepo) Create(ctx context.Context, user *entity.User) error {
	for _, u := range m.users {
		if u.Email == user.Email {
			return errors.NewAlreadyExists("user with this email already exists")
		}
	}
	m.counter++
	user.ID = fmt.Sprintf("mock-id-%d", m.counter)
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepo) GetByID(ctx context.Context, id string) (*entity.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, errors.NewNotFound("user not found")
	}
	return u, nil
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, errors.NewNotFound("user not found")
}

func (m *mockUserRepo) Update(ctx context.Context, user *entity.User) error {
	_, ok := m.users[user.ID]
	if !ok {
		return errors.NewNotFound("user not found")
	}
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepo) Delete(ctx context.Context, id string) error {
	_, ok := m.users[id]
	if !ok {
		return errors.NewNotFound("user not found")
	}
	delete(m.users, id)
	return nil
}

func (m *mockUserRepo) List(ctx context.Context) ([]*entity.User, error) {
	var users []*entity.User
	for _, u := range m.users {
		users = append(users, u)
	}
	return users, nil
}

func TestCreateUser_Success(t *testing.T) {
	svc := NewUserService(newMockUserRepo())
	user, err := svc.Create(context.Background(), "John", "john@test.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Name != "John" {
		t.Fatalf("expected name John, got %s", user.Name)
	}
	if user.Email != "john@test.com" {
		t.Fatalf("expected email john@test.com, got %s", user.Email)
	}
}

func TestCreateUser_EmptyName(t *testing.T) {
	svc := NewUserService(newMockUserRepo())
	_, err := svc.Create(context.Background(), "", "john@test.com")
	if err == nil {
		t.Fatal("expected error for empty name")
	}
	if appErr, ok := err.(*errors.AppError); ok {
		if appErr.Code != 400 {
			t.Fatalf("expected code 400, got %d", appErr.Code)
		}
	}
}

func TestCreateUser_InvalidEmail(t *testing.T) {
	svc := NewUserService(newMockUserRepo())
	_, err := svc.Create(context.Background(), "John", "invalid")
	if err == nil {
		t.Fatal("expected error for invalid email")
	}
}

func TestGetUser_Success(t *testing.T) {
	svc := NewUserService(newMockUserRepo())
	created, _ := svc.Create(context.Background(), "John", "john@test.com")
	fetched, err := svc.GetByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fetched.ID != created.ID {
		t.Fatalf("expected id %s, got %s", created.ID, fetched.ID)
	}
}

func TestGetUser_NotFound(t *testing.T) {
	svc := NewUserService(newMockUserRepo())
	_, err := svc.GetByID(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent user")
	}
}

func TestGetUserByEmail_Success(t *testing.T) {
	svc := NewUserService(newMockUserRepo())
	svc.Create(context.Background(), "John", "john@test.com")
	fetched, err := svc.GetByEmail(context.Background(), "john@test.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fetched.Email != "john@test.com" {
		t.Fatalf("expected email john@test.com, got %s", fetched.Email)
	}
}

func TestUpdateUser_Success(t *testing.T) {
	svc := NewUserService(newMockUserRepo())
	created, _ := svc.Create(context.Background(), "John", "john@test.com")
	updated, err := svc.Update(context.Background(), created.ID, "Jane", "jane@test.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.Name != "Jane" {
		t.Fatalf("expected name Jane, got %s", updated.Name)
	}
}

func TestDeleteUser_Success(t *testing.T) {
	svc := NewUserService(newMockUserRepo())
	created, _ := svc.Create(context.Background(), "John", "john@test.com")
	err := svc.Delete(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	_, err = svc.GetByID(context.Background(), created.ID)
	if err == nil {
		t.Fatal("expected error after deletion")
	}
}

func TestListUsers(t *testing.T) {
	svc := NewUserService(newMockUserRepo())
	svc.Create(context.Background(), "John", "john@test.com")
	svc.Create(context.Background(), "Jane", "jane@test.com")
	users, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
}
