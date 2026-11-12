package server


import (
	"context"
	"log/slog"
	"os"
	"io"
	"gopkg.in/natefinch/lumberjack.v2"
)

type LoggerEvent struct {
	Level   string
	Message string
}

type Logger struct {
	LogObj *slog.Logger
	EventChan chan LoggerEvent
	Ctx context.Context
}

func NewLogEvent(level, message string) LoggerEvent {
	return LoggerEvent{
		Level:   level,
		Message: message,
	}
}

func NewLogger(ctx context.Context, eventChan chan LoggerEvent) *Logger {
	logRotator := &lumberjack.Logger{
		Filename:   "/var/log/discord/app.log",
		MaxSize:    100,   // Max size in MB
		MaxBackups: 5,     // Number of backups
		MaxAge:     30,    // Days
		Compress:   true,  // Enable compression
	}

	multiWriter := slog.NewTextHandler(
		io.MultiWriter(os.Stdout, logRotator),
		&slog.HandlerOptions{
			AddSource: false,
			Level:     slog.LevelInfo,
		},
	)

	logger := slog.New(multiWriter)

	// logger.InfoContext(context.Background(), "Application started", slog.String("env", "production"))
	// logger.Warn("High memory usage", slog.Float64("memory_usage", 90.5))
	// logger.Error("Database connection failed", slog.String("error", "timeout"))
	return &Logger{
		LogObj: logger,
		EventChan: eventChan,
		Ctx: ctx,
	}
}


func(logObj *Logger) StartLogging() {
	for {
		select {
		case event := <-logObj.EventChan:
			switch event.Level {
			case "INFO":
				logObj.LogObj.Info( event.Message)
			case "WARN":
				logObj.LogObj.Warn( event.Message)
			case "ERROR":
				logObj.LogObj.Error( event.Message)
			default:
				logObj.LogObj.Info( event.Message)
			}
		case <-logObj.Ctx.Done():
			return
		}
	}
}