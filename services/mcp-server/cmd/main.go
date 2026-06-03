package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/microservices-platform/mcp-server/internal/client"
	"github.com/microservices-platform/mcp-server/internal/registry"
	"github.com/microservices-platform/mcp-server/internal/server"
	"github.com/microservices-platform/shared/config"
	"github.com/microservices-platform/shared/logger"
)

func main() {
	cfg := config.Load()
	port := cfg.MCPServerPort
	logger.Info("Starting MCP Server on port %s", port)

	grpcClients, err := client.NewGRPCClients(cfg)
	if err != nil {
		logger.Fatal("Failed to create gRPC clients: %v", err)
	}

	toolRegistry := registry.New(grpcClients)
	mcpHandler := server.NewMCPHandler(toolRegistry)

	mux := http.NewServeMux()
	mux.Handle("/mcp", mcpHandler)
	mux.HandleFunc("/tools", mcpHandler.ListTools)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: mux,
	}

	go func() {
		logger.Info("MCP Server HTTP server listening on :%s", port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down MCP Server...")
	httpServer.Close()
}
