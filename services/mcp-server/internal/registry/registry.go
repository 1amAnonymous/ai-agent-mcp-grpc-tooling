package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/microservices-platform/mcp-server/internal/client"
	"github.com/microservices-platform/shared/logger"
	notificationpb "github.com/microservices-platform/notification-service/proto/notification/v1"
	productpb "github.com/microservices-platform/product-service/proto/product/v1"
	userpb "github.com/microservices-platform/user-service/proto/user/v1"
)

type ToolFunc func(ctx context.Context, args json.RawMessage) (interface{}, error)

type ToolSchema struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties"`
	Required   []string               `json:"required,omitempty"`
}

type Tool struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	InputSchema ToolSchema `json:"input_schema"`
	Execute     ToolFunc   `json:"-"`
}

type Registry struct {
	mu    sync.RWMutex
	tools map[string]Tool
}

func New(clients *client.GRPCClients) *Registry {
	r := &Registry{tools: make(map[string]Tool)}
	r.registerAll(clients)
	return r
}

func (r *Registry) registerAll(c *client.GRPCClients) {
	r.Register(Tool{
		Name:        "create_user",
		Description: "Create a new user with name and email",
		InputSchema: ToolSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"name":  map[string]interface{}{"type": "string", "description": "User's full name"},
				"email": map[string]interface{}{"type": "string", "description": "User's email address"},
			},
			Required: []string{"name", "email"},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			var params struct {
				Name  string `json:"name"`
				Email string `json:"email"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}
			resp, err := c.User.CreateUser(ctx, &userpb.CreateUserRequest{Name: params.Name, Email: params.Email})
			if err != nil {
				return nil, err
			}
			return resp.User, nil
		},
	})

	r.Register(Tool{
		Name:        "get_user",
		Description: "Get a user by their ID",
		InputSchema: ToolSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "User ID"},
			},
			Required: []string{"id"},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			var params struct{ ID string `json:"id"` }
			if err := json.Unmarshal(args, &params); err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}
			resp, err := c.User.GetUser(ctx, &userpb.GetUserRequest{Id: params.ID})
			if err != nil {
				return nil, err
			}
			return resp.User, nil
		},
	})

	r.Register(Tool{
		Name:        "get_user_by_email",
		Description: "Get a user by their email address",
		InputSchema: ToolSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"email": map[string]interface{}{"type": "string", "description": "User's email address"},
			},
			Required: []string{"email"},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			var params struct{ Email string `json:"email"` }
			if err := json.Unmarshal(args, &params); err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}
			resp, err := c.User.GetUserByEmail(ctx, &userpb.GetUserByEmailRequest{Email: params.Email})
			if err != nil {
				return nil, err
			}
			return resp.User, nil
		},
	})

	r.Register(Tool{
		Name:        "list_users",
		Description: "List all users in the system",
		InputSchema: ToolSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			resp, err := c.User.ListUsers(ctx, &userpb.ListUsersRequest{})
			if err != nil {
				return nil, err
			}
			return resp.Users, nil
		},
	})

	r.Register(Tool{
		Name:        "update_user",
		Description: "Update a user's name and/or email",
		InputSchema: ToolSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"id":    map[string]interface{}{"type": "string", "description": "User ID"},
				"name":  map[string]interface{}{"type": "string", "description": "New name"},
				"email": map[string]interface{}{"type": "string", "description": "New email"},
			},
			Required: []string{"id"},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			var params struct {
				ID    string `json:"id"`
				Name  string `json:"name"`
				Email string `json:"email"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}
			resp, err := c.User.UpdateUser(ctx, &userpb.UpdateUserRequest{
				Id: params.ID, Name: params.Name, Email: params.Email,
			})
			if err != nil {
				return nil, err
			}
			return resp.User, nil
		},
	})

	r.Register(Tool{
		Name:        "delete_user",
		Description: "Delete a user by ID",
		InputSchema: ToolSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "User ID"},
			},
			Required: []string{"id"},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			var params struct{ ID string `json:"id"` }
			if err := json.Unmarshal(args, &params); err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}
			resp, err := c.User.DeleteUser(ctx, &userpb.DeleteUserRequest{Id: params.ID})
			if err != nil {
				return nil, err
			}
			return map[string]bool{"success": resp.Success}, nil
		},
	})

	r.Register(Tool{
		Name:        "create_product",
		Description: "Create a new product with name, description, and price",
		InputSchema: ToolSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"name":        map[string]interface{}{"type": "string", "description": "Product name"},
				"description": map[string]interface{}{"type": "string", "description": "Product description"},
				"price":       map[string]interface{}{"type": "number", "description": "Product price"},
			},
			Required: []string{"name", "price"},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			var params struct {
				Name        string  `json:"name"`
				Description string  `json:"description"`
				Price       float64 `json:"price"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}
			resp, err := c.Product.CreateProduct(ctx, &productpb.CreateProductRequest{
				Name: params.Name, Description: params.Description, Price: params.Price,
			})
			if err != nil {
				return nil, err
			}
			return resp.Product, nil
		},
	})

	r.Register(Tool{
		Name:        "get_product",
		Description: "Get a product by ID",
		InputSchema: ToolSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "Product ID"},
			},
			Required: []string{"id"},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			var params struct{ ID string `json:"id"` }
			if err := json.Unmarshal(args, &params); err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}
			resp, err := c.Product.GetProduct(ctx, &productpb.GetProductRequest{Id: params.ID})
			if err != nil {
				return nil, err
			}
			return resp.Product, nil
		},
	})

	r.Register(Tool{
		Name:        "list_products",
		Description: "List all products in the system",
		InputSchema: ToolSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			resp, err := c.Product.ListProducts(ctx, &productpb.ListProductsRequest{})
			if err != nil {
				return nil, err
			}
			return resp.Products, nil
		},
	})

	r.Register(Tool{
		Name:        "update_product",
		Description: "Update a product's name, description, and/or price",
		InputSchema: ToolSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"id":          map[string]interface{}{"type": "string", "description": "Product ID"},
				"name":        map[string]interface{}{"type": "string", "description": "New name"},
				"description": map[string]interface{}{"type": "string", "description": "New description"},
				"price":       map[string]interface{}{"type": "number", "description": "New price"},
			},
			Required: []string{"id"},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			var params struct {
				ID          string  `json:"id"`
				Name        string  `json:"name"`
				Description string  `json:"description"`
				Price       float64 `json:"price"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}
			resp, err := c.Product.UpdateProduct(ctx, &productpb.UpdateProductRequest{
				Id: params.ID, Name: params.Name, Description: params.Description, Price: params.Price,
			})
			if err != nil {
				return nil, err
			}
			return resp.Product, nil
		},
	})

	r.Register(Tool{
		Name:        "delete_product",
		Description: "Delete a product by ID",
		InputSchema: ToolSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "Product ID"},
			},
			Required: []string{"id"},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			var params struct{ ID string `json:"id"` }
			if err := json.Unmarshal(args, &params); err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}
			resp, err := c.Product.DeleteProduct(ctx, &productpb.DeleteProductRequest{Id: params.ID})
			if err != nil {
				return nil, err
			}
			return map[string]bool{"success": resp.Success}, nil
		},
	})

	r.Register(Tool{
		Name:        "send_notification",
		Description: "Send a notification to a recipient",
		InputSchema: ToolSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"recipient": map[string]interface{}{"type": "string", "description": "Recipient email or identifier"},
				"subject":   map[string]interface{}{"type": "string", "description": "Notification subject"},
				"message":   map[string]interface{}{"type": "string", "description": "Notification message body"},
			},
			Required: []string{"recipient", "subject", "message"},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			var params struct {
				Recipient string `json:"recipient"`
				Subject   string `json:"subject"`
				Message   string `json:"message"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}
			resp, err := c.Notification.SendNotification(ctx, &notificationpb.SendNotificationRequest{
				Recipient: params.Recipient, Subject: params.Subject, Message: params.Message,
			})
			if err != nil {
				return nil, err
			}
			return resp.Notification, nil
		},
	})

	r.Register(Tool{
		Name:        "get_notification",
		Description: "Get a notification by ID",
		InputSchema: ToolSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "Notification ID"},
			},
			Required: []string{"id"},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			var params struct{ ID string `json:"id"` }
			if err := json.Unmarshal(args, &params); err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}
			resp, err := c.Notification.GetNotification(ctx, &notificationpb.GetNotificationRequest{Id: params.ID})
			if err != nil {
				return nil, err
			}
			return resp.Notification, nil
		},
	})

	r.Register(Tool{
		Name:        "list_notifications",
		Description: "List all notifications in the system",
		InputSchema: ToolSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
		Execute: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			resp, err := c.Notification.ListNotifications(ctx, &notificationpb.ListNotificationsRequest{})
			if err != nil {
				return nil, err
			}
			return resp.Notifications, nil
		},
	})
}

func (r *Registry) Register(tool Tool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[tool.Name] = tool
	logger.Info("Registered tool: %s", tool.Name)
}

func (r *Registry) Get(name string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tool, ok := r.tools[name]
	return tool, ok
}

func (r *Registry) List() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		result = append(result, t)
	}
	return result
}
