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
)

type ScanService struct {
    Repo           app.ScanRepository
    Store          app.ObjectStore
    Queue          app.Queue
    AllowedExt     map[string]struct{}
    MaxUploadBytes int64
    QueueSubject   string
}

func NewScanService(repo app.ScanRepository, store app.ObjectStore, queue app.Queue, maxUploadBytes int64) *ScanService {
    return &ScanService{
        Repo:           repo,
        Store:          store,
        Queue:          queue,
        MaxUploadBytes: maxUploadBytes,
        QueueSubject:   "scan.ocr",
        AllowedExt: map[string]struct{}{
            ".jpg":  {},
            ".jpeg": {},
            ".png":  {},
            ".pdf":  {},
        },
    }
}

func (s *ScanService) CreateScan(ctx context.Context, userID string, input app.CreateScanInput) (*app.ScanWithUpload, error) {
    if input.SizeBytes <= 0 || input.SizeBytes > s.MaxUploadBytes {
        return nil, domain.ErrInvalidInput
    }

    ext := strings.ToLower(filepath.Ext(input.Filename))
    if _, ok := s.AllowedExt[ext]; !ok {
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
        return nil, err
    }

    uploadURL, err := s.Store.PresignPut(ctx, fileKey, input.SizeBytes)
    if err != nil {
        return nil, err
    }

    return &app.ScanWithUpload{Scan: scan, UploadURL: uploadURL}, nil
}

func (s *ScanService) FinalizeScan(ctx context.Context, userID, scanID string) error {
    scan, err := s.Repo.GetByID(ctx, scanID)
    if err != nil {
        return err
    }
    if scan.UserID != userID {
        return domain.ErrUnauthorized
    }

    if err := s.Repo.UpdateStatus(ctx, scanID, domain.ScanProcessing, ""); err != nil {
        return err
    }

    payload := []byte(scanID)
    if err := s.Queue.Publish(ctx, s.QueueSubject, payload); err != nil {
        return err
    }

    return nil
}

func (s *ScanService) GetScan(ctx context.Context, userID, scanID string) (*domain.Scan, *domain.ScanResult, []domain.ScanItem, error) {
    scan, err := s.Repo.GetByID(ctx, scanID)
    if err != nil {
        return nil, nil, nil, err
    }
    if scan.UserID != userID {
        return nil, nil, nil, domain.ErrUnauthorized
    }

    result, items, err := s.Repo.GetResult(ctx, scanID)
    if err != nil {
        return scan, nil, nil, err
    }

    return scan, result, items, nil
}
