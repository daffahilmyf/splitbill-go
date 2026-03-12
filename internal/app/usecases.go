package app

import (
	"context"

	"github.com/daffahilmyf/split-bill-go/internal/domain"
)

type Pagination struct {
	Limit  int
	Offset int
}

type AuthTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresInSec int
}

type RegisterInput struct {
	Email       string
	Password    string
	DisplayName string
}

type LoginInput struct {
	Email    string
	Password string
}

type AuthUsecase interface {
	Register(ctx context.Context, input RegisterInput) (*AuthTokens, error)
	Login(ctx context.Context, input LoginInput) (*AuthTokens, error)
	Refresh(ctx context.Context, refreshToken string) (*AuthTokens, error)
	Me(ctx context.Context, userID string) (*domain.User, error)
}

type CreateGroupInput struct {
	Name string
}

type AddMemberInput struct {
	GroupID string
	UserID  string
}

type CreateInviteInput struct {
	GroupID string
	Email   string
}

type AcceptInviteInput struct {
	Token string
}

type AcceptInviteByIDInput struct {
	InviteID string
	Token    string
}

type GroupUsecase interface {
	CreateGroup(ctx context.Context, userID string, input CreateGroupInput) (*domain.Group, error)
	ListGroups(ctx context.Context, userID string, pagination Pagination) ([]domain.Group, int, error)
	GetGroup(ctx context.Context, userID, groupID string) (*domain.Group, error)
	AddMember(ctx context.Context, userID string, input AddMemberInput) error
	ListMembers(ctx context.Context, userID, groupID string, pagination Pagination) ([]domain.Membership, int, error)
	CreateInvite(ctx context.Context, userID string, input CreateInviteInput) (*domain.Invite, error)
	ListInvites(ctx context.Context, userID, groupID string, pagination Pagination) ([]domain.Invite, int, error)
	ListPendingInvites(ctx context.Context, userID string, pagination Pagination) ([]domain.Invite, int, error)
	AcceptInvite(ctx context.Context, userID string, input AcceptInviteInput) (*domain.Invite, error)
	AcceptInviteByID(ctx context.Context, userID string, input AcceptInviteByIDInput) (*domain.Invite, error)
}

type ItemizedExpenseItemInput struct {
	Name         string
	Quantity     int
	AmountCents  int64
	Participants []string
}

type CreateItemizedExpenseInput struct {
	GroupID     string
	PaidByUser  string
	Description string
	IncurredAt  int64
	Items       []ItemizedExpenseItemInput
}

type CreateExpenseInput struct {
	GroupID      string
	PaidByUser   string
	AmountCents  int64
	Description  string
	IncurredAt   int64
	SplitMode    string
	Participants []string
	Splits       []SplitInput
}

type SplitInput struct {
	UserID      string
	AmountCents int64
}

type Balance struct {
	UserID string
	Amount domain.Money
}

type ExpenseUsecase interface {
	CreateExpense(ctx context.Context, userID string, input CreateExpenseInput) (*domain.Expense, error)
	CreateItemizedExpense(ctx context.Context, userID string, input CreateItemizedExpenseInput) (*domain.Expense, error)
	ListExpenses(ctx context.Context, userID, groupID string, pagination Pagination) ([]domain.Expense, int, error)
	GetBalances(ctx context.Context, userID, groupID string, pagination Pagination) ([]Balance, int, error)
}

type CreateScanInput struct {
	Filename   string
	SizeBytes  int64
	WebhookURL string
}

type ScanWithUpload struct {
	Scan      *domain.Scan
	UploadURL string
}

type ScanUsecase interface {
	CreateScan(ctx context.Context, userID string, input CreateScanInput) (*ScanWithUpload, error)
	FinalizeScan(ctx context.Context, userID, scanID string) error
	GetScan(ctx context.Context, userID, scanID string) (*domain.Scan, *domain.ScanResult, []domain.ScanItem, error)
	ListScanItems(ctx context.Context, userID, scanID string, pagination Pagination) ([]domain.ScanItem, int, error)
}
