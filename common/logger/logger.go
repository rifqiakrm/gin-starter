package logger

import (
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// LogLevel type for custom logging level mapping.
type LogLevel string

const (
	// LevelDebug represents debug level logging.
	LevelDebug LogLevel = "debug"
	// LevelInfo represents info level logging.
	LevelInfo LogLevel = "info"
	// LevelWarn represents warn level logging.
	LevelWarn LogLevel = "warn"
	// LevelError represents error level logging.
	LevelError LogLevel = "error"
	// LevelFatal represents fatal level logging.
	LevelFatal LogLevel = "fatal"
)

// Global logger instance (default to zero-config)
var globalLogger zerolog.Logger

// Init configures the global logger.
//
// Call this once in main.go:
//
//	logger.Init("lx-corp", "v1", "dev", logger.LevelDebug)
func Init(serviceName, version, env string, level LogLevel) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	zerolog.TimeFieldFormat = time.RFC3339Nano

	l := zerolog.New(os.Stdout).
		With().
		Timestamp().
		Str("service", serviceName).
		Str("version", version).
		Str("env", env).
		Str("hostname", hostname).
		Logger().
		Level(mapLogLevel(level))

	if strings.EqualFold(env, "dev") {
		l = l.Output(zerolog.ConsoleWriter{
			Out: os.Stdout,
		})
	}

	zerolog.DefaultContextLogger = &l
	globalLogger = l
}

// Map custom log level to zerolog level.
func mapLogLevel(level LogLevel) zerolog.Level {
	switch level {
	case LevelDebug:
		return zerolog.DebugLevel
	case LevelInfo:
		return zerolog.InfoLevel
	case LevelWarn:
		return zerolog.WarnLevel
	case LevelError:
		return zerolog.ErrorLevel
	case LevelFatal:
		return zerolog.FatalLevel
	default:
		return zerolog.InfoLevel
	}
}

// LogError structured error payload.
type LogError struct {
	Code    string
	Message string
	Err     error
	Detail  LogErrorDetail
}

// LogErrorDetail captures deeper error detail.
type LogErrorDetail struct {
	Error string
}

// MarshalZerologObject for structured logging with zerolog.
func (l LogError) MarshalZerologObject(e *zerolog.Event) {
	e.Str("code", l.Code).
		Str("message", l.Message).
		Str("error", l.Detail.Error)
}

// Info logs an informational message.
func Info(message string) {
	globalLogger.Info().
		Str("severity", "INFO").
		Str("logging.googleapis.com/trace", uuid.New().String()).
		Msg(message)
}

// Warn logs a warning message.
func Warn(err error) {
	globalLogger.Warn().
		Str("severity", "WARNING").
		Str("logging.googleapis.com/trace", uuid.New().String()).
		Str("message", err.Error()).
		Msg("warning")
}

// Error logs an structured application error.
func Error(message string, detail LogError) {
	globalLogger.Error().
		Str("severity", "ERROR").
		Str("logging.googleapis.com/trace", uuid.New().String()).
		Object("detail", detail).
		Msg(message)
}

// With adds context fields for request-specific logging and returns a ContextLogger
func With(fields map[string]string) ContextLogger {
	ctx := globalLogger.With()
	for k, v := range fields {
		ctx = ctx.Str(k, v)
	}
	return ContextLogger{ctx.Logger()}
}

// ContextLogger wraps zerolog.Logger to provide chainable methods with context
type ContextLogger struct {
	logger zerolog.Logger
}

// Info starts an info level log with context
func (cl ContextLogger) Info() *zerolog.Event {
	return cl.logger.Info().
		Str("severity", "INFO").
		Str("logging.googleapis.com/trace", uuid.New().String())
}

// Warn starts a warning level log with context
func (cl ContextLogger) Warn() *zerolog.Event {
	return cl.logger.Warn().
		Str("severity", "WARNING").
		Str("logging.googleapis.com/trace", uuid.New().String())
}

// Error starts an error level log with context
func (cl ContextLogger) Error() *zerolog.Event {
	return cl.logger.Error().
		Str("severity", "ERROR").
		Str("logging.googleapis.com/trace", uuid.New().String())
}

// Debug starts a debug level log with context
func (cl ContextLogger) Debug() *zerolog.Event {
	return cl.logger.Debug().
		Str("severity", "DEBUG").
		Str("logging.googleapis.com/trace", uuid.New().String())
}

// Logger returns the underlying zerolog.Logger for advanced usage
func (cl ContextLogger) Logger() zerolog.Logger {
	return cl.logger
}
