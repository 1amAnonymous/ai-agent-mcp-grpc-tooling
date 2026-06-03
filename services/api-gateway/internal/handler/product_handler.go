package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	productpb "github.com/microservices-platform/product-service/proto/product/v1"

	"github.com/microservices-platform/shared/logger"
	"github.com/microservices-platform/shared/response"
	"google.golang.org/grpc"
)

type ProductHandler struct {
	client productpb.ProductServiceClient
}

func NewProductHandler(conn *grpc.ClientConn) *ProductHandler {
	return &ProductHandler{client: productpb.NewProductServiceClient(conn)}
}

type createProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

type updateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	resp, err := h.client.CreateProduct(r.Context(), &productpb.CreateProductRequest{
		Name: req.Name, Description: req.Description, Price: req.Price,
	})
	if err != nil {
		logger.Error("CreateProduct failed: %v", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, resp.Product)
}

func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if id == "" {
		response.Error(w, http.StatusBadRequest, "id is required")
		return
	}
	resp, err := h.client.GetProduct(r.Context(), &productpb.GetProductRequest{Id: id})
	if err != nil {
		logger.Error("GetProduct failed: %v", err)
		response.Error(w, http.StatusNotFound, "product not found")
		return
	}
	response.JSON(w, http.StatusOK, resp.Product)
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	resp, err := h.client.ListProducts(r.Context(), &productpb.ListProductsRequest{})
	if err != nil {
		logger.Error("ListProducts failed: %v", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, resp.Products)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if id == "" {
		response.Error(w, http.StatusBadRequest, "id is required")
		return
	}
	var req updateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	resp, err := h.client.UpdateProduct(r.Context(), &productpb.UpdateProductRequest{
		Id: id, Name: req.Name, Description: req.Description, Price: req.Price,
	})
	if err != nil {
		logger.Error("UpdateProduct failed: %v", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, resp.Product)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if id == "" {
		response.Error(w, http.StatusBadRequest, "id is required")
		return
	}
	_, err := h.client.DeleteProduct(r.Context(), &productpb.DeleteProductRequest{Id: id})
	if err != nil {
		logger.Error("DeleteProduct failed: %v", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}
