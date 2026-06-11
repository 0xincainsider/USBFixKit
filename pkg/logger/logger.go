// Package logger provides structured logging for ForensicUSB.
// It supports multiple output levels, JSON and text formats,
// and optional file output with rotation capabilities.
package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Level represents the severity of a log message.
type Level int

const (
	// DebugLevel logs detailed debugging information.
	DebugLevel Level = iota
	// InfoLevel logs general operational information.
	InfoLevel
	// WarnLevel logs warnings that might need attention.
	WarnLevel
	// ErrorLevel logs errors that need investigation.
	ErrorLevel
	// SilentLevel disables all logging output.
	SilentLevel
)

// String returns the string representation of the log level.
func (l Level) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case SilentLevel:
		return "SILENT"
	default:
		return "UNKNOWN"
	}
}

// ParseLevel converts a string to a log level.
func ParseLevel(s string) (Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return DebugLevel, nil
	case "info":
		return InfoLevel, nil
	case "warn", "warning":
		return WarnLevel, nil
	case "error":
		return ErrorLevel, nil
	case "silent":
		return SilentLevel, nil
	default:
		return InfoLevel, fmt.Errorf("unknown log level: %s", s)
	}
}

// LogEntry represents a single structured log entry.
type LogEntry struct {
	Timestamp string         `json:"timestamp"`
	Level     string         `json:"level"`
	Message   string         `json:"message"`
	Module    string         `json:"module,omitempty"`
	Fields    map[string]any `json:"fields,omitempty"`
	Caller    string         `json:"caller,omitempty"`
}

// Logger provides structured logging capabilities.
type Logger struct {
	mu       sync.Mutex
	level    Level
	writer   io.Writer
	file     *os.File
	jsonMode bool
	module   string
}

// Option configures the logger.
type Option func(*Logger)

// WithLevel sets the minimum log level.
func WithLevel(level Level) Option {
	return func(l *Logger) {
		l.level = level
	}
}

// WithJSON enables JSON formatted output.
func WithJSON(enabled bool) Option {
	return func(l *Logger) {
		l.jsonMode = enabled
	}
}

// WithModule sets the module name for the logger.
func WithModule(module string) Option {
	return func(l *Logger) {
		l.module = module
	}
}

// WithFileOutput enables writing logs to a file.
func WithFileOutput(path string) Option {
	return func(l *Logger) {
		if path == "" {
			return
		}
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "error creating log directory: %v\n", err)
			return
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error opening log file: %v\n", err)
			return
		}
		l.file = f
		l.writer = io.MultiWriter(os.Stderr, f)
	}
}

// New creates a new Logger with the given options.
func New(opts ...Option) *Logger {
	l := &Logger{
		level:    InfoLevel,
		writer:   os.Stderr,
		jsonMode: false,
		module:   "forensicUSB",
	}

	for _, opt := range opts {
		opt(l)
	}

	return l
}

// Close closes the logger.
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// SetLevel updates the minimum log level at runtime.
func (l *Logger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// Debug logs a message at DEBUG level.
func (l *Logger) Debug(msg string, fields ...map[string]any) {
	l.log(DebugLevel, msg, fields...)
}

// Info logs a message at INFO level.
func (l *Logger) Info(msg string, fields ...map[string]any) {
	l.log(InfoLevel, msg, fields...)
}

// Warn logs a message at WARN level.
func (l *Logger) Warn(msg string, fields ...map[string]any) {
	l.log(WarnLevel, msg, fields...)
}

// Error logs a message at ERROR level.
func (l *Logger) Error(msg string, fields ...map[string]any) {
	l.log(ErrorLevel, msg, fields...)
}

// Debugf logs a formatted message at DEBUG level.
func (l *Logger) Debugf(format string, args ...any) {
	l.log(DebugLevel, fmt.Sprintf(format, args...))
}

// Infof logs a formatted message at INFO level.
func (l *Logger) Infof(format string, args ...any) {
	l.log(InfoLevel, fmt.Sprintf(format, args...))
}

// Warnf logs a formatted message at WARN level.
func (l *Logger) Warnf(format string, args ...any) {
	l.log(WarnLevel, fmt.Sprintf(format, args...))
}

// Errorf logs a formatted message at ERROR level.
func (l *Logger) Errorf(format string, args ...any) {
	l.log(ErrorLevel, fmt.Sprintf(format, args...))
}

func (l *Logger) log(level Level, msg string, fields ...map[string]any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if level < l.level {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     level.String(),
		Message:   msg,
		Module:    l.module,
	}
	if len(fields) > 0 && fields[0] != nil {
		entry.Fields = fields[0]
	}

	var output string
	if l.jsonMode {
		data, err := json.Marshal(entry)
		if err != nil {
			output = fmt.Sprintf("{\"error\":\"failed to marshal log entry: %v\"}", err)
		} else {
			output = string(data)
		}
	} else {
		output = l.formatText(entry)
	}

	fmt.Fprintln(l.writer, output)
}

func (l *Logger) formatText(entry LogEntry) string {
	levelColor := ""
	resetColor := ""
	if file, ok := l.writer.(*os.File); ok {
		if file.Fd() == os.Stderr.Fd() || file.Fd() == os.Stdout.Fd() {
			switch entry.Level {
			case "ERROR":
				levelColor = "\033[31m"
			case "WARN":
				levelColor = "\033[33m"
			case "INFO":
				levelColor = "\033[36m"
			case "DEBUG":
				levelColor = "\033[90m"
			}
			resetColor = "\033[0m"
		}
	}

	fields := ""
	if entry.Fields != nil {
		parts := make([]string, 0, len(entry.Fields))
		for k, v := range entry.Fields {
			parts = append(parts, fmt.Sprintf("%s=%v", k, v))
		}
		if len(parts) > 0 {
			fields = " [" + strings.Join(parts, ", ") + "]"
		}
	}

	return fmt.Sprintf("%s %s%-5s%s %s%s",
		entry.Timestamp,
		levelColor, entry.Level, resetColor,
		entry.Message,
		fields,
	)
}
