.PHONY: all proto gen-proto run-user run-product run-notification run-gateway run-mcp run-agent run-all clean

all: gen-proto

gen-proto:
	protoc --proto_path=proto --go_out=services/user-service --go_opt=paths=source_relative --go-grpc_out=services/user-service --go-grpc_opt=paths=source_relative proto/user/v1/user.proto
	protoc --proto_path=proto --go_out=services/product-service --go_opt=paths=source_relative --go-grpc_out=services/product-service --go-grpc_opt=paths=source_relative proto/product/v1/product.proto
	protoc --proto_path=proto --go_out=services/notification-service --go_opt=paths=source_relative --go-grpc_out=services/notification-service --go-grpc_opt=paths=source_relative proto/notification/v1/notification.proto

run-user:
	go run ./services/user-service/cmd

run-product:
	go run ./services/product-service/cmd

run-notification:
	go run ./services/notification-service/cmd

run-gateway:
	go run ./services/api-gateway/cmd

run-mcp:
	go run ./services/mcp-server/cmd

run-agent:
	go run ./services/ai-agent/cmd

run-all:
	start powershell -Command "cd $(PWD); go run ./services/user-service/cmd"
	start powershell -Command "cd $(PWD); go run ./services/product-service/cmd"
	start powershell -Command "cd $(PWD); go run ./services/notification-service/cmd"
	start powershell -Command "cd $(PWD); go run ./services/api-gateway/cmd"
	start powershell -Command "cd $(PWD); go run ./services/mcp-server/cmd"
	start powershell -Command "cd $(PWD); go run ./services/ai-agent/cmd"

clean:
	rmdir /s /q services\user-service\proto 2>nul
	rmdir /s /q services\product-service\proto 2>nul
	rmdir /s /q services\notification-service\proto 2>nul
