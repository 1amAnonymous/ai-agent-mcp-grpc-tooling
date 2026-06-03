package service

import (
	"context"
	"strings"

	"github.com/microservices-platform/notification-service/internal/entity"
	"github.com/microservices-platform/notification-service/internal/repository"
	"github.com/microservices-platform/shared/errors"
)

type NotificationService struct {
	repo repository.NotificationRepository
}

func NewNotificationService(repo repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

func (s *NotificationService) Send(ctx context.Context, recipient, subject, message string) (*entity.Notification, error) {
	if strings.TrimSpace(recipient) == "" {
		return nil, errors.NewInvalidInput("recipient is required")
	}
	if strings.TrimSpace(subject) == "" {
		return nil, errors.NewInvalidInput("subject is required")
	}
	if strings.TrimSpace(message) == "" {
		return nil, errors.NewInvalidInput("message is required")
	}
	notification := &entity.Notification{
		Recipient: recipient,
		Subject:   subject,
		Message:   message,
		Status:    "sent",
	}
	if err := s.repo.Create(ctx, notification); err != nil {
		return nil, err
	}
	return notification, nil
}

func (s *NotificationService) GetByID(ctx context.Context, id string) (*entity.Notification, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.NewInvalidInput("id is required")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *NotificationService) List(ctx context.Context) ([]*entity.Notification, error) {
	return s.repo.List(ctx)
}
