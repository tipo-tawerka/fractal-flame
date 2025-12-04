package pngWriter

import (
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// PNGWriter реализует сохранение изображения в формате PNG.
type PNGWriter struct {
}

// WriteImage сохраняет изображение в PNG-файл по указанному пути.
// Параметры:
//   - path: путь к файлу (должен заканчиваться на ".png")
//   - img: изображение для сохранения
//
// Автоматически создаёт все необходимые директории в пути.
// Возвращает ошибку, если img == nil, путь некорректен или произошла ошибка записи.
func (wp *PNGWriter) WriteImage(path string, img *image.RGBA) error {
	if img == nil {
		return errors.New("img не может быть nil")
	}
	if !strings.HasSuffix(path, ".png") {
		return errors.New("файл должен иметь расширение .png")
	}
	dir := filepath.Dir(path)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		err = os.MkdirAll(dir, 0766)
		if err != nil {
			return err
		}
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()
	return png.Encode(file, img)
}
