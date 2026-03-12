package app

import (
	"context"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}

type GroupRepository interface {
	Create(ctx context.Context, group *domain.Group) error
	GetByID(ctx context.Context, id string) (*domain.Group, error)
	ListByUser(ctx context.Context, userID string, pagination Pagination) ([]domain.Group, int, error)
	UpdateName(ctx context.Context, id string, name string) error
	UpdateOwner(ctx context.Context, id string, ownerID string) error
}

type MembershipRepository interface {
	Add(ctx context.Context, membership *domain.Membership) error
	ListByGroup(ctx context.Context, groupID string, pagination Pagination) ([]domain.Membership, int, error)
	ListByGroupAll(ctx context.Context, groupID string) ([]domain.Membership, error)
	CountByGroup(ctx context.Context, groupID string) (int, error)
	GetRole(ctx context.Context, groupID, userID string) (string, error)
	UpdateRole(ctx context.Context, groupID, userID, role string) error
	Delete(ctx context.Context, groupID, userID string) error
}

type ExpenseRepository interface {
	Create(ctx context.Context, expense *domain.Expense) error
	Update(ctx context.Context, expense *domain.Expense) error
	Delete(ctx context.Context, expenseID string) error
	ListByGroup(ctx context.Context, groupID string, pagination Pagination) ([]domain.Expense, int, error)
	ListByGroupAll(ctx context.Context, groupID string) ([]domain.Expense, error)
	ListBalancesByGroup(ctx context.Context, groupID string, pagination Pagination) ([]Balance, int, error)
	ListSplitsByExpense(ctx context.Context, expenseID string) ([]domain.Split, error)
	GetExpenseByID(ctx context.Context, expenseID string) (*domain.Expense, error)
	CreatePayment(ctx context.Context, payment *domain.Payment) error
	ListPaymentsByGroup(ctx context.Context, groupID string, pagination Pagination) ([]domain.Payment, int, error)
	GetPaymentByID(ctx context.Context, paymentID string) (*domain.Payment, error)
	DeletePayment(ctx context.Context, paymentID string) error
}

type InviteRepository interface {
	Create(ctx context.Context, invite *domain.Invite) error
	GetByID(ctx context.Context, id string) (*domain.Invite, error)
	ListByGroup(ctx context.Context, groupID string, pagination Pagination) ([]domain.Invite, int, error)
	ListPendingByEmail(ctx context.Context, email string, pagination Pagination) ([]domain.Invite, int, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (*domain.Invite, error)
	MarkAccepted(ctx context.Context, id string, acceptedAt time.Time) (*domain.Invite, error)
	UpdateStatus(ctx context.Context, id string, status domain.InviteStatus, expiresAt time.Time) (*domain.Invite, error)
	Resend(ctx context.Context, id string, tokenHash string, expiresAt time.Time) (*domain.Invite, error)
}

type ScanRepository interface {
	Create(ctx context.Context, scan *domain.Scan) error
	UpdateStatus(ctx context.Context, scanID string, status domain.ScanStatus, reason string) error
	EnqueueProcessing(ctx context.Context, scanID string) error
	GetByID(ctx context.Context, scanID string) (*domain.Scan, error)
	SaveResult(ctx context.Context, result *domain.ScanResult, items []domain.ScanItem) error
	GetResult(ctx context.Context, scanID string) (*domain.ScanResult, []domain.ScanItem, error)
	ListItems(ctx context.Context, scanID string, pagination Pagination) ([]domain.ScanItem, int, error)
}

type IdempotencyRecord struct {
	Key          string
	UserID       string
	Method       string
	Path         string
	RequestHash  string
	Status       int
	ResponseBody []byte
	ExpiresAt    time.Time
}

type IdempotencyStore interface {
	Get(ctx context.Context, key, userID, method, path string) (*IdempotencyRecord, error)
	Insert(ctx context.Context, record *IdempotencyRecord) error
	UpdateResponse(ctx context.Context, key, userID, method, path string, status int, responseBody []byte) error
	Delete(ctx context.Context, key, userID, method, path string) error
}

type OutboxRepository interface {
	ListPending(ctx context.Context, limit int) ([]OutboxEvent, error)
	MarkSent(ctx context.Context, id string) error
}

type TokenRepository interface {
	SaveRefreshToken(ctx context.Context, userID, tokenHash string) error
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
	IsRefreshTokenValid(ctx context.Context, tokenHash string) (bool, error)
	GetUserIDByRefreshToken(ctx context.Context, tokenHash string) (string, error)
}

type ObjectStore interface {
	PresignPut(ctx context.Context, key string, size int64) (string, error)
	GetObject(ctx context.Context, key string) ([]byte, error)
}

type Queue interface {
	Publish(ctx context.Context, subject string, payload []byte) error
}

type Notifier interface {
	SendInvite(ctx context.Context, invite *domain.Invite) error
	SendScanReady(ctx context.Context, scanID string) error
}
