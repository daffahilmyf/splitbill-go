package handler

import (
	"net/http"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/errcode"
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
	Email       string `json:"email" validate:"required,email,max=254" example:"user@example.com"`
	Password    string `json:"password" validate:"required,min=8,max=72" example:"strongpassword"`
	DisplayName string `json:"display_name" validate:"required,min=1,max=64" example:"Daffa"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=254" example:"user@example.com"`
	Password string `json:"password" validate:"required,min=8,max=72" example:"strongpassword"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required,min=16" example:"refresh_token"`
}

// Register godoc
// @Summary Register user
// @Description Register a new user and return tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Idempotency key"
// @Param request body RegisterRequest true "register payload"
// @Success 201 {object} AuthResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 409 {object} ErrorEnvelopeModel
// @Failure 429 {object} ErrorEnvelopeRateLimited
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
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

	writeData(c, http.StatusCreated, AuthResponse{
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
// @Success 200 {object} AuthResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 429 {object} ErrorEnvelopeRateLimited
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	tokens, err := h.uc.Login(c.Request.Context(), app.LoginInput{Email: req.Email, Password: req.Password})
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusOK, AuthResponse{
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
// @Success 200 {object} AuthResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 429 {object} ErrorEnvelopeRateLimited
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	tokens, err := h.uc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusOK, AuthResponse{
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
// @Success 200 {object} MeResponseEnvelope
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	user, err := h.uc.Me(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusOK, MeResponse{
		ID:          user.ID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
	})
}
