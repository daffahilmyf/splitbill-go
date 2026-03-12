package errcode

const (
	CodeInvalidInput          = "invalid_input"
	CodeInvalidJSON           = "invalid_json"
	CodeUnauthorized          = "unauthorized"
	CodeNotFound              = "not_found"
	CodeConflict              = "conflict"
	CodeInviteAlreadyAccepted = "invite_already_accepted"
	CodeInviteSelfForbidden   = "invite_self_forbidden"
	CodeInternal              = "internal"
	CodeRateLimited           = "rate_limited"
	CodeIdempotencyConflict   = "idempotency_conflict"
	CodeIdempotencyInProgress = "idempotency_in_progress"
)

const (
	MsgInvalidInput          = "invalid input"
	MsgInvalidJSON           = "invalid JSON payload"
	MsgUnauthorized          = "unauthorized"
	MsgNotFound              = "resource not found"
	MsgConflict              = "conflict"
	MsgInviteAlreadyAccepted = "invite already accepted"
	MsgInviteSelfForbidden   = "cannot invite yourself"
	MsgInternal              = "internal error"
	MsgRateLimited           = "too many requests"
	MsgIdempotencyConflict   = "idempotency key reuse with different payload"
	MsgIdempotencyInProgress = "request is already in progress"
)
