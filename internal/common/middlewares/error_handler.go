package middlewares

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/your-org/gin_template/internal/common/utils"
)

// RecoveryAndErrorHandler recovers from panics and formats errors attached to gin.Context.
func RecoveryAndErrorHandler(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recovered",
					"panic", rec,
					"request_id", GetRequestID(c),
					"path", c.Request.URL.Path,
					"stack", string(debug.Stack()),
				)
				if !c.Writer.Written() {
					utils.Error(c, http.StatusInternalServerError, "Internal server error", nil)
				}
				c.Abort()
			}
		}()

		c.Next()

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}

		err := c.Errors.Last().Err
		handleError(c, logger, err)
	}
}

func handleError(c *gin.Context, logger *slog.Logger, err error) {
	var appErr *utils.AppError
	if errors.As(err, &appErr) {
		utils.Error(c, appErr.StatusCode, appErr.Message, appErr.Details)
		return
	}

	var valErrs validator.ValidationErrors
	if errors.As(err, &valErrs) {
		details := make([]map[string]string, 0, len(valErrs))
		for _, fe := range valErrs {
			details = append(details, map[string]string{
				"field":   fe.Field(),
				"tag":     fe.Tag(),
				"message": fmt.Sprintf("Field '%s' failed validation on '%s'", fe.Field(), fe.Tag()),
			})
		}
		utils.Error(c, http.StatusBadRequest, "Validation failed", details)
		return
	}

	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &syntaxErr) || errors.As(err, &typeErr) {
		utils.Error(c, http.StatusBadRequest, "Malformed JSON payload", err.Error())
		return
	}

	logger.Error("unhandled request error",
		"error", err,
		"request_id", GetRequestID(c),
		"path", c.Request.URL.Path,
	)
	utils.Error(c, http.StatusInternalServerError, "Internal server error", nil)
}

// RequestLogger logs HTTP requests using structured slog output.
func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		rawQuery := c.Request.URL.RawQuery

		c.Next()

		if rawQuery != "" {
			path = path + "?" + rawQuery
		}

		logger.Info("http request",
			"method", c.Request.Method,
			"path", path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
			"client_ip", c.ClientIP(),
			"request_id", GetRequestID(c),
		)
	}
}
