package client

import (
	"context"

	pb "dift_backend_go/pricing-service/proto/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type PricingClient struct {
	conn   *grpc.ClientConn
	client pb.PricingClient
}

func NewPricingClient(addr string) (*PricingClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &PricingClient{conn: conn, client: pb.NewPricingClient(conn)}, nil
}

func (c *PricingClient) Calculate(ctx context.Context, vehicleType string, distanceKm, durationMin float64, areaCode string) (*pb.CalculateFareResponse, error) {
	return c.client.CalculateFare(ctx, &pb.CalculateFareRequest{VehicleType: vehicleType, DistanceKm: distanceKm, DurationMin: durationMin, AreaCode: areaCode})
}

func (c *PricingClient) Close() error { return c.conn.Close() }
