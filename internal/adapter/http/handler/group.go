package handler

import (
	"net/http"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/errcode"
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
	Name string `json:"name" validate:"required,min=1,max=100" example:"Trip Bali"`
}

type UpdateGroupRequest struct {
	Name string `json:"name" validate:"required,min=1,max=100" example:"Trip Bali"`
}

type TransferOwnershipRequest struct {
	NewOwnerID string `json:"new_owner_id" validate:"required,uuid4" example:"usr_123"`
}

type AddMemberRequest struct {
	UserID string `json:"user_id" validate:"required,uuid4" example:"usr_123"`
}

type CreateInviteRequest struct {
	Email string `json:"email" validate:"required,email,max=254" example:"user@example.com"`
}

type AcceptInviteRequest struct {
	Token string `json:"token" validate:"required,min=16" example:"inv_token"`
}

// CreateGroup godoc
// @Summary Create group
// @Tags groups
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Idempotency key"
// @Security BearerAuth
// @Param request body CreateGroupRequest true "create group payload"
// @Success 201 {object} GroupResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups [post]
// @Failure 400 {object} ErrorEnvelopeModel "invite_self_forbidden"
func (h *GroupHandler) CreateGroup(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	var req CreateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	group, err := h.uc.CreateGroup(c.Request.Context(), userID, app.CreateGroupInput{Name: req.Name})
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusCreated, toGroupResponse(*group))
}

// ListGroups godoc
// @Summary List groups
// @Tags groups
// @Produce json
// @Security BearerAuth
// @Param limit query int false "page size"
// @Param offset query int false "offset"
// @Success 200 {object} GroupListEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups [get]
func (h *GroupHandler) ListGroups(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	params, ok := parsePagination(c)
	if !ok {
		return
	}

	groups, total, err := h.uc.ListGroups(c.Request.Context(), userID, app.Pagination{Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		writeError(c, err)
		return
	}

	resp := make([]GroupResponse, 0, len(groups))
	for _, g := range groups {
		resp = append(resp, toGroupResponse(g))
	}

	writeDataWithMeta(c, http.StatusOK, resp, metaWithPagination(c, params, total))
}

// GetGroup godoc
// @Summary Get group
// @Tags groups
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Success 200 {object} GroupResponseEnvelope
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id} [get]
func (h *GroupHandler) GetGroup(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	group, err := h.uc.GetGroup(c.Request.Context(), userID, groupID)
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusOK, toGroupResponse(*group))
}

// AddMember godoc
// @Summary Add group member
// @Tags members
// @Accept json
// @Param Idempotency-Key header string false "Idempotency key"
// @Security BearerAuth
// @Param id path string true "group id"
// @Param request body AddMemberRequest true "add member payload"
// @Success 204
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/members [post]

// UpdateGroup godoc
// @Summary Update group
// @Tags groups
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Param request body UpdateGroupRequest true "update group payload"
// @Success 200 {object} GroupResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 403 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id} [patch]
func (h *GroupHandler) UpdateGroup(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	var req UpdateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	group, err := h.uc.UpdateGroup(c.Request.Context(), userID, groupID, app.UpdateGroupInput{Name: req.Name})
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusOK, toGroupResponse(*group))
}

// LeaveGroup godoc
// @Summary Leave group
// @Tags groups
// @Security BearerAuth
// @Param id path string true "group id"
// @Success 204
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 409 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/leave [post]
func (h *GroupHandler) LeaveGroup(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	if err := h.uc.LeaveGroup(c.Request.Context(), userID, groupID); err != nil {
		writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// RemoveMember godoc
// @Summary Remove group member
// @Tags members
// @Security BearerAuth
// @Param id path string true "group id"
// @Param user_id path string true "user id"
// @Success 204
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 403 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 409 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/members/{user_id} [delete]
func (h *GroupHandler) RemoveMember(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	memberID := c.Param("user_id")
	if !validateUUIDParam(c, "user_id", memberID) {
		return
	}

	if err := h.uc.RemoveMember(c.Request.Context(), userID, app.RemoveMemberInput{GroupID: groupID, UserID: memberID}); err != nil {
		writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// TransferOwnership godoc
// @Summary Transfer group ownership
// @Tags groups
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Param request body TransferOwnershipRequest true "transfer ownership payload"
// @Success 200 {object} GroupResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 403 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/transfer-ownership [post]
func (h *GroupHandler) TransferOwnership(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	var req TransferOwnershipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	group, err := h.uc.TransferOwnership(c.Request.Context(), userID, app.TransferOwnershipInput{GroupID: groupID, NewOwnerID: req.NewOwnerID})
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusOK, toGroupResponse(*group))
}

// RevokeInvite godoc
// @Summary Revoke invite
// @Tags invites
// @Produce json
// @Security BearerAuth
// @Param id path string true "invite id"
// @Success 200 {object} InviteResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 403 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 409 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/invites/{id}/revoke [post]
func (h *GroupHandler) RevokeInvite(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	inviteID := c.Param("id")
	if !validateUUIDParam(c, "invite_id", inviteID) {
		return
	}

	invite, err := h.uc.RevokeInvite(c.Request.Context(), userID, inviteID)
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusOK, toInviteResponse(*invite))
}

// ResendInvite godoc
// @Summary Resend invite
// @Tags invites
// @Produce json
// @Security BearerAuth
// @Param id path string true "invite id"
// @Success 200 {object} InviteResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 403 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 409 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/invites/{id}/resend [post]
func (h *GroupHandler) ResendInvite(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	inviteID := c.Param("id")
	if !validateUUIDParam(c, "invite_id", inviteID) {
		return
	}

	invite, err := h.uc.ResendInvite(c.Request.Context(), userID, inviteID)
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusOK, toInviteResponse(*invite))
}

// ExpireInvite godoc
// @Summary Expire invite
// @Tags invites
// @Produce json
// @Security BearerAuth
// @Param id path string true "invite id"
// @Success 200 {object} InviteResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 403 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 409 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/invites/{id}/expire [post]
func (h *GroupHandler) ExpireInvite(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	inviteID := c.Param("id")
	if !validateUUIDParam(c, "invite_id", inviteID) {
		return
	}

	invite, err := h.uc.ExpireInvite(c.Request.Context(), userID, inviteID)
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusOK, toInviteResponse(*invite))
}

func (h *GroupHandler) AddMember(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	var req AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	if err := h.uc.AddMember(c.Request.Context(), userID, app.AddMemberInput{GroupID: groupID, UserID: req.UserID}); err != nil {
		writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// ListMembers godoc
// @Summary List group members
// @Tags members
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Param limit query int false "page size"
// @Param offset query int false "offset"
// @Success 200 {object} MembershipListEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/members [get]
func (h *GroupHandler) ListMembers(c *gin.Context) {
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

	members, total, err := h.uc.ListMembers(c.Request.Context(), userID, groupID, app.Pagination{Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		writeError(c, err)
		return
	}

	resp := make([]MembershipResponse, 0, len(members))
	for _, m := range members {
		resp = append(resp, toMembershipResponse(m))
	}

	writeDataWithMeta(c, http.StatusOK, resp, metaWithPagination(c, params, total))
}

// CreateInvite godoc
// @Summary Create invite
// @Tags invites
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Idempotency key"
// @Security BearerAuth
// @Param id path string true "group id"
// @Param request body CreateInviteRequest true "invite payload"
// @Success 201 {object} InviteResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/invites [post]
// @Failure 400 {object} ErrorEnvelopeModel "invite_self_forbidden"
func (h *GroupHandler) CreateInvite(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	groupID := c.Param("id")
	if !validateUUIDParam(c, "group_id", groupID) {
		return
	}

	var req CreateInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	invite, err := h.uc.CreateInvite(c.Request.Context(), userID, app.CreateInviteInput{GroupID: groupID, Email: req.Email})
	if err != nil {
		writeError(c, err)
		return
	}

	writeData(c, http.StatusCreated, toInviteResponse(*invite))
}

// AcceptInvite godoc
// @Summary Accept invite
// @Tags invites
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body AcceptInviteRequest true "accept invite payload"
// @Success 200 {object} InviteResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 409 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/invites/accept [post]
func (h *GroupHandler) AcceptInvite(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	var req AcceptInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	invite, err := h.uc.AcceptInvite(c.Request.Context(), userID, app.AcceptInviteInput{Token: req.Token})
	if err != nil {
		writeError(c, err)
		return
	}
	if invite != nil {
		invite.Token = ""
	}

	writeData(c, http.StatusOK, toInviteResponse(*invite))
}

// ListInvites godoc
// @Summary List invites
// @Tags invites
// @Produce json
// @Security BearerAuth
// @Param id path string true "group id"
// @Param limit query int false "page size"
// @Param offset query int false "offset"
// @Success 200 {object} InviteListEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 404 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/groups/{id}/invites [get]
func (h *GroupHandler) ListInvites(c *gin.Context) {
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

	invites, total, err := h.uc.ListInvites(c.Request.Context(), userID, groupID, app.Pagination{Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		writeError(c, err)
		return
	}

	resp := make([]InviteResponse, 0, len(invites))
	for _, inv := range invites {
		resp = append(resp, toInviteResponse(inv))
	}

	writeDataWithMeta(c, http.StatusOK, resp, metaWithPagination(c, params, total))
}

// ListPendingInvites godoc
// @Summary List pending invites
// @Tags invites
// @Produce json
// @Security BearerAuth
// @Param limit query int false "page size"
// @Param offset query int false "offset"
// @Success 200 {object} InviteListEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/invites/pending [get]
func (h *GroupHandler) ListPendingInvites(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	params, ok := parsePagination(c)
	if !ok {
		return
	}

	invites, total, err := h.uc.ListPendingInvites(c.Request.Context(), userID, app.Pagination{Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		writeError(c, err)
		return
	}

	resp := make([]InviteResponse, 0, len(invites))
	for _, inv := range invites {
		resp = append(resp, toInviteResponse(inv))
	}

	writeDataWithMeta(c, http.StatusOK, resp, metaWithPagination(c, params, total))
}

// AcceptInviteByID godoc
// @Summary Accept invite by id
// @Tags invites
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "invite id"
// @Param request body AcceptInviteRequest true "accept invite payload"
// @Success 200 {object} InviteResponseEnvelope
// @Failure 400 {object} ErrorEnvelopeModel
// @Failure 400 {object} ErrorEnvelopeInvalidJSON
// @Failure 401 {object} ErrorEnvelopeModel
// @Failure 409 {object} ErrorEnvelopeModel
// @Failure 500 {object} ErrorEnvelopeModel
// @Router /v1/invites/{id}/accept [post]
func (h *GroupHandler) AcceptInviteByID(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		writeErrorResponse(c, http.StatusUnauthorized, errcode.CodeUnauthorized, errcode.MsgUnauthorized, nil)
		return
	}

	inviteID := c.Param("id")
	if !validateUUIDParam(c, "invite_id", inviteID) {
		return
	}

	var req AcceptInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(c, err)
		return
	}

	invite, err := h.uc.AcceptInviteByID(c.Request.Context(), userID, app.AcceptInviteByIDInput{InviteID: inviteID, Token: req.Token})
	if err != nil {
		writeError(c, err)
		return
	}
	if invite != nil {
		invite.Token = ""
	}

	writeData(c, http.StatusOK, toInviteResponse(*invite))
}

