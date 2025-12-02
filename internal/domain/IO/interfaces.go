package IO

import (
	"hw4/internal/domain/dto"
	"image"
)

type ConfigReader interface {
	ReadConfig(path string) (dto.Config, error)
}

type ImageWriter interface {
	WriteImage(path string, img *image.RGBA) error
}
