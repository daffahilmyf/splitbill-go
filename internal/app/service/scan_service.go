package service

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
)

type ScanService struct {
	Repo           app.ScanRepository
	Store          app.ObjectStore
	AllowedExt     map[string]struct{}
	MaxUploadBytes int64
}

func NewScanService(repo app.ScanRepository, store app.ObjectStore, _ app.Queue, maxUploadBytes int64) *ScanService {
	return &ScanService{
		Repo:           repo,
		Store:          store,
		MaxUploadBytes: maxUploadBytes,
		AllowedExt: map[string]struct{}{
			".jpg":  {},
			".jpeg": {},
			".png":  {},
			".pdf":  {},
		},
	}
}

func (s *ScanService) CreateScan(ctx context.Context, userID string, input app.CreateScanInput) (*app.ScanWithUpload, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "scan.create")
	defer span.End()

	if input.SizeBytes <= 0 || input.SizeBytes > s.MaxUploadBytes {
		recordSpanError(span, domain.ErrInvalidInput)
		return nil, domain.ErrInvalidInput
	}

	ext := strings.ToLower(filepath.Ext(input.Filename))
	if _, ok := s.AllowedExt[ext]; !ok {
		recordSpanError(span, domain.ErrInvalidInput)
		return nil, domain.ErrInvalidInput
	}

	scanID := uuid.NewString()
	fileKey := fmt.Sprintf("scans/%s/%s", scanID, filepath.Base(input.Filename))

	scan := &domain.Scan{
		ID:         scanID,
		UserID:     userID,
		FileKey:    fileKey,
		Status:     domain.ScanPending,
		WebhookURL: input.WebhookURL,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.Repo.Create(ctx, scan); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	uploadURL, err := s.Store.PresignPut(ctx, fileKey, input.SizeBytes)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return &app.ScanWithUpload{Scan: scan, UploadURL: uploadURL}, nil
}

func (s *ScanService) FinalizeScan(ctx context.Context, userID, scanID string) error {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "scan.finalize")
	defer span.End()

	scan, err := s.Repo.GetByID(ctx, scanID)
	if err != nil {
		recordSpanError(span, err)
		return err
	}
	if scan.UserID != userID {
		recordSpanError(span, domain.ErrUnauthorized)
		return domain.ErrUnauthorized
	}

	if err := s.Repo.EnqueueProcessing(ctx, scanID); err != nil {
		recordSpanError(span, err)
		return err
	}

	return nil
}

func (s *ScanService) GetScan(ctx context.Context, userID, scanID string) (*domain.Scan, *domain.ScanResult, []domain.ScanItem, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "scan.get")
	defer span.End()

	scan, err := s.Repo.GetByID(ctx, scanID)
	if err != nil {
		recordSpanError(span, err)
		return nil, nil, nil, err
	}
	if scan.UserID != userID {
		recordSpanError(span, domain.ErrUnauthorized)
		return nil, nil, nil, domain.ErrUnauthorized
	}

	result, items, err := s.Repo.GetResult(ctx, scanID)
	if err != nil {
		recordSpanError(span, err)
		return scan, nil, nil, err
	}

	return scan, result, items, nil
}

func (s *ScanService) ListScanItems(ctx context.Context, userID, scanID string, pagination app.Pagination) ([]domain.ScanItem, int, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "scan.items")
	defer span.End()

	scan, err := s.Repo.GetByID(ctx, scanID)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}
	if scan.UserID != userID {
		recordSpanError(span, domain.ErrUnauthorized)
		return nil, 0, domain.ErrUnauthorized
	}

	items, total, err := s.Repo.ListItems(ctx, scanID, pagination)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return items, total, nil
}
