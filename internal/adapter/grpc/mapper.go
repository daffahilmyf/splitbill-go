package grpc

import (
    splitbillv1 "github.com/daffahilmyf/split-bill-go/internal/adapter/grpc/gen/proto/splitbill/v1"
    "github.com/daffahilmyf/split-bill-go/internal/domain"
)

func mapScan(scan *domain.Scan) *splitbillv1.Scan {
    if scan == nil {
        return nil
    }
    return &splitbillv1.Scan{
        Id:            scan.ID,
        UserId:        scan.UserID,
        FileKey:       scan.FileKey,
        Status:        string(scan.Status),
        WebhookUrl:    scan.WebhookURL,
        ErrorReason:   scan.ErrorReason,
        CreatedAtUnix: scan.CreatedAt.Unix(),
        UpdatedAtUnix: scan.UpdatedAt.Unix(),
    }
}

func mapResult(result *domain.ScanResult) *splitbillv1.ScanResult {
    if result == nil {
        return nil
    }

    dateUnix := int64(0)
    if result.Date != nil {
        dateUnix = result.Date.Unix()
    }

    return &splitbillv1.ScanResult{
        ScanId:        result.ScanID,
        Merchant:      result.Merchant,
        DateUnix:      dateUnix,
        SubtotalCents: result.Subtotal.Amount,
        TaxCents:      result.Tax.Amount,
        TipCents:      result.Tip.Amount,
        TotalCents:    result.Total.Amount,
        Confidence:    result.Confidence,
        ParsedAtUnix:  result.ParsedAt.Unix(),
    }
}

func mapItems(items []domain.ScanItem) []*splitbillv1.ScanItem {
    if len(items) == 0 {
        return nil
    }

    out := make([]*splitbillv1.ScanItem, 0, len(items))
    for _, item := range items {
        out = append(out, &splitbillv1.ScanItem{
            ScanId:      item.ScanID,
            Name:        item.Name,
            Quantity:    int32(item.Quantity),
            AmountCents: item.Amount.Amount,
            LineNo:      int32(item.LineNo),
            Confidence:  item.Confidence,
        })
    }

    return out
}
