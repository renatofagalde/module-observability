package logger

import "context"

type Fields map[string]any

type Logger interface {
	Info(ctx context.Context, msg string, fields Fields)
	Error(ctx context.Context, msg string, fields Fields)
}
