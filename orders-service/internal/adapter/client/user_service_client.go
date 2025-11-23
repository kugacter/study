package client

import (
	"context"
	"time"

	"github.com/avast/retry-go"
	"github.com/sony/gobreaker"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	// You need to copy or reference the generated proto file from users-service
	"ecom/orders-service/api/proto" // This path needs to be valid
)

type UserServiceClient struct {
	client proto.UserServiceClient
	cb     *gobreaker.CircuitBreaker
}

func NewUserServiceClient(addr string) (*UserServiceClient, error) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	st := gobreaker.Settings{
		Name:    "user-service",
		Timeout: 3 * time.Second, // Timeout for the underlying request
	}
	cb := gobreaker.NewCircuitBreaker(st)

	return &UserServiceClient{
		client: proto.NewUserServiceClient(conn),
		cb:     cb,
	}, nil
}

func (c *UserServiceClient) GetUser(ctx context.Context, id string) (*proto.User, error) {
	var user *proto.User
	err := retry.Do(
		func() error {
			_, cbErr := c.cb.Execute(func() (interface{}, error) {
				// Add a context with timeout for the gRPC call itself
				callCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
				defer cancel()

				res, err := c.client.GetUser(callCtx, &proto.GetUserRequest{Id: id})
				if err != nil {
					return nil, err
				}
				user = res
				return res, nil
			})
			return cbErr
		},
		retry.Attempts(3),                 // Retry up to 3 times
		retry.Delay(time.Millisecond*100), // 100ms delay between retries
		retry.Context(ctx),
	)
	return user, err
}
