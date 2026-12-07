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
	slog.Error("request failed", "status", statusCode, "error", message)
	c.AbortWithStatusJSON(statusCode, errorResponse{message})
}

func newBindingErrorResponse(c *gin.Context, err error) {
	var val validator.ValidationErrors
	if errors.As(err, &val) {
		field := strings.ToLower(val[0].Field())
		message := "invalid request body"

		if val[0].Tag() == "required" {
			message = field + " is required"
		}

		slog.Warn("request failed", "status", http.StatusBadRequest, "field", field, "tag", val[0].Tag())
		c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{message})
		return
	}

	slog.Warn("request failed", "status", http.StatusBadRequest, "err", err)
	c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{"invalid request body"})
}

func newInternalErrorResponse(c *gin.Context, err error) {
	slog.Error("request failed", "status", http.StatusInternalServerError, "err", err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{"internal server error"})
}
