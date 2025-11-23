package handler

import (
	"context"
	"ecom/orders-service/api/proto"
	"ecom/orders-service/internal/core/command"
	"ecom/orders-service/internal/core/domain"
	"ecom/orders-service/internal/core/query"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// GRPCServer implements the gRPC server for the Order service.
type GRPCServer struct {
	proto.UnimplementedOrderServiceServer
	createOrderHandler *command.CreateOrderHandler
	getOrderHandler    *query.GetOrderByIDHandler
	updateOrderHandler *command.UpdateOrderHandler // New handler
}

func NewGRPCServer(createOrder *command.CreateOrderHandler, getOrder *query.GetOrderByIDHandler, updateOrder *command.UpdateOrderHandler) *GRPCServer {
	return &GRPCServer{
		createOrderHandler: createOrder,
		getOrderHandler:    getOrder,
		updateOrderHandler: updateOrder,
	}
}

func (s *GRPCServer) CreateOrder(ctx context.Context, req *proto.CreateOrderRequest) (*proto.Order, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, err // Invalid UserID format
	}

	var items []domain.OrderItem
	for _, itemProto := range req.GetItems() {
		productID, err := uuid.Parse(itemProto.GetProductId())
		if err != nil {
			return nil, err // Invalid ProductID format
		}
		items = append(items, domain.OrderItem{
			ProductID:    productID,
			Quantity:     int(itemProto.GetQuantity()),
			PricePerUnit: itemProto.GetPricePerUnit(),
		})
	}

	cmd := command.CreateOrderCommand{
		UserID: userID,
		Items:  items,
	}
	order, err := s.createOrderHandler.Handle(ctx, cmd)
	if err != nil {
		return nil, err
	}

	return toProtoOrder(order), nil
}

func (s *GRPCServer) GetOrder(ctx context.Context, req *proto.GetOrderRequest) (*proto.Order, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, err // Invalid ID format
	}

	order, err := s.getOrderHandler.Handle(ctx, id)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, err // Not found
	}

	return toProtoOrder(order), nil
}

// Helper to convert domain.Order to proto.Order
func toProtoOrder(order *domain.Order) *proto.Order {
	var protoItems []*proto.OrderItem
	for _, item := range order.Items {
		protoItems = append(protoItems, &proto.OrderItem{
			Id:           item.ID.String(),
			ProductId:    item.ProductID.String(),
			Quantity:     int32(item.Quantity),
			PricePerUnit: item.PricePerUnit,
		})
	}

	return &proto.Order{
		Id:         order.ID.String(),
		UserId:     order.UserID.String(),
		Status:     string(order.Status),
		TotalPrice: order.TotalPrice,
		Items:      protoItems,
		CreatedAt:  timestamppb.New(order.CreatedAt),
		UpdatedAt:  timestamppb.New(order.UpdatedAt),
	}
}
