package normal

import (
	flame "hw4/internal/domain/image"
	"image"
	"image/color"
)

type PostNormal struct {
	img    *flame.Image
	result *image.RGBA
	mx     uint64
}

func (pn *PostNormal) Process(img *flame.Image) *image.RGBA {
	pn.img = img
	pn.maxCount()
	pn.result = image.NewRGBA(image.Rect(0, 0, img.Width(), img.Height()))
	w := img.Width()
	h := img.Height()
	for y := range h {
		for x := range w {
			pn.normalize(x, y)
		}
	}
	return pn.result
}

func (pn *PostNormal) maxCount() {
	w := pn.img.Width()
	h := pn.img.Height()
	for y := range h {
		for x := range w {
			pixel := pn.img.GetPixel(x, y)
			if pixel.Counter > pn.mx {
				pn.mx = pixel.Counter
			}
		}
	}
}

func (pn *PostNormal) normalize(x, y int) {
	pixel := pn.img.GetPixel(x, y)

	// Проверка на пустой пиксель
	if pixel.Counter == 0 {
		pn.result.SetRGBA(x, y, color.RGBA{R: 0, G: 0, B: 0, A: 255})
		return
	}

	alpha := float64(pixel.Counter) / float64(pn.mx)

	// Сначала делим на Counter (чтобы получить средний цвет), потом умножаем на яркость
	r := pn.toUint8((pixel.R / float64(pixel.Counter)) * alpha)
	g := pn.toUint8((pixel.G / float64(pixel.Counter)) * alpha)
	b := pn.toUint8((pixel.B / float64(pixel.Counter)) * alpha)
	pn.result.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
}

func (pn *PostNormal) toUint8(val float64) uint8 {
	if val > 1.0 {
		val = 1.0
	}
	if val < 0.0 {
		val = 0.0
	}
	return uint8(val * 255.0)
}
