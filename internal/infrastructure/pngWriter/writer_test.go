package pngWriter

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPNGWriter_WriteImage_ValidImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))

	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			r := uint8((x * 255) / 10)
			g := uint8((y * 255) / 10)
			b := uint8(128)
			img.Set(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "test_output.png")

	writer := &PNGWriter{}
	err := writer.WriteImage(outputPath, img)

	assert.NoError(t, err)

	_, err = os.Stat(outputPath)
	assert.NoError(t, err)
}

func TestPNGWriter_WriteImage_SmallImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "small_test.png")

	writer := &PNGWriter{}
	err := writer.WriteImage(outputPath, img)

	assert.NoError(t, err)

	info, err := os.Stat(outputPath)
	require.NoError(t, err)
	assert.Greater(t, info.Size(), int64(0))
}

func TestPNGWriter_WriteImage_NilImage(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "nil_test.png")

	writer := &PNGWriter{}
	err := writer.WriteImage(outputPath, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nil")
}

func TestPNGWriter_WriteImage_InvalidPath(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))

	writer := &PNGWriter{}
	err := writer.WriteImage("invalid.txt", img) // Неправильное расширение

	assert.Error(t, err)
	assert.Contains(t, err.Error(), ".png")
}

func TestPNGWriter_WriteImage_EmptyPath(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))

	writer := &PNGWriter{}
	err := writer.WriteImage("", img)

	assert.Error(t, err)
}

func TestPNGWriter_WriteImage_DirectoryPath(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))

	tmpDir := t.TempDir()

	writer := &PNGWriter{}
	err := writer.WriteImage(tmpDir, img) // Передаем директорию вместо файла

	assert.Error(t, err)
}

func TestPNGWriter_WriteImage_CreateDirectories(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for i := 0; i < 5; i++ {
		for j := 0; j < 5; j++ {
			img.Set(i, j, color.RGBA{R: uint8(i * 50), G: uint8(j * 50), B: 100, A: 255})
		}
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "nested", "dir", "test.png")

	writer := &PNGWriter{}
	err := writer.WriteImage(outputPath, img)

	assert.NoError(t, err)

	_, err = os.Stat(outputPath)
	assert.NoError(t, err)
}

func TestPNGWriter_WriteImage_OverwriteExisting(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 5, 5))

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "overwrite_test.png")

	writer := &PNGWriter{}

	err := writer.WriteImage(outputPath, img)
	assert.NoError(t, err)

	err = writer.WriteImage(outputPath, img)
	assert.NoError(t, err)
}
