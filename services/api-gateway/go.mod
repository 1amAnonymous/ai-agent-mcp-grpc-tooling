module github.com/microservices-platform/api-gateway

go 1.26

require (
	github.com/gorilla/mux v1.8.1
	github.com/microservices-platform/notification-service v0.0.0
	github.com/microservices-platform/product-service v0.0.0
	github.com/microservices-platform/shared v0.0.0
	github.com/microservices-platform/user-service v0.0.0
	google.golang.org/grpc v1.70.0
)

require (
	golang.org/x/net v0.32.0 // indirect
	golang.org/x/sys v0.28.0 // indirect
	golang.org/x/text v0.21.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20241202173237-19429a94021a // indirect
	google.golang.org/protobuf v1.36.5 // indirect
)

replace github.com/microservices-platform/shared => ../../shared

replace github.com/microservices-platform/user-service => ../user-service

replace github.com/microservices-platform/product-service => ../product-service

replace github.com/microservices-platform/notification-service => ../notification-service
