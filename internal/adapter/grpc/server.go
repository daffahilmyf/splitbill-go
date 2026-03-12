package grpc

import (
    splitbillv1 "github.com/daffahilmyf/split-bill-go/internal/adapter/grpc/gen/proto/splitbill/v1"
    "github.com/daffahilmyf/split-bill-go/internal/app"
    "google.golang.org/grpc"
    "google.golang.org/grpc/health"
    healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func NewServer(scan app.ScanUsecase) (*grpc.Server, *health.Server) {
    srv := grpc.NewServer()

    splitbillv1.RegisterScanServiceServer(srv, &scanService{uc: scan})

    hs := health.NewServer()
    hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
    healthpb.RegisterHealthServer(srv, hs)

    return srv, hs
}
