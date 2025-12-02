package linear

import (
	"hw4/internal/domain/image"
	"math/rand"
)

type Coefficient struct {
	A, B, C, D, E, F float64
	Red, Green, Blue float64
}

type Linear struct {
	count int
	coef  []Coefficient
}

func NewLinear(count int, seed int64) *Linear {
	linear := &Linear{}
	linear.count = count
	for i := range count {
		linear.coef = append(linear.coef, linear.generateCoef(seed+int64(i)))
	}
	return linear
}

func NewLinearWithCoef(coef []Coefficient) *Linear {
	return &Linear{
		count: len(coef),
		coef:  coef,
	}
}

const maxIteration = 100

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

func (l *Linear) Transform(rnd *rand.Rand, x, y float64) (float64, float64, image.Colors) {
	coef := l.coef[rnd.Intn(l.count)]
	newX := coef.A*x + coef.B*y + coef.C
	newY := coef.D*x + coef.E*y + coef.F
	return newX, newY, image.Colors{R: coef.Red, G: coef.Green, B: coef.Blue}
}
