package postgres

import (
    "context"
    "database/sql"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres/sqlc"
)

type TokenRepo struct {
    db *sql.DB
    q  *sqlc.Queries
}

func NewTokenRepo(db *sql.DB) *TokenRepo {
    return &TokenRepo{db: db, q: sqlc.New(db)}
}

func (r *TokenRepo) SaveRefreshToken(ctx context.Context, userID, tokenHash string) error {
    uid, err := parseUUID(userID)
    if err != nil {
        return err
    }

    return r.q.SaveRefreshToken(ctx, sqlc.SaveRefreshTokenParams{
        TokenHash: tokenHash,
        UserID:    uid,
    })
}

func (r *TokenRepo) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
    return r.q.RevokeRefreshToken(ctx, tokenHash)
}

func (r *TokenRepo) IsRefreshTokenValid(ctx context.Context, tokenHash string) (bool, error) {
    userID, err := r.q.GetUserIDByRefreshToken(ctx, tokenHash)
    if err != nil {
        if err == sql.ErrNoRows {
            return false, nil
        }
        return false, err
    }
    return userID != uuidZero, nil
}

func (r *TokenRepo) GetUserIDByRefreshToken(ctx context.Context, tokenHash string) (string, error) {
    userID, err := r.q.GetUserIDByRefreshToken(ctx, tokenHash)
    if err != nil {
        if err == sql.ErrNoRows {
            return "", nil
        }
        return "", err
    }
    return userID.String(), nil
}
