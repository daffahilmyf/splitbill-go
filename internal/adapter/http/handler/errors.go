package handler

import (
	"net/http"

	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error string `json:"error" example:"invalid payload"`
}

func writeError(c *gin.Context, err error) {
	switch err {
	case domain.ErrNotFound:
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
	case domain.ErrUnauthorized:
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
	case domain.ErrInvalidInput:
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
	case domain.ErrConflict:
		c.JSON(http.StatusConflict, ErrorResponse{Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "internal error"})
	}
}
