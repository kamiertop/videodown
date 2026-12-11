package logger

import (
	"io"
	"os"

	"github.com/rs/zerolog"
	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/kamiertop/videodown/internal/apppaths"
)

type Logger struct {
	zerolog.Logger
}

func New() *Logger {
	zerolog.SetGlobalLevel(zerolog.DebugLevel)

	if IsProdMode() {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}

	return &Logger{
		zerolog.New(logWriter()).With().Timestamp().CallerWithSkipFrameCount(3).Logger(),
	}
}

func (l *Logger) WithName(name string) *Logger {
	return &Logger{
		l.Logger.With().Str("name", name).Logger(),
	}
}

func logWriter() io.Writer {
	if IsProdMode() {
		root, err := apppaths.Directory()
		if err != nil {
			return os.Stderr
		}
		logPath, err := apppaths.Inside(root, "videodown.log")
		if err != nil {
			return os.Stderr
		}

		return &lumberjack.Logger{
			Filename:   logPath,
			MaxSize:    10, // MB
			MaxAge:     0,
			MaxBackups: 100,
			Compress:   true,
		}
	}

	return os.Stdout
}

func (l *Logger) Print(message string) {
	l.Logger.Print(message)
}

func (l *Logger) Trace(message string) {
	l.Logger.Trace().Msg(message)
}

func (l *Logger) Debug(message string) {
	l.Logger.Debug().Msg(message)
}

func (l *Logger) Info(message string) {
	l.Logger.Info().Msg(message)
}

func (l *Logger) Warning(message string) {
	l.Logger.Warn().Msg(message)
}

func (l *Logger) Error(message string) {
	l.Logger.Error().Msg(message)
}

func (l *Logger) Fatal(message string) {
	l.Logger.Fatal().Msg(message)
}
