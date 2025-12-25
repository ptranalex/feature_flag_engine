package ffx

// Logger is a minimal structured logger interface.
//
// Implementations should treat kv as alternating key/value pairs.
type Logger interface {
	Debug(msg string, kv ...any)
	Info(msg string, kv ...any)
	Warn(msg string, kv ...any)
	Error(msg string, kv ...any)
}

type nopLogger struct{}

func (nopLogger) Debug(string, ...any) {}
func (nopLogger) Info(string, ...any)  {}
func (nopLogger) Warn(string, ...any)  {}
func (nopLogger) Error(string, ...any) {}

func defaultLogger(l Logger) Logger {
	if l == nil {
		return nopLogger{}
	}
	return l
}


