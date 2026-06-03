package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/microservices-platform/product-service/internal/repository"
	"github.com/microservices-platform/product-service/internal/server"
	"github.com/microservices-platform/product-service/internal/service"
	productpb "github.com/microservices-platform/product-service/proto/product/v1"
	"github.com/microservices-platform/shared/config"
	"github.com/microservices-platform/shared/logger"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg := config.Load()
	port := cfg.ProductServicePort
	logger.Info("Starting Product Service on port %s", port)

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
	productRepo := repository.NewMongoProductRepository(db)
	productSvc := service.NewProductService(productRepo)
	grpcServer := server.NewProductGRPCServer(productSvc)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		logger.Fatal("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	productpb.RegisterProductServiceServer(s, grpcServer)
	reflection.Register(s)

	go func() {
		logger.Info("Product Service gRPC server listening on :%s", port)
		if err := s.Serve(lis); err != nil {
			logger.Fatal("Failed to serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down Product Service...")
	s.GracefulStop()
}
