package postgres

import (
    "context"
    "database/sql"
)

type TokenRepo struct {
    db *sql.DB
}

func NewTokenRepo(db *sql.DB) *TokenRepo {
    return &TokenRepo{db: db}
}

func (r *TokenRepo) SaveRefreshToken(ctx context.Context, userID, tokenHash string) error {
    _, err := r.db.ExecContext(ctx,
        `INSERT INTO refresh_tokens (token_hash, user_id) VALUES ($1, $2)`,
        tokenHash, userID,
    )
    return err
}

func (r *TokenRepo) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
    _, err := r.db.ExecContext(ctx,
        `UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`,
        tokenHash,
    )
    return err
}

func (r *TokenRepo) IsRefreshTokenValid(ctx context.Context, tokenHash string) (bool, error) {
    row := r.db.QueryRowContext(ctx,
        `SELECT revoked_at FROM refresh_tokens WHERE token_hash = $1`,
        tokenHash,
    )

    var revoked sql.NullTime
    if err := row.Scan(&revoked); err != nil {
        if err == sql.ErrNoRows {
            return false, nil
        }
        return false, err
    }

    return !revoked.Valid, nil
}

func (r *TokenRepo) GetUserIDByRefreshToken(ctx context.Context, tokenHash string) (string, error) {
    row := r.db.QueryRowContext(ctx,
        `SELECT user_id FROM refresh_tokens WHERE token_hash = $1 AND revoked_at IS NULL`,
        tokenHash,
    )

    var userID string
    if err := row.Scan(&userID); err != nil {
        if err == sql.ErrNoRows {
            return "", nil
        }
        return "", err
    }

    return userID, nil
}
