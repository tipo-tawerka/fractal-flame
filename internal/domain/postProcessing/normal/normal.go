package normal

import (
	flame "hw4/internal/domain/image"
	"image"
	"image/color"
)

// PostNormal реализует постобработку изображения с линейной нормализацией.
// Применяет простое линейное масштабирование интенсивности пикселей
// на основе отношения счётчика пикселя к максимальному счётчику.
type PostNormal struct {
	img    *flame.Image
	result *image.RGBA
	mx     uint64
}

// Process применяет линейную нормализацию к изображению фрактала.
// Параметры:
//   - img: исходное изображение с накопленными значениями пикселей
//
// Возвращает готовое изображение в формате RGBA.
// Возвращает nil, если входное изображение nil.
func (pn *PostNormal) Process(img *flame.Image) *image.RGBA {
	if img == nil {
		return nil
	}
	pn.img = img
	pn.mx = img.MaxCount()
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

// normalize применяет линейную нормализацию к пикселю с координатами (x, y).
// Использует формулу: alpha = counter / max_counter
// Чёрный цвет (0, 0, 0) устанавливается для пикселей с нулевым счётчиком.
func (pn *PostNormal) normalize(x, y int) {
	pixel := pn.img.GetPixel(x, y)

	if pixel.Counter == 0 {
		pn.result.SetRGBA(x, y, color.RGBA{R: 0, G: 0, B: 0, A: 255})
		return
	}

	alpha := float64(pixel.Counter) / float64(pn.mx)

	r := pn.toUint8((pixel.R / float64(pixel.Counter)) * alpha)
	g := pn.toUint8((pixel.G / float64(pixel.Counter)) * alpha)
	b := pn.toUint8((pixel.B / float64(pixel.Counter)) * alpha)
	pn.result.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
}

// toUint8 преобразует нормализованное значение (0..1) в uint8 (0..255).
// Значения вне диапазона [0, 1] обрезаются до границ.
func (pn *PostNormal) toUint8(val float64) uint8 {
	if val > 1.0 {
		val = 1.0
	}
	if val < 0.0 {
		val = 0.0
	}
	return uint8(val * 255.0)
}
