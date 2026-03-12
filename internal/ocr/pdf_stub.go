//go:build !cgo

package ocr

import (
	"fmt"
	"image"
)

func RenderFirstPage(_ []byte) (image.Image, error) {
	return nil, fmt.Errorf("pdf rendering requires cgo")
}
