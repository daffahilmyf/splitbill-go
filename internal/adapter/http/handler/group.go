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

type CreateGroupRequest struct {
	Name string `json:"name" validate:"required" example:"Trip Bali"`
}

type AddMemberRequest struct {
	UserID string `json:"user_id" validate:"required" example:"usr_123"`
}

type CreateInviteRequest struct {
	Email string `json:"email" validate:"required,email" example:"user@example.com"`
}

type GroupResponse struct {
	ID   string `json:"id" example:"grp_123"`
	Name string `json:"name" example:"Trip Bali"`
}

// CreateGroup godoc
// @Summary Create group
// @Tags groups
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateGroupRequest true "create group payload"
// @Success 201 {object} GroupResponse
// @Failure 400 {object} ErrorBadRequest
// @Failure 401 {object} ErrorUnauthorized
// @Failure 500 {object} ErrorInternal
// @Router /v1/groups [post]
func (h *GroupHandler) CreateGroup(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	var req CreateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}
	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}

	group, err := h.uc.CreateGroup(c.Request.Context(), userID, app.CreateGroupInput{Name: req.Name})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, GroupResponse{ID: group.ID, Name: group.Name})
}

// ListGroups godoc
// @Summary List groups
// @Tags groups
// @Produce json
// @Security BearerAuth
// @Success 200 {array} GroupModel
// @Failure 401 {object} ErrorUnauthorized
// @Failure 500 {object} ErrorInternal
// @Router /v1/groups [get]
func (h *GroupHandler) ListGroups(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	groups, err := h.uc.ListGroups(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, groups)
}

// GetGroup godoc
// @Summary Get group
// @Tags groups
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Success 200 {object} GroupModel
// @Failure 401 {object} ErrorUnauthorized
// @Failure 404 {object} ErrorNotFound
// @Failure 500 {object} ErrorInternal
// @Router /v1/groups/{id} [get]
func (h *GroupHandler) GetGroup(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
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

// AddMember godoc
// @Summary Add group member
// @Tags groups
// @Accept json
// @Security BearerAuth
// @Param id path string true "group id"
// @Param request body AddMemberRequest true "add member payload"
// @Success 204
// @Failure 400 {object} ErrorBadRequest
// @Failure 401 {object} ErrorUnauthorized
// @Failure 404 {object} ErrorNotFound
// @Failure 500 {object} ErrorInternal
// @Router /v1/groups/{id}/members [post]
func (h *GroupHandler) AddMember(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	var req AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}
	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}

	if err := h.uc.AddMember(c.Request.Context(), userID, app.AddMemberInput{GroupID: c.Param("id"), UserID: req.UserID}); err != nil {
		writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// ListMembers godoc
// @Summary List group members
// @Tags groups
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Success 200 {array} MembershipModel
// @Failure 401 {object} ErrorUnauthorized
// @Failure 404 {object} ErrorNotFound
// @Failure 500 {object} ErrorInternal
// @Router /v1/groups/{id}/members [get]
func (h *GroupHandler) ListMembers(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	members, err := h.uc.ListMembers(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, members)
}

// CreateInvite godoc
// @Summary Create invite
// @Tags groups
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Param request body CreateInviteRequest true "invite payload"
// @Success 201 {object} InviteModel
// @Failure 400 {object} ErrorBadRequest
// @Failure 401 {object} ErrorUnauthorized
// @Failure 404 {object} ErrorNotFound
// @Failure 500 {object} ErrorInternal
// @Router /v1/groups/{id}/invites [post]
func (h *GroupHandler) CreateInvite(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	var req CreateInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}
	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid payload"})
		return
	}

	invite, err := h.uc.CreateInvite(c.Request.Context(), userID, app.CreateInviteInput{GroupID: c.Param("id"), Email: req.Email})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, invite)
}
