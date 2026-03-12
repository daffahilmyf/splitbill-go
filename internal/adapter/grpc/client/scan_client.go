package client

import (
	"context"
	"fmt"
	"time"

	grpcadapter "github.com/daffahilmyf/split-bill-go/internal/adapter/grpc"
	splitbillv1 "github.com/daffahilmyf/split-bill-go/internal/adapter/grpc/gen/proto/splitbill/v1"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type ScanClient struct {
	conn   *grpc.ClientConn
	client splitbillv1.ScanServiceClient
	token  string
}

func NewScanClient(addr string, token string, logger *zap.Logger) (*ScanClient, error) {
	if logger == nil {
		logger = zap.NewNop()
	}

	conn, err := grpc.Dial(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(
			otelgrpc.UnaryClientInterceptor(),
			grpcadapter.ClientLoggingInterceptor(logger),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("dial grpc: %w", err)
	}

	return &ScanClient{
		conn:   conn,
		client: splitbillv1.NewScanServiceClient(conn),
		token:  token,
	}, nil
}

func (c *ScanClient) Close() error {
	return c.conn.Close()
}

func (c *ScanClient) GetScan(ctx context.Context, scanID, userID string) (*splitbillv1.GetScanResponse, error) {
	if c.token != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+c.token)
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return c.client.GetScan(ctx, &splitbillv1.GetScanRequest{
		ScanId: scanID,
		UserId: userID,
	})
}
