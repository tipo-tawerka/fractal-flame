package generate

import (
	"hw4/internal/domain/image"
	"hw4/internal/domain/transformation/linear"
	"hw4/internal/domain/transformation/nonlinear"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGenerator_Success(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(2, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	gen, err := NewGenerator(100, 100, 2, 1, *lin, *nl, logger)

	assert.NoError(t, err)
	assert.NotNil(t, gen)
	assert.Equal(t, 100, gen.width)
	assert.Equal(t, 100, gen.height)
	assert.Equal(t, 2, gen.threads)
	assert.Equal(t, 1, gen.symmetry)
}

func TestNewGenerator_InvalidParameters(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(2, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	tests := []struct {
		name     string
		width    int
		height   int
		threads  int
		symmetry int
		wantErr  string
	}{
		{
			name:     "negative width",
			width:    -1,
			height:   100,
			threads:  1,
			symmetry: 1,
			wantErr:  "ширина и высота должны быть положительными",
		},
		{
			name:     "zero width",
			width:    0,
			height:   100,
			threads:  1,
			symmetry: 1,
			wantErr:  "ширина и высота должны быть положительными",
		},
		{
			name:     "negative height",
			width:    100,
			height:   -1,
			threads:  1,
			symmetry: 1,
			wantErr:  "ширина и высота должны быть положительными",
		},
		{
			name:     "zero height",
			width:    100,
			height:   0,
			threads:  1,
			symmetry: 1,
			wantErr:  "ширина и высота должны быть положительными",
		},
		{
			name:     "negative threads",
			width:    100,
			height:   100,
			threads:  -1,
			symmetry: 1,
			wantErr:  "количество потоков должно быть положительным",
		},
		{
			name:     "zero threads",
			width:    100,
			height:   100,
			threads:  0,
			symmetry: 1,
			wantErr:  "количество потоков должно быть положительным",
		},
		{
			name:     "negative symmetry",
			width:    100,
			height:   100,
			threads:  1,
			symmetry: -1,
			wantErr:  "коэффициент симметрии должен быть положительным",
		},
		{
			name:     "zero symmetry",
			width:    100,
			height:   100,
			threads:  1,
			symmetry: 0,
			wantErr:  "коэффициент симметрии должен быть положительным",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen, err := NewGenerator(tt.width, tt.height, tt.threads, tt.symmetry, *lin, *nl, logger)

			assert.Error(t, err)
			assert.Nil(t, gen)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestGenerator_Generate_Success(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(2, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	gen, err := NewGenerator(50, 50, 1, 1, *lin, *nl, logger)
	require.NoError(t, err)

	img, err := gen.Generate(500, 123)

	assert.NoError(t, err)
	assert.NotNil(t, img)
	assert.Equal(t, 50, img.Width())
	assert.Equal(t, 50, img.Height())
}

func TestGenerator_Generate_MultiThreaded(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(3, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	gen, err := NewGenerator(100, 100, 4, 1, *lin, *nl, logger)
	require.NoError(t, err)

	img, err := gen.Generate(1000, 456)

	assert.NoError(t, err)
	assert.NotNil(t, img)
	assert.Equal(t, 100, img.Width())
	assert.Equal(t, 100, img.Height())
}

func TestGenerator_Generate_WithSymmetry(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(2, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	gen, err := NewGenerator(60, 60, 1, 6, *lin, *nl, logger)
	require.NoError(t, err)

	img, err := gen.Generate(800, 789)

	assert.NoError(t, err)
	assert.NotNil(t, img)
	assert.Equal(t, 60, img.Width())
	assert.Equal(t, 60, img.Height())
}

func TestGenerator_Generate_EdgeCaseIterations(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(2, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	gen, err := NewGenerator(50, 50, 1, 1, *lin, *nl, logger)
	require.NoError(t, err)

	tests := []struct {
		name       string
		iterations int
	}{
		{
			name:       "zero iterations",
			iterations: 0,
		},
		{
			name:       "small iterations",
			iterations: 1,
		},
		{
			name:       "medium iterations",
			iterations: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := gen.Generate(tt.iterations, 123)
			assert.NoError(t, err)
			assert.NotNil(t, img)
			assert.Equal(t, 50, img.Width())
			assert.Equal(t, 50, img.Height())
		})
	}
}

func TestGenerator_drawSymmetryPoints(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(2, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	gen, err := NewGenerator(100, 100, 1, 4, *lin, *nl, logger)
	require.NoError(t, err)

	img, err := image.NewImage(100, 100)
	require.NoError(t, err)

	colors := image.Colors{R: 1.0, G: 0.5, B: 0.3}

	err = gen.drawSymmetryPoints(img, 0.5, 0.3, colors)

	assert.NoError(t, err)
	maxCount := img.MaxCount()
	assert.Greater(t, maxCount, uint64(0))
}

func TestGenerator_getBorders(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(2, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	gen, err := NewGenerator(100, 100, 1, 1, *lin, *nl, logger)
	require.NoError(t, err)

	tests := []struct {
		name   string
		width  int
		height int
	}{
		{"square", 100, 100},
		{"wide", 200, 100},
		{"tall", 100, 200},
		{"small", 50, 50},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			xBorder, yBorder := gen.getBorders(tt.width, tt.height)

			assert.Greater(t, xBorder, 0.0)
			assert.Greater(t, yBorder, 0.0)

			if tt.width == tt.height {
				assert.Equal(t, xBorder, yBorder)
			}
		})
	}
}

func TestGenerator_fromCordToPixel(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(2, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	gen, err := NewGenerator(100, 100, 1, 1, *lin, *nl, logger)
	require.NoError(t, err)

	tests := []struct {
		name                 string
		x, y                 float64
		xBorder, yBorder     float64
		expectedX, expectedY int
		shouldBeInBounds     bool
	}{
		{
			name:             "center point",
			x:                0.0,
			y:                0.0,
			xBorder:          2.0,
			yBorder:          2.0,
			expectedX:        50,
			expectedY:        50,
			shouldBeInBounds: true,
		},
		{
			name:             "math top left corner",
			x:                -2.0,
			y:                2.0,
			xBorder:          2.0,
			yBorder:          2.0,
			expectedX:        0,
			expectedY:        99,
			shouldBeInBounds: true,
		},
		{
			name:             "math bottom right corner",
			x:                2.0,
			y:                -2.0,
			xBorder:          2.0,
			yBorder:          2.0,
			expectedX:        99,
			expectedY:        0,
			shouldBeInBounds: true,
		},
		{
			name:             "out of bounds positive",
			x:                5.0,
			y:                5.0,
			xBorder:          2.0,
			yBorder:          2.0,
			expectedX:        -1, // will be out of bounds
			expectedY:        -1, // will be out of bounds
			shouldBeInBounds: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pixelX, pixelY := gen.fromCordToPixel(tt.x, tt.y, tt.xBorder, tt.yBorder)

			if tt.shouldBeInBounds {
				assert.Equal(t, tt.expectedX, pixelX)
				assert.Equal(t, tt.expectedY, pixelY)
				assert.GreaterOrEqual(t, pixelX, 0)
				assert.Less(t, pixelX, gen.width)
				assert.GreaterOrEqual(t, pixelY, 0)
				assert.Less(t, pixelY, gen.height)
			}
		})
	}
}

func TestGenerator_multiThreadedGenerate_Direct(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(3, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	gen, err := NewGenerator(100, 100, 4, 1, *lin, *nl, logger)
	require.NoError(t, err)

	img, err := gen.multiThreadedGenerate(1000, 123)

	assert.NoError(t, err)
	assert.NotNil(t, img)
	assert.Equal(t, 100, img.Width())
	assert.Equal(t, 100, img.Height())
}

func TestGenerator_multiThreadedGenerate_InvalidIterations(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(2, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	gen, err := NewGenerator(50, 50, 2, 1, *lin, *nl, logger)
	require.NoError(t, err)

	// Тест с недопустимыми итерациями (< 1)
	img, err := gen.multiThreadedGenerate(0, 123)

	assert.Error(t, err)
	assert.Nil(t, img)
	assert.Contains(t, err.Error(), "количество итераций должно быть положительным")
}

func TestGenerator_multiThreadedGenerate_SmallIterations(t *testing.T) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(2, 42)
	nl, err := nonlinear.NewTransformer()
	require.NoError(t, err)

	gen, err := NewGenerator(50, 50, 8, 1, *lin, *nl, logger) // много потоков, мало итераций
	require.NoError(t, err)

	// Тест с малым количеством итераций (меньше количества потоков)
	img, err := gen.multiThreadedGenerate(3, 123)

	assert.NoError(t, err)
	assert.NotNil(t, img)
	assert.Equal(t, 50, img.Width())
	assert.Equal(t, 50, img.Height())
}
