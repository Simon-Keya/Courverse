package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	adminmodule "github.com/courverse/courverse-api/internal/admin"
	"github.com/courverse/courverse-api/internal/httpapi"
	"github.com/courverse/courverse-api/internal/identity"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	Repo     *adminmodule.Repository
	Identity *identity.Repository
}

func adminFilter(value string, maxRunes int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) > maxRunes {
		return string(runes[:maxRunes])
	}
	return value
}

func (h *AdminHandler) Users(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "25"))
	status := strings.ToUpper(adminFilter(c.Query("status"), 20))
	if status != "" && status != "ACTIVE" && status != "SUSPENDED" && status != "DEACTIVATED" {
		apiError(c, 400, "INVALID_STATUS_FILTER", "Unknown account status filter")
		return
	}
	result, err := h.Repo.ListUsers(c.Request.Context(), page, limit, adminFilter(c.Query("q"), 120), status)
	if err != nil {
		apiError(c, http.StatusInternalServerError, "ADMIN_USERS_UNAVAILABLE", "Could not load users")
		return
	}
	c.JSON(http.StatusOK, result)
}
func (h *AdminHandler) Roles(c *gin.Context) {
	result, err := h.Repo.ListRoles(c.Request.Context())
	if err != nil {
		apiError(c, 500, "ADMIN_ROLES_UNAVAILABLE", "Could not load roles")
		return
	}
	c.JSON(200, gin.H{"items": result})
}

type userStatusInput struct {
	Status string `json:"status" binding:"required"`
	Reason string `json:"reason"`
}

func (h *AdminHandler) UpdateUserStatus(c *gin.Context) {
	if !uuidPattern.MatchString(c.Param("userID")) {
		apiError(c, 400, "INVALID_USER_ID", "User ID must be a UUID")
		return
	}
	var in userStatusInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, 400, "INVALID_INPUT", "A valid account status is required")
		return
	}
	p, _ := httpapi.PrincipalFrom(c)
	err := h.Identity.UpdateUserStatus(c.Request.Context(), p.UserID, c.Param("userID"), in.Status, in.Reason)
	if errors.Is(err, identity.ErrNotFound) {
		apiError(c, 404, "USER_NOT_FOUND", "User was not found")
		return
	}
	if errors.Is(err, identity.ErrForbidden) {
		apiError(c, 403, "ADMIN_ACTION_FORBIDDEN", "You cannot change this account")
		return
	}
	if errors.Is(err, identity.ErrInvalid) {
		apiError(c, 400, "INVALID_STATUS", "Status must be valid and a reason of 1–500 characters is required")
		return
	}
	if err != nil {
		apiError(c, 500, "ADMIN_USER_UPDATE_FAILED", "Could not update user status")
		return
	}
	c.JSON(200, gin.H{"status": "updated"})
}

type userRolesInput struct {
	Roles  []string `json:"roles" binding:"required,min=1"`
	Reason string   `json:"reason"`
}

func (h *AdminHandler) ReplaceUserRoles(c *gin.Context) {
	if !uuidPattern.MatchString(c.Param("userID")) {
		apiError(c, 400, "INVALID_USER_ID", "User ID must be a UUID")
		return
	}
	var in userRolesInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, 400, "INVALID_INPUT", "At least one valid role is required")
		return
	}
	p, _ := httpapi.PrincipalFrom(c)
	err := h.Identity.ReplaceUserRoles(c.Request.Context(), p.UserID, c.Param("userID"), in.Roles, in.Reason)
	if errors.Is(err, identity.ErrNotFound) {
		apiError(c, 404, "USER_NOT_FOUND", "User was not found")
		return
	}
	if errors.Is(err, identity.ErrForbidden) {
		apiError(c, 403, "ADMIN_ACTION_FORBIDDEN", "You cannot change these roles")
		return
	}
	if errors.Is(err, identity.ErrInvalid) {
		apiError(c, 400, "INVALID_ROLES", "Select valid roles and provide a reason of 1–500 characters")
		return
	}
	if err != nil {
		apiError(c, 500, "ADMIN_ROLE_UPDATE_FAILED", "Could not update user roles")
		return
	}
	c.JSON(200, gin.H{"status": "updated"})
}
func (h *AdminHandler) Overview(c *gin.Context) {
	result, err := h.Repo.Overview(c.Request.Context())
	if err != nil {
		apiError(c, 500, "ADMIN_OVERVIEW_UNAVAILABLE", "Could not load administration overview")
		return
	}
	c.JSON(200, result)
}
func (h *AdminHandler) AuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	result, err := h.Repo.AuditLogs(c.Request.Context(), page, limit, adminFilter(c.Query("action"), 120), adminFilter(c.Query("resourceType"), 60))
	if err != nil {
		apiError(c, 500, "ADMIN_AUDIT_UNAVAILABLE", "Could not load audit history")
		return
	}
	c.JSON(200, result)
}
func (h *AdminHandler) Payments(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "25"))
	status := strings.ToUpper(adminFilter(c.Query("status"), 20))
	if status != "" && status != "CREATED" && status != "PENDING" && status != "SUCCEEDED" && status != "FAILED" && status != "CANCELLED" && status != "EXPIRED" {
		apiError(c, 400, "INVALID_PAYMENT_STATUS", "Unknown payment status filter")
		return
	}
	provider := strings.ToUpper(adminFilter(c.Query("provider"), 20))
	if provider != "" && provider != "STRIPE" && provider != "PAYSTACK" {
		apiError(c, 400, "INVALID_PAYMENT_PROVIDER", "Unknown payment provider filter")
		return
	}
	result, err := h.Repo.ListPayments(c.Request.Context(), page, limit, status, provider, adminFilter(c.Query("q"), 120))
	if err != nil {
		apiError(c, 500, "ADMIN_PAYMENTS_UNAVAILABLE", "Could not load payment records")
		return
	}
	c.JSON(200, result)
}
func (h *AdminHandler) Contributors(c *gin.Context) {
	result, err := h.Repo.Contributors(c.Request.Context())
	if err != nil {
		apiError(c, 500, "ADMIN_CONTRIBUTORS_UNAVAILABLE", "Could not load staff contributors")
		return
	}
	c.JSON(200, gin.H{"items": result})
}
func (h *AdminHandler) Rewards(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "25"))
	result, err := h.Repo.RewardLeaders(c.Request.Context(), limit)
	if err != nil {
		apiError(c, 500, "ADMIN_REWARDS_UNAVAILABLE", "Could not load reward activity")
		return
	}
	c.JSON(200, gin.H{"items": result})
}
