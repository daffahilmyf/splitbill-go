package handler

type ErrorBadRequest struct {
	Error string `json:"error" example:"invalid payload"`
}

type ErrorUnauthorized struct {
	Error string `json:"error" example:"unauthorized"`
}

type ErrorNotFound struct {
	Error string `json:"error" example:"resource not found"`
}

type ErrorConflict struct {
	Error string `json:"error" example:"conflict"`
}

type ErrorInternal struct {
	Error string `json:"error" example:"internal error"`
}

type MoneyModel struct {
	Amount   int64  `json:"Amount" example:"12345"`
	Currency string `json:"Currency" example:"USD"`
}

type GroupModel struct {
	ID        string `json:"ID" example:"grp_123"`
	Name      string `json:"Name" example:"Trip Bali"`
	OwnerID   string `json:"OwnerID" example:"usr_123"`
	CreatedAt string `json:"CreatedAt" example:"2026-03-12T04:00:00Z"`
}

type MembershipModel struct {
	ID        string `json:"ID" example:"mem_123"`
	GroupID   string `json:"GroupID" example:"grp_123"`
	UserID    string `json:"UserID" example:"usr_123"`
	Role      string `json:"Role" example:"owner"`
	CreatedAt string `json:"CreatedAt" example:"2026-03-12T04:00:00Z"`
}

type InviteModel struct {
	ID         string `json:"ID" example:"inv_123"`
	GroupID    string `json:"GroupID" example:"grp_123"`
	Email      string `json:"Email" example:"user@example.com"`
	Token      string `json:"Token" example:"inv_token"`
	Status     string `json:"Status" example:"pending"`
	ExpiresAt  string `json:"ExpiresAt" example:"2026-03-13T04:00:00Z"`
	CreatedAt  string `json:"CreatedAt" example:"2026-03-12T04:00:00Z"`
	AcceptedAt string `json:"AcceptedAt" example:""`
}

type SplitModel struct {
	ID        string     `json:"ID" example:"spl_123"`
	ExpenseID string     `json:"ExpenseID" example:"exp_123"`
	UserID    string     `json:"UserID" example:"usr_123"`
	Amount    MoneyModel `json:"Amount"`
}

type ExpenseModel struct {
	ID          string       `json:"ID" example:"exp_123"`
	GroupID     string       `json:"GroupID" example:"grp_123"`
	PaidByUser  string       `json:"PaidByUser" example:"usr_123"`
	Amount      MoneyModel   `json:"Amount"`
	Description string       `json:"Description" example:"Dinner"`
	IncurredAt  string       `json:"IncurredAt" example:"2026-03-12T04:00:00Z"`
	CreatedAt   string       `json:"CreatedAt" example:"2026-03-12T04:00:00Z"`
	Splits      []SplitModel `json:"Splits"`
}

type BalanceModel struct {
	UserID string     `json:"UserID" example:"usr_123"`
	Amount MoneyModel `json:"Amount"`
}

type ScanModel struct {
	ID          string `json:"ID" example:"scan_123"`
	UserID      string `json:"UserID" example:"usr_123"`
	FileKey     string `json:"FileKey" example:"receipts/scan_123.png"`
	Status      string `json:"Status" example:"pending"`
	WebhookURL  string `json:"WebhookURL" example:""`
	ErrorReason string `json:"ErrorReason" example:""`
	CreatedAt   string `json:"CreatedAt" example:"2026-03-12T04:00:00Z"`
	UpdatedAt   string `json:"UpdatedAt" example:"2026-03-12T04:00:00Z"`
}

type ScanResultModel struct {
	ScanID     string     `json:"ScanID" example:"scan_123"`
	Merchant   string     `json:"Merchant" example:"Cafe"`
	Date       string     `json:"Date" example:"2026-03-12T00:00:00Z"`
	Subtotal   MoneyModel `json:"Subtotal"`
	Tax        MoneyModel `json:"Tax"`
	Tip        MoneyModel `json:"Tip"`
	Total      MoneyModel `json:"Total"`
	Confidence float64    `json:"Confidence" example:"0.92"`
	ParsedAt   string     `json:"ParsedAt" example:"2026-03-12T04:01:00Z"`
}

type ScanItemModel struct {
	ScanID     string     `json:"ScanID" example:"scan_123"`
	Name       string     `json:"Name" example:"Latte"`
	Quantity   int        `json:"Quantity" example:"1"`
	Amount     MoneyModel `json:"Amount"`
	LineNo     int        `json:"LineNo" example:"1"`
	Confidence float64    `json:"Confidence" example:"0.9"`
}

type ScanCreateResponse struct {
	Scan      ScanModel `json:"scan"`
	UploadURL string    `json:"upload_url" example:"https://s3.local/upload"`
}

type ScanGetResponse struct {
	Scan   ScanModel       `json:"scan"`
	Result ScanResultModel `json:"result"`
	Items  []ScanItemModel `json:"items"`
}
