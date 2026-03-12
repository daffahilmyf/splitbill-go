package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/errcode"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

const (
	defaultLimit = 50
	maxLimit     = 200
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

type PaginationParams struct {
	Limit  int
	Offset int
}

type APIError struct {
	Code    string `json:"code" example:"invalid_input"`
	Message string `json:"message" example:"invalid input"`
	Details any    `json:"details,omitempty"`
}

type ErrorEnvelope struct {
	Error APIError `json:"error"`
	Meta  *Meta    `json:"meta,omitempty"`
}

type ValidationErrorDetail struct {
	Field string `json:"field" example:"limit"`
	Rule  string `json:"rule" example:"max"`
	Param string `json:"param,omitempty" example:"200"`
}

func writeData(c *gin.Context, status int, data any) {
	meta := metaWithRequestID(c, nil)
	c.JSON(status, Envelope{Data: data, Meta: meta})
}

func writeDataWithMeta(c *gin.Context, status int, data any, meta *Meta) {
	meta = metaWithRequestID(c, meta)
	c.JSON(status, Envelope{Data: data, Meta: meta})
}

func writeErrorResponse(c *gin.Context, status int, code, message string, details any) {
	meta := metaWithRequestID(c, nil)
	c.JSON(status, ErrorEnvelope{Error: APIError{Code: code, Message: message, Details: details}, Meta: meta})
}

func writeFieldError(c *gin.Context, field, rule, param string) {
	detail := ValidationErrorDetail{Field: field, Rule: rule, Param: param}
	writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInvalidInput, errcode.MsgInvalidInput, []ValidationErrorDetail{detail})
}

func validateUUIDParam(c *gin.Context, field, value string) bool {
	if _, err := uuid.Parse(value); err != nil {
		writeFieldError(c, field, "uuid", "")
		return false
	}
	return true
}

func parsePagination(c *gin.Context) (PaginationParams, bool) {
	limit := defaultLimit
	offset := 0

	if v := c.Query("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInvalidInput, errcode.MsgInvalidInput, []ValidationErrorDetail{{Field: "limit", Rule: "int"}})
			return PaginationParams{}, false
		}
		if n < 1 {
			writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInvalidInput, errcode.MsgInvalidInput, []ValidationErrorDetail{{Field: "limit", Rule: "min", Param: "1"}})
			return PaginationParams{}, false
		}
		if n > maxLimit {
			writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInvalidInput, errcode.MsgInvalidInput, []ValidationErrorDetail{{Field: "limit", Rule: "max", Param: strconv.Itoa(maxLimit)}})
			return PaginationParams{}, false
		}
		limit = n
	}

	if v := c.Query("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInvalidInput, errcode.MsgInvalidInput, []ValidationErrorDetail{{Field: "offset", Rule: "int"}})
			return PaginationParams{}, false
		}
		if n < 0 {
			writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInvalidInput, errcode.MsgInvalidInput, []ValidationErrorDetail{{Field: "offset", Rule: "min", Param: "0"}})
			return PaginationParams{}, false
		}
		offset = n
	}

	return PaginationParams{Limit: limit, Offset: offset}, true
}

func metaWithPagination(c *gin.Context, params PaginationParams, total int) *Meta {
	meta := &Meta{
		Pagination: &Pagination{Limit: params.Limit, Offset: params.Offset, Total: total},
	}
	return metaWithRequestID(c, meta)
}

func metaWithRequestID(c *gin.Context, meta *Meta) *Meta {
	if c == nil {
		return meta
	}
	if v, ok := c.Get("request_id"); ok {
		if rid, ok := v.(string); ok && rid != "" {
			if meta == nil {
				meta = &Meta{}
			}
			meta.RequestID = rid
		}
	}
	return meta
}

func writeValidationError(c *gin.Context, err error) {
	verrs, ok := err.(validator.ValidationErrors)
	if !ok {
		writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInvalidInput, errcode.MsgInvalidInput, nil)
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

	writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInvalidInput, errcode.MsgInvalidInput, details)
}

func writeBindError(c *gin.Context) {
	writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInvalidJSON, errcode.MsgInvalidJSON, nil)
}

func writeError(c *gin.Context, err error) {
	switch err {
	case domain.ErrNotFound:
		writeErrorResponse(c, http.StatusNotFound, errcode.CodeNotFound, errcode.MsgNotFound, nil)
	case domain.ErrUnauthorized:
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
	case domain.ErrInvalidInput:
		writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInvalidInput, errcode.MsgInvalidInput, nil)
	case domain.ErrConflict:
		writeErrorResponse(c, http.StatusConflict, errcode.CodeConflict, errcode.MsgConflict, nil)
	case domain.ErrForbidden:
		writeErrorResponse(c, http.StatusForbidden, errcode.CodeForbidden, errcode.MsgForbidden, nil)
	case domain.ErrOwnerTransfer:
		writeErrorResponse(c, http.StatusConflict, errcode.CodeOwnerTransferRequired, errcode.MsgOwnerTransferRequired, nil)
	case domain.ErrOwnerRemove:
		writeErrorResponse(c, http.StatusConflict, errcode.CodeOwnerRemoveForbidden, errcode.MsgOwnerRemoveForbidden, nil)
	case domain.ErrInviteAccepted:
		writeErrorResponse(c, http.StatusConflict, errcode.CodeInviteAlreadyAccepted, errcode.MsgInviteAlreadyAccepted, nil)
	case domain.ErrInviteSelf:
		writeErrorResponse(c, http.StatusBadRequest, errcode.CodeInviteSelfForbidden, errcode.MsgInviteSelfForbidden, nil)
	default:
		writeErrorResponse(c, http.StatusInternalServerError, errcode.CodeInternal, errcode.MsgInternal, nil)
	}
}
