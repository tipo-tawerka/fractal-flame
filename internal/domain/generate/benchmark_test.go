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
		width      = 1920
		height     = 1080
		iterations = 10000000
		seed       = int64(1000)
	)

	threadCounts := []int{1, 2, 4, 8}

	// Генерируем изображение один раз для каждого количества потоков
	for _, threads := range threadCounts {
		b.Run(fmt.Sprintf("Threads_%d", threads), func(b *testing.B) {
			gen, err := NewGenerator(width, height, threads, 1, *lin, *nl, logger)
			require.NoError(b, err)

			b.ResetTimer()
			start := time.Now()

			_, err = gen.Generate(iterations, seed)
			require.NoError(b, err)

			elapsed := time.Since(start)
			b.ReportMetric(elapsed.Seconds()*1000, "ms")
		})
	}
}
