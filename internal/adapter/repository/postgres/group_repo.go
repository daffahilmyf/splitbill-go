package postgres

import (
    "context"
    "database/sql"
    "errors"

    "github.com/daffahilmyf/split-bill-go/internal/domain"
)

type GroupRepo struct {
    db *sql.DB
}

func NewGroupRepo(db *sql.DB) *GroupRepo {
    return &GroupRepo{db: db}
}

func (r *GroupRepo) Create(ctx context.Context, group *domain.Group) error {
    _, err := r.db.ExecContext(ctx,
        `INSERT INTO groups (id, name, owner_id) VALUES ($1, $2, $3)`,
        group.ID, group.Name, group.OwnerID,
    )
    return err
}

func (r *GroupRepo) GetByID(ctx context.Context, id string) (*domain.Group, error) {
    row := r.db.QueryRowContext(ctx,
        `SELECT id, name, owner_id, created_at FROM groups WHERE id = $1`,
        id,
    )

    var g domain.Group
    if err := row.Scan(&g.ID, &g.Name, &g.OwnerID, &g.CreatedAt); err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, err
    }
    return &g, nil
}

func (r *GroupRepo) ListByUser(ctx context.Context, userID string) ([]domain.Group, error) {
    rows, err := r.db.QueryContext(ctx,
        `SELECT g.id, g.name, g.owner_id, g.created_at
         FROM groups g JOIN group_members gm ON gm.group_id = g.id
         WHERE gm.user_id = $1
         ORDER BY g.created_at DESC`,
        userID,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var groups []domain.Group
    for rows.Next() {
        var g domain.Group
        if err := rows.Scan(&g.ID, &g.Name, &g.OwnerID, &g.CreatedAt); err != nil {
            return nil, err
        }
        groups = append(groups, g)
    }
    return groups, rows.Err()
}

type MembershipRepo struct {
    db *sql.DB
}

func NewMembershipRepo(db *sql.DB) *MembershipRepo {
    return &MembershipRepo{db: db}
}

func (r *MembershipRepo) Add(ctx context.Context, m *domain.Membership) error {
    _, err := r.db.ExecContext(ctx,
        `INSERT INTO group_members (id, group_id, user_id, role) VALUES ($1, $2, $3, $4)
         ON CONFLICT (group_id, user_id) DO NOTHING`,
        m.ID, m.GroupID, m.UserID, m.Role,
    )
    return err
}

func (r *MembershipRepo) ListByGroup(ctx context.Context, groupID string) ([]domain.Membership, error) {
    rows, err := r.db.QueryContext(ctx,
        `SELECT id, group_id, user_id, role, created_at FROM group_members WHERE group_id = $1 ORDER BY created_at ASC`,
        groupID,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var members []domain.Membership
    for rows.Next() {
        var m domain.Membership
        if err := rows.Scan(&m.ID, &m.GroupID, &m.UserID, &m.Role, &m.CreatedAt); err != nil {
            return nil, err
        }
        members = append(members, m)
    }
    return members, rows.Err()
}

type InviteRepo struct {
    db *sql.DB
}

func NewInviteRepo(db *sql.DB) *InviteRepo {
    return &InviteRepo{db: db}
}

func (r *InviteRepo) Create(ctx context.Context, invite *domain.Invite) error {
    _, err := r.db.ExecContext(ctx,
        `INSERT INTO invites (id, group_id, email, token_hash, status, expires_at) VALUES ($1, $2, $3, $4, $5, $6)`,
        invite.ID, invite.GroupID, invite.Email, invite.TokenHash, string(invite.Status), invite.ExpiresAt,
    )
    return err
}

func (r *InviteRepo) GetByID(ctx context.Context, id string) (*domain.Invite, error) {
    row := r.db.QueryRowContext(ctx,
        `SELECT id, group_id, email, token_hash, status, expires_at, created_at, accepted_at FROM invites WHERE id = $1`,
        id,
    )

    var inv domain.Invite
    var status string
    if err := row.Scan(&inv.ID, &inv.GroupID, &inv.Email, &inv.TokenHash, &status, &inv.ExpiresAt, &inv.CreatedAt, &inv.AcceptedAt); err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, err
    }
    inv.Status = domain.InviteStatus(status)
    return &inv, nil
}
