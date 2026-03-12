package handler

import (
	"net/http"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/middleware"
	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type ExpenseHandler struct {
	uc       app.ExpenseUsecase
	validate *validator.Validate
}

func NewExpenseHandler(uc app.ExpenseUsecase) *ExpenseHandler {
	return &ExpenseHandler{uc: uc, validate: validator.New()}
}

type CreateExpenseRequest struct {
	PaidByUser  string               `json:"paid_by_user" validate:"required" example:"usr_123"`
	AmountCents int64                `json:"amount_cents" validate:"required" example:"120000"`
	Description string               `json:"description" validate:"required" example:"Dinner"`
	IncurredAt  int64                `json:"incurred_at" validate:"required" example:"1700000000"`
	Splits      []CreateSplitRequest `json:"splits" validate:"required,min=1,dive"`
}

type CreateSplitRequest struct {
	UserID      string `json:"user_id" validate:"required" example:"usr_123"`
	AmountCents int64  `json:"amount_cents" validate:"required" example:"60000"`
}

// CreateExpense godoc
// @Summary Create expense
// @Tags expenses
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Param request body CreateExpenseRequest true "create expense payload"
// @Success 201 {object} ExpenseModel
// @Failure 400 {object} ErrorBadRequest
// @Failure 401 {object} ErrorUnauthorized
// @Failure 404 {object} ErrorNotFound
// @Failure 500 {object} ErrorInternal
// @Router /v1/groups/{id}/expenses [post]
func (h *ExpenseHandler) CreateExpense(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	var req CreateExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}
	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}

	splits := make([]app.SplitInput, 0, len(req.Splits))
	for _, s := range req.Splits {
		splits = append(splits, app.SplitInput{UserID: s.UserID, AmountCents: s.AmountCents})
	}

	expense, err := h.uc.CreateExpense(c.Request.Context(), userID, app.CreateExpenseInput{
		GroupID:     c.Param("id"),
		PaidByUser:  req.PaidByUser,
		AmountCents: req.AmountCents,
		Description: req.Description,
		IncurredAt:  req.IncurredAt,
		Splits:      splits,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, expense)
}

// ListExpenses godoc
// @Summary List expenses
// @Tags expenses
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Success 200 {array} ExpenseModel
// @Failure 401 {object} ErrorUnauthorized
// @Failure 404 {object} ErrorNotFound
// @Failure 500 {object} ErrorInternal
// @Router /v1/groups/{id}/expenses [get]
func (h *ExpenseHandler) ListExpenses(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	expenses, err := h.uc.ListExpenses(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, expenses)
}

// GetBalances godoc
// @Summary Get balances
// @Tags expenses
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Success 200 {array} BalanceModel
// @Failure 401 {object} ErrorUnauthorized
// @Failure 404 {object} ErrorNotFound
// @Failure 500 {object} ErrorInternal
// @Router /v1/groups/{id}/balances [get]
func (h *ExpenseHandler) GetBalances(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	balances, err := h.uc.GetBalances(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, balances)
}
