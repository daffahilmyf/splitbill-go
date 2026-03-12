package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres/sqlc"
	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/google/uuid"
)

type GroupRepo struct {
	db *sql.DB
	q  *sqlc.Queries
}

func NewGroupRepo(db *sql.DB) *GroupRepo {
	return &GroupRepo{db: db, q: sqlc.New(db)}
}

func (r *GroupRepo) Create(ctx context.Context, group *domain.Group) error {
	id, err := uuid.Parse(group.ID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	ownerID, err := uuid.Parse(group.OwnerID)
	if err != nil {
		return domain.ErrInvalidInput
	}

	return r.q.CreateGroup(ctx, sqlc.CreateGroupParams{
		ID:      id,
		Name:    group.Name,
		OwnerID: ownerID,
	})
}

func (r *GroupRepo) GetByID(ctx context.Context, id string) (*domain.Group, error) {
	gid, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	row, err := r.q.GetGroupByID(ctx, gid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &domain.Group{
		ID:        row.ID.String(),
		Name:      row.Name,
		OwnerID:   row.OwnerID.String(),
		CreatedAt: row.CreatedAt,
	}, nil
}

func (r *GroupRepo) UpdateName(ctx context.Context, id string, name string) error {
	gid, err := uuid.Parse(id)
	if err != nil {
		return domain.ErrInvalidInput
	}

	return r.q.UpdateGroupName(ctx, sqlc.UpdateGroupNameParams{ID: gid, Name: name})
}

func (r *GroupRepo) UpdateOwner(ctx context.Context, id string, ownerID string) error {
	gid, err := uuid.Parse(id)
	if err != nil {
		return domain.ErrInvalidInput
	}
	uid, err := uuid.Parse(ownerID)
	if err != nil {
		return domain.ErrInvalidInput
	}

	return r.q.UpdateGroupOwner(ctx, sqlc.UpdateGroupOwnerParams{ID: gid, OwnerID: uid})
}

func (r *GroupRepo) ListByUser(ctx context.Context, userID string, pagination app.Pagination) ([]domain.Group, int, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, 0, domain.ErrInvalidInput
	}

	total, err := r.q.CountGroupsByUser(ctx, uid)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.q.ListGroupsByUserPaginated(ctx, sqlc.ListGroupsByUserPaginatedParams{
		UserID: uid,
		Limit:  int32(pagination.Limit),
		Offset: int32(pagination.Offset),
	})
	if err != nil {
		return nil, 0, err
	}

	groups := make([]domain.Group, 0, len(rows))
	for _, row := range rows {
		groups = append(groups, domain.Group{
			ID:        row.ID.String(),
			Name:      row.Name,
			OwnerID:   row.OwnerID.String(),
			CreatedAt: row.CreatedAt,
		})
	}

	return groups, int(total), nil
}

type MembershipRepo struct {
	db *sql.DB
	q  *sqlc.Queries
}

func NewMembershipRepo(db *sql.DB) *MembershipRepo {
	return &MembershipRepo{db: db, q: sqlc.New(db)}
}

func (r *MembershipRepo) Add(ctx context.Context, m *domain.Membership) error {
	id, err := uuid.Parse(m.ID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	gid, err := uuid.Parse(m.GroupID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	uid, err := uuid.Parse(m.UserID)
	if err != nil {
		return domain.ErrInvalidInput
	}

	return r.q.AddGroupMember(ctx, sqlc.AddGroupMemberParams{
		ID:      id,
		GroupID: gid,
		UserID:  uid,
		Role:    m.Role,
	})
}

func (r *MembershipRepo) CountByGroup(ctx context.Context, groupID string) (int, error) {
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return 0, domain.ErrInvalidInput
	}

	total, err := r.q.CountGroupMembers(ctx, gid)
	if err != nil {
		return 0, err
	}

	return int(total), nil
}

func (r *MembershipRepo) GetRole(ctx context.Context, groupID, userID string) (string, error) {
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return "", domain.ErrInvalidInput
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return "", domain.ErrInvalidInput
	}

	role, err := r.q.GetGroupMemberRole(ctx, sqlc.GetGroupMemberRoleParams{GroupID: gid, UserID: uid})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", domain.ErrNotFound
		}
		return "", err
	}

	return role, nil
}

func (r *MembershipRepo) UpdateRole(ctx context.Context, groupID, userID, role string) error {
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return domain.ErrInvalidInput
	}

	return r.q.UpdateGroupMemberRole(ctx, sqlc.UpdateGroupMemberRoleParams{GroupID: gid, UserID: uid, Role: role})
}

func (r *MembershipRepo) Delete(ctx context.Context, groupID, userID string) error {
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return domain.ErrInvalidInput
	}

	return r.q.DeleteGroupMember(ctx, sqlc.DeleteGroupMemberParams{GroupID: gid, UserID: uid})
}

func (r *MembershipRepo) ListByGroupAll(ctx context.Context, groupID string) ([]domain.Membership, error) {
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	rows, err := r.q.ListGroupMembers(ctx, gid)
	if err != nil {
		return nil, err
	}

	members := make([]domain.Membership, 0, len(rows))
	for _, row := range rows {
		members = append(members, domain.Membership{
			ID:        row.ID.String(),
			GroupID:   row.GroupID.String(),
			UserID:    row.UserID.String(),
			Role:      row.Role,
			CreatedAt: row.CreatedAt,
		})
	}

	return members, nil
}

func (r *MembershipRepo) ListByGroup(ctx context.Context, groupID string, pagination app.Pagination) ([]domain.Membership, int, error) {
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return nil, 0, domain.ErrInvalidInput
	}

	total, err := r.q.CountGroupMembers(ctx, gid)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.q.ListGroupMembersPaginated(ctx, sqlc.ListGroupMembersPaginatedParams{
		GroupID: gid,
		Limit:   int32(pagination.Limit),
		Offset:  int32(pagination.Offset),
	})
	if err != nil {
		return nil, 0, err
	}

	members := make([]domain.Membership, 0, len(rows))
	for _, row := range rows {
		members = append(members, domain.Membership{
			ID:        row.ID.String(),
			GroupID:   row.GroupID.String(),
			UserID:    row.UserID.String(),
			Role:      row.Role,
			CreatedAt: row.CreatedAt,
		})
	}

	return members, int(total), nil
}

type InviteRepo struct {
	db *sql.DB
	q  *sqlc.Queries
}

func NewInviteRepo(db *sql.DB) *InviteRepo {
	return &InviteRepo{db: db, q: sqlc.New(db)}
}

func (r *InviteRepo) Create(ctx context.Context, invite *domain.Invite) error {
	id, err := uuid.Parse(invite.ID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	gid, err := uuid.Parse(invite.GroupID)
	if err != nil {
		return domain.ErrInvalidInput
	}

	return r.q.CreateInvite(ctx, sqlc.CreateInviteParams{
		ID:        id,
		GroupID:   gid,
		Email:     invite.Email,
		TokenHash: invite.TokenHash,
		Status:    string(invite.Status),
		ExpiresAt: invite.ExpiresAt,
	})
}

func (r *InviteRepo) GetByID(ctx context.Context, id string) (*domain.Invite, error) {
	iid, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	row, err := r.q.GetInviteByID(ctx, iid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	invite := &domain.Invite{
		ID:         row.ID.String(),
		GroupID:    row.GroupID.String(),
		Email:      row.Email,
		TokenHash:  row.TokenHash,
		Status:     domain.InviteStatus(row.Status),
		ExpiresAt:  row.ExpiresAt,
		CreatedAt:  row.CreatedAt,
		AcceptedAt: toTimePtrInvite(row.AcceptedAt),
	}

	return invite, nil
}

func (r *InviteRepo) ListByGroup(ctx context.Context, groupID string, pagination app.Pagination) ([]domain.Invite, int, error) {
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return nil, 0, domain.ErrInvalidInput
	}

	total, err := r.q.CountInvitesByGroup(ctx, gid)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.q.ListInvitesByGroupPaginated(ctx, sqlc.ListInvitesByGroupPaginatedParams{
		GroupID: gid,
		Limit:   int32(pagination.Limit),
		Offset:  int32(pagination.Offset),
	})
	if err != nil {
		return nil, 0, err
	}

	invites := make([]domain.Invite, 0, len(rows))
	for _, row := range rows {
		invites = append(invites, domain.Invite{
			ID:         row.ID.String(),
			GroupID:    row.GroupID.String(),
			Email:      row.Email,
			TokenHash:  row.TokenHash,
			Status:     domain.InviteStatus(row.Status),
			ExpiresAt:  row.ExpiresAt,
			CreatedAt:  row.CreatedAt,
			AcceptedAt: toTimePtrInvite(row.AcceptedAt),
		})
	}

	return invites, int(total), nil
}

func (r *InviteRepo) ListPendingByEmail(ctx context.Context, email string, pagination app.Pagination) ([]domain.Invite, int, error) {
	total, err := r.q.CountPendingInvitesByEmail(ctx, email)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.q.ListPendingInvitesByEmailPaginated(ctx, sqlc.ListPendingInvitesByEmailPaginatedParams{
		Lower:  email,
		Limit:  int32(pagination.Limit),
		Offset: int32(pagination.Offset),
	})
	if err != nil {
		return nil, 0, err
	}

	invites := make([]domain.Invite, 0, len(rows))
	for _, row := range rows {
		invites = append(invites, domain.Invite{
			ID:         row.ID.String(),
			GroupID:    row.GroupID.String(),
			Email:      row.Email,
			TokenHash:  row.TokenHash,
			Status:     domain.InviteStatus(row.Status),
			ExpiresAt:  row.ExpiresAt,
			CreatedAt:  row.CreatedAt,
			AcceptedAt: toTimePtrInvite(row.AcceptedAt),
		})
	}

	return invites, int(total), nil
}

func toTimePtrInvite(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func (r *InviteRepo) UpdateStatus(ctx context.Context, id string, status domain.InviteStatus, expiresAt time.Time) (*domain.Invite, error) {
	iid, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	row, err := r.q.UpdateInviteStatus(ctx, sqlc.UpdateInviteStatusParams{ID: iid, Status: string(status), ExpiresAt: expiresAt})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &domain.Invite{
		ID:         row.ID.String(),
		GroupID:    row.GroupID.String(),
		Email:      row.Email,
		TokenHash:  row.TokenHash,
		Status:     domain.InviteStatus(row.Status),
		ExpiresAt:  row.ExpiresAt,
		CreatedAt:  row.CreatedAt,
		AcceptedAt: toTimePtrInvite(row.AcceptedAt),
	}, nil
}

func (r *InviteRepo) Resend(ctx context.Context, id string, tokenHash string, expiresAt time.Time) (*domain.Invite, error) {
	iid, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	row, err := r.q.ResendInvite(ctx, sqlc.ResendInviteParams{ID: iid, TokenHash: tokenHash, ExpiresAt: expiresAt})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &domain.Invite{
		ID:         row.ID.String(),
		GroupID:    row.GroupID.String(),
		Email:      row.Email,
		TokenHash:  row.TokenHash,
		Status:     domain.InviteStatus(row.Status),
		ExpiresAt:  row.ExpiresAt,
		CreatedAt:  row.CreatedAt,
		AcceptedAt: toTimePtrInvite(row.AcceptedAt),
	}, nil
}

func (r *InviteRepo) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.Invite, error) {
	row, err := r.q.GetInviteByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	invite := &domain.Invite{
		ID:         row.ID.String(),
		GroupID:    row.GroupID.String(),
		Email:      row.Email,
		TokenHash:  row.TokenHash,
		Status:     domain.InviteStatus(row.Status),
		ExpiresAt:  row.ExpiresAt,
		CreatedAt:  row.CreatedAt,
		AcceptedAt: toTimePtrInvite(row.AcceptedAt),
	}

	return invite, nil
}

func (r *InviteRepo) MarkAccepted(ctx context.Context, id string, acceptedAt time.Time) (*domain.Invite, error) {
	iid, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	row, err := r.q.MarkInviteAccepted(ctx, sqlc.MarkInviteAcceptedParams{ID: iid, AcceptedAt: sql.NullTime{Time: acceptedAt, Valid: true}})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	invite := &domain.Invite{
		ID:         row.ID.String(),
		GroupID:    row.GroupID.String(),
		Email:      row.Email,
		TokenHash:  row.TokenHash,
		Status:     domain.InviteStatus(row.Status),
		ExpiresAt:  row.ExpiresAt,
		CreatedAt:  row.CreatedAt,
		AcceptedAt: toTimePtrInvite(row.AcceptedAt),
	}

	return invite, nil
}
