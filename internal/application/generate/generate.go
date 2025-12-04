package generate

import (
	"errors"
	"fmt"
	"hw4/internal/domain/IO"
	"hw4/internal/domain/dto"
	"hw4/internal/domain/generate"
	"hw4/internal/domain/postProcessing/gamma"
	"hw4/internal/domain/postProcessing/normal"
	"hw4/internal/domain/transformation/linear"
	"hw4/internal/domain/transformation/nonlinear"
	"image"
	"math/rand"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
)

// Generator управляет всем процессом генерации фрактального изображения.
type Generator struct {
	imageWriter IO.ImageWriter
	config      dto.Config
	logger      zerolog.Logger
}

// NewGenerator создаёт новый генератор уровня приложения.
// Параметры:
//   - config: конфигурация генерации (размеры, итерации, преобразования)
//   - imageWriter: writer для сохранения результата
//   - logger: логгер для отслеживания процесса
func NewGenerator(config dto.Config, imageWriter IO.ImageWriter, logger zerolog.Logger) *Generator {
	return &Generator{imageWriter: imageWriter, config: config, logger: logger}
}

// Generate выполняет полный цикл генерации фрактального изображения:
// 1. Парсит строковые параметры функций и аффинных преобразований
// 2. Создаёт генератор с настроенными преобразованиями
// 3. Запускает генерацию фрактала
// 4. Применяет постобработку (гамма-коррекция или нормализация)
// 5. Сохраняет результат в файл
//
// Параметры:
//   - functions: строка формата "name1:weight1,name2:weight2,..." (например, "sinusoidal:0.5,spherical:0.3")
//   - affine: строка формата "a,b,c,d,e,f\a,b,c,d,e,f\..." (коэффициенты разделены "\")
//
// Возвращает ошибку на любом этапе процесса.
func (g *Generator) Generate(functions, affine string) error {
	g.logger.Info().Msg("Начало парсинга конфигурации")

	err := g.parseFunctions(functions)
	if err != nil {
		g.logger.Error().Err(err).Str("functions", functions).Msg("Ошибка парсинга функций преобразования")
		return err
	}
	err = g.parseAffine(affine)
	if err != nil {
		g.logger.Error().Err(err).Str("affine", affine).Msg("Ошибка парсинга аффинных параметров")
		return err
	}
	linearFunctions := g.getLinear(*g.config.Seed)
	nonLinear, err := g.getNonLinear()
	if err != nil {
		g.logger.Error().Err(err).Msg("Ошибка создания нелинейных преобразований")
		return err
	}
	g.logger.Info().Msg("Конфигурация успешно загружена, начало генерации")
	gn, err := generate.NewGenerator(*g.config.Size.Width, *g.config.Size.Height,
		*g.config.Threads, *g.config.Symmetric, *linearFunctions, *nonLinear, g.logger)
	if err != nil {
		g.logger.Error().Err(err).Msg("Ошибка создания генератора")
		return err
	}
	img, err := gn.Generate(*g.config.Iterations, *g.config.Seed)
	if err != nil {
		g.logger.Error().Err(err).Msg("Ошибка генерации изображения")
		return err
	}

	var resultImg *image.RGBA
	g.logger.Info().Msg("Начало постобработки изображения")
	if *g.config.IsGamma {
		g.logger.Info().Float64("gamma", *g.config.Gamma).Msg("Применение гамма-коррекции")
		gm := gamma.PostGamma{}
		resultImg = gm.Process(img, *g.config.Gamma)
	} else {
		g.logger.Info().Msg("Применение обычной нормализации")
		postNormal := normal.PostNormal{}
		resultImg = postNormal.Process(img)
	}
	g.logger.Info().Msg("Постобработка завершена")

	g.logger.Info().Str("path", *g.config.Output).Msg("Начало сохранения изображения")
	err = g.imageWriter.WriteImage(*g.config.Output, resultImg)
	if err != nil {
		g.logger.Error().Err(err).Str("path", *g.config.Output).Msg("Ошибка записи изображения")
		return err
	}
	g.logger.Info().Str("path", *g.config.Output).Msg("Изображение успешно сохранено")
	return nil
}

// parseFunctions парсит строку с именами функций и их весами.
// Формат: "name1:weight1,name2:weight2,..."
// Пример: "sinusoidal:0.5,spherical:0.3,swirl:0.2"
// Обновляет g.config.Functions распарсенными значениями.
func (g *Generator) parseFunctions(functionString string) error {
	if functionString == "" {
		return nil
	}
	g.config.Functions = g.config.Functions[:0]
	functionsWithWeights := strings.Split(functionString, ",")
	for _, partStr := range functionsWithWeights {
		str := strings.Split(partStr, ":")
		if len(str) != 2 {
			return fmt.Errorf("некорректный формат функции: %s", partStr)
		}
		w, err := strconv.ParseFloat(str[1], 64)
		if err != nil {
			return fmt.Errorf("некорректное значение веса: %s", str[1])
		}
		g.config.Functions = append(g.config.Functions, dto.Function{
			Name:   &str[0],
			Weight: &w,
		})
	}
	return nil
}

// parseAffine парсит строку с коэффициентами аффинных преобразований.
// Формат: "a,b,c,d,e,f\a,b,c,d,e,f\..." (преобразования разделены обратной косой чертой)
// Каждое преобразование задаётся 6 коэффициентами.
// Обновляет g.config.Affine распарсенными значениями.
func (g *Generator) parseAffine(affineString string) error {
	if affineString == "" {
		return nil
	}
	g.config.Affine = g.config.Affine[:0]
	affines := strings.Split(affineString, "\\")
	for _, partStr := range affines {
		str := strings.Split(partStr, ",")
		if len(str) != 6 {
			return fmt.Errorf("некорректный формат аффинных параметров: %s", partStr)
		}
		a, err1 := strconv.ParseFloat(str[0], 64)
		b, err2 := strconv.ParseFloat(str[1], 64)
		c, err3 := strconv.ParseFloat(str[2], 64)
		d, err4 := strconv.ParseFloat(str[3], 64)
		e, err5 := strconv.ParseFloat(str[4], 64)
		f, err6 := strconv.ParseFloat(str[5], 64)
		if errors.Join(err1, err2, err3, err4, err5, err6) != nil {
			return fmt.Errorf("некорректные значения аффинных параметров в: %s", partStr)
		}
		g.config.Affine = append(g.config.Affine, dto.AffineParams{
			A: &a,
			B: &b,
			C: &c,
			D: &d,
			E: &e,
			F: &f,
		})
	}
	return nil
}

const countLinear = 7

// getLinear создаёт линейные преобразования на основе конфигурации.
// Если аффинные параметры заданы в config, использует их.
// Иначе генерирует случайные преобразования с использованием seed.
func (g *Generator) getLinear(seed int64) *linear.Linear {
	if g.config.Affine == nil {
		return linear.NewLinear(countLinear, seed)
	}
	rnd := rand.New(rand.NewSource(seed))
	var coeffs []linear.Coefficient
	for _, aff := range g.config.Affine {
		coeffs = append(coeffs, linear.Coefficient{
			A:     *aff.A,
			B:     *aff.B,
			C:     *aff.C,
			D:     *aff.D,
			E:     *aff.E,
			F:     *aff.F,
			Red:   rnd.Float64(),
			Green: rnd.Float64(),
			Blue:  rnd.Float64(),
		})
	}
	return linear.NewLinearWithCoef(coeffs)
}

// getNonLinear создаёт нелинейные преобразования на основе конфигурации.
// Использует имена функций и их веса из g.config.Functions.
// Если функции не заданы, создаёт трансформер с параметрами по умолчанию.
func (g *Generator) getNonLinear() (*nonlinear.Transformer, error) {
	var funcs []string
	var weights []float64
	for _, fn := range g.config.Functions {
		funcs = append(funcs, *fn.Name)
		weights = append(weights, *fn.Weight)
	}
	if len(funcs) == 0 || len(weights) == 0 {
		return nonlinear.NewTransformer()
	}
	return nonlinear.NewTransformerConf(funcs, weights)
}
