package grpc

import (
    "context"

    splitbillv1 "github.com/daffahilmyf/split-bill-go/internal/adapter/grpc/gen/proto/splitbill/v1"
    "github.com/daffahilmyf/split-bill-go/internal/app"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

type scanService struct {
    splitbillv1.UnimplementedScanServiceServer
    uc app.ScanUsecase
}

func (s *scanService) GetScan(ctx context.Context, req *splitbillv1.GetScanRequest) (*splitbillv1.GetScanResponse, error) {
    if req.GetScanId() == "" {
        return nil, status.Error(codes.InvalidArgument, "scan_id is required")
    }

    scan, result, items, err := s.uc.GetScan(ctx, req.GetUserId(), req.GetScanId())
    if err != nil {
        return nil, status.Error(codes.Internal, "failed to get scan")
    }

    resp := &splitbillv1.GetScanResponse{
        Scan:   mapScan(scan),
        Result: mapResult(result),
        Items:  mapItems(items),
    }

    return resp, nil
}
