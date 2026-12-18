package logger

import (
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

const requestLoggerKey = "request_logger"

func RequestLogger(log *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		requestID := uuid.NewString()

		c.Header("X-Request-ID", requestID)

		entry := log.WithFields(logrus.Fields{
			"request_id": requestID,
			"method":     c.Request.Method,
		})

		c.Set(requestLoggerKey, entry)

		ctx := WithContext(c.Request.Context(), entry)
		c.Request = c.Request.WithContext(ctx)

		c.Next()

		status := c.Writer.Status()

		entry = entry.WithFields(logrus.Fields{
			"path":        c.FullPath(),
			"status":      status,
			"duration_ms": float64(time.Since(start)) / float64(time.Millisecond),
			"size_bytes":  c.Writer.Size(),
		})

		switch {
		case status >= 500:
			entry.Error("request completed")
		case status >= 400:
			entry.Warn("request completed")
		default:
			entry.Info("request completed")
		}
	}
}

func FromContext(c *gin.Context) *logrus.Entry {
	if value, exists := c.Get(requestLoggerKey); exists {
		if entry, ok := value.(*logrus.Entry); ok {
			return entry
		}
	}

	return logrus.NewEntry(logrus.StandardLogger())
}

func Recovery(log *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				entry := logrus.NewEntry(log)

				if value, exists := c.Get(requestLoggerKey); exists {
					if requestEntry, ok := value.(*logrus.Entry); ok {
						entry = requestEntry
					}
				}

				entry.WithFields(logrus.Fields{
					"panic": recovered,
					"stack": string(debug.Stack()),
				}).Error("panic recovered")

				c.AbortWithStatusJSON(
					http.StatusInternalServerError,
					gin.H{
						"error": "internal server error",
					},
				)
			}
		}()

		c.Next()
	}
}
