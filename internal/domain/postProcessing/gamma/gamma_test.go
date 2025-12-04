package gamma

import (
	"fmt"
	flame "hw4/internal/domain/image"
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostGamma_Process_NilImage(t *testing.T) {
	pg := &PostGamma{}
	result := pg.Process(nil, 2.2)
	assert.Nil(t, result)
}

func TestPostGamma_Process_ValidImage(t *testing.T) {
	img, err := flame.NewImage(2, 2)
	require.NoError(t, err)

	img.SetPixel(0, 0, flame.NewPixel(0.5, 0.3, 0.1, 100))
	img.SetPixel(1, 0, flame.NewPixel(1.0, 0.8, 0.6, 200))
	img.SetPixel(0, 1, flame.NewPixel(0.0, 0.0, 0.0, 0)) // черный пиксель
	img.SetPixel(1, 1, flame.NewPixel(0.2, 0.4, 0.8, 50))

	pg := &PostGamma{}
	result := pg.Process(img, 2.2)

	require.NotNil(t, result)
	assert.Equal(t, 2, result.Bounds().Max.X)
	assert.Equal(t, 2, result.Bounds().Max.Y)

	blackPixel := result.RGBAAt(0, 1)
	assert.Equal(t, uint8(0), blackPixel.R)
	assert.Equal(t, uint8(0), blackPixel.G)
	assert.Equal(t, uint8(0), blackPixel.B)
	assert.Equal(t, uint8(255), blackPixel.A)
}

func TestPostGamma_gammaCorrect(t *testing.T) {
	img, err := flame.NewImage(1, 1)
	require.NoError(t, err)

	img.SetPixel(0, 0, flame.NewPixel(1.0, 0.5, 0.0, 100))

	pg := &PostGamma{}
	pg.img = img
	pg.gamma = 2.2
	pg.mx = 100
	pg.result = image.NewRGBA(image.Rect(0, 0, 1, 1))

	pg.gammaCorrect(0, 0)

	pixel := pg.result.RGBAAt(0, 0)

	assert.Greater(t, pixel.R, uint8(0))
	assert.Equal(t, uint8(255), pixel.A)
}

func TestPostGamma_gammaCorrect_ZeroCounter(t *testing.T) {
	img, err := flame.NewImage(1, 1)
	require.NoError(t, err)

	img.SetPixel(0, 0, flame.NewPixel(1.0, 1.0, 1.0, 0))

	pg := &PostGamma{}
	pg.img = img
	pg.gamma = 2.2
	pg.mx = 100
	pg.result = image.NewRGBA(image.Rect(0, 0, 1, 1))

	pg.gammaCorrect(0, 0)

	pixel := pg.result.RGBAAt(0, 0)

	assert.Equal(t, uint8(0), pixel.R)
	assert.Equal(t, uint8(0), pixel.G)
	assert.Equal(t, uint8(0), pixel.B)
	assert.Equal(t, uint8(255), pixel.A)
}

func TestPostGamma_toUint8(t *testing.T) {
	pg := &PostGamma{}

	tests := []struct {
		name     string
		input    float64
		expected uint8
	}{
		{"zero", 0.0, 0},
		{"half", 0.5, 127},
		{"one", 1.0, 255},
		{"negative", -0.5, 0},
		{"above one", 1.5, 255},
		{"small positive", 0.1, 25},
		{"large positive", 10.0, 255},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := pg.toUint8(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestPostGamma_Process_DifferentGammaValues(t *testing.T) {
	img, err := flame.NewImage(1, 1)
	require.NoError(t, err)

	img.SetPixel(0, 0, flame.NewPixel(0.5, 0.5, 0.5, 100))

	pg := &PostGamma{}

	gammas := []float64{1.0, 2.0, 2.2, 0.5}

	for _, gamma := range gammas {
		t.Run(fmt.Sprintf("gamma_%.1f", gamma), func(t *testing.T) {
			result := pg.Process(img, gamma)
			require.NotNil(t, result)

			pixel := result.RGBAAt(0, 0)
			assert.LessOrEqual(t, pixel.R, uint8(255))
			assert.LessOrEqual(t, pixel.G, uint8(255))
			assert.LessOrEqual(t, pixel.B, uint8(255))
			assert.Equal(t, uint8(255), pixel.A)
		})
	}
}

func TestPostGamma_Process_EmptyImage(t *testing.T) {
	img, err := flame.NewImage(3, 3)
	require.NoError(t, err)
	pg := &PostGamma{}
	result := pg.Process(img, 2.2)

	require.NotNil(t, result)

	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			pixel := result.RGBAAt(x, y)
			assert.Equal(t, uint8(0), pixel.R, "x=%d, y=%d", x, y)
			assert.Equal(t, uint8(0), pixel.G, "x=%d, y=%d", x, y)
			assert.Equal(t, uint8(0), pixel.B, "x=%d, y=%d", x, y)
			assert.Equal(t, uint8(255), pixel.A, "x=%d, y=%d", x, y)
		}
	}
}

func TestPostGamma_Process_SinglePixel(t *testing.T) {
	img, err := flame.NewImage(2, 2)
	require.NoError(t, err)

	img.SetPixel(0, 0, flame.NewPixel(0.8, 0.6, 0.4, 10)) // основной пиксель
	img.SetPixel(0, 1, flame.NewPixel(1.0, 1.0, 1.0, 20)) // максимальный счетчик
	img.SetPixel(1, 0, flame.NewPixel(0.2, 0.2, 0.2, 5))  // минимальный
	img.SetPixel(1, 1, flame.NewPixel(0.0, 0.0, 0.0, 0))  // нулевой

	pg := &PostGamma{}
	result := pg.Process(img, 1.0) // Гамма = 1.0 не изменяет значения

	require.NotNil(t, result)
	pixel := result.RGBAAt(0, 0)

	assert.Greater(t, pixel.R, uint8(0))
	assert.Greater(t, pixel.G, uint8(0))
	assert.Greater(t, pixel.B, uint8(0))
	assert.Equal(t, uint8(255), pixel.A)
}
