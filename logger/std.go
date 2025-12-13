package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type stdLogger struct{}

func Std() Logger { return &stdLogger{} }

func (l *stdLogger) Info(ctx context.Context, msg string, fields Fields) {
	l.print("INFO", msg, fields)
}
func (l *stdLogger) Error(ctx context.Context, msg string, fields Fields) {
	l.print("ERROR", msg, fields)
}

func (l *stdLogger) print(level, msg string, fields Fields) {
	payload := map[string]any{
		"level": level,
		"msg":   msg,
		"ts":    time.Now().Format(time.RFC3339Nano),
	}
	for k, v := range fields {
		payload[k] = v
	}

	b, _ := json.MarshalIndent(payload, "", "  ")
	fmt.Println(string(b))
}
