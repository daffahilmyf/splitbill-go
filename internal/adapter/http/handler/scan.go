package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/errcode"
	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/middleware"
	"github.com/daffahilmyf/split-bill-go/internal/app"
)

type ScanHandler struct {
	uc       app.ScanUsecase
	validate *validator.Validate
}

func NewScanHandler(uc app.ScanUsecase) *ScanHandler {
	return &ScanHandler{uc: uc, validate: validator.New()}
}

type CreateScanRequest struct {
	Filename   string `json:"filename" validate:"required,min=1,max=255" example:"receipt.png"`
	SizeBytes  int64  `json:"size_bytes" validate:"required,gt=0" example:"204800"`
	WebhookURL string `json:"webhook_url" validate:"omitempty,url" example:""`
}

// CreateScan godoc
// @Summary Create scan
// @Tags scans
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Idempotency key"
// @Security BearerAuth
// @Param request body CreateScanRequest true "create scan payload"
// @Success 201 {object} ScanCreateEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 429 {object} ErrorEnvelopeRateLimited
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/scans [post]
func (h *ScanHandler) CreateScan(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	var req CreateScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	res, err := h.uc.CreateScan(c.Request.Context(), userID, app.CreateScanInput{
		Filename:   req.Filename,
		SizeBytes:  req.SizeBytes,
		WebhookURL: req.WebhookURL,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusCreated, ScanCreateResponse{
		Scan:      toScanResponse(*res.Scan),
		UploadURL: res.UploadURL,
	})
}

// FinalizeScan godoc
// @Summary Finalize scan
// @Tags scans
// @Security BearerAuth
// @Param Idempotency-Key header string false "Idempotency key"
// @Param id path string true "scan id"
// @Success 204
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/scans/{id}/finalize [post]
func (h *ScanHandler) FinalizeScan(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	scanID := c.Param("id")
	if !validateUUIDParam(c, "scan_id", scanID) {
		return
	}

	if err := h.uc.FinalizeScan(c.Request.Context(), userID, scanID); err != nil {
		writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// GetScan godoc
// @Summary Get scan
// @Tags scans
// @Produce json
// @Security BearerAuth
// @Param id path string true "scan id"
// @Success 200 {object} ScanGetEnvelope
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/scans/{id} [get]
func (h *ScanHandler) GetScan(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	scanID := c.Param("id")
	if !validateUUIDParam(c, "scan_id", scanID) {
		return
	}

	scan, result, items, err := h.uc.GetScan(c.Request.Context(), userID, scanID)
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusOK, ScanGetResponse{
		Scan:   toScanResponse(*scan),
		Result: toScanResultResponse(result),
		Items:  toScanItemResponses(items),
	})
}

// ListScanItems godoc
// @Summary List scan items
// @Tags scans
// @Produce json
// @Security BearerAuth
// @Param id path string true "scan id"
// @Param limit query int false "page size"
// @Param offset query int false "offset"
// @Success 200 {object} ScanItemListEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/scans/{id}/items [get]
func (h *ScanHandler) ListScanItems(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	scanID := c.Param("id")
	if !validateUUIDParam(c, "scan_id", scanID) {
		return
	}

	params, ok := parsePagination(c)
	if !ok {
		return
	}

	items, total, err := h.uc.ListScanItems(c.Request.Context(), userID, scanID, app.Pagination{Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		writeError(c, err)
		return
	}

	resp := toScanItemResponses(items)
	writeDataWithMeta(c, http.StatusOK, resp, metaWithPagination(c, params, total))
}
