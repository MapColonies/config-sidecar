package log

import (
	"encoding/json"
	"fmt"
	stdlog "log"
	"os"
	"time"
)

type Logger struct {
	format   string
	logLevel LogLevel
}

type LogLevel int

const (
	DebugLevel LogLevel = iota
	InfoLevel
	ErrorLevel
	FatalLevel
)

var SuppressOutputForTests bool

func parseLogLevel(level string) LogLevel {
	switch level {
	case "debug":
		return DebugLevel
	case "info":
		return InfoLevel
	case "error":
		return ErrorLevel
	case "fatal":
		return FatalLevel
	default:
		return InfoLevel
	}
}

func New(format, level string) *Logger {
	return &Logger{format: format, logLevel: parseLogLevel(level)}
}
func (l *Logger) Debugf(format string, v ...interface{}) {
	l.logWithLevel(DebugLevel, "DEBUG", format, v...)
}

func (l *Logger) Infof(format string, v ...interface{}) {
	l.logWithLevel(InfoLevel, "INFO", format, v...)
}

func (l *Logger) Errorf(format string, v ...interface{}) {
	l.logWithLevel(ErrorLevel, "ERROR", format, v...)
}

func (l *Logger) logWithLevel(msgLevel LogLevel, level, format string, v ...interface{}) {
	if SuppressOutputForTests {
		return
	}
	if msgLevel < l.logLevel {
		return
	}
	msg := fmt.Sprintf(format, v...)
	if l.format == "json" {
		entry := map[string]interface{}{
			"timestamp": time.Now().Format(time.RFC3339Nano),
			"severity":  level,
			"message":   msg,
		}
		enc := json.NewEncoder(os.Stderr)
		_ = enc.Encode(entry)
	} else {
		stdlog.Printf("%s: %s", level, msg)
	}
}
