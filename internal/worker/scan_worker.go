package worker

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "image"
    "os"
    "path/filepath"
    "strings"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/webhook"
    "github.com/daffahilmyf/split-bill-go/internal/app"
    "github.com/daffahilmyf/split-bill-go/internal/domain"
    "github.com/daffahilmyf/split-bill-go/internal/ocr"
    "github.com/disintegration/imaging"
)

type ScanWorker struct {
    Repo     app.ScanRepository
    Store    app.ObjectStore
    Engine   *ocr.Engine
    Currency string
    Webhook  *webhook.Sender
}

func (w *ScanWorker) Process(ctx context.Context, scanID string) error {
    scan, err := w.Repo.GetByID(ctx, scanID)
    if err != nil {
        return err
    }

    data, err := w.Store.GetObject(ctx, scan.FileKey)
    if err != nil {
        _ = w.Repo.UpdateStatus(ctx, scanID, domain.ScanFailed, "file fetch failed")
        return err
    }

    img, err := decodeImage(scan.FileKey, data)
    if err != nil {
        _ = w.Repo.UpdateStatus(ctx, scanID, domain.ScanFailed, "decode failed")
        return err
    }

    processed, err := ocr.Preprocess(img)
    if err != nil {
        _ = w.Repo.UpdateStatus(ctx, scanID, domain.ScanFailed, "preprocess failed")
        return err
    }

    tempPath, err := writeTempImage(processed)
    if err != nil {
        _ = w.Repo.UpdateStatus(ctx, scanID, domain.ScanFailed, "temp write failed")
        return err
    }
    defer os.Remove(tempPath)

    text, err := w.Engine.ExtractText(tempPath)
    if err != nil {
        _ = w.Repo.UpdateStatus(ctx, scanID, domain.ScanFailed, "ocr failed")
        return err
    }

    parsed := ocr.ParseReceipt(text)
    result := &domain.ScanResult{
        ScanID:     scanID,
        Merchant:   parsed.Merchant,
        Date:       parsed.Date,
        Subtotal:   domain.Money{Amount: parsed.Subtotal, Currency: w.Currency},
        Tax:        domain.Money{Amount: parsed.Tax, Currency: w.Currency},
        Tip:        domain.Money{Amount: parsed.Tip, Currency: w.Currency},
        Total:      domain.Money{Amount: parsed.Total, Currency: w.Currency},
        Confidence: parsed.Confidence,
        ParsedAt:   time.Now(),
    }

    items := make([]domain.ScanItem, 0, len(parsed.Items))
    for _, item := range parsed.Items {
        items = append(items, domain.ScanItem{
            ScanID:     scanID,
            Name:       item.Name,
            Quantity:   item.Quantity,
            Amount:     domain.Money{Amount: item.AmountCents, Currency: w.Currency},
            LineNo:     item.LineNo,
            Confidence: item.Confidence,
        })
    }

    if err := w.Repo.SaveResult(ctx, result, items); err != nil {
        _ = w.Repo.UpdateStatus(ctx, scanID, domain.ScanFailed, "result save failed")
        return err
    }

    if err := w.Repo.UpdateStatus(ctx, scanID, domain.ScanCompleted, ""); err != nil {
        return err
    }

    if w.Webhook != nil && scan.WebhookURL != "" {
        payload := map[string]any{
            "scan_id": scanID,
            "status":  domain.ScanCompleted,
            "result":  result,
            "items":   items,
        }
        body, err := json.Marshal(payload)
        if err != nil {
            return fmt.Errorf("marshal webhook payload: %w", err)
        }
        if err := w.Webhook.Send(ctx, scan.WebhookURL, body); err != nil {
            return err
        }
    }

    return nil
}

func decodeImage(fileKey string, data []byte) (image.Image, error) {
    ext := strings.ToLower(filepath.Ext(fileKey))
    if ext == ".pdf" {
        return ocr.RenderFirstPage(data)
    }

    img, err := imaging.Decode(bytes.NewReader(data))
    if err != nil {
        return nil, fmt.Errorf("decode image: %w", err)
    }
    return img, nil
}

func writeTempImage(img image.Image) (string, error) {
    tmp, err := os.CreateTemp("", "scan-*.png")
    if err != nil {
        return "", err
    }
    defer tmp.Close()

    if err := imaging.Encode(tmp, img, imaging.PNG); err != nil {
        return "", err
    }

    return tmp.Name(), nil
}
