package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/microservices-platform/api-gateway/internal/client"
	"github.com/microservices-platform/api-gateway/internal/handler"
	"github.com/microservices-platform/api-gateway/internal/router"
	"github.com/microservices-platform/shared/config"
	"github.com/microservices-platform/shared/logger"
)

func main() {
	cfg := config.Load()
	port := cfg.GatewayPort
	logger.Info("Starting API Gateway on port %s", port)

	grpcClients, err := client.NewGRPCClients(cfg)
	if err != nil {
		logger.Fatal("Failed to create gRPC clients: %v", err)
	}
	defer grpcClients.Close()

	userHandler := handler.NewUserHandler(grpcClients.UserConn)
	productHandler := handler.NewProductHandler(grpcClients.ProductConn)
	notificationHandler := handler.NewNotificationHandler(grpcClients.NotificationConn)

	handler := router.New(cfg, userHandler, productHandler, notificationHandler)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: handler,
	}

	go func() {
		logger.Info("API Gateway HTTP server listening on :%s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down API Gateway...")
	server.Close()
}
