package ginobs

import (
	"bytes"
	"context"
	"io"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/renatofagalde/module-observability/config"
	"github.com/renatofagalde/module-observability/logger"
	"github.com/renatofagalde/module-observability/redact"
	"github.com/renatofagalde/module-observability/requestid"
)

type bodyLogWriter struct {
	gin.ResponseWriter
	buf *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	if w.buf != nil {
		_, _ = w.buf.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

func shouldSkipBody(path string, skipPrefixes []string) bool {
	for _, p := range skipPrefixes {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

func clampBody(raw []byte, max int) []byte {
	if max <= 0 || len(raw) <= max {
		return raw
	}
	return raw[:max]
}

func Middleware(cfg config.Config, log logger.Logger) gin.HandlerFunc {
	if cfg.RequestIDHeader == "" {
		cfg.RequestIDHeader = "X-Request-ID"
	}

	return func(c *gin.Context) {
		startedAt := time.Now()
		ctx := context.Background()

		rid := requestid.NormalizeOrGenerate(c.GetHeader(cfg.RequestIDHeader))
		c.Writer.Header().Set(cfg.RequestIDHeader, rid)
		c.Set("request_id", rid)

		path := c.Request.URL.Path
		skipBody := shouldSkipBody(path, cfg.SkipBodyPaths)

		var reqBody []byte
		if cfg.LogRequestBody && !skipBody && c.Request.Body != nil {
			body, _ := io.ReadAll(c.Request.Body)
			reqBody = clampBody(body, cfg.MaxBodyBytes)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
		}

		var respBuf *bytes.Buffer
		if cfg.LogResponseBody && !skipBody {
			respBuf = bytes.NewBufferString("")
			c.Writer = &bodyLogWriter{ResponseWriter: c.Writer, buf: respBuf}
		}

		c.Next()

		finishedAt := time.Now()
		duration := finishedAt.Sub(startedAt)
		status := c.Writer.Status()

		logBodies := !skipBody && (!cfg.OnlyLogBodyOnError || status >= 400)

		req := map[string]any{
			"id":     rid,
			"method": c.Request.Method,
			"path":   path,
			"ip":     c.ClientIP(),
		}

		if cfg.LogHeaders {
			req["headers"] = redact.Headers(c.Request.Header, cfg.MaskedHeaders)
		}
		if logBodies && cfg.LogRequestBody {
			req["body"] = redact.Body(reqBody)
		}

		resp := map[string]any{
			"status": status,
		}
		if logBodies && cfg.LogResponseBody && respBuf != nil {
			respBody := clampBody(respBuf.Bytes(), cfg.MaxBodyBytes)
			resp["body"] = redact.Body(respBody)
		}

		fields := logger.Fields{
			"timestamp": map[string]any{
				"started_at":  startedAt.Format(time.RFC3339Nano),
				"finished_at": finishedAt.Format(time.RFC3339Nano),
				"duration_ms": float64(duration.Microseconds()) / 1000.0,
			},
			"request":  req,
			"response": resp,
		}

		if status >= 400 {
			log.Error(ctx, "http_request", fields)
			return
		}
		log.Info(ctx, "http_request", fields)
	}
}
