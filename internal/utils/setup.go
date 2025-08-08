package utils

import (
	"GameNode/internal/shared"
	"github.com/rs/zerolog"
	"os"
	"time"
)

func setupLogger() {
	logger := zerolog.New(
		zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.DateTime},
	).Level(zerolog.TraceLevel).With().Timestamp().Caller().Logger()

	shared.Logger = logger

	logger.Info().Msg("Logger setup complete")
}
