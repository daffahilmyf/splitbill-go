package postgres

import (
    "context"
    "database/sql"
    "errors"

    "github.com/daffahilmyf/split-bill-go/internal/domain"
)

type UserRepo struct {
    db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
    return &UserRepo{db: db}
}

func (r *UserRepo) Create(ctx context.Context, user *domain.User) error {
    _, err := r.db.ExecContext(ctx,
        `INSERT INTO users (id, email, password_hash, display_name) VALUES ($1, $2, $3, $4)`,
        user.ID, user.Email, user.PasswordHash, user.DisplayName,
    )
    return err
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
    row := r.db.QueryRowContext(ctx,
        `SELECT id, email, password_hash, display_name, created_at FROM users WHERE id = $1`,
        id,
    )

    var u domain.User
    if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.CreatedAt); err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, err
    }
    return &u, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
    row := r.db.QueryRowContext(ctx,
        `SELECT id, email, password_hash, display_name, created_at FROM users WHERE email = $1`,
        email,
    )

    var u domain.User
    if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.CreatedAt); err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, err
    }
    return &u, nil
}
