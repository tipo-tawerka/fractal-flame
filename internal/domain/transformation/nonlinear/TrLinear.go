package nonlinear

// LinearTransformation реализует линейное (тождественное) преобразование.
// Преобразование: (x, y) → (x, y)
// Оставляет координаты точки неизменными.
type LinearTransformation struct {
}

// Transform возвращает координаты без изменений.
func (l *LinearTransformation) Transform(x, y float64) (float64, float64) {
	return x, y
}

// Name возвращает имя преобразования "linear".
func (l *LinearTransformation) Name() string {
	return "linear"
}

func init() {
	registerNonlinear(&LinearTransformation{})
}
