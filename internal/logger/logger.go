package logger

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// Level represents the severity of a log message.
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// Logger is the interface for structured logging used throughout the app.
type Logger interface {
	Debug(msg string, keysAndValues ...interface{})
	Info(msg string, keysAndValues ...interface{})
	Warn(msg string, keysAndValues ...interface{})
	Error(msg string, keysAndValues ...interface{})
	With(keysAndValues ...interface{}) Logger
}

// defaultLogger is the package-level logger instance.
var (
	defaultLogger Logger = newNoopLogger()
	mu            sync.RWMutex
)

// Init initialises the package-level logger.
// Call once from main before using Get().
func Init(levelStr string, verbose bool) error {
	lvl := parseLevel(levelStr)
	if verbose && lvl > LevelDebug {
		lvl = LevelDebug
	}
	mu.Lock()
	defer mu.Unlock()
	defaultLogger = newTextLogger(os.Stdout, lvl)
	return nil
}

// Get returns the package-level logger.
func Get() Logger {
	mu.RLock()
	defer mu.RUnlock()
	return defaultLogger
}

// --- text logger ---

type textLogger struct {
	out    io.Writer
	level  Level
	fields []interface{}
}

func newTextLogger(out io.Writer, level Level) Logger {
	return &textLogger{out: out, level: level}
}

func (l *textLogger) Debug(msg string, kvs ...interface{}) { l.log(LevelDebug, msg, kvs) }
func (l *textLogger) Info(msg string, kvs ...interface{})  { l.log(LevelInfo, msg, kvs) }
func (l *textLogger) Warn(msg string, kvs ...interface{})  { l.log(LevelWarn, msg, kvs) }
func (l *textLogger) Error(msg string, kvs ...interface{}) { l.log(LevelError, msg, kvs) }

func (l *textLogger) With(kvs ...interface{}) Logger {
	merged := append(l.fields, kvs...)
	return &textLogger{out: l.out, level: l.level, fields: merged}
}

func (l *textLogger) log(lvl Level, msg string, kvs []interface{}) {
	if lvl < l.level {
		return
	}
	ts := time.Now().Format("2006-01-02T15:04:05")
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s [%s] %s", ts, levelStr(lvl), msg))

	// Merge stored fields + call-site fields
	all := append(l.fields, kvs...)
	for i := 0; i+1 < len(all); i += 2 {
		sb.WriteString(fmt.Sprintf(" %v=%v", all[i], all[i+1]))
	}
	sb.WriteByte('\n')
	fmt.Fprint(l.out, sb.String())
}

func levelStr(l Level) string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO "
	case LevelWarn:
		return "WARN "
	case LevelError:
		return "ERROR"
	}
	return "?????"
}

func parseLevel(s string) Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelInfo
	}
}

// --- noop logger (used before Init is called) ---

type noopLogger struct{}

func newNoopLogger() Logger                                   { return &noopLogger{} }
func (n *noopLogger) Debug(string, ...interface{})            {}
func (n *noopLogger) Info(string, ...interface{})             {}
func (n *noopLogger) Warn(string, ...interface{})             {}
func (n *noopLogger) Error(string, ...interface{})            {}
func (n *noopLogger) With(...interface{}) Logger              { return n }
