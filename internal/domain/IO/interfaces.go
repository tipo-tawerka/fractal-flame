package IO

import (
	"hw4/internal/domain/dto"
	"image"
)

// ConfigReader определяет интерфейс для чтения конфигурации из внешних источников.
type ConfigReader interface {
	// ReadConfig читает конфигурацию из указанного пути и возвращает объект Config.
	// Возвращает ошибку, если файл не найден, повреждён или содержит невалидные данные.
	ReadConfig(path string) (dto.Config, error)
}

// ImageWriter определяет интерфейс для записи изображения в файл или другое хранилище.
type ImageWriter interface {
	// WriteImage сохраняет изображение по указанному пути.
	// Создаёт необходимые директории, если они не существуют.
	// Возвращает ошибку при проблемах с доступом к файловой системе или кодированием.
	WriteImage(path string, img *image.RGBA) error
}
