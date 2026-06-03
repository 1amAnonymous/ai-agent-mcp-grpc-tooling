package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/microservices-platform/notification-service/internal/entity"
	"github.com/microservices-platform/shared/errors"
)

type mockNotifRepo struct {
	notifications map[string]*entity.Notification
	counter       int
}

func newMockNotifRepo() *mockNotifRepo {
	return &mockNotifRepo{notifications: make(map[string]*entity.Notification), counter: 0}
}

func (m *mockNotifRepo) Create(ctx context.Context, n *entity.Notification) error {
	m.counter++
	n.ID = fmt.Sprintf("mock-id-%d", m.counter)
	m.notifications[n.ID] = n
	return nil
}

func (m *mockNotifRepo) GetByID(ctx context.Context, id string) (*entity.Notification, error) {
	n, ok := m.notifications[id]
	if !ok {
		return nil, errors.NewNotFound("notification not found")
	}
	return n, nil
}

func (m *mockNotifRepo) List(ctx context.Context) ([]*entity.Notification, error) {
	var notifications []*entity.Notification
	for _, n := range m.notifications {
		notifications = append(notifications, n)
	}
	return notifications, nil
}

func TestSendNotification_Success(t *testing.T) {
	svc := NewNotificationService(newMockNotifRepo())
	n, err := svc.Send(context.Background(), "user@test.com", "Welcome", "Hello!")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if n.Recipient != "user@test.com" {
		t.Fatalf("expected recipient user@test.com, got %s", n.Recipient)
	}
	if n.Status != "sent" {
		t.Fatalf("expected status sent, got %s", n.Status)
	}
}

func TestSendNotification_EmptyRecipient(t *testing.T) {
	svc := NewNotificationService(newMockNotifRepo())
	_, err := svc.Send(context.Background(), "", "Subject", "Message")
	if err == nil {
		t.Fatal("expected error for empty recipient")
	}
}

func TestSendNotification_EmptySubject(t *testing.T) {
	svc := NewNotificationService(newMockNotifRepo())
	_, err := svc.Send(context.Background(), "user@test.com", "", "Message")
	if err == nil {
		t.Fatal("expected error for empty subject")
	}
}

func TestSendNotification_EmptyMessage(t *testing.T) {
	svc := NewNotificationService(newMockNotifRepo())
	_, err := svc.Send(context.Background(), "user@test.com", "Subject", "")
	if err == nil {
		t.Fatal("expected error for empty message")
	}
}

func TestGetNotification_NotFound(t *testing.T) {
	svc := NewNotificationService(newMockNotifRepo())
	_, err := svc.GetByID(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent notification")
	}
}

func TestListNotifications(t *testing.T) {
	svc := NewNotificationService(newMockNotifRepo())
	svc.Send(context.Background(), "a@test.com", "Subject1", "Msg1")
	svc.Send(context.Background(), "b@test.com", "Subject2", "Msg2")
	notifs, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(notifs) != 2 {
		t.Fatalf("expected 2 notifications, got %d", len(notifs))
	}
}
