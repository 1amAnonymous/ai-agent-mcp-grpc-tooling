package router

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/microservices-platform/api-gateway/internal/handler"
	"github.com/microservices-platform/api-gateway/internal/middleware"
	"github.com/microservices-platform/shared/config"
	"github.com/microservices-platform/shared/logger"
)

func New(cfg *config.Config, userHandler *handler.UserHandler, productHandler *handler.ProductHandler, notificationHandler *handler.NotificationHandler) http.Handler {
	r := mux.NewRouter()

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	}).Methods("GET")

	api := r.PathPrefix("").Subrouter()

	api.HandleFunc("/users", userHandler.List).Methods("GET")
	api.HandleFunc("/users", userHandler.Create).Methods("POST")
	api.HandleFunc("/users/{id}", userHandler.GetByID).Methods("GET")
	api.HandleFunc("/users/{id}", userHandler.Update).Methods("PUT")
	api.HandleFunc("/users/{id}", userHandler.Delete).Methods("DELETE")

	api.HandleFunc("/products", productHandler.List).Methods("GET")
	api.HandleFunc("/products", productHandler.Create).Methods("POST")
	api.HandleFunc("/products/{id}", productHandler.GetByID).Methods("GET")
	api.HandleFunc("/products/{id}", productHandler.Update).Methods("PUT")
	api.HandleFunc("/products/{id}", productHandler.Delete).Methods("DELETE")

	api.HandleFunc("/notifications", notificationHandler.List).Methods("GET")
	api.HandleFunc("/notifications", notificationHandler.Send).Methods("POST")
	api.HandleFunc("/notifications/{id}", notificationHandler.GetByID).Methods("GET")

	var h http.Handler = r
	h = middleware.ContentTypeJSON(h)
	h = middleware.CORS(h)
	h = middleware.Recovery(h)

	logger.Info("Routes registered with gorilla/mux")
	return h
}
