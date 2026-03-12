package domain

import "errors"

var (
	ErrNotFound       = errors.New("resource not found")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrInvalidInput   = errors.New("invalid input")
	ErrConflict       = errors.New("conflict")
	ErrForbidden      = errors.New("forbidden")
	ErrOwnerTransfer  = errors.New("owner transfer required")
	ErrOwnerRemove    = errors.New("cannot remove owner")
	ErrInviteAccepted = errors.New("invite already accepted")
	ErrInviteSelf     = errors.New("invite self forbidden")
)
