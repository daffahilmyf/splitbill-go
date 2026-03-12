package s3

import (
    "context"
    "fmt"
    "io"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/app"
    "github.com/daffahilmyf/split-bill-go/internal/config"
    "github.com/minio/minio-go/v7"
    "github.com/minio/minio-go/v7/pkg/credentials"
)

type Store struct {
    client *minio.Client
    bucket string
}

func New(cfg config.S3Config) (*Store, error) {
    client, err := minio.New(cfg.Endpoint, &minio.Options{
        Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
        Secure: cfg.UseSSL,
        Region: cfg.Region,
    })
    if err != nil {
        return nil, fmt.Errorf("create s3 client: %w", err)
    }

    return &Store{client: client, bucket: cfg.Bucket}, nil
}

func (s *Store) PresignPut(ctx context.Context, key string, size int64) (string, error) {
    _ = size
    presigned, err := s.client.PresignedPutObject(ctx, s.bucket, key, 15*time.Minute)
    if err != nil {
        return "", fmt.Errorf("presign put: %w", err)
    }
    return presigned.String(), nil
}

func (s *Store) GetObject(ctx context.Context, key string) ([]byte, error) {
    obj, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
    if err != nil {
        return nil, fmt.Errorf("get object: %w", err)
    }
    defer obj.Close()

    data, err := io.ReadAll(obj)
    if err != nil {
        return nil, fmt.Errorf("read object: %w", err)
    }
    return data, nil
}

var _ app.ObjectStore = (*Store)(nil)
