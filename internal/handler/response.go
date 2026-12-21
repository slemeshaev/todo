package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type statusResponse struct {
	Status string `json:"status"`
}

type errorResponse struct {
	Message string `json:"message"`
}

func newErrorResponse(c *gin.Context, statusCode int, message string) {
	switch {
	case statusCode >= 400 && statusCode < 500:
		slog.Warn("request failed", "status", statusCode, "request_id", c.GetString(requestIDCtx), "err", message)
	case statusCode >= 500 && statusCode < 600:
		slog.Error("request failed", "status", statusCode, "request_id", c.GetString(requestIDCtx), "err", message)
	default:
		slog.Info("request failed", "status", statusCode, "request_id", c.GetString(requestIDCtx), "err", message)
	}

	c.AbortWithStatusJSON(statusCode, errorResponse{message})
}

func newBindingErrorResponse(c *gin.Context, err error) {
	var val validator.ValidationErrors
	if errors.As(err, &val) {
		field := strings.ToLower(val[0].Field())
		message := "invalid request body"

		switch val[0].Tag() {
		case "required":
			message = field + " is required"
		case "max":
			message = field + " must be at most " + val[0].Param() + " characters"
		}

		slog.Warn("request failed", "status", http.StatusBadRequest, "request_id", c.GetString(requestIDCtx), "field", field, "tag", val[0].Tag())
		c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{message})
		return
	}

	slog.Warn("request failed", "status", http.StatusBadRequest, "request_id", c.GetString(requestIDCtx), "err", err)
	c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{"invalid request body"})
}

func newInternalErrorResponse(c *gin.Context, err error) {
	slog.Error("request failed", "status", http.StatusInternalServerError, "request_id", c.GetString(requestIDCtx), "err", err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{"internal server error"})
}
