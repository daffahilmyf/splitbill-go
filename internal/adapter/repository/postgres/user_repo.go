package postgres

import (
    "context"
    "database/sql"
    "errors"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres/sqlc"
    "github.com/daffahilmyf/split-bill-go/internal/domain"
    "github.com/google/uuid"
)

type UserRepo struct {
    db *sql.DB
    q  *sqlc.Queries
}

func NewUserRepo(db *sql.DB) *UserRepo {
    return &UserRepo{db: db, q: sqlc.New(db)}
}

func (r *UserRepo) Create(ctx context.Context, user *domain.User) error {
    id, err := uuid.Parse(user.ID)
    if err != nil {
        return domain.ErrInvalidInput
    }

    return r.q.CreateUser(ctx, sqlc.CreateUserParams{
        ID:           id,
        Email:        user.Email,
        PasswordHash: user.PasswordHash,
        DisplayName:  user.DisplayName,
    })
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
    uid, err := uuid.Parse(id)
    if err != nil {
        return nil, domain.ErrInvalidInput
    }

    row, err := r.q.GetUserByID(ctx, uid)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, err
    }

    return &domain.User{
        ID:           row.ID.String(),
        Email:        row.Email,
        PasswordHash: row.PasswordHash,
        DisplayName:  row.DisplayName,
        CreatedAt:    row.CreatedAt,
    }, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
    row, err := r.q.GetUserByEmail(ctx, email)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, err
    }

    return &domain.User{
        ID:           row.ID.String(),
        Email:        row.Email,
        PasswordHash: row.PasswordHash,
        DisplayName:  row.DisplayName,
        CreatedAt:    row.CreatedAt,
    }, nil
}
