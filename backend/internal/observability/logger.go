package observability

import (
	"encoding/json"
	"io"
	"log"
)

type Logger interface {
	Info(msg string, fields map[string]any)
	Error(msg string, fields map[string]any)
}

type stdLogger struct {
	inner *log.Logger
}

func NewLogger(w io.Writer) Logger {
	return &stdLogger{inner: log.New(w, "", log.LstdFlags)}
}

func (l *stdLogger) Info(msg string, fields map[string]any) {
	l.log("INFO", msg, fields)
}

func (l *stdLogger) Error(msg string, fields map[string]any) {
	l.log("ERROR", msg, fields)
}

func (l *stdLogger) log(level, msg string, fields map[string]any) {
	payload := map[string]any{"level": level, "message": msg}
	for k, v := range fields {
		payload[k] = v
	}
	b, err := json.Marshal(payload)
	if err != nil {
		l.inner.Printf("level=%s message=%s", level, msg)
		return
	}
	l.inner.Print(string(b))
}
