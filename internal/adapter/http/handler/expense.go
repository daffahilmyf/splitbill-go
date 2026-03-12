package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/errcode"
	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/middleware"
	"github.com/daffahilmyf/split-bill-go/internal/app"
)

type ExpenseHandler struct {
	uc       app.ExpenseUsecase
	validate *validator.Validate
}

func NewExpenseHandler(uc app.ExpenseUsecase) *ExpenseHandler {
	return &ExpenseHandler{uc: uc, validate: validator.New()}
}

type CreateExpenseRequest struct {
	PaidByUser   string               `json:"paid_by_user" validate:"required,uuid4" example:"usr_123"`
	AmountCents  int64                `json:"amount_cents" validate:"required,gt=0" example:"120000"`
	Description  string               `json:"description" validate:"required,min=1,max=255" example:"Dinner"`
	IncurredAt   int64                `json:"incurred_at" validate:"omitempty,gt=0" example:"1700000000"`
	SplitMode    string               `json:"split_mode" validate:"omitempty,oneof=equal custom" example:"custom"`
	Participants []string             `json:"participants" validate:"omitempty,min=1,dive,uuid4"`
	Splits       []CreateSplitRequest `json:"splits" validate:"omitempty,min=1,dive"`
}

type CreateSplitRequest struct {
	UserID      string `json:"user_id" validate:"required,uuid4" example:"usr_123"`
	AmountCents int64  `json:"amount_cents" validate:"required,gt=0" example:"60000"`
}

type CreateItemizedExpenseRequest struct {
	PaidByUser  string                     `json:"paid_by_user" validate:"required,uuid4" example:"usr_123"`
	Description string                     `json:"description" validate:"required,min=1,max=255" example:"Dinner"`
	IncurredAt  int64                      `json:"incurred_at" validate:"omitempty,gt=0" example:"1700000000"`
	Items       []CreateExpenseItemRequest `json:"items" validate:"required,min=1,dive"`
}

type CreateExpenseItemRequest struct {
	Name         string   `json:"name" validate:"required,min=1,max=255" example:"Pizza"`
	Quantity     int      `json:"quantity" validate:"omitempty,gt=0" example:"2"`
	AmountCents  int64    `json:"amount_cents" validate:"required,gt=0" example:"50000"`
	Participants []string `json:"participants" validate:"required,min=1,dive,uuid4"`
}
type CreatePaymentRequest struct {
	PayerID     string `json:"payer_id" validate:"required,uuid4" example:"usr_123"`
	PayeeID     string `json:"payee_id" validate:"required,uuid4" example:"usr_456"`
	AmountCents int64  `json:"amount_cents" validate:"required,gt=0" example:"5000"`
	PaidAt      int64  `json:"paid_at" validate:"omitempty,gt=0" example:"1700000000"`
} // CreateExpense godoc
// @Summary Create expense
// @Tags expenses
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Idempotency key"
// @Security BearerAuth
// @Param id path string true "group id"
// @Param request body CreateExpenseRequest true "create expense payload"
// @Success 201 {object} ExpenseResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/expenses [post]
func (h *ExpenseHandler) CreateExpense(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	var req CreateExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	splitMode := strings.ToLower(strings.TrimSpace(req.SplitMode))
	if splitMode == "" {
		splitMode = "custom"
	}
	switch splitMode {
	case "custom":
		if len(req.Splits) == 0 {
			writeFieldError(c, "splits", "required", "")
			return
		}
	case "equal":
		if len(req.Participants) == 0 {
			writeFieldError(c, "participants", "required", "")
			return
		}
	default:
		writeFieldError(c, "split_mode", "oneof", "equal custom")
		return
	}

	splits := make([]app.SplitInput, 0, len(req.Splits))
	for _, s := range req.Splits {
		splits = append(splits, app.SplitInput{UserID: s.UserID, AmountCents: s.AmountCents})
	}

	expense, err := h.uc.CreateExpense(c.Request.Context(), userID, app.CreateExpenseInput{
		GroupID:      groupID,
		PaidByUser:   req.PaidByUser,
		AmountCents:  req.AmountCents,
		Description:  req.Description,
		IncurredAt:   req.IncurredAt,
		SplitMode:    splitMode,
		Participants: req.Participants,
		Splits:       splits,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusCreated, toExpenseResponse(*expense))

}

// CreateItemizedExpense godoc
// @Summary Create itemized expense
// @Tags expense-items
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Idempotency key"
// @Security BearerAuth
// @Param id path string true "group id"
// @Param request body CreateItemizedExpenseRequest true "create itemized expense payload"
// @Success 201 {object} ExpenseResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/expenses/itemized [post]
func (h *ExpenseHandler) CreateItemizedExpense(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	var req CreateItemizedExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	items := make([]app.ItemizedExpenseItemInput, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, app.ItemizedExpenseItemInput{
			Name:         item.Name,
			Quantity:     item.Quantity,
			AmountCents:  item.AmountCents,
			Participants: item.Participants,
		})
	}

	expense, err := h.uc.CreateItemizedExpense(c.Request.Context(), userID, app.CreateItemizedExpenseInput{
		GroupID:     groupID,
		PaidByUser:  req.PaidByUser,
		Description: req.Description,
		IncurredAt:  req.IncurredAt,
		Items:       items,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusCreated, toExpenseResponse(*expense))
}

// UpdateExpense godoc
// @Summary Update expense
// @Tags expenses
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Idempotency key"
// @Security BearerAuth
// @Param id path string true "group id"
// @Param expense_id path string true "expense id"
// @Param request body CreateExpenseRequest true "update expense payload"
// @Success 200 {object} ExpenseResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/expenses/{expense_id} [put]
func (h *ExpenseHandler) UpdateExpense(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	expenseID := c.Param("expense_id")
	if !validateUUIDParam(c, "expense_id", expenseID) {
		return
	}

	var req CreateExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	splitMode := strings.ToLower(strings.TrimSpace(req.SplitMode))
	if splitMode == "" {
		splitMode = "custom"
	}
	switch splitMode {
	case "custom":
		if len(req.Splits) == 0 {
			writeFieldError(c, "splits", "required", "")
			return
		}
	case "equal":
		if len(req.Participants) == 0 {
			writeFieldError(c, "participants", "required", "")
			return
		}
	default:
		writeFieldError(c, "split_mode", "oneof", "equal custom")
		return
	}

	splits := make([]app.SplitInput, 0, len(req.Splits))
	for _, s := range req.Splits {
		splits = append(splits, app.SplitInput{UserID: s.UserID, AmountCents: s.AmountCents})
	}

	expense, err := h.uc.UpdateExpense(c.Request.Context(), userID, expenseID, app.CreateExpenseInput{
		GroupID:      groupID,
		PaidByUser:   req.PaidByUser,
		AmountCents:  req.AmountCents,
		Description:  req.Description,
		IncurredAt:   req.IncurredAt,
		SplitMode:    splitMode,
		Participants: req.Participants,
		Splits:       splits,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusOK, toExpenseResponse(*expense))
}

// DeleteExpense godoc
// @Summary Delete expense
// @Tags expenses
// @Security BearerAuth
// @Param id path string true "group id"
// @Param expense_id path string true "expense id"
// @Success 204
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/expenses/{expense_id} [delete]
func (h *ExpenseHandler) DeleteExpense(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	expenseID := c.Param("expense_id")
	if !validateUUIDParam(c, "expense_id", expenseID) {
		return
	}

	if err := h.uc.DeleteExpense(c.Request.Context(), userID, expenseID); err != nil {
		writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// CreatePayment godoc
// @Summary Create payment
// @Tags payments
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Idempotency key"
// @Security BearerAuth
// @Param id path string true "group id"
// @Param request body CreatePaymentRequest true "create payment payload"
// @Success 201 {object} PaymentResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/payments [post]
func (h *ExpenseHandler) CreatePayment(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	payment, err := h.uc.CreatePayment(c.Request.Context(), userID, app.CreatePaymentInput{
		GroupID:     groupID,
		PayerID:     req.PayerID,
		PayeeID:     req.PayeeID,
		AmountCents: req.AmountCents,
		PaidAt:      req.PaidAt,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusCreated, toPaymentResponse(*payment))
}

// DeletePayment godoc
// @Summary Delete payment
// @Tags payments
// @Security BearerAuth
// @Param id path string true "group id"
// @Param payment_id path string true "payment id"
// @Success 204
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 403 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/payments/{payment_id} [delete]
func (h *ExpenseHandler) DeletePayment(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	paymentID := c.Param("payment_id")
	if !validateUUIDParam(c, "payment_id", paymentID) {
		return
	}

	if err := h.uc.DeletePayment(c.Request.Context(), userID, groupID, paymentID); err != nil {
		writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
} // ListPayments godoc
// @Summary List payments
// @Tags payments
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Param limit query int false "page size"
// @Param offset query int false "offset"
// @Success 200 {object} PaymentListEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/payments [get]
func (h *ExpenseHandler) ListPayments(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	params, ok := parsePagination(c)
	if !ok {
		return
	}

	payments, total, err := h.uc.ListPayments(c.Request.Context(), userID, groupID, app.Pagination{Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		writeError(c, err)
		return
	}

	resp := make([]PaymentResponse, 0, len(payments))
	for _, p := range payments {
		resp = append(resp, toPaymentResponse(p))
	}

	writeDataWithMeta(c, http.StatusOK, resp, metaWithPagination(c, params, total))
} // ListExpenses godoc
// @Summary List expenses
// @Tags expenses
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Param limit query int false "page size"
// @Param offset query int false "offset"
// @Success 200 {object} ExpenseListEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/expenses [get]
func (h *ExpenseHandler) ListExpenses(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	params, ok := parsePagination(c)
	if !ok {
		return
	}

	expenses, total, err := h.uc.ListExpenses(c.Request.Context(), userID, groupID, app.Pagination{Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		writeError(c, err)
		return
	}

	resp := make([]ExpenseResponse, 0, len(expenses))
	for _, e := range expenses {
		resp = append(resp, toExpenseResponse(e))
	}

	writeDataWithMeta(c, http.StatusOK, resp, metaWithPagination(c, params, total))
} // GetBalances godoc
// @Summary Get balances
// @Tags balances
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Param limit query int false "page size"
// @Param offset query int false "offset"
// @Success 200 {object} BalanceListEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/balances [get]
func (h *ExpenseHandler) GetBalances(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	params, ok := parsePagination(c)
	if !ok {
		return
	}

	balances, total, err := h.uc.GetBalances(c.Request.Context(), userID, groupID, app.Pagination{Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		writeError(c, err)
		return
	}

	resp := make([]BalanceResponse, 0, len(balances))
	for _, b := range balances {
		resp = append(resp, toBalanceResponse(b))
	}

	writeDataWithMeta(c, http.StatusOK, resp, metaWithPagination(c, params, total))
}


