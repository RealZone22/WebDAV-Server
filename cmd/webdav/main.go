package webdav

import (
	"GameNode/api"
	"GameNode/internal/config"
	"GameNode/internal/shared"
	"GameNode/internal/utils"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func Startup() {
	if err := config.LoadConfig(); err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
		return
	}

	utils.Setup()

	shared.Logger.Info().
		Int("pid", os.Getpid()).
		Msg("Starting")

	go func() {
		gin.SetMode(gin.ReleaseMode)
		router := gin.New()
		router.Use(Logger())

		api.RegisterEndpoints(router)

		shared.Logger.Info().Str("ip", shared.ConfigInstance.Url).Str("port", shared.ConfigInstance.Port).Msg("Starting API server")
		if err := router.Run(shared.ConfigInstance.Url + ":" + shared.ConfigInstance.Port); err != nil {
			shared.Logger.Fatal().Err(err).Msg("Failed to start API server")
		}
	}()

	shared.Logger.Info().Msg("WebDAV started. Press CTRL+C to exit")

	s := make(chan os.Signal, 1)
	signal.Notify(s, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-s
	shared.Logger.Info().Msg("Shutting down...")

}

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		shared.Logger.Info().
			Str("ip", c.ClientIP()).
			Str("method", c.Request.Method).
			Str("uri", c.Request.RequestURI).
			Int("status", c.Writer.Status()).
			Dur("duration", time.Since(start)).
			Msg("Request")
	}
}
