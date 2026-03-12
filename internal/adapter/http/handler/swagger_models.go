package handler

// Error responses

type ErrorEnvelopeModel struct {
	Error APIError   `json:"error"`
	Meta  *MetaModel `json:"meta,omitempty"`
}

type ErrorEnvelopeInvalidJSON struct {
	Error APIErrorInvalidJSON `json:"error"`
	Meta  *MetaModel          `json:"meta,omitempty"`
}

type APIErrorInvalidJSON struct {
	Code    string `json:"code" example:"invalid_json"`
	Message string `json:"message" example:"invalid JSON payload"`
}

type ErrorEnvelopeRateLimited struct {
	Error APIErrorRateLimited `json:"error"`
	Meta  *MetaModel          `json:"meta,omitempty"`
}

type APIErrorRateLimited struct {
	Code    string `json:"code" example:"rate_limited"`
	Message string `json:"message" example:"too many requests"`
}

// Common models

type MetaModel struct {
	RequestID  string           `json:"request_id,omitempty" example:"req_123"`
	Pagination *PaginationModel `json:"pagination,omitempty"`
}

type PaginationModel struct {
	Limit  int `json:"limit" example:"20"`
	Offset int `json:"offset" example:"0"`
	Total  int `json:"total" example:"100"`
}

type MoneyResponse struct {
	AmountCents int64  `json:"amount_cents" example:"12345"`
	Currency    string `json:"currency" example:"USD"`
}

// Auth

type AuthResponse struct {
	AccessToken  string `json:"access_token" example:"access_token"`
	RefreshToken string `json:"refresh_token" example:"refresh_token"`
	TokenType    string `json:"token_type" example:"Bearer"`
	ExpiresInSec int    `json:"expires_in_sec" example:"900"`
}

type AuthResponseEnvelope struct {
	Data AuthResponse `json:"data"`
	Meta *MetaModel   `json:"meta,omitempty"`
}

type MeResponse struct {
	ID          string `json:"id" example:"usr_123"`
	Email       string `json:"email" example:"user@example.com"`
	DisplayName string `json:"display_name" example:"Daffa"`
}

type MeResponseEnvelope struct {
	Data MeResponse `json:"data"`
	Meta *MetaModel `json:"meta,omitempty"`
}

// Groups

type GroupResponse struct {
	ID        string `json:"id" example:"grp_123"`
	Name      string `json:"name" example:"Trip Bali"`
	OwnerID   string `json:"owner_id" example:"usr_123"`
	CreatedAt string `json:"created_at" example:"2026-03-12T04:00:00Z"`
}

type GroupResponseEnvelope struct {
	Data GroupResponse `json:"data"`
	Meta *MetaModel    `json:"meta,omitempty"`
}

type GroupListEnvelope struct {
	Data []GroupResponse `json:"data"`
	Meta *MetaModel      `json:"meta,omitempty"`
}

type MembershipResponse struct {
	ID        string `json:"id" example:"mem_123"`
	GroupID   string `json:"group_id" example:"grp_123"`
	UserID    string `json:"user_id" example:"usr_123"`
	Role      string `json:"role" example:"owner"`
	CreatedAt string `json:"created_at" example:"2026-03-12T04:00:00Z"`
}

type MembershipListEnvelope struct {
	Data []MembershipResponse `json:"data"`
	Meta *MetaModel           `json:"meta,omitempty"`
}

type InviteResponse struct {
	ID         string `json:"id" example:"inv_123"`
	GroupID    string `json:"group_id" example:"grp_123"`
	Email      string `json:"email" example:"user@example.com"`
	Token      string `json:"token" example:"inv_token"`
	Status     string `json:"status" example:"pending"`
	ExpiresAt  string `json:"expires_at" example:"2026-03-13T04:00:00Z"`
	CreatedAt  string `json:"created_at" example:"2026-03-12T04:00:00Z"`
	AcceptedAt string `json:"accepted_at" example:""`
}

type InviteResponseEnvelope struct {
	Data InviteResponse `json:"data"`
	Meta *MetaModel     `json:"meta,omitempty"`
}

type InviteListEnvelope struct {
	Data []InviteResponse `json:"data"`
	Meta *MetaModel       `json:"meta,omitempty"`
}

// Expenses

type SplitResponse struct {
	ID        string        `json:"id" example:"spl_123"`
	ExpenseID string        `json:"expense_id" example:"exp_123"`
	UserID    string        `json:"user_id" example:"usr_123"`
	Amount    MoneyResponse `json:"amount"`
}

type ExpenseResponse struct {
	ID          string          `json:"id" example:"exp_123"`
	GroupID     string          `json:"group_id" example:"grp_123"`
	PaidByUser  string          `json:"paid_by_user" example:"usr_123"`
	Amount      MoneyResponse   `json:"amount"`
	Description string          `json:"description" example:"Dinner"`
	IncurredAt  string          `json:"incurred_at" example:"2026-03-12T04:00:00Z"`
	CreatedAt   string          `json:"created_at" example:"2026-03-12T04:00:00Z"`
	Splits      []SplitResponse `json:"splits"`
}

type ExpenseResponseEnvelope struct {
	Data ExpenseResponse `json:"data"`
	Meta *MetaModel      `json:"meta,omitempty"`
}

type ExpenseListEnvelope struct {
	Data []ExpenseResponse `json:"data"`
	Meta *MetaModel        `json:"meta,omitempty"`
}

type BalanceResponse struct {
	UserID string        `json:"user_id" example:"usr_123"`
	Amount MoneyResponse `json:"amount"`
}

type BalanceListEnvelope struct {
	Data []BalanceResponse `json:"data"`
	Meta *MetaModel        `json:"meta,omitempty"`
}

type PaymentResponse struct {
	ID        string        `json:"id" example:"pay_123"`
	GroupID   string        `json:"group_id" example:"grp_123"`
	PayerID   string        `json:"payer_id" example:"usr_123"`
	PayeeID   string        `json:"payee_id" example:"usr_456"`
	Amount    MoneyResponse `json:"amount"`
	PaidAt    string        `json:"paid_at" example:"2026-03-12T04:00:00Z"`
	CreatedAt string        `json:"created_at" example:"2026-03-12T04:00:00Z"`
}

type PaymentResponseEnvelope struct {
	Data PaymentResponse `json:"data"`
	Meta *MetaModel      `json:"meta,omitempty"`
}

type PaymentListEnvelope struct {
	Data []PaymentResponse `json:"data"`
	Meta *MetaModel        `json:"meta,omitempty"`
} // Scans

type ScanResponse struct {
	ID          string `json:"id" example:"scan_123"`
	UserID      string `json:"user_id" example:"usr_123"`
	FileKey     string `json:"file_key" example:"receipts/scan_123.png"`
	Status      string `json:"status" example:"pending"`
	WebhookURL  string `json:"webhook_url" example:""`
	ErrorReason string `json:"error_reason" example:""`
	CreatedAt   string `json:"created_at" example:"2026-03-12T04:00:00Z"`
	UpdatedAt   string `json:"updated_at" example:"2026-03-12T04:00:00Z"`
}

type ScanResultResponse struct {
	ScanID     string        `json:"scan_id" example:"scan_123"`
	Merchant   string        `json:"merchant" example:"Cafe"`
	Date       string        `json:"date" example:"2026-03-12T00:00:00Z"`
	Subtotal   MoneyResponse `json:"subtotal"`
	Tax        MoneyResponse `json:"tax"`
	Tip        MoneyResponse `json:"tip"`
	Total      MoneyResponse `json:"total"`
	Confidence float64       `json:"confidence" example:"0.92"`
	ParsedAt   string        `json:"parsed_at" example:"2026-03-12T04:01:00Z"`
}

type ScanItemResponse struct {
	ScanID     string        `json:"scan_id" example:"scan_123"`
	Name       string        `json:"name" example:"Latte"`
	Quantity   int           `json:"quantity" example:"1"`
	Amount     MoneyResponse `json:"amount"`
	LineNo     int           `json:"line_no" example:"1"`
	Confidence float64       `json:"confidence" example:"0.9"`
}

type ScanCreateResponse struct {
	Scan      ScanResponse `json:"scan"`
	UploadURL string       `json:"upload_url" example:"https://s3.local/upload"`
}

type ScanCreateEnvelope struct {
	Data ScanCreateResponse `json:"data"`
	Meta *MetaModel         `json:"meta,omitempty"`
}

type ScanGetResponse struct {
	Scan   ScanResponse        `json:"scan"`
	Result *ScanResultResponse `json:"result,omitempty"`
	Items  []ScanItemResponse  `json:"items"`
}

type ScanGetEnvelope struct {
	Data ScanGetResponse `json:"data"`
	Meta *MetaModel      `json:"meta,omitempty"`
}

// Health

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

type HealthEnvelope struct {
	Data HealthResponse `json:"data"`
	Meta *MetaModel     `json:"meta,omitempty"`
}

type ScanItemListEnvelope struct {
	Data []ScanItemResponse `json:"data"`
	Meta *MetaModel         `json:"meta,omitempty"`
}
