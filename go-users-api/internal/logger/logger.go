package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var log *zap.Logger

// Init initialises the global Zap logger.
// In production (APP_ENV=production) it uses JSON; otherwise human-readable console output.
func Init() {
	var cfg zap.Config

	env := os.Getenv("APP_ENV")
	if env == "production" {
		cfg = zap.NewProductionConfig()
	} else {
		cfg = zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	var err error
	log, err = cfg.Build()
	if err != nil {
		panic("failed to initialise logger: " + err.Error())
	}
}

// Get returns the global logger instance.
func Get() *zap.Logger {
	if log == nil {
		Init()
	}
	return log
}

// Sync flushes any buffered log entries.  Call on shutdown.
func Sync() {
	if log != nil {
		_ = log.Sync()
	}
}
