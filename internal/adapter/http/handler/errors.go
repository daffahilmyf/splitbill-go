package handler

import (
    "net/http"

    "github.com/daffahilmyf/split-bill-go/internal/domain"
    "github.com/gin-gonic/gin"
)

type errorResponse struct {
    Error string `json:"error"`
}

func writeError(c *gin.Context, err error) {
    switch err {
    case domain.ErrNotFound:
        c.JSON(http.StatusNotFound, errorResponse{Error: err.Error()})
    case domain.ErrUnauthorized:
        c.JSON(http.StatusUnauthorized, errorResponse{Error: err.Error()})
    case domain.ErrInvalidInput:
        c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
    case domain.ErrConflict:
        c.JSON(http.StatusConflict, errorResponse{Error: err.Error()})
    default:
        c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal error"})
    }
}
