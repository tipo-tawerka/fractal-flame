package gamma

import (
	flame "hw4/internal/domain/image"
	"image"
	"image/color"
	"math"
)

type PostGamma struct {
	img    *flame.Image
	result *image.RGBA
	mx     uint64
	gamma  float64
}

func (pg *PostGamma) Process(img *flame.Image, gamma float64) *image.RGBA {
	pg.img = img
	pg.gamma = gamma
	pg.maxCount()
	pg.result = image.NewRGBA(image.Rect(0, 0, img.Width(), img.Height()))
	w := img.Width()
	h := img.Height()
	for y := range h {
		for x := range w {
			pg.gammaCorrect(x, y)
		}
	}
	return pg.result
}

func (pg *PostGamma) maxCount() {
	w := pg.img.Width()
	h := pg.img.Height()
	for y := range h {
		for x := range w {
			pixel := pg.img.GetPixel(x, y)
			if pixel.Counter > pg.mx {
				pg.mx = pixel.Counter
			}
		}
	}
}

func (pg *PostGamma) gammaCorrect(x, y int) {
	pixel := pg.img.GetPixel(x, y)

	// Проверка на пустой пиксель
	if pixel.Counter == 0 {
		pg.result.SetRGBA(x, y, color.RGBA{R: 0, G: 0, B: 0, A: 255})
		return
	}

	alpha := math.Log(float64(pixel.Counter)) / math.Log(float64(pg.mx))
	alphaCorrected := math.Pow(alpha, 1/pg.gamma)

	r := pg.toUint8((pixel.R / float64(pixel.Counter)) * alphaCorrected)
	g := pg.toUint8((pixel.G / float64(pixel.Counter)) * alphaCorrected)
	b := pg.toUint8((pixel.B / float64(pixel.Counter)) * alphaCorrected)
	pg.result.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
}

func (pg *PostGamma) toUint8(val float64) uint8 {
	if val > 1.0 {
		val = 1.0
	}
	if val < 0.0 {
		val = 0.0
	}
	return uint8(val * 255.0)
}
