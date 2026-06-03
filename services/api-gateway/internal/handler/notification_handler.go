package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	notificationpb "github.com/microservices-platform/notification-service/proto/notification/v1"

	"github.com/microservices-platform/shared/logger"
	"github.com/microservices-platform/shared/response"
	"google.golang.org/grpc"
)

type NotificationHandler struct {
	client notificationpb.NotificationServiceClient
}

func NewNotificationHandler(conn *grpc.ClientConn) *NotificationHandler {
	return &NotificationHandler{client: notificationpb.NewNotificationServiceClient(conn)}
}

type sendNotificationRequest struct {
	Recipient string `json:"recipient"`
	Subject   string `json:"subject"`
	Message   string `json:"message"`
}

func (h *NotificationHandler) Send(w http.ResponseWriter, r *http.Request) {
	var req sendNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	resp, err := h.client.SendNotification(r.Context(), &notificationpb.SendNotificationRequest{
		Recipient: req.Recipient, Subject: req.Subject, Message: req.Message,
	})
	if err != nil {
		logger.Error("SendNotification failed: %v", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, resp.Notification)
}

func (h *NotificationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if id == "" {
		response.Error(w, http.StatusBadRequest, "id is required")
		return
	}
	resp, err := h.client.GetNotification(r.Context(), &notificationpb.GetNotificationRequest{Id: id})
	if err != nil {
		logger.Error("GetNotification failed: %v", err)
		response.Error(w, http.StatusNotFound, "notification not found")
		return
	}
	response.JSON(w, http.StatusOK, resp.Notification)
}

func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	resp, err := h.client.ListNotifications(r.Context(), &notificationpb.ListNotificationsRequest{})
	if err != nil {
		logger.Error("ListNotifications failed: %v", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, resp.Notifications)
}
