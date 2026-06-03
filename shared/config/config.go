package config

import (
	"os"
	"strconv"
)

type Config struct {
	MongoDBURI      string
	MongoDBName     string
	GatewayPort     string
	UserServicePort string
	ProductServicePort string
	NotificationServicePort string
	MCPServerPort   string
	AgentPort       string
	GrokAPIKey      string
	GrokModel       string
	LLMAPIURL       string
	LLMProvider     string
	UserGRPCAddr    string
	ProductGRPCAddr string
	NotificationGRPCAddr string
	MCPAddr         string
	AgentAddr       string
	APIKey          string
}

func Load() *Config {
	return &Config{
		MongoDBURI:      getEnv("MONGODB_URI", "mongodb://localhost:27017"),
		MongoDBName:     getEnv("MONGODB_NAME", "microservices_db"),
		GatewayPort:     getEnv("GATEWAY_PORT", "8080"),
		UserServicePort: getEnv("USER_SERVICE_PORT", "50051"),
		ProductServicePort: getEnv("PRODUCT_SERVICE_PORT", "50052"),
		NotificationServicePort: getEnv("NOTIFICATION_SERVICE_PORT", "50053"),
		MCPServerPort:   getEnv("MCP_SERVER_PORT", "8090"),
		AgentPort:       getEnv("AGENT_PORT", "8091"),
		GrokAPIKey:      getEnv("GROK_API_KEY", ""),
		GrokModel:       getEnv("GROK_MODEL", "gemini-2.0-flash"),
		LLMAPIURL:       getEnv("LLM_API_URL", "https://generativelanguage.googleapis.com/v1beta/models"),
		LLMProvider:     getEnv("LLM_PROVIDER", "gemini"),
		UserGRPCAddr:    getEnv("USER_GRPC_ADDR", "localhost:50051"),
		ProductGRPCAddr: getEnv("PRODUCT_GRPC_ADDR", "localhost:50052"),
		NotificationGRPCAddr: getEnv("NOTIFICATION_GRPC_ADDR", "localhost:50053"),
		MCPAddr:         getEnv("MCP_ADDR", "localhost:8090"),
		AgentAddr:       getEnv("AGENT_ADDR", "localhost:8091"),
		APIKey:          getEnv("API_KEY", "dev-api-key-change-in-production"),
	}
}

func (c *Config) Port() int {
	p, err := strconv.Atoi(c.GatewayPort)
	if err != nil {
		return 8080
	}
	return p
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
