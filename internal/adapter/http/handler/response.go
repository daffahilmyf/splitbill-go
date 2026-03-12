package handler

import (
	"net/http"
	"strings"

	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Envelope struct {
	Data any   `json:"data"`
	Meta *Meta `json:"meta,omitempty"`
}

type Meta struct {
	RequestID  string      `json:"request_id,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

type Pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Total  int `json:"total"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

type ErrorEnvelope struct {
	Error APIError `json:"error"`
}

type ValidationErrorDetail struct {
	Field string `json:"field"`
	Rule  string `json:"rule"`
	Param string `json:"param,omitempty"`
}

func writeData(c *gin.Context, status int, data any) {
	var meta *Meta
	if v, ok := c.Get("request_id"); ok {
		if rid, ok := v.(string); ok && rid != "" {
			meta = &Meta{RequestID: rid}
		}
	}
	c.JSON(status, Envelope{Data: data, Meta: meta})
}

func writeErrorResponse(c *gin.Context, status int, code, message string, details any) {
	c.JSON(status, ErrorEnvelope{Error: APIError{Code: code, Message: message, Details: details}})
}

func writeValidationError(c *gin.Context, err error) {
	verrs, ok := err.(validator.ValidationErrors)
	if !ok {
		writeErrorResponse(c, http.StatusBadRequest, "invalid_input", "invalid payload", nil)
		return
	}

	details := make([]ValidationErrorDetail, 0, len(verrs))
	for _, fe := range verrs {
		details = append(details, ValidationErrorDetail{
			Field: strings.ToLower(fe.Field()),
			Rule:  fe.Tag(),
			Param: fe.Param(),
		})
	}

	writeErrorResponse(c, http.StatusBadRequest, "invalid_input", "invalid payload", details)
}

func writeBindError(c *gin.Context) {
	writeErrorResponse(c, http.StatusBadRequest, "invalid_json", "invalid JSON payload", nil)
}

func writeError(c *gin.Context, err error) {
	switch err {
	case domain.ErrNotFound:
		writeErrorResponse(c, http.StatusNotFound, "not_found", err.Error(), nil)
	case domain.ErrUnauthorized:
		writeErrorResponse(c, http.StatusUnauthorized, "unauthorized", err.Error(), nil)
	case domain.ErrInvalidInput:
		writeErrorResponse(c, http.StatusBadRequest, "invalid_input", err.Error(), nil)
	case domain.ErrConflict:
		writeErrorResponse(c, http.StatusConflict, "conflict", err.Error(), nil)
	default:
		writeErrorResponse(c, http.StatusInternalServerError, "internal", "internal error", nil)
	}
}
