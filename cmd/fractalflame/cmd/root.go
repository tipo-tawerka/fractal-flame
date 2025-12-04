package cmd

import (
	"fmt"
	"hw4/internal/application/generate"
	"hw4/internal/domain/dto"
	jsonReader "hw4/internal/infrastructure/jsonReader"
	pngWriter "hw4/internal/infrastructure/pngWriter"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
)

const (
	// exampleConfig содержит пример JSON-конфигурации
	exampleConfig = `{
  "size": {
    "width": 1920,
    "height": 1080
  },
  "iteration_count": 10000,
  "output_path": "output.png",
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
    },
    {
      "name": "swirl",
      "weight": 1.0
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
    },
    {
      "a": -0.4,
      "b": 0.1,
      "c": 0.2,
      "d": 0.2,
      "e": -0.4,
      "f": 0.3
    }
  ]
}`
)

var rootCmd = &cobra.Command{
	Use:   "fractal-flame [флаги]",
	Short: "Генератор фрактального пламени",
	Long: `Инструмент командной строки для генерации изображений фрактального пламени.

Программа создает красивые фрактальные изображения на основе алгоритма Fractal Flame,
используя линейные и нелинейные преобразования. Поддерживает многопоточную генерацию,
различные виды постобработки и гибкую настройку через флаги командной строки или JSON-конфигурацию.

Доступные нелинейные функции преобразования:
  • linear      - Линейное преобразование (x, y) → (x, y)
  • sinusoidal  - Синусоидальное преобразование (x, y) → (sin(x), sin(y))
  • spherical   - Сферическое преобразование (x, y) → (x/r², y/r²)
  • swirl       - Вихревое преобразование с вращением вокруг центра
  • horseshoe   - Преобразование "подкова" (гиперболическое)

Приоритет параметров:
  1. Флаги командной строки (наивысший приоритет)
  2. JSON-файл конфигурации (--config)
  3. Значения по умолчанию`,

	Example: `  # Базовая генерация с параметрами по умолчанию
  fractal-flame

  # Генерация высокого разрешения с большим количеством итераций
  fractal-flame -w 3840 -h 2160 -i 10000

  # Использование конфигурационного файла
  fractal-flame --config config.json

  # Многопоточная генерация с конкретными функциями преобразования
  fractal-flame -t 8 -f "sinusoidal:1.5,spherical:2.0,swirl:1.0"

  # Генерация с 6-кратной симметрией и гамма-коррекцией
  fractal-flame -y 6 --gamma 2.2 -g

  # Сложный пример с множественными параметрами
  fractal-flame -w 2560 -h 1440 -i 50000 -t 4 -y 8 \
    -f "swirl:2.0,horseshoe:1.5,spherical:1.0" \
    -a "0.5,0.2,0.1,0.3,0.5,0.2\-0.4,0.1,0.2,0.2,-0.4,0.3" \
    --gamma 2.4 -o beautiful_fractal.png`,

	RunE:          runRootCmd,
	SilenceUsage:  true,
	SilenceErrors: true,
}

var logger zerolog.Logger

// configExampleCmd показывает пример JSON-конфигурации
var configExampleCmd = &cobra.Command{
	Use:   "config-example",
	Short: "Показать пример JSON-конфигурации",
	Long: `Выводит пример полного JSON-файла конфигурации со всеми доступными параметрами.
	
Вы можете сохранить этот вывод в файл и использовать его как основу:
  fractal-flame config-example > my-config.json`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(exampleConfig)
	},
}

// Execute запускает главную команду приложения.
// Параметры:
//   - log: логгер
//
// Возвращает ошибку выполнения, если она произошла.
func Execute(log zerolog.Logger) error {
	logger = log
	return rootCmd.Execute()
}

const (
	// Параметры по умолчанию для генерации
	defaultWidth           = 1920
	defaultHeight          = 1080
	defaultIterationCount  = 2500
	defaultOutputPath      = "result.png"
	defaultThreads         = 1
	defaultSeed            = 22
	defaultGamma           = 2.2
	defaultGammaCorrection = true
	defaultSymmetryLevel   = 1
)

// runRootCmd выполняет основную логику команды генерации фрактала.
// Загружает конфигурацию из файла или использует параметры командной строки,
// создаёт генератор и запускает процесс генерации изображения.
func runRootCmd(cmd *cobra.Command, _ []string) error {
	logger.Info().Msg("Запуск генератора фрактального пламени")

	var config dto.Config
	var err error

	if cfgPath, _ := cmd.Flags().GetString("config"); cfgPath != "" {
		logger.Info().Str("path", cfgPath).Msg("Загрузка конфигурации из файла")
		json := jsonReader.JSONReader{}
		config, err = json.ReadConfig(cfgPath)
		if err != nil {
			logger.Error().Err(err).Str("path", cfgPath).Msg("Ошибка чтения файла конфигурации")
			return err
		}
		logger.Info().Msg("Конфигурация успешно загружена из файла")
	} else {
		logger.Info().Msg("Использование параметров из командной строки")
	}

	width, _ := cmd.Flags().GetInt("width")
	height, _ := cmd.Flags().GetInt("height")
	iterationCount, _ := cmd.Flags().GetInt("iteration-count")
	outputPath, _ := cmd.Flags().GetString("output-path")
	threads, _ := cmd.Flags().GetInt("threads")
	seed, _ := cmd.Flags().GetInt64("seed")
	gamma, _ := cmd.Flags().GetFloat64("gamma")
	gammaCorrection, _ := cmd.Flags().GetBool("gamma-correction")
	symmetryLevel, _ := cmd.Flags().GetInt("symmetry-level")
	affineParams, _ := cmd.Flags().GetString("affine-params")
	functions, _ := cmd.Flags().GetString("functions")

	config.Size = &dto.Size{}
	setParam(&config.Size.Width, defaultWidth, width)
	setParam(&config.Size.Height, defaultHeight, height)
	setParam(&config.Iterations, defaultIterationCount, iterationCount)
	setParam(&config.Output, defaultOutputPath, outputPath)
	setParam(&config.Threads, defaultThreads, threads)
	setParam(&config.Seed, defaultSeed, seed)
	setParam(&config.Gamma, defaultGamma, gamma)
	setParam(&config.IsGamma, defaultGammaCorrection, gammaCorrection)
	setParam(&config.Symmetric, defaultSymmetryLevel, symmetryLevel)

	generator := generate.NewGenerator(config, &pngWriter.PNGWriter{}, logger)
	err = generator.Generate(functions, affineParams)

	if err != nil {
		logger.Error().Err(err).Msg("Ошибка генерации фрактала")
		return err
	}

	logger.Info().Msg("Генерация фрактального пламени успешно завершена")
	return nil
}

// init инициализирует флаги командной строки для rootCmd.
// Настраивает все доступные параметры генерации фрактала.
func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.PersistentFlags().Bool("help", false, "Показать справку по команде")
	rootCmd.AddCommand(configExampleCmd)

	rootCmd.Flags().IntP("width", "w", 1920,
		"Ширина изображения в пикселях")
	rootCmd.Flags().IntP("height", "h", 1080,
		"Высота изображения в пикселях")
	rootCmd.Flags().IntP("iteration-count", "i", 2500,
		"Количество итераций генерации (больше = детальнее)")
	rootCmd.Flags().StringP("output-path", "o", "result.png",
		"Путь к выходному PNG-файлу")
	rootCmd.Flags().IntP("threads", "t", 1,
		"Количество потоков для параллельной генерации")
	rootCmd.Flags().Int64("seed", 22,
		"Seed генератора случайных чисел")
	rootCmd.Flags().Float64("gamma", 2.2,
		"Значение гамма-коррекции")
	rootCmd.Flags().BoolP("gamma-correction", "g", true,
		"Применить гамма-коррекцию к изображению")
	rootCmd.Flags().IntP("symmetry-level", "s", 1,
		"Уровень вращательной симметрии (N = N-кратная симметрия)")
	rootCmd.Flags().StringP("affine-params", "a", "",
		"Аффинные коэффициенты: \"a,b,c,d,e,f\\a,b,c,d,e,f\" (разделитель: \\)")
	rootCmd.Flags().StringP("functions", "f", "",
		"Функции преобразования: \"имя:вес,имя:вес\" (linear|sinusoidal|spherical|swirl|horseshoe)")
	rootCmd.Flags().String("config", "",
		"Путь к JSON-конфигурации (параметры CLI имеют приоритет)")
}

// setDefault устанавливает значение по умолчанию для указателя на указатель,
// если он равен nil. Используется для применения значений флагов к конфигурации.
func setParam[T comparable](ptr **T, defaultValue, cliValue T) {
	if *ptr == nil {
		*ptr = &defaultValue
	}
	if cliValue != defaultValue {
		*ptr = &cliValue
	}
}
