package logger

import (
	"fmt"
	"loan-service/internal/domain/state"

	"go.uber.org/zap"
)

// LoggerAdapter adapts zap.Logger to state.Logger interface
type LoggerAdapter struct {
	logger *zap.Logger
}

// NewLoggerAdapter creates a new logger adapter
func NewLoggerAdapter(zapLogger *zap.Logger) state.Logger {
	return &LoggerAdapter{
		logger: zapLogger,
	}
}

func (l *LoggerAdapter) Info(msg string, fields ...interface{}) {
	l.logger.Info(msg, l.convertFields(fields)...)
}

func (l *LoggerAdapter) Warn(msg string, fields ...interface{}) {
	l.logger.Warn(msg, l.convertFields(fields)...)
}

func (l *LoggerAdapter) Error(msg string, fields ...interface{}) {
	l.logger.Error(msg, l.convertFields(fields)...)
}

func (l *LoggerAdapter) Fatal(msg string, fields ...interface{}) {
	l.logger.Fatal(msg, l.convertFields(fields)...)
}

func (l *LoggerAdapter) convertFields(fields []interface{}) []zap.Field {
	if len(fields) == 0 {
		return nil
	}

	var zapFields []zap.Field
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			zapFields = append(zapFields, zap.Any(fmt.Sprintf("%v", fields[i]), fields[i+1]))
		}
	}
	return zapFields
}
