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

type RegisterRequest struct {
	Email       string `json:"email" validate:"required,email" example:"user@example.com"`
	Password    string `json:"password" validate:"required,min=8" example:"strongpassword"`
	DisplayName string `json:"display_name" validate:"required" example:"Daffa"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email" example:"user@example.com"`
	Password string `json:"password" validate:"required" example:"strongpassword"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required" example:"refresh_token"`
}

type AuthResponse struct {
	AccessToken  string `json:"access_token" example:"access_token"`
	RefreshToken string `json:"refresh_token" example:"refresh_token"`
	TokenType    string `json:"token_type" example:"Bearer"`
	ExpiresInSec int    `json:"expires_in_sec" example:"900"`
}

type MeResponse struct {
	ID          string `json:"id" example:"usr_123"`
	Email       string `json:"email" example:"user@example.com"`
	DisplayName string `json:"display_name" example:"Daffa"`
}

// Register godoc
// @Summary Register user
// @Description Register a new user and return tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "register payload"
// @Success 201 {object} AuthResponse
// @Failure 400 {object} ErrorBadRequest
// @Failure 409 {object} ErrorConflict
// @Failure 500 {object} ErrorInternal
// @Router /v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}
	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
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

	c.JSON(http.StatusCreated, AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		TokenType:    "Bearer",
		ExpiresInSec: tokens.ExpiresInSec,
	})
}

// Login godoc
// @Summary Login
// @Description Login and return tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "login payload"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} ErrorBadRequest
// @Failure 401 {object} ErrorUnauthorized
// @Failure 500 {object} ErrorInternal
// @Router /v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}
	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}

	tokens, err := h.uc.Login(c.Request.Context(), app.LoginInput{Email: req.Email, Password: req.Password})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		TokenType:    "Bearer",
		ExpiresInSec: tokens.ExpiresInSec,
	})
}

// Refresh godoc
// @Summary Refresh token
// @Description Refresh access token using refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RefreshRequest true "refresh payload"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} ErrorBadRequest
// @Failure 401 {object} ErrorUnauthorized
// @Failure 500 {object} ErrorInternal
// @Router /v1/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}
	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}

	tokens, err := h.uc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		TokenType:    "Bearer",
		ExpiresInSec: tokens.ExpiresInSec,
	})
}

// Me godoc
// @Summary Get current user
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} MeResponse
// @Failure 401 {object} ErrorUnauthorized
// @Failure 500 {object} ErrorInternal
// @Router /v1/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	user, err := h.uc.Me(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, MeResponse{
		ID:          user.ID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
	})
}
