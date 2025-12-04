package nonlinear

// SphericalTransformation реализует сферическое преобразование.
// Преобразование: (x, y) → (x/r², y/r²), где r² = x² + y²
// Создаёт эффект инверсии относительно окружности единичного радиуса.
type SphericalTransformation struct{}

// Transform применяет сферическую инверсию к точке.
// Возвращает (0, 0) для точки в начале координат.
func (s *SphericalTransformation) Transform(x, y float64) (float64, float64) {
	r2 := x*x + y*y
	if r2 == 0 {
		return 0, 0
	}
	return x / r2, y / r2
}

// Name возвращает имя преобразования "spherical".
func (s *SphericalTransformation) Name() string {
	return "spherical"
}

func init() {
	registerNonlinear(&SphericalTransformation{})
}
