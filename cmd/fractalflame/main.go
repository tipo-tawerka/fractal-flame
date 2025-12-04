// Package main является точкой входа в приложение для генерации фрактального пламени.
package main

import (
	"hw4/cmd/fractalflame/cmd"
	"os"

	"github.com/rs/zerolog"
)

// main запускает приложение для генерации фракталов.
// Инициализирует логгер и выполняет команды CLI через Cobra.
func main() {
	log := zerolog.New(os.Stdout).With().Timestamp().Logger()
	err := cmd.Execute(log)
	if err != nil {
		log.Fatal().Err(err).Msg("ошибка выполнения программы")
	}
}
