package domain

import "time"

type InviteStatus string

const (
    InvitePending  InviteStatus = "pending"
    InviteAccepted InviteStatus = "accepted"
    InviteExpired  InviteStatus = "expired"
)

type Invite struct {
    ID          string
    GroupID     string
    Email       string
    Token       string
    TokenHash   string
    Status      InviteStatus
    ExpiresAt   time.Time
    CreatedAt   time.Time
    AcceptedAt  *time.Time
}
