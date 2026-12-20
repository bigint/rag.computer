package logging

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

const ExitConfig = 78

const ExitInterrupted = 130

var announcer = slog.Default()

func Init() {
	InitTo(os.Stdout)
}

func InitTo(w io.Writer) {
	level := levelFrom(os.Getenv("BIGRAG_LOG"))
	slog.SetDefault(slog.New(handler(w, level)))
	announcer = slog.New(handler(w, slog.LevelInfo))
}

func Announce(msg string, args ...any) {
	announcer.Info(msg, args...)
}

func levelFrom(text string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(text)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	}
	return slog.LevelInfo
}

func handler(w io.Writer, level slog.Level) slog.Handler {
	if IsTerminal(os.Stdout) {
		return slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})
	}
	return slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level, ReplaceAttr: jsonKeys})
}

func jsonKeys(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return attr
	}
	switch attr.Key {
	case slog.TimeKey:
		return slog.String("timestamp", attr.Value.Time().UTC().Format("2006-01-02T15:04:05.000000Z"))
	case slog.MessageKey:
		attr.Key = "message"
	}
	return attr
}

func IsTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func ShutdownSignal() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-signals
		slog.Info("shutting down")
		cancel()
		<-signals
		slog.Warn("a second signal: exiting now")
		os.Exit(ExitInterrupted)
	}()
	return ctx
}
