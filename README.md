# AI-Powered Golang Microservices Platform

A production-style microservices platform with AI-powered natural language interface, built entirely in Go with gRPC, gorilla/mux, MCP, and Google Gemini AI integration.

## Architecture

```
User -> AI Agent (8091) -> MCP Server (8090) -> gRPC Services -> MongoDB Atlas
                         -> API Gateway (8081) -> gRPC Services -> MongoDB Atlas
```

### Services

| Service | Port | Technology | Description |
|---------|------|-----------|-------------|
| API Gateway | 8081 | gorilla/mux | REST API gateway, routes requests to gRPC services |
| User Service | 50051 | gRPC | User CRUD operations |
| Product Service | 50052 | gRPC | Product CRUD operations |
| Notification Service | 50053 | gRPC | Notification sending and history |
| MCP Server | 8090 | JSON-RPC | Exposes business operations as MCP tools |
| AI Agent | 8091 | HTTP | Natural language interface using Google Gemini AI |

### Data Flow

```
                           +------------------+
                           |   MongoDB Atlas  |
                           +--------+---------+
                                    |
          +---------+  +-----------+-----------+  +---------+
          |  User   |  |  Product  |  Notification |         |
          | Service |  |  Service  |    Service    |         |
          +----+----+  +-----+-----+------+------+         |
               |             |             |                |
               +------+------+------+------+                |
                      |             |                       |
              +-------v-------------v-------+         +-----+-------+
              |   API Gateway (8081)         |         |  AI Agent   |
              |   (gorilla/mux -> gRPC)      |         |  (8091)     |
              +------+-----------------------+         +-----+-------+
                     |                                       |
                     |                              +--------v-------+
                     |                              |  MCP Server    |
                     |                              |  (8090)        |
                     |                              +----------------+
                     |
              +-------v--------+
              |   Client Apps  |
              | (Postman, Web) |
              +----------------+
```

## Technology Stack

- **Language:** Go 1.26
- **HTTP Routing:** gorilla/mux
- **RPC:** gRPC with Protocol Buffers
- **Database:** MongoDB Atlas
- **AI Provider:** Google Gemini 2.5 Flash
- **Protocol:** MCP (Model Context Protocol) via JSON-RPC

## Prerequisites

- Go 1.26+ (https://go.dev/dl/)
- MongoDB Atlas account (https://www.mongodb.com/atlas)
- Google Gemini API key (https://aistudio.google.com/apikey)
- Protocol Buffers compiler (protoc)
- protoc-gen-go and protoc-gen-go-grpc

## MongoDB Atlas Setup

1. Create a free MongoDB Atlas account
2. Create a new cluster
3. Under "Database Access", create a database user with read/write privileges
4. Under "Network Access", add your IP address (or 0.0.0.0/0 for development)
5. Click "Connect" -> "Connect your application" and copy the connection string
6. Replace `<username>`, `<password>`, and `<cluster>` in the connection string

## Gemini API Setup

1. Sign up at https://aistudio.google.com/
2. Generate an API key from https://aistudio.google.com/apikey
3. Copy the API key for the `.env` file

## Environment Variables

Copy `.env.example` to `.env` and configure:

```env
# MongoDB Atlas
MONGODB_URI=mongodb+srv://username:password@cluster0.xxxxx.mongodb.net/?retryWrites=true&w=majority
MONGODB_NAME=microservices_db

# LLM API (Gemini)
GROK_API_KEY=your_gemini_api_key_here
GROK_MODEL=gemini-2.5-flash
LLM_PROVIDER=gemini
LLM_API_URL=https://generativelanguage.googleapis.com/v1beta/models

# API Gateway
GATEWAY_PORT=8081
API_KEY=dev-api-key-change-in-production

# User Service
USER_SERVICE_PORT=50051
USER_GRPC_ADDR=localhost:50051

# Product Service
PRODUCT_SERVICE_PORT=50052
PRODUCT_GRPC_ADDR=localhost:50052

# Notification Service
NOTIFICATION_SERVICE_PORT=50053
NOTIFICATION_GRPC_ADDR=localhost:50053

# MCP Server
MCP_SERVER_PORT=8090
MCP_ADDR=localhost:8090

# AI Agent
AGENT_PORT=8091
AGENT_ADDR=localhost:8091
```

## Project Structure

```
project-root/
  proto/
    user/v1/user.proto
    product/v1/product.proto
    notification/v1/notification.proto
  shared/
    config/config.go
    logger/logger.go
    errors/errors.go
    middleware/middleware.go
    response/response.go
  services/
    api-gateway/
      cmd/main.go
      internal/
        client/grpc_client.go
        handler/user_handler.go
        handler/product_handler.go
        handler/notification_handler.go
        middleware/middleware.go
        router/router.go
    user-service/
      cmd/main.go
      internal/
        entity/user.go
        repository/repository.go
        repository/mongo_repository.go
        service/service.go
        server/grpc.go
    product-service/
      cmd/main.go
      internal/
        entity/product.go
        repository/repository.go
        repository/mongo_repository.go
        service/service.go
        server/grpc.go
    notification-service/
      cmd/main.go
      internal/
        entity/notification.go
        repository/repository.go
        repository/mongo_repository.go
        service/service.go
        server/grpc.go
    mcp-server/
      cmd/main.go
      internal/
        client/grpc_client.go
        registry/registry.go
        server/server.go
    ai-agent/
      cmd/main.go
      internal/
        handler/handler.go
        agent/agent.go
        llm/provider.go
        llm/grok.go
        llm/gemini.go
        llm/prompts.go
        llm/tool_parser.go
        llm/memory.go
        memory/repository.go
        memory/mongo.go
  go.work
  Makefile
  .env.example
  generate_proto.ps1
  start_all.ps1
  postman_collection.json
  bruno_collection/
  README.md
```

## Startup Order (Windows PowerShell)

Open **6 separate PowerShell terminals** from the project root directory:

### Terminal 1 - User Service
```powershell
$env:MONGODB_URI = "your_mongodb_uri"
$env:MONGODB_NAME = "microservices_db"
$env:USER_SERVICE_PORT = "50051"
go run ./services/user-service/cmd
```

### Terminal 2 - Product Service
```powershell
$env:MONGODB_URI = "your_mongodb_uri"
$env:MONGODB_NAME = "microservices_db"
$env:PRODUCT_SERVICE_PORT = "50052"
go run ./services/product-service/cmd
```

### Terminal 3 - Notification Service
```powershell
$env:MONGODB_URI = "your_mongodb_uri"
$env:MONGODB_NAME = "microservices_db"
$env:NOTIFICATION_SERVICE_PORT = "50053"
go run ./services/notification-service/cmd
```

### Terminal 4 - API Gateway
```powershell
$env:GATEWAY_PORT = "8081"
$env:USER_GRPC_ADDR = "localhost:50051"
$env:PRODUCT_GRPC_ADDR = "localhost:50052"
$env:NOTIFICATION_GRPC_ADDR = "localhost:50053"
go run ./services/api-gateway/cmd
```

### Terminal 5 - MCP Server
```powershell
$env:MCP_SERVER_PORT = "8090"
$env:USER_GRPC_ADDR = "localhost:50051"
$env:PRODUCT_GRPC_ADDR = "localhost:50052"
$env:NOTIFICATION_GRPC_ADDR = "localhost:50053"
go run ./services/mcp-server/cmd
```

### Terminal 6 - AI Agent
```powershell
$env:AGENT_PORT = "8091"
$env:GROK_API_KEY = "your_gemini_api_key"
$env:GROK_MODEL = "gemini-2.5-flash"
$env:LLM_PROVIDER = "gemini"
$env:LLM_API_URL = "https://generativelanguage.googleapis.com/v1beta/models"
$env:MCP_ADDR = "localhost:8090"
$env:MONGODB_URI = "your_mongodb_uri"
go run ./services/ai-agent/cmd
```

### Quick Start Script
Start all 6 services with one command (`.env` file is loaded automatically):
```powershell
.\start_all.ps1
```

Stop all services:
```powershell
.\stop_all.ps1
```

## API Documentation

### Users API (via Gateway)
```
POST   /users          - Create user
GET    /users          - List users
GET    /users/{id}     - Get user by ID
PUT    /users/{id}     - Update user
DELETE /users/{id}     - Delete user
```

### Products API (via Gateway)
```
POST   /products       - Create product
GET    /products       - List products
GET    /products/{id}  - Get product by ID
PUT    /products/{id}  - Update product
DELETE /products/{id}  - Delete product
```

### Notifications API (via Gateway)
```
POST   /notifications  - Send notification
GET    /notifications  - List notifications
GET    /notifications/{id} - Get notification by ID
```

### API Response Format
```json
{
  "success": true,
  "data": { ... }
}
```

Error response:
```json
{
  "success": false,
  "error": "error message"
}
```

## MCP Documentation

The MCP Server uses JSON-RPC 2.0 protocol.

### List Tools
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "list_tools",
  "params": {}
}
```

### Call Tool
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "call_tool",
  "params": {
    "name": "create_user",
    "arguments": {
      "name": "John",
      "email": "john@example.com"
    }
  }
}
```

### Available Tools

| Tool | Description |
|------|-------------|
| create_user | Create a new user |
| get_user | Get user by ID |
| get_user_by_email | Get user by email |
| list_users | List all users |
| update_user | Update user details |
| delete_user | Delete a user |
| create_product | Create a new product |
| get_product | Get product by ID |
| list_products | List all products |
| update_product | Update product details |
| delete_product | Delete a product |
| send_notification | Send a notification |
| get_notification | Get notification by ID |
| list_notifications | List all notifications |

## AI Agent Documentation

The AI Agent provides a natural language interface to all business operations.

### Chat Endpoint
```json
POST http://localhost:8091/chat
{
  "message": "Create a user named John with email john@example.com",
  "session_id": "session-123"
}
```

### Example Conversations

**Single tool call:**
```
User: "Create a user named John"
Agent: Creates user via MCP tool, returns result
```

**Multi-step:**
```
User: "Create a product and email me confirmation"
Agent: Step 1: Creates product
       Step 2: Sends notification
       Returns: Both results
```

**Informational:**
```
User: "Show all products"
Agent: Lists all products
```

**Conversational:**
```
User: "Hello, what can you do?"
Agent: "I can help you manage users, products, and notifications..."
```

## gRPC Documentation

### User Service (port 50051)
```protobuf
service UserService {
  rpc CreateUser(CreateUserRequest) returns (CreateUserResponse);
  rpc GetUser(GetUserRequest) returns (GetUserResponse);
  rpc GetUserByEmail(GetUserByEmailRequest) returns (GetUserResponse);
  rpc UpdateUser(UpdateUserRequest) returns (UpdateUserResponse);
  rpc DeleteUser(DeleteUserRequest) returns (DeleteUserResponse);
  rpc ListUsers(ListUsersRequest) returns (ListUsersResponse);
}
```

### Product Service (port 50052)
```protobuf
service ProductService {
  rpc CreateProduct(CreateProductRequest) returns (CreateProductResponse);
  rpc GetProduct(GetProductRequest) returns (GetProductResponse);
  rpc UpdateProduct(UpdateProductRequest) returns (UpdateProductResponse);
  rpc DeleteProduct(DeleteProductRequest) returns (DeleteProductResponse);
  rpc ListProducts(ListProductsRequest) returns (ListProductsResponse);
}
```

### Notification Service (port 50053)
```protobuf
service NotificationService {
  rpc SendNotification(SendNotificationRequest) returns (SendNotificationResponse);
  rpc GetNotification(GetNotificationRequest) returns (GetNotificationResponse);
  rpc ListNotifications(ListNotificationsRequest) returns (ListNotificationsResponse);
}
```

## Proto Generation (PowerShell)

```powershell
# Ensure protoc, protoc-gen-go, and protoc-gen-go-grpc are installed
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Run the generation script
.\generate_proto.ps1
```

## Clean Architecture

Each service follows Clean Architecture principles:

```
Entity (Domain)
  |
Repository (Interface)
  |
MongoRepository (Implementation)
  |
Service (Business Logic)
  |
gRPC Server (Transport)
```

## Security

- API Key authentication available on gateway (set via `API_KEY` env var)
- Input validation at service layer
- CORS middleware
- Environment-based configuration
- Panic recovery middleware

## Testing

```powershell
# Run all unit tests
go test ./services/user-service/internal/...
go test ./services/product-service/internal/...
go test ./services/notification-service/internal/...
```

## Troubleshooting

### Connection refused to gRPC services
Ensure all services are started in the correct order (microservices first, then gateway/MCP).

### MongoDB connection fails
- Verify your MongoDB Atlas connection string
- Check that your IP is whitelisted in Atlas Network Access
- Ensure the database user has correct permissions

### AI Agent returns error
- Verify GROK_API_KEY is set correctly with your Gemini API key
- Check that LLM_PROVIDER is set to "gemini"
- Check that MCP Server is running on port 8090
- Gemini free tier has rate limits (see API response for retry timing)

### Port conflicts
Modify port settings in `.env` file or via environment variables, then run `.\stop_all.ps1` and `.\start_all.ps1` to restart.

### Windows Firewall
Windows may prompt to allow network access for Go binaries. Click "Allow access".

## License

MIT
