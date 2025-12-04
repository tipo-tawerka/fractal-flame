package nonlinear

import "math"

// HorseShoeTransformation реализует преобразование "подкова".
// Преобразование: (x, y) → ((x²-y²)/r, 2xy/r), где r = √(x²+y²)
// Создаёт характерные подковообразные структуры в фрактале.
type HorseShoeTransformation struct{}

// Transform применяет преобразование "подкова" к точке.
// Возвращает (0, 0) для точки в начале координат.
func (hst *HorseShoeTransformation) Transform(x, y float64) (float64, float64) {
	r := math.Sqrt(x*x + y*y)
	if r == 0 {
		return 0, 0
	}
	newX := (x*x - y*y) / r
	newY := (2 * x * y) / r
	return newX, newY
}

// Name возвращает имя преобразования "horseshoe".
func (hst *HorseShoeTransformation) Name() string {
	return "horseshoe"
}

func init() {
	registerNonlinear(&HorseShoeTransformation{})
}
