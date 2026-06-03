package client

import (
	"github.com/microservices-platform/shared/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GRPCClients struct {
	UserConn         *grpc.ClientConn
	ProductConn      *grpc.ClientConn
	NotificationConn *grpc.ClientConn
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
		UserConn:         userConn,
		ProductConn:      productConn,
		NotificationConn: notificationConn,
	}, nil
}

func (c *GRPCClients) Close() {
	if c.UserConn != nil {
		c.UserConn.Close()
	}
	if c.ProductConn != nil {
		c.ProductConn.Close()
	}
	if c.NotificationConn != nil {
		c.NotificationConn.Close()
	}
}
