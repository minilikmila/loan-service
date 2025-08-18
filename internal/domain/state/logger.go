package state

// Logger interface for dependency injection
// This interface should be implemented by the platform layer (e.g., zap logger)
type Logger interface {
	Info(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
	Error(msg string, fields ...interface{})
	Fatal(msg string, fields ...interface{})
}
