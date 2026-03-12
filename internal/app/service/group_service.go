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

func (s *GroupService) requireMember(ctx context.Context, groupID, userID string) error {
	if _, err := s.Members.GetRole(ctx, groupID, userID); err != nil {
		if err == domain.ErrNotFound {
			return domain.ErrForbidden
		}
		return err
	}
	return nil
}

func (s *GroupService) requireOwner(ctx context.Context, groupID, userID string) (*domain.Group, error) {
	group, err := s.Groups.GetByID(ctx, groupID)
	if err != nil {
		return nil, 0, err
	}
	if group.OwnerID != userID {
		return nil, domain.ErrForbidden
	}
	return group, nil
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
		return nil, 0, err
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
		return nil, 0, err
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

	if err := s.requireMember(ctx, groupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	group, err := s.Groups.GetByID(ctx, groupID)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return group, nil
}

func (s *GroupService) UpdateGroup(ctx context.Context, userID, groupID string, input app.UpdateGroupInput) (*domain.Group, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.update")
	defer span.End()

	if strings.TrimSpace(input.Name) == "" {
		return nil, domain.ErrInvalidInput
	}

	group, err := s.requireOwner(ctx, groupID, userID)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	if err := s.Groups.UpdateName(ctx, groupID, input.Name); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	group.Name = input.Name
	return group, nil
}

func (s *GroupService) LeaveGroup(ctx context.Context, userID, groupID string) error {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.leave")
	defer span.End()

	group, err := s.Groups.GetByID(ctx, groupID)
	if err != nil {
		recordSpanError(span, err)
		return err
	}
	if group.OwnerID == userID {
		return domain.ErrOwnerTransfer
	}

	if err := s.requireMember(ctx, groupID, userID); err != nil {
		recordSpanError(span, err)
		return err
	}

	if err := s.Members.Delete(ctx, groupID, userID); err != nil {
		recordSpanError(span, err)
		return err
	}

	return nil
}

func (s *GroupService) TransferOwnership(ctx context.Context, userID string, input app.TransferOwnershipInput) (*domain.Group, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.transfer_ownership")
	defer span.End()

	group, err := s.requireOwner(ctx, input.GroupID, userID)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	if _, err := s.Members.GetRole(ctx, input.GroupID, input.NewOwnerID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	if err := s.Groups.UpdateOwner(ctx, input.GroupID, input.NewOwnerID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	_ = s.Members.UpdateRole(ctx, input.GroupID, userID, "member")
	_ = s.Members.UpdateRole(ctx, input.GroupID, input.NewOwnerID, "owner")

	group.OwnerID = input.NewOwnerID
	return group, nil
}

func (s *GroupService) RevokeInvite(ctx context.Context, userID, inviteID string) (*domain.Invite, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.revoke_invite")
	defer span.End()

	invite, err := s.Invites.GetByID(ctx, inviteID)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	if _, err := s.requireOwner(ctx, invite.GroupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	if invite.Status == domain.InviteAccepted {
		return nil, domain.ErrInviteAccepted
	}
	if invite.Status != domain.InvitePending {
		return nil, domain.ErrConflict
	}

	updated, err := s.Invites.UpdateStatus(ctx, invite.ID, domain.InviteExpired, time.Now())
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return updated, nil
}

func (s *GroupService) ResendInvite(ctx context.Context, userID, inviteID string) (*domain.Invite, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.resend_invite")
	defer span.End()

	invite, err := s.Invites.GetByID(ctx, inviteID)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	if _, err := s.requireOwner(ctx, invite.GroupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	if invite.Status == domain.InviteAccepted {
		return nil, domain.ErrInviteAccepted
	}
	if invite.Status != domain.InvitePending {
		return nil, domain.ErrConflict
	}

	rawToken, err := generateRandomToken()
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	expiresAt := time.Now().Add(s.InviteTTL)
	updated, err := s.Invites.Resend(ctx, invite.ID, security.HashToken(rawToken), expiresAt)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	updated.Token = rawToken
	if s.Notifier != nil {
		_ = s.Notifier.SendInvite(ctx, updated)
	}

	return updated, nil
}

func (s *GroupService) ExpireInvite(ctx context.Context, userID, inviteID string) (*domain.Invite, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.expire_invite")
	defer span.End()

	invite, err := s.Invites.GetByID(ctx, inviteID)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	if _, err := s.requireOwner(ctx, invite.GroupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	if invite.Status == domain.InviteAccepted {
		return nil, domain.ErrInviteAccepted
	}
	if invite.Status != domain.InvitePending {
		return nil, domain.ErrConflict
	}

	updated, err := s.Invites.UpdateStatus(ctx, invite.ID, domain.InviteExpired, time.Now())
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return updated, nil
}

func (s *GroupService) RemoveMember(ctx context.Context, userID string, input app.RemoveMemberInput) error {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.remove_member")
	defer span.End()

	group, err := s.requireOwner(ctx, input.GroupID, userID)
	if err != nil {
		recordSpanError(span, err)
		return err
	}
	if input.UserID == group.OwnerID {
		return domain.ErrOwnerRemove
	}

	if _, err := s.Members.GetRole(ctx, input.GroupID, input.UserID); err != nil {
		recordSpanError(span, err)
		return err
	}

	if err := s.Members.Delete(ctx, input.GroupID, input.UserID); err != nil {
		recordSpanError(span, err)
		return err
	}

	return nil
}

func (s *GroupService) AddMember(ctx context.Context, userID string, input app.AddMemberInput) error {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.add_member")
	defer span.End()

	if _, err := s.requireOwner(ctx, input.GroupID, userID); err != nil {
		recordSpanError(span, err)
		return err
	}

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

	if err := s.requireMember(ctx, groupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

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

	if _, err := s.requireOwner(ctx, input.GroupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	user, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}
	if strings.EqualFold(user.Email, input.Email) {
		return nil, domain.ErrInviteSelf
	}

	rawToken, err := generateRandomToken()
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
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
		return nil, 0, err
	}

	if s.Notifier != nil {
		_ = s.Notifier.SendInvite(ctx, invite)
	}

	return invite, nil
}

func (s *GroupService) ListInvites(ctx context.Context, userID, groupID string, pagination app.Pagination) ([]domain.Invite, int, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "group.list_invites")
	defer span.End()

	if err := s.requireMember(ctx, groupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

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
		return nil, 0, err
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
		return nil, 0, err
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
		return nil, 0, err
	}

	acceptedAt := time.Now()
	updated, err := s.Invites.MarkAccepted(ctx, invite.ID, acceptedAt)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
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
		return nil, 0, err
	}
	if invite.TokenHash != security.HashToken(token) {
		return nil, domain.ErrInvalidInput
	}

	if invite.Status == domain.InviteAccepted {
		return nil, domain.ErrInviteAccepted
	}
	if invite.Status != domain.InvitePending {
		return nil, domain.ErrConflict
	}
	if invite.Status != domain.InvitePending || time.Now().After(invite.ExpiresAt) {
		return nil, domain.ErrInvalidInput
	}

	user, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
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
		return nil, 0, err
	}

	acceptedAt := time.Now()
	updated, err := s.Invites.MarkAccepted(ctx, invite.ID, acceptedAt)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	updated.Token = ""
	return updated, nil
}
