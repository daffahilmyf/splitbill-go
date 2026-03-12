package service

import (
    "context"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/app"
    "github.com/daffahilmyf/split-bill-go/internal/domain"
    "github.com/daffahilmyf/split-bill-go/internal/security"
    "github.com/google/uuid"
)

type GroupService struct {
    Groups    app.GroupRepository
    Members   app.MembershipRepository
    Invites   app.InviteRepository
    Notifier  app.Notifier
    InviteTTL time.Duration
}

func NewGroupService(groups app.GroupRepository, members app.MembershipRepository, invites app.InviteRepository, notifier app.Notifier) *GroupService {
    return &GroupService{
        Groups:    groups,
        Members:   members,
        Invites:   invites,
        Notifier:  notifier,
        InviteTTL: 7 * 24 * time.Hour,
    }
}

func (s *GroupService) CreateGroup(ctx context.Context, userID string, input app.CreateGroupInput) (*domain.Group, error) {
    group := &domain.Group{
        ID:        uuid.NewString(),
        Name:      input.Name,
        OwnerID:   userID,
        CreatedAt: time.Now(),
    }

    if err := s.Groups.Create(ctx, group); err != nil {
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
        return nil, err
    }

    return group, nil
}

func (s *GroupService) ListGroups(ctx context.Context, userID string) ([]domain.Group, error) {
    return s.Groups.ListByUser(ctx, userID)
}

func (s *GroupService) GetGroup(ctx context.Context, userID, groupID string) (*domain.Group, error) {
    return s.Groups.GetByID(ctx, groupID)
}

func (s *GroupService) AddMember(ctx context.Context, userID string, input app.AddMemberInput) error {
    membership := &domain.Membership{
        ID:        uuid.NewString(),
        GroupID:   input.GroupID,
        UserID:    input.UserID,
        Role:      "member",
        CreatedAt: time.Now(),
    }
    return s.Members.Add(ctx, membership)
}

func (s *GroupService) ListMembers(ctx context.Context, userID, groupID string) ([]domain.Membership, error) {
    return s.Members.ListByGroup(ctx, groupID)
}

func (s *GroupService) CreateInvite(ctx context.Context, userID string, input app.CreateInviteInput) (*domain.Invite, error) {
    rawToken, err := generateRandomToken()
    if err != nil {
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
        return nil, err
    }

    if s.Notifier != nil {
        _ = s.Notifier.SendInvite(ctx, invite)
    }

    return invite, nil
}
