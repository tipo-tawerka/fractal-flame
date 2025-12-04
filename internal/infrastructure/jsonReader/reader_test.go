package jsonReader

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hw4/internal/domain/dto"
)

func TestJSONReader_ReadConfig_ValidFile(t *testing.T) {
	jsonContent := `{
		"size": {
			"width": 1920,
			"height": 1080
		},
		"iteration_count": 10000,
		"output_path": "test.png",
		"threads": 4,
		"seed": 42,
		"gamma": 2.2,
		"gamma_correction": true,
		"symmetry_level": 6,
		"functions": [
			{
				"name": "sinusoidal",
				"weight": 1.5
			},
			{
				"name": "spherical",
				"weight": 2.0
			}
		],
		"affine_params": [
			{
				"a": 0.5,
				"b": 0.2,
				"c": 0.1,
				"d": 0.3,
				"e": 0.5,
				"f": 0.2
			}
		]
	}`

	tmpFile, err := os.CreateTemp("", "config_*.json")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(tmpFile.Name())
	}()

	_, err = tmpFile.WriteString(jsonContent)
	require.NoError(t, err)
	_ = tmpFile.Close()

	reader := &JSONReader{}
	config, err := reader.ReadConfig(tmpFile.Name())

	require.NoError(t, err)
	require.NotNil(t, config.Size)
	assert.Equal(t, 1920, *config.Size.Width)
	assert.Equal(t, 1080, *config.Size.Height)
	assert.Equal(t, 10000, *config.Iterations)
	assert.Equal(t, "test.png", *config.Output)
	assert.Equal(t, 4, *config.Threads)
	assert.Equal(t, int64(42), *config.Seed)
	assert.Equal(t, 2.2, *config.Gamma)
	assert.True(t, *config.IsGamma)
	assert.Equal(t, 6, *config.Symmetric)

	require.Len(t, config.Functions, 2)
	assert.Equal(t, "sinusoidal", *config.Functions[0].Name)
	assert.Equal(t, 1.5, *config.Functions[0].Weight)
	assert.Equal(t, "spherical", *config.Functions[1].Name)
	assert.Equal(t, 2.0, *config.Functions[1].Weight)

	require.Len(t, config.Affine, 1)
	assert.Equal(t, 0.5, *config.Affine[0].A)
	assert.Equal(t, 0.2, *config.Affine[0].B)
	assert.Equal(t, 0.1, *config.Affine[0].C)
	assert.Equal(t, 0.3, *config.Affine[0].D)
	assert.Equal(t, 0.5, *config.Affine[0].E)
	assert.Equal(t, 0.2, *config.Affine[0].F)
}

func TestJSONReader_ReadConfig_MinimalFile(t *testing.T) {
	jsonContent := `{
		"size": {
			"width": 800,
			"height": 600
		}
	}`

	tmpFile, err := os.CreateTemp("", "config_*.json")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(tmpFile.Name())
	}()

	_, err = tmpFile.WriteString(jsonContent)
	require.NoError(t, err)
	_ = tmpFile.Close()

	reader := &JSONReader{}
	config, err := reader.ReadConfig(tmpFile.Name())

	require.NoError(t, err)
	require.NotNil(t, config.Size)
	assert.Equal(t, 800, *config.Size.Width)
	assert.Equal(t, 600, *config.Size.Height)

	assert.Nil(t, config.Iterations)
	assert.Nil(t, config.Output)
	assert.Nil(t, config.Threads)
}

func TestJSONReader_ReadConfig_EmptyFile(t *testing.T) {
	jsonContent := `{}`

	tmpFile, err := os.CreateTemp("", "config_*.json")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(tmpFile.Name())
	}()

	_, err = tmpFile.WriteString(jsonContent)
	require.NoError(t, err)
	_ = tmpFile.Close()

	reader := &JSONReader{}
	config, err := reader.ReadConfig(tmpFile.Name())

	require.NoError(t, err)

	assert.Nil(t, config.Size)
	assert.Nil(t, config.Iterations)
	assert.Empty(t, config.Functions)
	assert.Empty(t, config.Affine)
}

func TestJSONReader_ReadConfig_FileNotFound(t *testing.T) {
	reader := &JSONReader{}
	config, err := reader.ReadConfig("nonexistent_file.json")

	assert.Error(t, err)
	assert.Equal(t, dto.Config{}, config)
}

func TestJSONReader_ReadConfig_InvalidJSON(t *testing.T) {
	invalidJSON := `{
		"size": {
			"width": 800,
			"height": 600
		},
		"invalid_field": 
	}`

	tmpFile, err := os.CreateTemp("", "config_*.json")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(tmpFile.Name())
	}()

	_, err = tmpFile.WriteString(invalidJSON)
	require.NoError(t, err)
	_ = tmpFile.Close()

	reader := &JSONReader{}
	config, err := reader.ReadConfig(tmpFile.Name())

	assert.Error(t, err)
	assert.Equal(t, dto.Config{}, config)
}

func TestJSONReader_ReadConfig_PartiallyFilledFunctions(t *testing.T) {
	jsonContent := `{
		"functions": [
			{
				"name": "linear"
			},
			{
				"weight": 1.5
			},
			{
				"name": "swirl",
				"weight": 0.8
			}
		]
	}`

	tmpFile, err := os.CreateTemp("", "config_*.json")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(tmpFile.Name())
	}()

	_, err = tmpFile.WriteString(jsonContent)
	require.NoError(t, err)
	_ = tmpFile.Close()

	reader := &JSONReader{}
	config, err := reader.ReadConfig(tmpFile.Name())

	require.NoError(t, err)
	require.Len(t, config.Functions, 3)

	assert.Equal(t, "linear", *config.Functions[0].Name)
	assert.Nil(t, config.Functions[0].Weight)

	assert.Nil(t, config.Functions[1].Name)
	assert.Equal(t, 1.5, *config.Functions[1].Weight)

	assert.Equal(t, "swirl", *config.Functions[2].Name)
	assert.Equal(t, 0.8, *config.Functions[2].Weight)
}

func TestJSONReader_ReadConfig_PartiallyFilledAffine(t *testing.T) {
	jsonContent := `{
		"affine_params": [
			{
				"a": 0.5,
				"c": 0.1,
				"e": 0.5
			},
			{
				"b": 0.2,
				"d": 0.3,
				"f": 0.2
			}
		]
	}`

	tmpFile, err := os.CreateTemp("", "config_*.json")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(tmpFile.Name())
	}()

	_, err = tmpFile.WriteString(jsonContent)
	require.NoError(t, err)
	_ = tmpFile.Close()

	reader := &JSONReader{}
	config, err := reader.ReadConfig(tmpFile.Name())

	require.NoError(t, err)
	require.Len(t, config.Affine, 2)

	assert.Equal(t, 0.5, *config.Affine[0].A)
	assert.Nil(t, config.Affine[0].B)
	assert.Equal(t, 0.1, *config.Affine[0].C)
	assert.Nil(t, config.Affine[0].D)
	assert.Equal(t, 0.5, *config.Affine[0].E)
	assert.Nil(t, config.Affine[0].F)

	assert.Nil(t, config.Affine[1].A)
	assert.Equal(t, 0.2, *config.Affine[1].B)
	assert.Nil(t, config.Affine[1].C)
	assert.Equal(t, 0.3, *config.Affine[1].D)
	assert.Nil(t, config.Affine[1].E)
	assert.Equal(t, 0.2, *config.Affine[1].F)
}

func TestJSONReader_ReadConfig_NegativeValues(t *testing.T) {
	jsonContent := `{
		"size": {
			"width": -800,
			"height": -600
		},
		"iteration_count": -1000,
		"threads": -4,
		"seed": -42,
		"gamma": -2.2,
		"symmetry_level": -6,
		"functions": [
			{
				"name": "test",
				"weight": -1.5
			}
		],
		"affine_params": [
			{
				"a": -0.5,
				"b": -0.2,
				"c": -0.1,
				"d": -0.3,
				"e": -0.5,
				"f": -0.2
			}
		]
	}`

	tmpFile, err := os.CreateTemp("", "config_*.json")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(tmpFile.Name())
	}()

	_, err = tmpFile.WriteString(jsonContent)
	require.NoError(t, err)
	_ = tmpFile.Close()

	reader := &JSONReader{}
	config, err := reader.ReadConfig(tmpFile.Name())

	require.NoError(t, err)

	assert.Equal(t, -800, *config.Size.Width)
	assert.Equal(t, -600, *config.Size.Height)
	assert.Equal(t, -1000, *config.Iterations)
	assert.Equal(t, -4, *config.Threads)
	assert.Equal(t, int64(-42), *config.Seed)
	assert.Equal(t, -2.2, *config.Gamma)
	assert.Equal(t, -6, *config.Symmetric)
	assert.Equal(t, -1.5, *config.Functions[0].Weight)
	assert.Equal(t, -0.5, *config.Affine[0].A)
}
