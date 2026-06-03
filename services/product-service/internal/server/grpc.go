package server

import (
	"context"

	"github.com/microservices-platform/product-service/internal/entity"
	"github.com/microservices-platform/product-service/internal/service"
	productpb "github.com/microservices-platform/product-service/proto/product/v1"
	"github.com/microservices-platform/shared/errors"
	"github.com/microservices-platform/shared/logger"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type productGRPCServer struct {
	productpb.UnimplementedProductServiceServer
	svc *service.ProductService
}

func NewProductGRPCServer(svc *service.ProductService) productpb.ProductServiceServer {
	return &productGRPCServer{svc: svc}
}

func appErrToGRPC(err error) error {
	if appErr, ok := err.(*errors.AppError); ok {
		switch appErr.Code {
		case 404:
			return status.Errorf(codes.NotFound, appErr.Message)
		case 400:
			return status.Errorf(codes.InvalidArgument, appErr.Message)
		default:
			return status.Errorf(codes.Internal, appErr.Message)
		}
	}
	return status.Errorf(codes.Internal, err.Error())
}

func (s *productGRPCServer) CreateProduct(ctx context.Context, req *productpb.CreateProductRequest) (*productpb.CreateProductResponse, error) {
	logger.Info("CreateProduct: name=%s", req.GetName())
	product, err := s.svc.Create(ctx, req.GetName(), req.GetDescription(), req.GetPrice())
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	return &productpb.CreateProductResponse{Product: entityToProto(product)}, nil
}

func (s *productGRPCServer) GetProduct(ctx context.Context, req *productpb.GetProductRequest) (*productpb.GetProductResponse, error) {
	logger.Info("GetProduct: id=%s", req.GetId())
	product, err := s.svc.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	return &productpb.GetProductResponse{Product: entityToProto(product)}, nil
}

func (s *productGRPCServer) UpdateProduct(ctx context.Context, req *productpb.UpdateProductRequest) (*productpb.UpdateProductResponse, error) {
	logger.Info("UpdateProduct: id=%s", req.GetId())
	product, err := s.svc.Update(ctx, req.GetId(), req.GetName(), req.GetDescription(), req.GetPrice())
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	return &productpb.UpdateProductResponse{Product: entityToProto(product)}, nil
}

func (s *productGRPCServer) DeleteProduct(ctx context.Context, req *productpb.DeleteProductRequest) (*productpb.DeleteProductResponse, error) {
	logger.Info("DeleteProduct: id=%s", req.GetId())
	if err := s.svc.Delete(ctx, req.GetId()); err != nil {
		return nil, appErrToGRPC(err)
	}
	return &productpb.DeleteProductResponse{Success: true}, nil
}

func (s *productGRPCServer) ListProducts(ctx context.Context, req *productpb.ListProductsRequest) (*productpb.ListProductsResponse, error) {
	logger.Info("ListProducts")
	products, err := s.svc.List(ctx)
	if err != nil {
		return nil, appErrToGRPC(err)
	}
	var protoProducts []*productpb.Product
	for _, p := range products {
		protoProducts = append(protoProducts, entityToProto(p))
	}
	return &productpb.ListProductsResponse{Products: protoProducts}, nil
}

func entityToProto(p *entity.Product) *productpb.Product {
	return &productpb.Product{
		Id:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		CreatedAt:   p.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   p.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
