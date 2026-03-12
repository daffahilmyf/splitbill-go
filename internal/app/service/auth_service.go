package service

import (
    "context"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/app"
    "github.com/daffahilmyf/split-bill-go/internal/domain"
    "github.com/daffahilmyf/split-bill-go/internal/security"
    "github.com/google/uuid"
)

type AuthService struct {
    Users  app.UserRepository
    Tokens app.TokenRepository
    JWT    *security.TokenManager
}

func NewAuthService(users app.UserRepository, tokens app.TokenRepository, jwt *security.TokenManager) *AuthService {
    return &AuthService{Users: users, Tokens: tokens, JWT: jwt}
}

func (s *AuthService) Register(ctx context.Context, input app.RegisterInput) (*app.AuthTokens, error) {
    if _, err := s.Users.GetByEmail(ctx, input.Email); err == nil {
        return nil, domain.ErrConflict
    } else if err != domain.ErrNotFound {
        return nil, err
    }

    hash, err := security.HashPassword(input.Password, security.DefaultArgonParams)
    if err != nil {
        return nil, err
    }

    user := &domain.User{
        ID:           uuid.NewString(),
        Email:        input.Email,
        PasswordHash: hash,
        DisplayName:  input.DisplayName,
        CreatedAt:    time.Now(),
    }

    if err := s.Users.Create(ctx, user); err != nil {
        return nil, err
    }

    refresh, err := generateRandomToken()
    if err != nil {
        return nil, err
    }

    if err := s.Tokens.SaveRefreshToken(ctx, user.ID, security.HashToken(refresh)); err != nil {
        return nil, err
    }

    access, expires := s.JWT.GenerateAccessToken(user.ID)

    return &app.AuthTokens{AccessToken: access, RefreshToken: refresh, ExpiresInSec: expires}, nil
}

func (s *AuthService) Login(ctx context.Context, input app.LoginInput) (*app.AuthTokens, error) {
    user, err := s.Users.GetByEmail(ctx, input.Email)
    if err != nil {
        return nil, domain.ErrUnauthorized
    }

    ok, err := security.VerifyPassword(user.PasswordHash, input.Password)
    if err != nil || !ok {
        return nil, domain.ErrUnauthorized
    }

    refresh, err := generateRandomToken()
    if err != nil {
        return nil, err
    }

    if err := s.Tokens.SaveRefreshToken(ctx, user.ID, security.HashToken(refresh)); err != nil {
        return nil, err
    }

    access, expires := s.JWT.GenerateAccessToken(user.ID)

    return &app.AuthTokens{AccessToken: access, RefreshToken: refresh, ExpiresInSec: expires}, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*app.AuthTokens, error) {
    hash := security.HashToken(refreshToken)
    valid, err := s.Tokens.IsRefreshTokenValid(ctx, hash)
    if err != nil || !valid {
        return nil, domain.ErrUnauthorized
    }

    userID, err := s.Tokens.GetUserIDByRefreshToken(ctx, hash)
    if err != nil || userID == "" {
        return nil, domain.ErrUnauthorized
    }

    _ = s.Tokens.RevokeRefreshToken(ctx, hash)

    access, expires := s.JWT.GenerateAccessToken(userID)
    newRefresh, err := generateRandomToken()
    if err != nil {
        return nil, err
    }
    if err := s.Tokens.SaveRefreshToken(ctx, userID, security.HashToken(newRefresh)); err != nil {
        return nil, err
    }

    return &app.AuthTokens{AccessToken: access, RefreshToken: newRefresh, ExpiresInSec: expires}, nil
}

func (s *AuthService) Me(ctx context.Context, userID string) (*domain.User, error) {
    return s.Users.GetByID(ctx, userID)
}
