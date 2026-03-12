package handler

import (
    "net/http"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/http/middleware"
    "github.com/daffahilmyf/split-bill-go/internal/app"
    "github.com/gin-gonic/gin"
    "github.com/go-playground/validator/v10"
)

type AuthHandler struct {
    uc       app.AuthUsecase
    validate *validator.Validate
}

func NewAuthHandler(uc app.AuthUsecase) *AuthHandler {
    return &AuthHandler{uc: uc, validate: validator.New()}
}

type registerRequest struct {
    Email       string `json:"email" validate:"required,email"`
    Password    string `json:"password" validate:"required,min=8"`
    DisplayName string `json:"display_name" validate:"required"`
}

type loginRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required"`
}

type refreshRequest struct {
    RefreshToken string `json:"refresh_token" validate:"required"`
}

type authResponse struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    ExpiresInSec int    `json:"expires_in_sec"`
}

func (h *AuthHandler) Register(c *gin.Context) {
    var req registerRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }
    if err := h.validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }

    tokens, err := h.uc.Register(c.Request.Context(), app.RegisterInput{
        Email:       req.Email,
        Password:    req.Password,
        DisplayName: req.DisplayName,
    })
    if err != nil {
        writeError(c, err)
        return
    }

    c.JSON(http.StatusCreated, authResponse{
        AccessToken:  tokens.AccessToken,
        RefreshToken: tokens.RefreshToken,
        ExpiresInSec: tokens.ExpiresInSec,
    })
}

func (h *AuthHandler) Login(c *gin.Context) {
    var req loginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }
    if err := h.validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }

    tokens, err := h.uc.Login(c.Request.Context(), app.LoginInput{Email: req.Email, Password: req.Password})
    if err != nil {
        writeError(c, err)
        return
    }

    c.JSON(http.StatusOK, authResponse{
        AccessToken:  tokens.AccessToken,
        RefreshToken: tokens.RefreshToken,
        ExpiresInSec: tokens.ExpiresInSec,
    })
}

func (h *AuthHandler) Refresh(c *gin.Context) {
    var req refreshRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }
    if err := h.validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }

    tokens, err := h.uc.Refresh(c.Request.Context(), req.RefreshToken)
    if err != nil {
        writeError(c, err)
        return
    }

    c.JSON(http.StatusOK, authResponse{
        AccessToken:  tokens.AccessToken,
        RefreshToken: tokens.RefreshToken,
        ExpiresInSec: tokens.ExpiresInSec,
    })
}

func (h *AuthHandler) Me(c *gin.Context) {
    userID, ok := middleware.UserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
        return
    }

    user, err := h.uc.Me(c.Request.Context(), userID)
    if err != nil {
        writeError(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "id":           user.ID,
        "email":        user.Email,
        "display_name": user.DisplayName,
    })
}
