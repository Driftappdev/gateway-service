package client

import (
	"context"

	pb "dift_backend_go/risk-scoring-service/proto/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type RiskClient struct {
	conn   *grpc.ClientConn
	client pb.RiskScoringClient
}

func NewRiskClient(addr string) (*RiskClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &RiskClient{conn: conn, client: pb.NewRiskScoringClient(conn)}, nil
}

func (c *RiskClient) Score(ctx context.Context, req *pb.RiskScoreRequest) (*pb.RiskScoreResponse, error) {
	return c.client.ScoreTripRisk(ctx, req)
}

func (c *RiskClient) Close() error { return c.conn.Close() }
