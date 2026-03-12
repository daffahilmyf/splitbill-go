package ocr

import (
    "fmt"
    "image"

    "github.com/gen2brain/go-fitz"
)

func RenderFirstPage(pdfBytes []byte) (image.Image, error) {
    doc, err := fitz.NewFromMemory(pdfBytes)
    if err != nil {
        return nil, fmt.Errorf("open pdf: %w", err)
    }
    defer doc.Close()

    if doc.NumPage() == 0 {
        return nil, fmt.Errorf("empty pdf")
    }

    img, err := doc.Image(0)
    if err != nil {
        return nil, fmt.Errorf("render page: %w", err)
    }

    return img, nil
}
