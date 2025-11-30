package linear

import "math/rand"

type Coefficient struct {
	A, B, C, D, E, F float64
}

type Linear struct {
	count int
	coef  []Coefficient
	rand  *rand.Rand
}

func NewLinear(count int, seed int64) *Linear {
	var coef []Coefficient
	linear := &Linear{}
	linear.rand = rand.New(rand.NewSource(seed))
	linear.count = count
	for range count {
		coef = append(coef, linear.generateCoef())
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

func (l *Linear) generateCoef() Coefficient {
	coef := Coefficient{}
	defaultCoef := Coefficient{0.5, 0, 0, 0, 0.5, 0.5}
	for range maxIteration {
		coef.A = l.rand.Float64()*2 - 1
		coef.B = l.rand.Float64()*2 - 1
		coef.C = l.rand.Float64()*2 - 1
		coef.D = l.rand.Float64()*2 - 1
		coef.E = l.rand.Float64()*2 - 1
		coef.F = l.rand.Float64()*2 - 1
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

func (l *Linear) Transform(x, y float64) (float64, float64) {
	coef := l.coef[l.rand.Intn(l.count)]
	newX := coef.A*x + coef.B*y + coef.E
	newY := coef.C*x + coef.D*y + coef.F
	return newX, newY
}
