package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	userpb "github.com/microservices-platform/user-service/proto/user/v1"

	"github.com/microservices-platform/shared/logger"
	"github.com/microservices-platform/shared/response"
	"google.golang.org/grpc"
)

type UserHandler struct {
	client userpb.UserServiceClient
}

func NewUserHandler(conn *grpc.ClientConn) *UserHandler {
	return &UserHandler{client: userpb.NewUserServiceClient(conn)}
}

type createUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type updateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	resp, err := h.client.CreateUser(r.Context(), &userpb.CreateUserRequest{Name: req.Name, Email: req.Email})
	if err != nil {
		logger.Error("CreateUser failed: %v", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, resp.User)
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if id == "" {
		response.Error(w, http.StatusBadRequest, "id is required")
		return
	}
	resp, err := h.client.GetUser(r.Context(), &userpb.GetUserRequest{Id: id})
	if err != nil {
		logger.Error("GetUser failed: %v", err)
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}
	response.JSON(w, http.StatusOK, resp.User)
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	resp, err := h.client.ListUsers(r.Context(), &userpb.ListUsersRequest{})
	if err != nil {
		logger.Error("ListUsers failed: %v", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, resp.Users)
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if id == "" {
		response.Error(w, http.StatusBadRequest, "id is required")
		return
	}
	var req updateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	resp, err := h.client.UpdateUser(r.Context(), &userpb.UpdateUserRequest{
		Id: id, Name: req.Name, Email: req.Email,
	})
	if err != nil {
		logger.Error("UpdateUser failed: %v", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, resp.User)
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if id == "" {
		response.Error(w, http.StatusBadRequest, "id is required")
		return
	}
	_, err := h.client.DeleteUser(r.Context(), &userpb.DeleteUserRequest{Id: id})
	if err != nil {
		logger.Error("DeleteUser failed: %v", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}
