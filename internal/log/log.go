package log

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

type Format string

const (
	FormatText Format = "text"
	FormatJSON Format = "json"
)

func ParseFormat(s string) (Format, error) {
	switch Format(s) {
	case FormatText:
		return FormatText, nil
	case FormatJSON:
		return FormatJSON, nil
	default:
		return FormatText, fmt.Errorf("%q is not a valid log format", s)
	}
}

var Level = &slog.LevelVar{}

func Setup(level slog.Level, format Format, noColor bool) {
	Level.Set(level.Level())
	logger := slog.New(newHandler(os.Stderr, Level.Level(), format, noColor))
	slog.SetDefault(logger)
}

func ParseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(s) {
	case "error":
		return slog.LevelError, nil
	case "warn":
		return slog.LevelWarn, nil
	case "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	default:
		return slog.LevelInfo, fmt.Errorf("%q is not a valid log level", s)
	}
}
