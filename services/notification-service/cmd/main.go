package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/microservices-platform/notification-service/internal/repository"
	"github.com/microservices-platform/notification-service/internal/server"
	"github.com/microservices-platform/notification-service/internal/service"
	notificationpb "github.com/microservices-platform/notification-service/proto/notification/v1"
	"github.com/microservices-platform/shared/config"
	"github.com/microservices-platform/shared/logger"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg := config.Load()
	port := cfg.NotificationServicePort
	logger.Info("Starting Notification Service on port %s", port)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoDBURI))
	if err != nil {
		logger.Fatal("Failed to connect to MongoDB: %v", err)
	}
	defer mongoClient.Disconnect(ctx)

	if err := mongoClient.Ping(ctx, nil); err != nil {
		logger.Fatal("Failed to ping MongoDB: %v", err)
	}
	logger.Info("Connected to MongoDB")

	db := mongoClient.Database(cfg.MongoDBName)
	notifRepo := repository.NewMongoNotificationRepository(db)
	notifSvc := service.NewNotificationService(notifRepo)
	grpcServer := server.NewNotificationGRPCServer(notifSvc)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		logger.Fatal("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	notificationpb.RegisterNotificationServiceServer(s, grpcServer)
	reflection.Register(s)

	go func() {
		logger.Info("Notification Service gRPC server listening on :%s", port)
		if err := s.Serve(lis); err != nil {
			logger.Fatal("Failed to serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down Notification Service...")
	s.GracefulStop()
}
