package postgres

import (
    "github.com/daffahilmyf/split-bill-go/internal/domain"
    "github.com/google/uuid"
)

var uuidZero uuid.UUID

func parseUUID(id string) (uuid.UUID, error) {
    parsed, err := uuid.Parse(id)
    if err != nil {
        return uuidZero, domain.ErrInvalidInput
    }
    return parsed, nil
}
