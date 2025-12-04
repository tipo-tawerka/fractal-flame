package image

import (
	"errors"
)

// Colors представляет RGB-компоненты цвета в виде чисел с плавающей точкой.
// Значения находятся в диапазоне [0, 1].
type Colors struct {
	R, G, B float64
}

// Pixel представляет один пиксель изображения фрактала.
// Содержит накопленные цветовые компоненты и счётчик попаданий точек.
type Pixel struct {
	Colors
	Counter uint64
}

// Image представляет двумерное изображение фрактала.
// Хранит матрицу пикселей и размеры изображения.
type Image struct {
	Pixels [][]Pixel
	width  int
	height int
}

// NewPixel создаёт новый пиксель с заданными параметрами.
// Параметры:
//   - r, g, b: компоненты цвета
//   - counter: счётчик попаданий
func NewPixel(r, g, b float64, counter uint64) Pixel {
	return Pixel{
		Colors: Colors{
			R: r,
			G: g,
			B: b,
		},
		Counter: counter,
	}
}

// NewImage создаёт новое изображение с заданными размерами.
// Параметры:
//   - width: ширина изображения в пикселях
//   - height: высота изображения в пикселях
//
// Возвращает ошибку, если размеры некорректны (≤ 0).
func NewImage(width, height int) (*Image, error) {
	if width <= 0 || height <= 0 {
		return nil, errors.New("ширина и высота должны быть положительными")
	}
	pixels := make([][]Pixel, height)
	for i := range pixels {
		pixels[i] = make([]Pixel, width)
	}
	return &Image{
		Pixels: pixels,
		width:  width,
		height: height,
	}, nil
}

// SetPixel устанавливает пиксель в позиции (x, y).
// Паникует, если координаты выходят за границы изображения.
func (img *Image) SetPixel(x, y int, p Pixel) {
	if x < 0 || x >= img.width || y < 0 || y >= img.height {
		panic("SetPixel: координаты за пределами изображения")
	}
	img.Pixels[y][x] = p
}

// GetPixel возвращает пиксель в позиции (x, y).
// Паникует, если координаты выходят за границы изображения.
func (img *Image) GetPixel(x, y int) Pixel {
	if x < 0 || x >= img.width || y < 0 || y >= img.height {
		panic("GetPixel: координаты за пределами изображения")
	}
	return img.Pixels[y][x]
}

// Width возвращает ширину изображения в пикселях.
func (img *Image) Width() int {
	return img.width
}

// Height возвращает высоту изображения в пикселях.
func (img *Image) Height() int {
	return img.height
}

// Merge объединяет текущее изображение с другим изображением.
// Суммирует цветовые компоненты и счётчики попаданий для каждого пикселя.
// Используется для объединения результатов из разных потоков.
// Возвращает ошибку, если размеры изображений не совпадают.
func (img *Image) Merge(other *Image) error {
	if img.width != other.width || img.height != other.height {
		return errors.New("изображения должны иметь одинаковые размеры для объединения")
	}
	for y := range img.height {
		for x := range img.width {
			p1 := img.GetPixel(x, y)
			p2 := other.GetPixel(x, y)
			img.SetPixel(x, y, NewPixel(
				p1.R+p2.R, p1.G+p2.G, p1.B+p2.B, p1.Counter+p2.Counter))
		}
	}
	return nil
}

// MaxCount возвращает максимальный счётчик попаданий среди всех пикселей.
// Используется для нормализации изображения при постобработке.
func (img *Image) MaxCount() uint64 {
	var mx uint64
	for y := range img.height {
		for x := range img.width {
			pixel := img.GetPixel(x, y)
			if pixel.Counter > mx {
				mx = pixel.Counter
			}
		}
	}
	return mx
}
