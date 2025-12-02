package pngWriter

import (
	"errors"
	"image"
	"image/png"
	"os"
	"strings"
)

type WriterPng struct {
}

func (wp *WriterPng) WriteImage(path string, img *image.RGBA) error {
	if img == nil {
		return errors.New("imh must not be nil")
	}
	if !strings.HasSuffix(path, ".png") {
		return errors.New("file extension must be .png")
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()
	return png.Encode(file, img)
}
