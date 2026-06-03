package server

import (
	"context"

	notificationpb "github.com/microservices-platform/notification-service/proto/notification/v1"

	"github.com/microservices-platform/notification-service/internal/entity"
	"github.com/microservices-platform/notification-service/internal/service"
	"github.com/microservices-platform/shared/errors"
	"github.com/microservices-platform/shared/logger"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type notificationGRPCServer struct {
	notificationpb.UnimplementedNotificationServiceServer
	svc *service.NotificationService
}

func NewNotificationGRPCServer(svc *service.NotificationService) notificationpb.NotificationServiceServer {
	return &notificationGRPCServer{svc: svc}
}

func appErrToGRPC(err error) error {
	if appErr, ok := err.(*errors.AppError); ok {
		switch appErr.Code {
		case 404:
			return status.Errorf(codes.NotFound, appErr.Message)
		case 400:
			return status.Errorf(codes.InvalidArgument, appErr.Message)
		default:
			return status.Errorf(codes.Internal, appErr.Message)
		}
	}
	return status.Errorf(codes.Internal, err.Error())
}

func (s *notificationGRPCServer) SendNotification(ctx context.Context, req *notificationpb.SendNotificationRequest) (*notificationpb.SendNotificationResponse, error) {
	logger.Info("SendNotification: recipient=%s subject=%s", req.GetRecipient(), req.GetSubject())
	notification, err := s.svc.Send(ctx, req.GetRecipient(), req.GetSubject(), req.GetMessage())
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	return &notificationpb.SendNotificationResponse{Notification: entityToProto(notification)}, nil
}

func (s *notificationGRPCServer) GetNotification(ctx context.Context, req *notificationpb.GetNotificationRequest) (*notificationpb.GetNotificationResponse, error) {
	logger.Info("GetNotification: id=%s", req.GetId())
	notification, err := s.svc.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	return &notificationpb.GetNotificationResponse{Notification: entityToProto(notification)}, nil
}

func (s *notificationGRPCServer) ListNotifications(ctx context.Context, req *notificationpb.ListNotificationsRequest) (*notificationpb.ListNotificationsResponse, error) {
	logger.Info("ListNotifications")
	notifications, err := s.svc.List(ctx)
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	var protoNotifications []*notificationpb.Notification
	for _, n := range notifications {
		protoNotifications = append(protoNotifications, entityToProto(n))
	}
	return &notificationpb.ListNotificationsResponse{Notifications: protoNotifications}, nil
}

func entityToProto(n *entity.Notification) *notificationpb.Notification {
	return &notificationpb.Notification{
		Id:        n.ID,
		Recipient: n.Recipient,
		Subject:   n.Subject,
		Message:   n.Message,
		Status:    n.Status,
		CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
