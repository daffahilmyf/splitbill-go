package domain

import "time"

type Group struct {
    ID        string
    Name      string
    OwnerID   string
    CreatedAt time.Time
}

type Membership struct {
    ID        string
    GroupID   string
    UserID    string
    Role      string
    CreatedAt time.Time
}
