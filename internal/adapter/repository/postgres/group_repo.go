package postgres

import (
    "context"
    "database/sql"
    "errors"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres/sqlc"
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

func (r *GroupRepo) ListByUser(ctx context.Context, userID string) ([]domain.Group, error) {
    uid, err := uuid.Parse(userID)
    if err != nil {
        return nil, domain.ErrInvalidInput
    }

    rows, err := r.q.ListGroupsByUser(ctx, uid)
    if err != nil {
        return nil, err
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

    return groups, nil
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

func (r *MembershipRepo) ListByGroup(ctx context.Context, groupID string) ([]domain.Membership, error) {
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

func toTimePtrInvite(t sql.NullTime) *time.Time {
    if !t.Valid {
        return nil
    }
    return &t.Time
}
