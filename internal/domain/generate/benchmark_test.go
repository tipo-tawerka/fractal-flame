package generate

import (
	"fmt"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"

	"hw4/internal/domain/transformation/linear"
	"hw4/internal/domain/transformation/nonlinear"
)

// Benchmark для демонстрации производительности генерации с разным количеством потоков
func BenchmarkGenerator_PerformanceComparison(b *testing.B) {
	logger := zerolog.Nop()
	lin := linear.NewLinear(3, 42)
	nl, err := nonlinear.NewTransformerConf(
		[]string{"linear", "sinusoidal", "spherical"},
		[]float64{1.0, 1.5, 2.0},
	)
	require.NoError(b, err)

	const (
		width      = 800
		height     = 600
		iterations = 50000
	)

	threadCounts := []int{1, 2, 4, 8}

	// Выполняем benchmark тесты с подробными метриками
	for _, threads := range threadCounts {
		b.Run(fmt.Sprintf("Threads_%d", threads), func(b *testing.B) {
			gen, err := NewGenerator(width, height, threads, 1, *lin, *nl, logger)
			require.NoError(b, err)

			var totalTime time.Duration
			b.ResetTimer()

			start := time.Now()
			for i := 0; i < b.N; i++ {
				iterStart := time.Now()
				_, err := gen.Generate(iterations, int64(1000))
				require.NoError(b, err)
				totalTime += time.Since(iterStart)
			}
			elapsed := time.Since(start)

			// Вычисляем различные метрики
			avgTimePerOp := totalTime / time.Duration(b.N)

			// Добавляем кастомные метрики
			b.ReportMetric(float64(avgTimePerOp.Nanoseconds())/1e6, "ms/op")
			b.ReportMetric(elapsed.Seconds(), "total_time_sec")
		})
	}
}
