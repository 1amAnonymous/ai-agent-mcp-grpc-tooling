package repository

import (
	"context"
	"time"

	"github.com/microservices-platform/notification-service/internal/entity"
	"github.com/microservices-platform/shared/errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type mongoNotificationRepository struct {
	coll *mongo.Collection
}

func NewMongoNotificationRepository(db *mongo.Database) NotificationRepository {
	return &mongoNotificationRepository{coll: db.Collection("notifications")}
}

func (r *mongoNotificationRepository) Create(ctx context.Context, notification *entity.Notification) error {
	notification.ID = primitive.NewObjectID().Hex()
	notification.CreatedAt = time.Now()
	if notification.Status == "" {
		notification.Status = "sent"
	}
	_, err := r.coll.InsertOne(ctx, notification)
	return err
}

func (r *mongoNotificationRepository) GetByID(ctx context.Context, id string) (*entity.Notification, error) {
	var notification entity.Notification
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&notification)
	if err == mongo.ErrNoDocuments {
		return nil, errors.NewNotFound("notification not found")
	}
	return &notification, err
}

func (r *mongoNotificationRepository) List(ctx context.Context) ([]*entity.Notification, error) {
	cursor, err := r.coll.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var notifications []*entity.Notification
	if err := cursor.All(ctx, &notifications); err != nil {
		return nil, err
	}
	return notifications, nil
}
