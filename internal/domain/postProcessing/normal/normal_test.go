package normal

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	flame "hw4/internal/domain/image"
)

func TestPostNormal_Process_NilImage(t *testing.T) {
	pn := &PostNormal{}
	result := pn.Process(nil)
	assert.Nil(t, result)
}

func TestPostNormal_Process_ValidImage(t *testing.T) {
	img, err := flame.NewImage(2, 2)
	require.NoError(t, err)

	img.SetPixel(0, 0, flame.NewPixel(0.5, 0.3, 0.1, 100))
	img.SetPixel(1, 0, flame.NewPixel(1.0, 0.8, 0.6, 200))
	img.SetPixel(0, 1, flame.NewPixel(0.0, 0.0, 0.0, 0)) // черный пиксель
	img.SetPixel(1, 1, flame.NewPixel(0.2, 0.4, 0.8, 50))

	pn := &PostNormal{}
	result := pn.Process(img)

	require.NotNil(t, result)
	assert.Equal(t, 2, result.Bounds().Max.X)
	assert.Equal(t, 2, result.Bounds().Max.Y)

	blackPixel := result.RGBAAt(0, 1)
	assert.Equal(t, uint8(0), blackPixel.R)
	assert.Equal(t, uint8(0), blackPixel.G)
	assert.Equal(t, uint8(0), blackPixel.B)
	assert.Equal(t, uint8(255), blackPixel.A)
}

func TestPostNormal_normalize(t *testing.T) {
	img, err := flame.NewImage(1, 1)
	require.NoError(t, err)

	img.SetPixel(0, 0, flame.NewPixel(1.0, 0.5, 0.0, 100))

	pn := &PostNormal{}
	pn.img = img
	pn.mx = 100
	pn.result = image.NewRGBA(image.Rect(0, 0, 1, 1))

	pn.normalize(0, 0)

	pixel := pn.result.RGBAAt(0, 0)

	assert.Greater(t, pixel.R, uint8(0))
	assert.Equal(t, uint8(255), pixel.A)
}

func TestPostNormal_normalize_ZeroCounter(t *testing.T) {
	img, err := flame.NewImage(1, 1)
	require.NoError(t, err)

	img.SetPixel(0, 0, flame.NewPixel(1.0, 1.0, 1.0, 0))

	pn := &PostNormal{}
	pn.img = img
	pn.mx = 100
	pn.result = image.NewRGBA(image.Rect(0, 0, 1, 1))

	pn.normalize(0, 0)

	pixel := pn.result.RGBAAt(0, 0)

	assert.Equal(t, uint8(0), pixel.R)
	assert.Equal(t, uint8(0), pixel.G)
	assert.Equal(t, uint8(0), pixel.B)
	assert.Equal(t, uint8(255), pixel.A)
}

func TestPostNormal_toUint8(t *testing.T) {
	pn := &PostNormal{}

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
			result := pn.toUint8(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestPostNormal_Process_LinearScaling(t *testing.T) {
	img, err := flame.NewImage(3, 1)
	require.NoError(t, err)
	img.SetPixel(0, 0, flame.NewPixel(25.0, 25.0, 25.0, 25))     // 25% от максимума
	img.SetPixel(1, 0, flame.NewPixel(50.0, 50.0, 50.0, 50))     // 50% от максимума
	img.SetPixel(2, 0, flame.NewPixel(100.0, 100.0, 100.0, 100)) // 100% от максимума

	pn := &PostNormal{}
	result := pn.Process(img)

	require.NotNil(t, result)

	pixel1 := result.RGBAAt(0, 0)
	pixel2 := result.RGBAAt(1, 0)
	pixel3 := result.RGBAAt(2, 0)

	assert.Less(t, pixel1.R, pixel2.R)
	assert.Less(t, pixel2.R, pixel3.R)
	assert.Equal(t, uint8(255), pixel3.R) // максимальный счетчик -> максимальная интенсивность
}

func TestPostNormal_Process_EmptyImage(t *testing.T) {
	img, err := flame.NewImage(3, 3)
	require.NoError(t, err)

	pn := &PostNormal{}
	result := pn.Process(img)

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

func TestPostNormal_Process_SinglePixel(t *testing.T) {
	img, err := flame.NewImage(1, 1)
	require.NoError(t, err)

	img.SetPixel(0, 0, flame.NewPixel(0.8, 0.6, 0.4, 1))

	pn := &PostNormal{}
	result := pn.Process(img)

	require.NotNil(t, result)
	pixel := result.RGBAAt(0, 0)

	assert.Equal(t, uint8(204), pixel.R) // 0.8 * 255 ≈ 204
	assert.Equal(t, uint8(153), pixel.G) // 0.6 * 255 ≈ 153
	assert.Equal(t, uint8(102), pixel.B) // 0.4 * 255 ≈ 102
	assert.Equal(t, uint8(255), pixel.A)
}

func TestPostNormal_Process_ColorPreservation(t *testing.T) {
	img, err := flame.NewImage(3, 1)
	require.NoError(t, err)

	img.SetPixel(0, 0, flame.NewPixel(100.0, 0.0, 0.0, 100)) // красный
	img.SetPixel(1, 0, flame.NewPixel(0.0, 100.0, 0.0, 100)) // зеленый
	img.SetPixel(2, 0, flame.NewPixel(0.0, 0.0, 100.0, 100)) // синий

	pn := &PostNormal{}
	result := pn.Process(img)

	require.NotNil(t, result)

	redPixel := result.RGBAAt(0, 0)
	greenPixel := result.RGBAAt(1, 0)
	bluePixel := result.RGBAAt(2, 0)

	assert.Equal(t, uint8(255), redPixel.R)
	assert.Equal(t, uint8(0), redPixel.G)
	assert.Equal(t, uint8(0), redPixel.B)

	assert.Equal(t, uint8(0), greenPixel.R)
	assert.Equal(t, uint8(255), greenPixel.G)
	assert.Equal(t, uint8(0), greenPixel.B)

	assert.Equal(t, uint8(0), bluePixel.R)
	assert.Equal(t, uint8(0), bluePixel.G)
	assert.Equal(t, uint8(255), bluePixel.B)
}
