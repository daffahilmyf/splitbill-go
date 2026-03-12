//go:build !tesseract

package ocr

import "fmt"

type Engine struct {
    Language string
}

func (e *Engine) ExtractText(_ string) (string, error) {
    return "", fmt.Errorf("ocr engine requires tesseract build tag")
}
