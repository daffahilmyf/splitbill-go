package service

import (
	"context"
	"strings"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/daffahilmyf/split-bill-go/internal/security"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
)

type GroupService struct {
	Groups    app.GroupRepository
	Members   app.MembershipRepository
	Invites   app.InviteRepository
	Users     app.UserRepository
	Notifier  app.Notifier
	InviteTTL time.Duration
}

func NewGroupService(groups app.GroupRepository, members app.MembershipRepository, invites app.InviteRepository, users app.UserRepository, notifier app.Notifier) *GroupService {
	return &GroupService{
		Groups:    groups,
		Members:   members,
		Invites:   invites,
		Users:     users,
		Notifier:  notifier,
		InviteTTL: 7 * 24 * time.Hour,
	}
}

func (s *GroupService) CreateGroup(ctx context.Context, userID string, input app.CreateGroupInput) (*domain.Group, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.create")
	defer span.End()

	group := &domain.Group{
		ID:        uuid.NewString(),
		Name:      input.Name,
		OwnerID:   userID,
		CreatedAt: time.Now(),
	}

	if err := s.Groups.Create(ctx, group); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	membership := &domain.Membership{
		ID:        uuid.NewString(),
		GroupID:   group.ID,
		UserID:    userID,
		Role:      "owner",
		CreatedAt: time.Now(),
	}

	if err := s.Members.Add(ctx, membership); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return group, nil
}

func (s *GroupService) ListGroups(ctx context.Context, userID string, pagination app.Pagination) ([]domain.Group, int, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.list")
	defer span.End()

	groups, total, err := s.Groups.ListByUser(ctx, userID, pagination)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return groups, total, nil
}

func (s *GroupService) GetGroup(ctx context.Context, userID, groupID string) (*domain.Group, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.get")
	defer span.End()

	group, err := s.Groups.GetByID(ctx, groupID)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return group, nil
}

func (s *GroupService) AddMember(ctx context.Context, userID string, input app.AddMemberInput) error {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.add_member")
	defer span.End()

	membership := &domain.Membership{
		ID:        uuid.NewString(),
		GroupID:   input.GroupID,
		UserID:    input.UserID,
		Role:      "member",
		CreatedAt: time.Now(),
	}
	if err := s.Members.Add(ctx, membership); err != nil {
		recordSpanError(span, err)
		return err
	}
	return nil
}

func (s *GroupService) ListMembers(ctx context.Context, userID, groupID string, pagination app.Pagination) ([]domain.Membership, int, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.list_members")
	defer span.End()

	members, total, err := s.Members.ListByGroup(ctx, groupID, pagination)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return members, total, nil
}

func (s *GroupService) CreateInvite(ctx context.Context, userID string, input app.CreateInviteInput) (*domain.Invite, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.create_invite")
	defer span.End()

	user, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}
	if strings.EqualFold(user.Email, input.Email) {
		return nil, domain.ErrInviteSelf
	}

	rawToken, err := generateRandomToken()
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	invite := &domain.Invite{
		ID:        uuid.NewString(),
		GroupID:   input.GroupID,
		Email:     input.Email,
		Token:     rawToken,
		TokenHash: security.HashToken(rawToken),
		Status:    domain.InvitePending,
		ExpiresAt: time.Now().Add(s.InviteTTL),
		CreatedAt: time.Now(),
	}

	if err := s.Invites.Create(ctx, invite); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	if s.Notifier != nil {
		_ = s.Notifier.SendInvite(ctx, invite)
	}

	return invite, nil
}

func (s *GroupService) ListInvites(ctx context.Context, userID, groupID string, pagination app.Pagination) ([]domain.Invite, int, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.list_invites")
	defer span.End()

	invites, total, err := s.Invites.ListByGroup(ctx, groupID, pagination)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return invites, total, nil
}

func (s *GroupService) ListPendingInvites(ctx context.Context, userID string, pagination app.Pagination) ([]domain.Invite, int, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.list_pending_invites")
	defer span.End()

	user, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}
	if strings.TrimSpace(user.Email) == "" {
		return nil, 0, domain.ErrInvalidInput
	}

	invites, total, err := s.Invites.ListPendingByEmail(ctx, user.Email, pagination)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return invites, total, nil
}

func (s *GroupService) AcceptInvite(ctx context.Context, userID string, input app.AcceptInviteInput) (*domain.Invite, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.accept_invite")
	defer span.End()

	token := strings.TrimSpace(input.Token)
	if token == "" {
		return nil, domain.ErrInvalidInput
	}

	invite, err := s.Invites.GetByTokenHash(ctx, security.HashToken(token))
	if err != nil {
		recordSpanError(span, err)
		if err == domain.ErrNotFound {
			return nil, domain.ErrInvalidInput
		}
		return nil, err
	}

	if invite.Status == domain.InviteAccepted {
		return nil, domain.ErrConflict
	}
	if invite.Status != domain.InvitePending || time.Now().After(invite.ExpiresAt) {
		return nil, domain.ErrInvalidInput
	}

	user, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}
	if !strings.EqualFold(user.Email, invite.Email) {
		return nil, domain.ErrInvalidInput
	}

	membership := &domain.Membership{
		ID:        uuid.NewString(),
		GroupID:   invite.GroupID,
		UserID:    userID,
		Role:      "member",
		CreatedAt: time.Now(),
	}
	if err := s.Members.Add(ctx, membership); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	acceptedAt := time.Now()
	updated, err := s.Invites.MarkAccepted(ctx, invite.ID, acceptedAt)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	updated.Token = ""
	return updated, nil
}

func (s *GroupService) AcceptInviteByID(ctx context.Context, userID string, input app.AcceptInviteByIDInput) (*domain.Invite, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.accept_invite_by_id")
	defer span.End()

	if _, err := uuid.Parse(input.InviteID); err != nil {
		return nil, domain.ErrInvalidInput
	}
	token := strings.TrimSpace(input.Token)
	if token == "" {
		return nil, domain.ErrInvalidInput
	}

	invite, err := s.Invites.GetByID(ctx, input.InviteID)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}
	if invite.TokenHash != security.HashToken(token) {
		return nil, domain.ErrInvalidInput
	}

	if invite.Status == domain.InviteAccepted {
		return nil, domain.ErrInviteAccepted
	}
	if invite.Status != domain.InvitePending || time.Now().After(invite.ExpiresAt) {
		return nil, domain.ErrInvalidInput
	}

	user, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}
	if !strings.EqualFold(user.Email, invite.Email) {
		return nil, domain.ErrInvalidInput
	}

	membership := &domain.Membership{
		ID:        uuid.NewString(),
		GroupID:   invite.GroupID,
		UserID:    userID,
		Role:      "member",
		CreatedAt: time.Now(),
	}
	if err := s.Members.Add(ctx, membership); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	acceptedAt := time.Now()
	updated, err := s.Invites.MarkAccepted(ctx, invite.ID, acceptedAt)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	updated.Token = ""
	return updated, nil
}
