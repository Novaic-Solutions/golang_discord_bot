package server


import (
	"context"
	"log/slog"
	"os"
	"io"

	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger struct {
	LogObj *slog.Logger

}

func main() {
	logRotator := &lumberjack.Logger{
		Filename:   "/var/log/discord/app.log",
		MaxSize:    100,   // Max size in MB
		MaxBackups: 5,     // Number of backups
		MaxAge:     30,    // Days
		Compress:   true,  // Enable compression
	}

	multiWriter := slog.NewJSONHandler(
		io.MultiWriter(os.Stdout, logRotator),
		&slog.HandlerOptions{
			AddSource: true,
			Level:     slog.LevelInfo,
		},
	)

	logger := slog.New(multiWriter)

	logger.InfoContext(context.Background(), "Application started", slog.String("env", "production"))
	logger.Warn("High memory usage", slog.Float64("memory_usage", 90.5))
	logger.Error("Database connection failed", slog.String("error", "timeout"))
}