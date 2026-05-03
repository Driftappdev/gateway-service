package client

import (
	"context"

	pb "dift_backend_go/routing-service/proto/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type RoutingClient struct {
	conn   *grpc.ClientConn
	client pb.RoutingServiceClient
}

func NewRoutingClient(addr string) (*RoutingClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &RoutingClient{conn: conn, client: pb.NewRoutingServiceClient(conn)}, nil
}

func (c *RoutingClient) Calculate(ctx context.Context, originLat, originLng, destLat, destLng float64) (*pb.RouteResponse, error) {
	return c.client.CalculateRoute(ctx, &pb.RouteRequest{OriginLat: originLat, OriginLng: originLng, DestLat: destLat, DestLng: destLng})
}

func (c *RoutingClient) Close() error { return c.conn.Close() }
