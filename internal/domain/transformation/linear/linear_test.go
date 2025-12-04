package linear

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLinear(t *testing.T) {
	tests := []struct {
		name  string
		count int
		seed  int64
	}{
		{"single coefficient", 1, 42},
		{"multiple coefficients", 5, 123},
		{"many coefficients", 10, 999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			linear := NewLinear(tt.count, tt.seed)
			require.NotNil(t, linear)
			assert.Equal(t, tt.count, linear.count)
			assert.Len(t, linear.coef, tt.count)
		})
	}
}

func TestNewLinearWithCoef(t *testing.T) {
	coeffs := []Coefficient{
		{A: 0.5, B: 0.0, C: 0.1, D: 0.0, E: 0.5, F: 0.1, Red: 1.0, Green: 0.0, Blue: 0.0},
		{A: -0.5, B: 0.0, C: -0.1, D: 0.0, E: -0.5, F: -0.1, Red: 0.0, Green: 1.0, Blue: 0.0},
	}

	linear := NewLinearWithCoef(coeffs)
	require.NotNil(t, linear)
	assert.Equal(t, len(coeffs), linear.count)
	assert.Len(t, linear.coef, 2)
	assert.Equal(t, coeffs[0].A, linear.coef[0].A)
	assert.Equal(t, coeffs[1].E, linear.coef[1].E)
}

func TestLinear_Transform(t *testing.T) {
	coeffs := []Coefficient{
		{A: 1.0, B: 0.0, C: 0.0, D: 0.0, E: 1.0, F: 0.0, Red: 1.0, Green: 0.0, Blue: 0.0},
	}
	linear := NewLinearWithCoef(coeffs)
	rnd := rand.New(rand.NewSource(42))

	x, y, color := linear.Transform(rnd, 1.0, 2.0)

	assert.Equal(t, 1.0, x)
	assert.Equal(t, 2.0, y)
	assert.Equal(t, 1.0, color.R)
	assert.Equal(t, 0.0, color.G)
	assert.Equal(t, 0.0, color.B)
}

func TestCoefficient_Structure(t *testing.T) {
	coef := Coefficient{
		A:     0.1,
		B:     0.2,
		C:     0.3,
		D:     0.4,
		E:     0.5,
		F:     0.6,
		Red:   0.7,
		Green: 0.8,
		Blue:  0.9,
	}

	assert.Equal(t, 0.1, coef.A)
	assert.Equal(t, 0.2, coef.B)
	assert.Equal(t, 0.3, coef.C)
	assert.Equal(t, 0.4, coef.D)
	assert.Equal(t, 0.5, coef.E)
	assert.Equal(t, 0.6, coef.F)
	assert.Equal(t, 0.7, coef.Red)
	assert.Equal(t, 0.8, coef.Green)
	assert.Equal(t, 0.9, coef.Blue)
}

func TestLinear_generateCoef(t *testing.T) {
	linear := &Linear{}

	tests := []struct {
		name string
		seed int64
	}{
		{"seed 42", 42},
		{"seed 123", 123},
		{"seed 999", 999},
		{"seed 0", 0},
		{"negative seed", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			coef := linear.generateCoef(tt.seed)

			assert.GreaterOrEqual(t, coef.A, -1.0)
			assert.LessOrEqual(t, coef.A, 1.0)
			assert.GreaterOrEqual(t, coef.B, -1.0)
			assert.LessOrEqual(t, coef.B, 1.0)
			assert.GreaterOrEqual(t, coef.C, -1.0)
			assert.LessOrEqual(t, coef.C, 1.0)
			assert.GreaterOrEqual(t, coef.D, -1.0)
			assert.LessOrEqual(t, coef.D, 1.0)
			assert.GreaterOrEqual(t, coef.E, -1.0)
			assert.LessOrEqual(t, coef.E, 1.0)
			assert.GreaterOrEqual(t, coef.F, -1.0)
			assert.LessOrEqual(t, coef.F, 1.0)

			assert.GreaterOrEqual(t, coef.Red, 0.0)
			assert.LessOrEqual(t, coef.Red, 1.0)
			assert.GreaterOrEqual(t, coef.Green, 0.0)
			assert.LessOrEqual(t, coef.Green, 1.0)
			assert.GreaterOrEqual(t, coef.Blue, 0.0)
			assert.LessOrEqual(t, coef.Blue, 1.0)
		})
	}
}

func TestLinear_generateCoef_Determinism(t *testing.T) {
	linear := &Linear{}
	seed := int64(42)
	coef1 := linear.generateCoef(seed)
	coef2 := linear.generateCoef(seed)

	assert.Equal(t, coef1.A, coef2.A)
	assert.Equal(t, coef1.B, coef2.B)
	assert.Equal(t, coef1.C, coef2.C)
	assert.Equal(t, coef1.D, coef2.D)
	assert.Equal(t, coef1.E, coef2.E)
	assert.Equal(t, coef1.F, coef2.F)
	assert.Equal(t, coef1.Red, coef2.Red)
	assert.Equal(t, coef1.Green, coef2.Green)
	assert.Equal(t, coef1.Blue, coef2.Blue)
}

func TestLinear_generateCoef_Validity(t *testing.T) {
	linear := &Linear{}

	for i := 0; i < 100; i++ {
		coef := linear.generateCoef(int64(i))

		cond1 := coef.A*coef.A+coef.D*coef.D < 1
		cond2 := coef.B*coef.B+coef.C*coef.C < 1
		cond3 := coef.A*coef.A+coef.B*coef.B+coef.C*coef.C+coef.D*coef.D < 1+(coef.A*coef.E-coef.B*coef.D)

		if !(coef.A == 0.5 && coef.B == 0 && coef.C == 0 && coef.D == 0 && coef.E == 0.5 && coef.F == 0.5) {
			assert.True(t, cond1, "Condition 1 failed for seed %d: A²+D² >= 1", i)
			assert.True(t, cond2, "Condition 2 failed for seed %d: B²+C² >= 1", i)
			assert.True(t, cond3, "Condition 3 failed for seed %d", i)
		}
	}
}
