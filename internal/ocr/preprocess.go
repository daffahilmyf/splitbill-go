package ocr

import (
    "bytes"
    "image"
    "image/png"

    "github.com/disintegration/imaging"
)

func Preprocess(img image.Image) (image.Image, error) {
    gray := imaging.Grayscale(img)
    sharpened := imaging.Sharpen(gray, 0.5)
    return sharpened, nil
}

func EncodePNG(img image.Image) ([]byte, error) {
    var buf bytes.Buffer
    if err := png.Encode(&buf, img); err != nil {
        return nil, err
    }
    return buf.Bytes(), nil
}
