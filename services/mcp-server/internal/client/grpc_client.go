package client

import (
	notificationpb "github.com/microservices-platform/notification-service/proto/notification/v1"
	productpb "github.com/microservices-platform/product-service/proto/product/v1"
	"github.com/microservices-platform/shared/config"
	userpb "github.com/microservices-platform/user-service/proto/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GRPCClients struct {
	User         userpb.UserServiceClient
	Product      productpb.ProductServiceClient
	Notification notificationpb.NotificationServiceClient
}

func NewGRPCClients(cfg *config.Config) (*GRPCClients, error) {
	userConn, err := grpc.Dial(cfg.UserGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	productConn, err := grpc.Dial(cfg.ProductGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		userConn.Close()
		return nil, err
	}
	notificationConn, err := grpc.Dial(cfg.NotificationGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		userConn.Close()
		productConn.Close()
		return nil, err
	}
	return &GRPCClients{
		User:         userpb.NewUserServiceClient(userConn),
		Product:      productpb.NewProductServiceClient(productConn),
		Notification: notificationpb.NewNotificationServiceClient(notificationConn),
	}, nil
}
