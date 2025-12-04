package nonlinear

import "math"

// SwirlTransformation реализует вихревое преобразование.
// Преобразование создаёт вращение точки вокруг начала координат,
// где угол вращения зависит от расстояния до центра.
// Создаёт спиралевидные узоры в фрактале.
type SwirlTransformation struct{}

// Transform применяет вихревое вращение к точке.
// Угол вращения равен r² (квадрату расстояния до центра).
func (s *SwirlTransformation) Transform(x, y float64) (float64, float64) {
	r2 := x*x + y*y
	newX := x*math.Sin(r2) - y*math.Cos(r2)
	newY := x*math.Cos(r2) + y*math.Sin(r2)
	return newX, newY
}

// Name возвращает имя преобразования "swirl".
func (s *SwirlTransformation) Name() string {
	return "swirl"
}

func init() {
	registerNonlinear(&SwirlTransformation{})
}
