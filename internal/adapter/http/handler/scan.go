package handler

import (
    "net/http"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/http/middleware"
    "github.com/daffahilmyf/split-bill-go/internal/app"
    "github.com/gin-gonic/gin"
    "github.com/go-playground/validator/v10"
)

type ScanHandler struct {
    uc       app.ScanUsecase
    validate *validator.Validate
}

func NewScanHandler(uc app.ScanUsecase) *ScanHandler {
    return &ScanHandler{uc: uc, validate: validator.New()}
}

type createScanRequest struct {
    Filename   string `json:"filename" validate:"required"`
    SizeBytes  int64  `json:"size_bytes" validate:"required"`
    WebhookURL string `json:"webhook_url"`
}

func (h *ScanHandler) CreateScan(c *gin.Context) {
    userID, ok := middleware.UserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
        return
    }

    var req createScanRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }
    if err := h.validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }

    res, err := h.uc.CreateScan(c.Request.Context(), userID, app.CreateScanInput{
        Filename:  req.Filename,
        SizeBytes: req.SizeBytes,
        WebhookURL: req.WebhookURL,
    })
    if err != nil {
        writeError(c, err)
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "scan":       res.Scan,
        "upload_url": res.UploadURL,
    })
}

func (h *ScanHandler) FinalizeScan(c *gin.Context) {
    userID, ok := middleware.UserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
        return
    }

    if err := h.uc.FinalizeScan(c.Request.Context(), userID, c.Param("id")); err != nil {
        writeError(c, err)
        return
    }

    c.Status(http.StatusNoContent)
}

func (h *ScanHandler) GetScan(c *gin.Context) {
    userID, ok := middleware.UserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
        return
    }

    scan, result, items, err := h.uc.GetScan(c.Request.Context(), userID, c.Param("id"))
    if err != nil {
        writeError(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "scan":   scan,
        "result": result,
        "items":  items,
    })
}
