package repository

import (
	"context"

	"github.com/microservices-platform/notification-service/internal/entity"
)

type NotificationRepository interface {
	Create(ctx context.Context, notification *entity.Notification) error
	GetByID(ctx context.Context, id string) (*entity.Notification, error)
	List(ctx context.Context) ([]*entity.Notification, error)
}
