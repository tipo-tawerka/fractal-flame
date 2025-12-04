package linear

import (
	"hw4/internal/domain/image"
	"math/rand"
)

// Coefficient представляет коэффициенты одного линейного аффинного преобразования.
// Преобразование определяется формулами:
//
//	x' = A*x + B*y + C
//	y' = D*x + E*y + F
//
// где A, B, C, D, E, F - коэффициенты преобразования.
// Red, Green, Blue - цветовые компоненты, ассоциированные с этим преобразованием.
type Coefficient struct {
	A, B, C, D, E, F float64 // Коэффициенты аффинного преобразования
	Red, Green, Blue float64 // Цветовые компоненты (диапазон [0.0, 1.0])
}

// Linear управляет набором линейных аффинных преобразований.
// При каждом применении случайным образом выбирает одно из доступных преобразований.
type Linear struct {
	count int           // Количество доступных преобразований
	coef  []Coefficient // Массив коэффициентов преобразований
}

// NewLinear создаёт новый набор случайно сгенерированных линейных преобразований.
// count - количество преобразований для генерации.
// seed - начальное значение для генератора случайных чисел.
// Каждое преобразование проверяется на математическую корректность (сжатие).
func NewLinear(count int, seed int64) *Linear {
	linear := &Linear{}
	linear.count = count
	linear.coef = make([]Coefficient, count)
	for i := range count {
		linear.coef[i] = linear.generateCoef(seed + int64(i))
	}
	return linear
}

// NewLinearWithCoef создаёт набор линейных преобразований из предоставленных коэффициентов.
// Используется для загрузки пользовательских аффинных параметров из конфигурации.
func NewLinearWithCoef(coef []Coefficient) *Linear {
	return &Linear{
		count: len(coef),
		coef:  coef,
	}
}

// maxIteration - максимальное количество попыток генерации корректного преобразования.
// Если после 100 попыток не найдено валидное преобразование, используется значение по умолчанию.
const maxIteration = 100

// generateCoef генерирует случайные коэффициенты для одного линейного преобразования.
// Коэффициенты проверяются на условие сжатия (contraction mapping), необходимое
// для сходимости алгоритма.
// Если после maxIteration попыток не найдено валидное преобразование,
// возвращается безопасное преобразование по умолчанию.
func (l *Linear) generateCoef(seed int64) Coefficient {
	rnd := rand.New(rand.NewSource(seed))
	coef := Coefficient{}
	defaultCoef := Coefficient{0.5, 0, 0, 0, 0.5, 0.5, 0.5, 0.5, 0.5}
	for range maxIteration {
		coef.A = rnd.Float64()*2 - 1
		coef.B = rnd.Float64()*2 - 1
		coef.C = rnd.Float64()*2 - 1
		coef.D = rnd.Float64()*2 - 1
		coef.E = rnd.Float64()*2 - 1
		coef.F = rnd.Float64()*2 - 1
		coef.Red = rnd.Float64()
		coef.Green = rnd.Float64()
		coef.Blue = rnd.Float64()
		incorrect := (coef.A*coef.A+coef.D*coef.D >= 1) ||
			(coef.B*coef.B+coef.C*coef.C >= 1) ||
			(coef.A*coef.A+coef.B*coef.B+
				coef.C*coef.C+coef.D*coef.D >= 1+(coef.A*coef.E-coef.B*coef.D))
		if incorrect {
			continue
		}
		return coef
	}
	return defaultCoef
}

// Transform применяет случайно выбранное линейное преобразование к точке (x, y).
// Возвращает новые координаты (x', y') и цвет, ассоциированный с выбранным преобразованием.
// rnd - генератор случайных чисел для выбора преобразования.
// x, y - координаты исходной точки.
// Возвращает: новые координаты и цветовые компоненты.
func (l *Linear) Transform(rnd *rand.Rand, x, y float64) (float64, float64, image.Colors) {
	coef := l.coef[rnd.Intn(l.count)]
	newX := coef.A*x + coef.B*y + coef.C
	newY := coef.D*x + coef.E*y + coef.F
	return newX, newY, image.Colors{R: coef.Red, G: coef.Green, B: coef.Blue}
}
