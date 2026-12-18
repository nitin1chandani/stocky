package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nitin1chandani/stocky/internal/logger"
	"github.com/nitin1chandani/stocky/internal/service"
)

func handleError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	message := "internal server error"

	switch {
	case errors.Is(err, service.ErrInvalidInput):
		status = http.StatusBadRequest
		message = err.Error()

	case errors.Is(err, service.ErrUserNotFound),
		errors.Is(err, service.ErrStockNotFound):
		status = http.StatusNotFound
		message = err.Error()

	case errors.Is(err, service.ErrIdempotencyConflict):
		status = http.StatusConflict
		message = err.Error()

	case errors.Is(err, service.ErrPriceUnavailable):
		status = http.StatusServiceUnavailable
		message = err.Error()

	default:
		logger.FromContext(c).
			WithError(err).
			Error("request processing failed")
	}

	if status < http.StatusInternalServerError {
		logger.FromContext(c).WithError(err).Warn("request rejected")
	}

	c.JSON(status, gin.H{
		"error": message,
	})
}
