package image

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestColors_Structure(t *testing.T) {
	colors := Colors{R: 0.5, G: 0.3, B: 0.8}

	assert.Equal(t, 0.5, colors.R)
	assert.Equal(t, 0.3, colors.G)
	assert.Equal(t, 0.8, colors.B)
}

func TestNewPixel(t *testing.T) {
	pixel := NewPixel(0.1, 0.2, 0.3, 42)

	assert.Equal(t, 0.1, pixel.R)
	assert.Equal(t, 0.2, pixel.G)
	assert.Equal(t, 0.3, pixel.B)
	assert.Equal(t, uint64(42), pixel.Counter)
}

func TestPixel_Structure(t *testing.T) {
	pixel := Pixel{
		Colors:  Colors{R: 0.4, G: 0.5, B: 0.6},
		Counter: 100,
	}

	assert.Equal(t, 0.4, pixel.R)
	assert.Equal(t, 0.5, pixel.G)
	assert.Equal(t, 0.6, pixel.B)
	assert.Equal(t, uint64(100), pixel.Counter)
}

func TestNewImage(t *testing.T) {
	tests := []struct {
		name    string
		width   int
		height  int
		wantErr bool
	}{
		{"valid dimensions", 10, 20, false},
		{"square image", 100, 100, false},
		{"zero width", 0, 10, true},
		{"zero height", 10, 0, true},
		{"negative width", -5, 10, true},
		{"negative height", 10, -5, true},
		{"both negative", -5, -10, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := NewImage(tt.width, tt.height)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, img)
			} else {
				require.NoError(t, err)
				require.NotNil(t, img)
				assert.Equal(t, tt.width, img.Width())
				assert.Equal(t, tt.height, img.Height())
				assert.Len(t, img.Pixels, tt.height)
				for _, row := range img.Pixels {
					assert.Len(t, row, tt.width)
				}
			}
		})
	}
}

func TestImage_SetAndGetPixel(t *testing.T) {
	img, err := NewImage(10, 10)
	require.NoError(t, err)

	pixel := NewPixel(0.7, 0.8, 0.9, 123)

	img.SetPixel(5, 7, pixel)

	retrieved := img.GetPixel(5, 7)

	assert.Equal(t, pixel.R, retrieved.R)
	assert.Equal(t, pixel.G, retrieved.G)
	assert.Equal(t, pixel.B, retrieved.B)
	assert.Equal(t, pixel.Counter, retrieved.Counter)
}

func TestImage_SetPixel_OutOfBounds(t *testing.T) {
	img, err := NewImage(5, 5)
	require.NoError(t, err)

	pixel := NewPixel(1.0, 1.0, 1.0, 1)

	tests := []struct {
		name string
		x, y int
	}{
		{"negative x", -1, 2},
		{"negative y", 2, -1},
		{"x too large", 5, 2},
		{"y too large", 2, 5},
		{"both out of bounds", 10, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Panics(t, func() {
				img.SetPixel(tt.x, tt.y, pixel)
			})
		})
	}
}

func TestImage_GetPixel_OutOfBounds(t *testing.T) {
	img, err := NewImage(5, 5)
	require.NoError(t, err)

	tests := []struct {
		name string
		x, y int
	}{
		{"negative x", -1, 2},
		{"negative y", 2, -1},
		{"x too large", 5, 2},
		{"y too large", 2, 5},
		{"both out of bounds", 10, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Panics(t, func() {
				img.GetPixel(tt.x, tt.y)
			})
		})
	}
}

func TestImage_Dimensions(t *testing.T) {
	img, err := NewImage(15, 25)
	require.NoError(t, err)

	assert.Equal(t, 15, img.Width())
	assert.Equal(t, 25, img.Height())
}

func TestImage_Merge(t *testing.T) {
	img1, err := NewImage(3, 3)
	require.NoError(t, err)

	img2, err := NewImage(3, 3)
	require.NoError(t, err)

	pixel1 := NewPixel(0.1, 0.2, 0.3, 10)
	img1.SetPixel(1, 1, pixel1)

	pixel2 := NewPixel(0.4, 0.5, 0.6, 20)
	img2.SetPixel(1, 1, pixel2)

	err = img1.Merge(img2)
	require.NoError(t, err)

	merged := img1.GetPixel(1, 1)
	assert.InDelta(t, 0.5, merged.R, 0.0001)    // 0.1 + 0.4
	assert.InDelta(t, 0.7, merged.G, 0.0001)    // 0.2 + 0.5
	assert.InDelta(t, 0.9, merged.B, 0.0001)    // 0.3 + 0.6
	assert.Equal(t, uint64(30), merged.Counter) // 10 + 20
}

func TestImage_Merge_DifferentSizes(t *testing.T) {
	img1, err := NewImage(3, 3)
	require.NoError(t, err)

	img2, err := NewImage(5, 5)
	require.NoError(t, err)

	err = img1.Merge(img2)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "одинаковые размеры")
}

func TestImage_Merge_DifferentWidth(t *testing.T) {
	img1, err := NewImage(3, 5)
	require.NoError(t, err)

	img2, err := NewImage(4, 5)
	require.NoError(t, err)

	err = img1.Merge(img2)
	assert.Error(t, err)
}

func TestImage_Merge_DifferentHeight(t *testing.T) {
	img1, err := NewImage(5, 3)
	require.NoError(t, err)

	img2, err := NewImage(5, 4)
	require.NoError(t, err)

	err = img1.Merge(img2)
	assert.Error(t, err)
}

func TestImage_MaxCount(t *testing.T) {
	img, err := NewImage(3, 3)
	require.NoError(t, err)

	assert.Equal(t, uint64(0), img.MaxCount())

	img.SetPixel(0, 0, NewPixel(1.0, 1.0, 1.0, 10))
	img.SetPixel(1, 1, NewPixel(1.0, 1.0, 1.0, 50))
	img.SetPixel(2, 2, NewPixel(1.0, 1.0, 1.0, 25))

	assert.Equal(t, uint64(50), img.MaxCount())
}

func TestImage_MaxCount_EmptyImage(t *testing.T) {
	img, err := NewImage(5, 5)
	require.NoError(t, err)

	assert.Equal(t, uint64(0), img.MaxCount())
}

func TestImage_MaxCount_SinglePixel(t *testing.T) {
	img, err := NewImage(1, 1)
	require.NoError(t, err)

	pixel := NewPixel(0.5, 0.5, 0.5, 100)
	img.SetPixel(0, 0, pixel)

	assert.Equal(t, uint64(100), img.MaxCount())
}

func TestImage_PixelModification(t *testing.T) {
	img, err := NewImage(2, 2)
	require.NoError(t, err)

	initial := NewPixel(0.1, 0.2, 0.3, 5)
	img.SetPixel(0, 0, initial)

	current := img.GetPixel(0, 0)
	current.R += 0.1
	current.G += 0.2
	current.B += 0.3
	current.Counter += 10

	img.SetPixel(0, 0, current)

	modified := img.GetPixel(0, 0)
	assert.Equal(t, 0.2, modified.R)
	assert.Equal(t, 0.4, modified.G)
	assert.Equal(t, 0.6, modified.B)
	assert.Equal(t, uint64(15), modified.Counter)
}
