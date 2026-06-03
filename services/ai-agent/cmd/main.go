package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/microservices-platform/ai-agent/internal/agent"
	"github.com/microservices-platform/ai-agent/internal/handler"
	"github.com/microservices-platform/ai-agent/internal/llm"
	"github.com/microservices-platform/ai-agent/internal/memory"
	"github.com/microservices-platform/shared/config"
	"github.com/microservices-platform/shared/logger"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	cfg := config.Load()
	port := cfg.AgentPort
	logger.Info("Starting AI Agent on port %s", port)

	if cfg.GrokAPIKey == "" {
		logger.Warn("GROK_API_KEY not set. Agent will start but LLM calls may fail.")
	}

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
	memRepo := memory.NewMongoMemoryRepository(db)
	var llmProvider llm.LLMProvider
	switch cfg.LLMProvider {
	case "gemini":
		llmProvider = llm.NewGeminiProvider(cfg.GrokAPIKey, cfg.GrokModel, cfg.LLMAPIURL)
	default:
		llmProvider = llm.NewGrokProvider(cfg.GrokAPIKey, cfg.GrokModel, cfg.LLMAPIURL)
	}
	logger.Info("Using LLM provider: %s (model: %s)", cfg.LLMProvider, cfg.GrokModel)
	mcpURL := fmt.Sprintf("http://%s", cfg.MCPAddr)

	ag := agent.New(llmProvider, memRepo, mcpURL)
	if err := ag.RefreshTools(ctx); err != nil {
		logger.Warn("Failed to refresh tools on startup: %v", err)
	}

	agentHandler := handler.NewAgentHandler(ag)

	mux := http.NewServeMux()
	mux.HandleFunc("/chat", agentHandler.Chat)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"message":"AI Agent is running. POST to /chat to interact."}`))
	})

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: mux,
	}

	go func() {
		logger.Info("AI Agent HTTP server listening on :%s", port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down AI Agent...")
	httpServer.Close()
}
