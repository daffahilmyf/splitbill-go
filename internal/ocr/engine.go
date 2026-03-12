//go:build tesseract && cgo

package ocr

import (
    "fmt"

    "github.com/otiai10/gosseract/v2"
)

type Engine struct {
    Language string
}

func (e *Engine) ExtractText(imagePath string) (string, error) {
    client := gosseract.NewClient()
    defer client.Close()

    if e.Language != "" {
        if err := client.SetLanguage(e.Language); err != nil {
            return "", fmt.Errorf("set language: %w", err)
        }
    }

    if err := client.SetImage(imagePath); err != nil {
        return "", fmt.Errorf("set image: %w", err)
    }

    text, err := client.Text()
    if err != nil {
        return "", fmt.Errorf("extract text: %w", err)
    }

    return text, nil
}
