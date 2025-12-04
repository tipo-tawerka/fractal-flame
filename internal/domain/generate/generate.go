package generate

import (
	"errors"
	"hw4/internal/domain/image"
	"hw4/internal/domain/transformation/linear"
	"hw4/internal/domain/transformation/nonlinear"
	"math"
	"math/rand"

	"github.com/rs/zerolog"
	"golang.org/x/sync/errgroup"
)

// Generator реализует основную логику генерации фрактального изображения.
type Generator struct {
	linear        linear.Linear
	nonlinear     nonlinear.Transformer
	threads       int
	width, height int
	symmetry      int
	logger        zerolog.Logger
}

// NewGenerator создаёт новый генератор фрактального изображения.
// Параметры:
//   - width, height: размеры результирующего изображения в пикселях
//   - threads: количество потоков для параллельной генерации
//   - symmetry: степень симметрии (количество осей симметрии)
//   - linear: линейные (аффинные) преобразования
//   - nonlinear: нелинейные вариации
//   - logger: логгер для отслеживания процесса генерации
//
// Возвращает ошибку, если параметры некорректны (отрицательные или нулевые значения).
func NewGenerator(width, height int, threads, symmetry int,
	linear linear.Linear, nonlinear nonlinear.Transformer, logger zerolog.Logger) (*Generator, error) {
	if width <= 0 || height <= 0 {
		logger.Error().Int("width", width).Int("height", height).Msg("Некорректные размеры изображения")
		return nil, errors.New("ширина и высота должны быть положительными")
	}
	if threads <= 0 {
		logger.Error().Int("threads", threads).Msg("Некорректное количество потоков")
		return nil, errors.New("количество потоков должно быть положительным")
	}
	if symmetry <= 0 {
		logger.Error().Int("symmetry", symmetry).Msg("Некорректный коэффициент симметрии")
		return nil, errors.New("коэффициент симметрии должен быть положительным")
	}
	return &Generator{
		width:     width,
		height:    height,
		threads:   threads,
		linear:    linear,
		nonlinear: nonlinear,
		symmetry:  symmetry,
		logger:    logger,
	}, nil
}

// Generate запускает процесс генерации фрактального изображения.
// Параметры:
//   - iterations: количество итераций алгоритма
//   - seed: начальное значение для генератора случайных чисел
//
// Автоматически выбирает однопоточный или многопоточный режим
// в зависимости от значения g.threads.
// Возвращает готовое изображение или ошибку.
func (g *Generator) Generate(iterations int, seed int64) (*image.Image, error) {
	g.logger.Info().Msg("Начало генерации изображения")

	defer func() {
		g.logger.Info().Msg("Генерация изображения завершена")
	}()

	switch {
	case g.threads == 1:
		rnd := rand.New(rand.NewSource(seed))
		g.logger.Info().Msg("Выбран однопоточный режим генерации")
		return g.singleThreadedGenerate(iterations, rnd, g.logger)
	case g.threads > 1:
		g.logger.Info().Int("threads", g.threads).Msg("Выбран многопоточный режим генерации")
		return g.multiThreadedGenerate(iterations, seed)
	default:
		g.logger.Error().Int("threads", g.threads).Msg("Некорректное количество потоков")
		return nil, errors.New("количество потоков должно быть положительным")
	}
}

const (
	// skipIterations определяет количество "разогревающих" итераций,
	// которые не сохраняются на изображении для улучшения качества.
	skipIterations = 20
)

// singleThreadedGenerate выполняет генерацию фрактала в одном потоке.
// Реализует основной цикл алгоритма:
// 1. Пропускает первые skipIterations итераций для стабилизации
// 2. Применяет последовательно аффинные и нелинейные преобразования
// 3. Усредняет цвет текущей и новой точек
// 4. Рисует точку с учётом симметрии
//
// Логирует прогресс каждые 20% от общего количества итераций.
func (g *Generator) singleThreadedGenerate(iterations int, rnd *rand.Rand, log zerolog.Logger) (*image.Image, error) {
	log.Info().Int("iterations", iterations).Msg("Начало генерации точек")

	img, err := image.NewImage(g.width, g.height)
	if err != nil {
		log.Error().Err(err).Msg("Ошибка создания изображения")
		return nil, err
	}

	x, y := rnd.Float64()*2-1, rnd.Float64()*2-1
	curColors := image.Colors{R: rnd.Float64(), G: rnd.Float64(), B: rnd.Float64()}
	var newColors image.Colors

	// Логируем прогресс каждые 20% от общего количества итераций
	progressInterval := iterations / 5
	if progressInterval == 0 {
		progressInterval = 1
	}

	for i := -skipIterations; i < iterations; i++ {
		x, y, newColors = g.linear.Transform(rnd, x, y)
		x, y = g.nonlinear.Transform(rnd, x, y)
		curColors = image.Colors{
			R: (curColors.R + newColors.R) / 2,
			G: (curColors.G + newColors.G) / 2,
			B: (curColors.B + newColors.B) / 2,
		}
		if i < 0 {
			continue
		}

		err = g.drawSymmetryPoints(img, x, y, curColors)
		if err != nil {
			log.Error().Err(err).Int("iteration", i).Msg("Ошибка отрисовки точки")
			return nil, err
		}

		// Логируем прогресс
		if i > 0 && i%progressInterval == 0 {
			progress := float64(i) / float64(iterations) * 100
			log.Info().
				Float64("progress", progress).
				Msg("Прогресс генерации")
		}
	}

	log.Info().Int("total_iterations", iterations).Msg("Генерация точек завершена")
	return img, nil
}

// drawSymmetryPoints рисует точку с учётом симметрии относительно g.symmetry осей.
// Для каждой оси поворачивает точку на соответствующий угол и отображает
// её на пиксель изображения, если точка находится в допустимых границах.
// Накапливает счётчик попаданий и цветовые компоненты для каждого пикселя.
func (g *Generator) drawSymmetryPoints(img *image.Image, x, y float64, p image.Colors) error {
	xBorder, yBorder := g.getBorders(g.width, g.height)
	for i := 0; i < g.symmetry; i++ {
		var angle float64
		angle = float64(i) * 2 * math.Pi / float64(g.symmetry)
		sinAngle := math.Sin(angle)
		cosAngle := math.Cos(angle)
		newX := x*cosAngle - y*sinAngle
		newY := x*sinAngle + y*cosAngle
		if newX < -xBorder || newX > xBorder || newY < -yBorder || newY > yBorder {
			continue
		}
		pixelX, pixelY := g.fromCordToPixel(newX, newY, xBorder, yBorder)
		existingPixel := img.GetPixel(pixelX, pixelY)
		existingPixel.Counter++
		existingPixel.R += p.R
		existingPixel.G += p.G
		existingPixel.B += p.B
		img.SetPixel(pixelX, pixelY, existingPixel)
	}
	return nil
}

// multiThreadedGenerate выполняет генерацию фрактала в нескольких потоках.
// Распределяет итерации равномерно между потоками, последний поток получает
// остаток от деления. Каждый поток использует свой генератор случайных чисел
// с уникальным seed для независимости результатов.
// После завершения всех потоков объединяет результаты в одно изображение.
func (g *Generator) multiThreadedGenerate(iterations int, seed int64) (*image.Image, error) {
	if iterations < 1 {
		g.logger.Error().Int("iterations", iterations).Msg("Некорректное количество итераций")
		return nil, errors.New("количество итераций должно быть положительным")
	}

	partIterations := iterations / g.threads
	reminder := partIterations + iterations%g.threads
	resultChan := make(chan *image.Image, g.threads)
	var errGroup errgroup.Group

	// Запускаем g.threads-1 рабочих потоков, последний поток получает остаток итераций
	for i := 0; i < g.threads-1; i++ {
		partIter := partIterations
		threadID := i
		errGroup.Go(func() error {
			rnd := rand.New(rand.NewSource(int64(threadID) + seed))
			log := g.logger.With().Int("thread", threadID).Logger()
			log.Info().Int("iterations", partIter).Msg("Поток запущен")
			res, err := g.singleThreadedGenerate(partIter, rnd, log)
			if err != nil {
				log.Error().Err(err).Msg("Ошибка в потоке")
				return err
			}
			log.Info().Msg("Поток завершён")
			resultChan <- res
			return nil
		})
	}

	errGroup.Go(func() error {
		threadID := g.threads - 1
		rnd := rand.New(rand.NewSource(int64(threadID) + seed))
		log := g.logger.With().Int("thread", threadID).Logger()
		log.Info().Int("iterations", reminder).Msg("Поток запущен (последний, с остатком)")
		res, err := g.singleThreadedGenerate(reminder, rnd, log)
		if err != nil {
			log.Error().Err(err).Msg("Ошибка в потоке")
			return err
		}
		log.Info().Msg("Поток завершён")
		resultChan <- res
		return nil
	})

	if err := errGroup.Wait(); err != nil {
		g.logger.Error().Err(err).Msg("Ошибка выполнения потоков")
		return nil, err
	}
	close(resultChan)

	g.logger.Info().Msg("Все потоки завершены, начало объединения результатов")
	var resultImage *image.Image
	for img := range resultChan {
		if resultImage == nil {
			resultImage = img
			continue
		}
		err := resultImage.Merge(img)
		if err != nil {
			g.logger.Error().Err(err).Msg("Ошибка объединения изображений")
			return nil, err
		}
	}

	g.logger.Info().Msg("Объединение изображений завершено")
	return resultImage, nil
}

// getBorders вычисляет границы координатного пространства для корректного
// масштабирования при отображении точек на пиксели.
// Возвращает границы по X и Y, учитывая соотношение сторон изображения.
func (g *Generator) getBorders(width, height int) (float64, float64) {
	if width >= height {
		return float64(width) / float64(height), 1.0
	}
	return 1.0, float64(height) / float64(width)
}

// fromCordToPixel преобразует координаты точки из пространства [-xBorder, xBorder] × [-yBorder, yBorder]
// в пиксельные координаты [0, width) × [0, height).
// Обрезает значения, выходящие за границы изображения.
func (g *Generator) fromCordToPixel(x, y float64, xBorder, yBorder float64) (int, int) {
	pixelX := int((x + xBorder) / (2 * xBorder) * float64(g.width))
	pixelY := int((y + yBorder) / (2 * yBorder) * float64(g.height))
	if pixelX < 0 {
		pixelX = 0
	}
	if pixelX >= g.width {
		pixelX = g.width - 1
	}
	if pixelY < 0 {
		pixelY = 0
	}
	if pixelY >= g.height {
		pixelY = g.height - 1
	}
	return pixelX, pixelY
}
