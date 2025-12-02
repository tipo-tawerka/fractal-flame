package cmd

import (
	"hw4/internal/application/generate"
	"hw4/internal/domain/dto"
	"hw4/internal/infrastructure/jsonReader"
	"hw4/internal/infrastructure/pngWriter"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:           "fractal flame",
	Short:         "Fractal Flame Generator",
	Long:          `A command-line tool to generate fractal flame images based on specified configurations.`,
	RunE:          runRootCmd,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() error {
	return rootCmd.Execute()
}

func runRootCmd(cmd *cobra.Command, args []string) error {
	var config dto.Config
	var err error
	if cfgPath, _ := cmd.Flags().GetString("config"); cfgPath != "" {
		json := jsonReader.ReaderJson{}
		config, err = json.ReadConfig(cfgPath)
		if err != nil {
			return err
		}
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
	setDefault(&config.Size.Width, width)
	setDefault(&config.Size.Height, height)
	setDefault(&config.Iterations, iterationCount)
	setDefault(&config.Output, outputPath)
	setDefault(&config.Threads, threads)
	setDefault(&config.Seed, seed)
	setDefault(&config.Gamma, gamma)
	setDefault(&config.IsGamma, gammaCorrection)
	setDefault(&config.Symmetric, symmetryLevel)
	// все не nil, кроме functions и affineParams

	generator := generate.NewGenerator(config, &pngWriter.WriterPng{})
	return generator.Generate(functions, affineParams)

}

func init() {
	rootCmd.PersistentFlags().BoolP("help", "", false, "help for this command")
	rootCmd.Flags().IntP("width", "w", 1920, "image width")
	rootCmd.Flags().IntP("height", "h", 1080, "image height")
	rootCmd.Flags().IntP("iteration-count", "i", 2500, "number of iterations")
	rootCmd.Flags().StringP("output-path", "o", "result.png", "output file path")
	rootCmd.Flags().IntP("threads", "t", 1, "number of threads to use")
	rootCmd.Flags().Int64("seed", 22, "random seed")
	rootCmd.Flags().Float64("gamma", 2.2, "gamma correction value")
	rootCmd.Flags().BoolP("gamma-correction", "g", true, "enable gamma correction")
	rootCmd.Flags().IntP("symmetry-level", "y", 1, "symmetry level")
	rootCmd.Flags().StringP("affine-params", "a", "", "path to affine parameters file")
	rootCmd.Flags().StringP("functions", "f", "", "")
	rootCmd.Flags().String("config", "", "")
}

func setDefault[T any](ptr **T, defaultValue T) {
	if *ptr == nil {
		*ptr = &defaultValue
	}
}
