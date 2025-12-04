package nonlinear

import (
	"math"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Тесты для LinearTransformation
func TestLinearTransformation_Transform(t *testing.T) {
	lt := &LinearTransformation{}

	x, y := 3.5, -2.1
	newX, newY := lt.Transform(x, y)

	assert.Equal(t, x, newX)
	assert.Equal(t, y, newY)
}

func TestLinearTransformation_Name(t *testing.T) {
	lt := &LinearTransformation{}
	assert.Equal(t, "linear", lt.Name())
}

// Тесты для sinusoidalTransformation
func TestSinusoidalTransformation_Transform(t *testing.T) {
	st := &sinusoidalTransformation{}

	x, y := math.Pi/2, math.Pi
	newX, newY := st.Transform(x, y)

	assert.InDelta(t, 1.0, newX, 0.001)
	assert.InDelta(t, 0.0, newY, 0.001)
}

func TestSinusoidalTransformation_Name(t *testing.T) {
	st := &sinusoidalTransformation{}
	assert.Equal(t, "sinusoidal", st.Name())
}

// Тесты для SphericalTransformation
func TestSphericalTransformation_Transform(t *testing.T) {
	st := &SphericalTransformation{}

	x, y := 2.0, 3.0
	newX, newY := st.Transform(x, y)

	r2 := x*x + y*y     // 4 + 9 = 13
	expectedX := x / r2 // 2/13
	expectedY := y / r2 // 3/13

	assert.InDelta(t, expectedX, newX, 0.001)
	assert.InDelta(t, expectedY, newY, 0.001)
}

func TestSphericalTransformation_Transform_Origin(t *testing.T) {
	st := &SphericalTransformation{}

	newX, newY := st.Transform(0, 0)

	assert.Equal(t, 0.0, newX)
	assert.Equal(t, 0.0, newY)
}

func TestSphericalTransformation_Name(t *testing.T) {
	st := &SphericalTransformation{}
	assert.Equal(t, "spherical", st.Name())
}

// Тесты для SwirlTransformation
func TestSwirlTransformation_Transform(t *testing.T) {
	st := &SwirlTransformation{}

	x, y := 1.0, 1.0
	newX, newY := st.Transform(x, y)

	r2 := x*x + y*y // 2
	expectedX := x*math.Sin(r2) - y*math.Cos(r2)
	expectedY := x*math.Cos(r2) + y*math.Sin(r2)

	assert.InDelta(t, expectedX, newX, 0.001)
	assert.InDelta(t, expectedY, newY, 0.001)
}

func TestSwirlTransformation_Name(t *testing.T) {
	st := &SwirlTransformation{}
	assert.Equal(t, "swirl", st.Name())
}

// Тесты для HorseShoeTransformation
func TestHorseShoeTransformation_Transform(t *testing.T) {
	hst := &HorseShoeTransformation{}

	x, y := 3.0, 4.0
	newX, newY := hst.Transform(x, y)

	r := math.Sqrt(x*x + y*y)    // 5
	expectedX := (x*x - y*y) / r // (9-16)/5 = -7/5 = -1.4
	expectedY := (2 * x * y) / r // 24/5 = 4.8

	assert.InDelta(t, expectedX, newX, 0.001)
	assert.InDelta(t, expectedY, newY, 0.001)
}

func TestHorseShoeTransformation_Transform_Origin(t *testing.T) {
	hst := &HorseShoeTransformation{}

	newX, newY := hst.Transform(0, 0)

	assert.Equal(t, 0.0, newX)
	assert.Equal(t, 0.0, newY)
}

func TestHorseShoeTransformation_Name(t *testing.T) {
	hst := &HorseShoeTransformation{}
	assert.Equal(t, "horseshoe", hst.Name())
}

// Тесты для Transformer
func TestNewTransformer(t *testing.T) {
	tr, err := NewTransformer()

	require.NoError(t, err)
	require.NotNil(t, tr)
	assert.Greater(t, len(tr.usage), 0)
	assert.Equal(t, len(tr.usage), len(tr.weight))

	for i, w := range tr.weight {
		assert.Greater(t, w, 0.0)
		if i > 0 {
			assert.Greater(t, w, tr.weight[i-1])
		}
	}
}

func TestNewTransformerConf(t *testing.T) {
	usage := []string{"linear", "sinusoidal"}
	weights := []float64{1.0, 2.0}

	tr, err := NewTransformerConf(usage, weights)

	require.NoError(t, err)
	require.NotNil(t, tr)
	assert.Len(t, tr.usage, 2)
	assert.Len(t, tr.weight, 2)
	assert.Equal(t, 1.0, tr.weight[0])
	assert.Equal(t, 3.0, tr.weight[1])
}

func TestNewTransformerConf_InvalidFunction(t *testing.T) {
	usage := []string{"invalid_function"}
	weights := []float64{1.0}

	tr, err := NewTransformerConf(usage, weights)

	assert.Error(t, err)
	assert.Nil(t, tr)
	assert.Contains(t, err.Error(), "нелинейное преобразование не найдено")
}

func TestNewTransformerConf_NegativeWeight(t *testing.T) {
	usage := []string{"linear"}
	weights := []float64{-1.0}

	tr, err := NewTransformerConf(usage, weights)

	assert.Error(t, err)
	assert.Nil(t, tr)
	assert.Contains(t, err.Error(), "вес не может быть отрицательным")
}

func TestTransformer_Transform(t *testing.T) {
	usage := []string{"linear", "sinusoidal"}
	weights := []float64{1.0, 1.0}

	tr, err := NewTransformerConf(usage, weights)
	require.NoError(t, err)

	rnd := rand.New(rand.NewSource(42))
	x, y := 1.0, 2.0

	newX, newY := tr.Transform(rnd, x, y)

	isLinear := (newX == x && newY == y)
	isSinusoidal := (math.Abs(newX-math.Sin(x)) < 0.001 && math.Abs(newY-math.Sin(y)) < 0.001)

	assert.True(t, isLinear || isSinusoidal, "Result should match one of the transformations")
}

func TestTransformer_Transform_Deterministic(t *testing.T) {
	usage := []string{"linear", "spherical"}
	weights := []float64{1.0, 1.0}

	tr, err := NewTransformerConf(usage, weights)
	require.NoError(t, err)

	rnd1 := rand.New(rand.NewSource(123))
	x1, y1 := tr.Transform(rnd1, 2.0, 3.0)

	rnd2 := rand.New(rand.NewSource(123))
	x2, y2 := tr.Transform(rnd2, 2.0, 3.0)

	assert.Equal(t, x1, x2)
	assert.Equal(t, y1, y2)
}

func TestTransformer_Transform_Distribution(t *testing.T) {
	// Тест распределения вызовов функций
	usage := []string{"linear"}
	weights := []float64{1.0}

	tr, err := NewTransformerConf(usage, weights)
	require.NoError(t, err)

	rnd := rand.New(rand.NewSource(42))

	for i := 0; i < 100; i++ {
		x, y := float64(i), float64(i+1)
		newX, newY := tr.Transform(rnd, x, y)

		assert.Equal(t, x, newX)
		assert.Equal(t, y, newY)
	}
}

func TestTransformer_addNonLinear(t *testing.T) {
	tr := &Transformer{}

	err := tr.addNonLinear("linear")
	require.NoError(t, err)
	assert.Len(t, tr.usage, 1)
	assert.Equal(t, "linear", tr.usage[0].Name())
}

func TestTransformer_addNonLinear_Duplicate(t *testing.T) {
	tr := &Transformer{}

	err := tr.addNonLinear("linear")
	require.NoError(t, err)

	err = tr.addNonLinear("linear")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "уже добавлено")
}

func TestTransformer_addNonLinear_NotFound(t *testing.T) {
	tr := &Transformer{}

	err := tr.addNonLinear("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "не найдено")
}

func TestTransformer_Transform_ErrorCases(t *testing.T) {
	tr := &Transformer{
		usage:  []nonLinear{&LinearTransformation{}},
		weight: []float64{1.0},
	}
	rnd := rand.New(rand.NewSource(42))

	x, y := tr.Transform(rnd, 1.0, 2.0)
	assert.Equal(t, 1.0, x)
	assert.Equal(t, 2.0, y)
}

func TestTransformer_Transform_EdgeWeights(t *testing.T) {
	tr, err := NewTransformer()
	require.NoError(t, err)

	rnd := rand.New(rand.NewSource(1)) // Фиксированный seed для воспроизводимости

	for i := 0; i < 100; i++ {
		x, y := tr.Transform(rnd, float64(i), float64(-i))
		assert.False(t, math.IsNaN(x))
		assert.False(t, math.IsNaN(y))
		assert.False(t, math.IsInf(x, 0))
		assert.False(t, math.IsInf(y, 0))
	}
}

func TestRegisteredTransformations(t *testing.T) {
	expectedNames := []string{"linear", "sinusoidal", "spherical", "swirl", "horseshoe"}

	tr, err := NewTransformer()
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(tr.usage), len(expectedNames))

	for _, expectedName := range expectedNames {
		found := false
		for _, usage := range tr.usage {
			if usage.Name() == expectedName {
				found = true
				break
			}
		}
		assert.True(t, found, "Transformation %s not found", expectedName)
	}
}
