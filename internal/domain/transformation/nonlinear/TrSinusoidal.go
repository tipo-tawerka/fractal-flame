package nonlinear

import "math"

// sinusoidalTransformation реализует синусоидальное преобразование.
// Преобразование: (x, y) → (sin(x), sin(y))
// Создаёт волнообразные искажения в фрактале.
type sinusoidalTransformation struct{}

// Transform применяет синус к обеим координатам.
func (st *sinusoidalTransformation) Transform(x, y float64) (float64, float64) {
	return math.Sin(x), math.Sin(y)
}

// Name возвращает имя преобразования "sinusoidal".
func (st *sinusoidalTransformation) Name() string {
	return "sinusoidal"
}

func init() {
	registerNonlinear(&sinusoidalTransformation{})
}
