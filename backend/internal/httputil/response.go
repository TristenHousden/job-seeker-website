package httputil

import (
	"net/http"

	"job-seeker-api/internal/api"

	"github.com/gin-gonic/gin"
)

func Error(c *gin.Context, status int, errCode, message string) {
	c.JSON(status, api.ErrorResponse{
		Error:   &errCode,
		Message: &message,
	})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func Unauthorized(c *gin.Context, message string) {
	if message == "" {
		message = "Missing or invalid token"
	}
	Error(c, http.StatusUnauthorized, "unauthorized", message)
}

func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, "forbidden", message)
}

func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, "bad_request", message)
}

func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, "not_found", message)
}

func Conflict(c *gin.Context, message string) {
	Error(c, http.StatusConflict, "conflict", message)
}
