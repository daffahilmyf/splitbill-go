package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres/sqlc"
	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/google/uuid"
)

var zeroUUID = uuid.Nil

type IdempotencyRepo struct {
	q *sqlc.Queries
}

func NewIdempotencyRepo(db *sql.DB) *IdempotencyRepo {
	return &IdempotencyRepo{q: sqlc.New(db)}
}

func (r *IdempotencyRepo) Get(ctx context.Context, key, userID, method, path string) (*app.IdempotencyRecord, error) {
	uid := zeroUUID
	if userID != "" {
		parsed, err := uuid.Parse(userID)
		if err != nil {
			return nil, domain.ErrInvalidInput
		}
		uid = parsed
	}

	row, err := r.q.GetIdempotencyKey(ctx, sqlc.GetIdempotencyKeyParams{
		Key:    key,
		UserID: uid,
		Method: method,
		Path:   path,
	})
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &app.IdempotencyRecord{
		Key:          row.Key,
		UserID:       row.UserID.String(),
		Method:       row.Method,
		Path:         row.Path,
		RequestHash:  row.RequestHash,
		Status:       int(row.Status),
		ResponseBody: row.ResponseBody,
		ExpiresAt:    row.ExpiresAt,
	}, nil
}

func (r *IdempotencyRepo) Insert(ctx context.Context, record *app.IdempotencyRecord) error {
	uid := zeroUUID
	if record.UserID != "" {
		parsed, err := uuid.Parse(record.UserID)
		if err != nil {
			return domain.ErrInvalidInput
		}
		uid = parsed
	}

	payload := json.RawMessage(record.ResponseBody)
	return r.q.InsertIdempotencyKey(ctx, sqlc.InsertIdempotencyKeyParams{
		ID:           uuid.New(),
		Key:          record.Key,
		UserID:       uid,
		Method:       record.Method,
		Path:         record.Path,
		RequestHash:  record.RequestHash,
		Status:       int32(record.Status),
		ResponseBody: payload,
		ExpiresAt:    record.ExpiresAt,
	})
}

func (r *IdempotencyRepo) UpdateResponse(ctx context.Context, key, userID, method, path string, status int, responseBody []byte) error {
	uid := zeroUUID
	if userID != "" {
		parsed, err := uuid.Parse(userID)
		if err != nil {
			return domain.ErrInvalidInput
		}
		uid = parsed
	}

	return r.q.UpdateIdempotencyResponse(ctx, sqlc.UpdateIdempotencyResponseParams{
		Key:          key,
		Status:       int32(status),
		ResponseBody: responseBody,
		UserID:       uid,
		Method:       method,
		Path:         path,
	})
}

func (r *IdempotencyRepo) Delete(ctx context.Context, key, userID, method, path string) error {
	uid := zeroUUID
	if userID != "" {
		parsed, err := uuid.Parse(userID)
		if err != nil {
			return domain.ErrInvalidInput
		}
		uid = parsed
	}

	return r.q.DeleteIdempotencyKey(ctx, sqlc.DeleteIdempotencyKeyParams{
		Key:    key,
		UserID: uid,
		Method: method,
		Path:   path,
	})
}
