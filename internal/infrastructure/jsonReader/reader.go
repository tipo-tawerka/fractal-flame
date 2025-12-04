package jsonReader

import (
	"encoding/json"
	"hw4/internal/domain/dto"
	"os"
)

// JSONReader реализует чтение конфигурации из JSON-файла.
type JSONReader struct{}

// ReadConfig читает конфигурацию фрактала из JSON-файла.
// Параметры:
//   - path: путь к JSON-файлу с конфигурацией
//
// Возвращает распарсенную конфигурацию и ошибку, если файл не найден
// или формат JSON некорректен.
func (rj *JSONReader) ReadConfig(path string) (dto.Config, error) {
	var config dto.Config
	file, err := os.Open(path)
	if err != nil {
		return config, err
	}
	defer func() {
		_ = file.Close()
	}()
	err = json.NewDecoder(file).Decode(&config)
	return config, err
}
