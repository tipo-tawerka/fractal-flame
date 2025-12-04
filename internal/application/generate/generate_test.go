package generate

import (
	"errors"
	"image"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"hw4/internal/domain/dto"
)

// MockImageWriter мок для интерфейса IO.ImageWriter
type MockImageWriter struct {
	mock.Mock
}

func (m *MockImageWriter) WriteImage(path string, img *image.RGBA) error {
	args := m.Called(path, img)
	return args.Error(0)
}

// Helper функции для создания указателей
func intPtr(i int) *int             { return &i }
func int64Ptr(i int64) *int64       { return &i }
func stringPtr(s string) *string    { return &s }
func float64Ptr(f float64) *float64 { return &f }
func boolPtr(b bool) *bool          { return &b }

// createTestConfig создает тестовую конфигурацию
func createTestConfig() dto.Config {
	return dto.Config{
		Size: &dto.Size{
			Width:  intPtr(100),
			Height: intPtr(100),
		},
		Iterations: intPtr(1000),
		Output:     stringPtr("test.png"),
		Threads:    intPtr(2),
		Seed:       int64Ptr(42),
		Gamma:      float64Ptr(2.2),
		IsGamma:    boolPtr(true),
		Symmetric:  intPtr(1),
		Functions: []dto.Function{
			{
				Name:   stringPtr("linear"),
				Weight: float64Ptr(1.0),
			},
		},
		Affine: []dto.AffineParams{
			{
				A: float64Ptr(0.5),
				B: float64Ptr(0.0),
				C: float64Ptr(0.0),
				D: float64Ptr(0.0),
				E: float64Ptr(0.5),
				F: float64Ptr(0.0),
			},
		},
	}
}

func TestNewGenerator(t *testing.T) {
	mockWriter := new(MockImageWriter)
	config := createTestConfig()
	logger := zerolog.Nop()

	generator := NewGenerator(config, mockWriter, logger)

	assert.NotNil(t, generator)
}

func TestGenerator_Generate_Success(t *testing.T) {
	mockWriter := new(MockImageWriter)
	config := createTestConfig()
	logger := zerolog.Nop()

	mockWriter.On("WriteImage", "test.png", mock.AnythingOfType("*image.RGBA")).Return(nil)

	generator := NewGenerator(config, mockWriter, logger)

	// Используем простые параметры
	functions := "linear:1.0"
	affine := "0.5,0,0,0,0.5,0"

	err := generator.Generate(functions, affine)

	assert.NoError(t, err)
	mockWriter.AssertExpectations(t)
}

func TestGenerator_Generate_WriteImageError(t *testing.T) {
	mockWriter := new(MockImageWriter)
	config := createTestConfig()
	logger := zerolog.Nop()

	mockWriter.On("WriteImage", "test.png", mock.AnythingOfType("*image.RGBA")).Return(errors.New("write error"))

	generator := NewGenerator(config, mockWriter, logger)

	functions := "linear:1.0"
	affine := "0.5,0,0,0,0.5,0"

	err := generator.Generate(functions, affine)

	assert.Error(t, err)
	if err == nil {
		t.Fatal("expected an error but got nil")
	}
	assert.Contains(t, err.Error(), "write error")
	mockWriter.AssertExpectations(t)
}

func TestGenerator_Generate_InvalidFunctionString(t *testing.T) {
	mockWriter := new(MockImageWriter)
	config := createTestConfig()
	logger := zerolog.Nop()

	generator := NewGenerator(config, mockWriter, logger)

	functions := "invalid_format"
	affine := "0.5,0,0,0,0.5,0"

	err := generator.Generate(functions, affine)

	assert.Error(t, err)
	mockWriter.AssertNotCalled(t, "WriteImage")
}

func TestGenerator_Generate_InvalidAffineString(t *testing.T) {
	mockWriter := new(MockImageWriter)
	config := createTestConfig()
	logger := zerolog.Nop()

	generator := NewGenerator(config, mockWriter, logger)

	functions := "linear:1.0"
	affine := "invalid,format"

	err := generator.Generate(functions, affine)

	assert.Error(t, err)
	mockWriter.AssertNotCalled(t, "WriteImage")
}

func TestGenerator_Generate_MultipleTransformations(t *testing.T) {
	mockWriter := new(MockImageWriter)
	config := createTestConfig()
	logger := zerolog.Nop()

	mockWriter.On("WriteImage", "test.png", mock.AnythingOfType("*image.RGBA")).Return(nil)

	generator := NewGenerator(config, mockWriter, logger)

	functions := "linear:0.5,sinusoidal:0.3,spherical:0.2"
	affine := "0.5,0.2,0.1,0.3,0.5,0.2\\-0.3,0.1,0.2,0.4,-0.1,0.3"

	err := generator.Generate(functions, affine)

	assert.NoError(t, err)
	mockWriter.AssertExpectations(t)
}

func TestGenerator_Generate_WithSymmetry(t *testing.T) {
	mockWriter := new(MockImageWriter)
	config := createTestConfig()
	config.Symmetric = intPtr(6) // Симметрия 6-го порядка
	logger := zerolog.Nop()

	mockWriter.On("WriteImage", "test.png", mock.AnythingOfType("*image.RGBA")).Return(nil)

	generator := NewGenerator(config, mockWriter, logger)

	functions := "swirl:1.2"
	affine := "0.6,-0.1,0.1,0.1,0.6,-0.1"

	err := generator.Generate(functions, affine)

	assert.NoError(t, err)
	mockWriter.AssertExpectations(t)
}

func TestGenerator_Generate_WithGammaCorrection(t *testing.T) {
	mockWriter := new(MockImageWriter)
	config := createTestConfig()
	config.IsGamma = boolPtr(true)
	config.Gamma = float64Ptr(2.2)
	logger := zerolog.Nop()

	mockWriter.On("WriteImage", "test.png", mock.AnythingOfType("*image.RGBA")).Return(nil)

	generator := NewGenerator(config, mockWriter, logger)

	functions := "sinusoidal:1.0"
	affine := "0.7,0.1,-0.2,0.2,0.7,0.1"

	err := generator.Generate(functions, affine)

	assert.NoError(t, err)
	mockWriter.AssertExpectations(t)
}

func TestGenerator_Generate_WithoutGammaCorrection(t *testing.T) {
	mockWriter := new(MockImageWriter)
	config := createTestConfig()
	config.IsGamma = boolPtr(false) // Без гамма-коррекции
	logger := zerolog.Nop()

	mockWriter.On("WriteImage", "test.png", mock.AnythingOfType("*image.RGBA")).Return(nil)

	generator := NewGenerator(config, mockWriter, logger)

	functions := "spherical:0.8"
	affine := "0.4,0.3,0.1,-0.2,0.5,0.2"

	err := generator.Generate(functions, affine)

	assert.NoError(t, err)
	mockWriter.AssertExpectations(t)
}
