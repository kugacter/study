package handler

import (
	"context"
	"ecom/products-service/api/proto"
	"ecom/products-service/internal/core/query"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// GRPCServer implements the gRPC server for the Product service.
type GRPCServer struct {
	proto.UnimplementedProductServiceServer
	getProductHandler *query.GetProductByIDHandler
}

func NewGRPCServer(getProduct *query.GetProductByIDHandler) *GRPCServer {
	return &GRPCServer{
		getProductHandler: getProduct,
	}
}

func (s *GRPCServer) GetProduct(ctx context.Context, req *proto.GetProductRequest) (*proto.Product, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, err // Invalid ID format
	}

	product, err := s.getProductHandler.Handle(ctx, id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, err // Not found
	}

	return &proto.Product{
		Id:           product.ID.String(),
		Name:         product.Name,
		Description:  product.Description,
		Price:        product.Price,
		StockQuantity: int32(product.StockQuantity),
		CreatedAt:    timestamppb.New(product.CreatedAt),
		UpdatedAt:    timestamppb.New(product.UpdatedAt),
	}, nil
}
