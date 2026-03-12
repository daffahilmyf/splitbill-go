package handler

import (
    "net/http"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/http/middleware"
    "github.com/daffahilmyf/split-bill-go/internal/app"
    "github.com/gin-gonic/gin"
    "github.com/go-playground/validator/v10"
)

type GroupHandler struct {
    uc       app.GroupUsecase
    validate *validator.Validate
}

func NewGroupHandler(uc app.GroupUsecase) *GroupHandler {
    return &GroupHandler{uc: uc, validate: validator.New()}
}

type createGroupRequest struct {
    Name string `json:"name" validate:"required"`
}

type addMemberRequest struct {
    UserID string `json:"user_id" validate:"required"`
}

type createInviteRequest struct {
    Email string `json:"email" validate:"required,email"`
}

func (h *GroupHandler) CreateGroup(c *gin.Context) {
    userID, ok := middleware.UserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
        return
    }

    var req createGroupRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }
    if err := h.validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }

    group, err := h.uc.CreateGroup(c.Request.Context(), userID, app.CreateGroupInput{Name: req.Name})
    if err != nil {
        writeError(c, err)
        return
    }

    c.JSON(http.StatusCreated, gin.H{"id": group.ID, "name": group.Name})
}

func (h *GroupHandler) ListGroups(c *gin.Context) {
    userID, ok := middleware.UserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
        return
    }

    groups, err := h.uc.ListGroups(c.Request.Context(), userID)
    if err != nil {
        writeError(c, err)
        return
    }

    c.JSON(http.StatusOK, groups)
}

func (h *GroupHandler) GetGroup(c *gin.Context) {
    userID, ok := middleware.UserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
        return
    }

    groupID := c.Param("id")
    group, err := h.uc.GetGroup(c.Request.Context(), userID, groupID)
    if err != nil {
        writeError(c, err)
        return
    }

    c.JSON(http.StatusOK, group)
}

func (h *GroupHandler) AddMember(c *gin.Context) {
    userID, ok := middleware.UserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
        return
    }

    var req addMemberRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }
    if err := h.validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }

    if err := h.uc.AddMember(c.Request.Context(), userID, app.AddMemberInput{GroupID: c.Param("id"), UserID: req.UserID}); err != nil {
        writeError(c, err)
        return
    }

    c.Status(http.StatusNoContent)
}

func (h *GroupHandler) ListMembers(c *gin.Context) {
    userID, ok := middleware.UserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
        return
    }

    members, err := h.uc.ListMembers(c.Request.Context(), userID, c.Param("id"))
    if err != nil {
        writeError(c, err)
        return
    }

    c.JSON(http.StatusOK, members)
}

func (h *GroupHandler) CreateInvite(c *gin.Context) {
    userID, ok := middleware.UserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
        return
    }

    var req createInviteRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }
    if err := h.validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid payload"})
        return
    }

    invite, err := h.uc.CreateInvite(c.Request.Context(), userID, app.CreateInviteInput{GroupID: c.Param("id"), Email: req.Email})
    if err != nil {
        writeError(c, err)
        return
    }

    c.JSON(http.StatusCreated, invite)
}
