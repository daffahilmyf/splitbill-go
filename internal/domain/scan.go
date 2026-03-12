package domain

import "time"

type ScanStatus string

const (
    ScanPending    ScanStatus = "pending"
    ScanProcessing ScanStatus = "processing"
    ScanCompleted  ScanStatus = "completed"
    ScanFailed     ScanStatus = "failed"
)

type Scan struct {
    ID          string
    UserID      string
    FileKey     string
    Status      ScanStatus
    WebhookURL  string
    ErrorReason string
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type ScanResult struct {
    ScanID      string
    Merchant    string
    Date        *time.Time
    Subtotal    Money
    Tax         Money
    Tip         Money
    Total       Money
    Confidence  float64
    ParsedAt    time.Time
}

type ScanItem struct {
    ScanID    string
    Name      string
    Quantity  int
    Amount    Money
    LineNo    int
    Confidence float64
}
