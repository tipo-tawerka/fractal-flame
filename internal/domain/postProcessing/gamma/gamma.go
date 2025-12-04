package gamma

import (
	flame "hw4/internal/domain/image"
	"image"
	"image/color"
	"math"
)

// PostGamma реализует постобработку изображения с гамма-коррекцией.
// Применяет логарифмическое масштабирование интенсивности пикселей
// с последующей гамма-коррекцией для улучшения визуального восприятия.
type PostGamma struct {
	img    *flame.Image
	result *image.RGBA
	mx     uint64
	gamma  float64
}

// Process применяет гамма-коррекцию к изображению фрактала.
// Параметры:
//   - img: исходное изображение с накопленными значениями пикселей
//   - gamma: коэффициент гамма-коррекции
//
// Возвращает готовое изображение в формате RGBA.
// Возвращает nil, если входное изображение nil.
func (pg *PostGamma) Process(img *flame.Image, gamma float64) *image.RGBA {
	if img == nil {
		return nil
	}
	pg.img = img
	pg.gamma = gamma
	pg.mx = img.MaxCount()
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

// gammaCorrect применяет гамма-коррекцию к пикселю с координатами (x, y).
// Использует формулу: alpha' = (log(counter) / log(max_counter))^(1/gamma)
// Чёрный цвет (0, 0, 0) устанавливается для пикселей с нулевым счётчиком.
func (pg *PostGamma) gammaCorrect(x, y int) {
	pixel := pg.img.GetPixel(x, y)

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

// toUint8 преобразует нормализованное значение (0..1) в uint8 (0..255).
// Значения вне диапазона [0, 1] обрезаются до границ.
func (pg *PostGamma) toUint8(val float64) uint8 {
	if val > 1.0 {
		val = 1.0
	}
	if val < 0.0 {
		val = 0.0
	}
	return uint8(val * 255.0)
}
