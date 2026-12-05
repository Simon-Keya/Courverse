package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/courverse/courverse-api/internal/config"
	"github.com/courverse/courverse-api/internal/httpapi"
	"github.com/courverse/courverse-api/internal/identity"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	Service *identity.Service
	Config  config.Config
}
type authUser struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`
}

func toAuthUser(u identity.User) authUser {
	return authUser{ID: u.ID, Email: u.Email, Username: u.Username, Role: strings.ToLower(u.Role), FirstName: u.FirstName, LastName: u.LastName}
}
func (h *AuthHandler) Register(c *gin.Context) {
	var in struct {
		Email     string `json:"email" binding:"required,email,max=254"`
		Username  string `json:"username" binding:"required,min=3,max=40"`
		Password  string `json:"password" binding:"required,min=12,max=1024"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
	}
	if e := c.ShouldBindJSON(&in); e != nil {
		badRequest(c, "INVALID_REQUEST", "Please provide a valid email, username and password")
		return
	}
	_, e := h.Service.Register(c.Request.Context(), identity.RegisterInput{Email: in.Email, Username: in.Username, Password: in.Password, FirstName: in.FirstName, LastName: in.LastName})
	if errors.Is(e, identity.ErrConflict) {
		c.JSON(http.StatusConflict, gin.H{"error": gin.H{"code": "ACCOUNT_EXISTS", "message": "An account with those details already exists"}})
		return
	}
	if e != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "REGISTRATION_FAILED", "message": "Unable to create the account right now"}})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Account created. Check your email to verify your address before signing in.", "verification_required": true})
}
func (h *AuthHandler) Login(c *gin.Context) {
	var in struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if e := c.ShouldBindJSON(&in); e != nil {
		badRequest(c, "INVALID_CREDENTIALS", "Email and password are required")
		return
	}
	res, e := h.Service.Login(c.Request.Context(), in.Email, in.Password, c.Request.UserAgent(), c.ClientIP())
	if e != nil {
		if errors.Is(e, identity.ErrEmailNotVerified) {
			c.JSON(http.StatusForbidden, gin.H{"error": gin.H{"code": "EMAIL_NOT_VERIFIED", "message": "Verify your email address before signing in"}})
			return
		}
		if errors.Is(e, identity.ErrNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "INVALID_CREDENTIALS", "message": "Email or password is incorrect"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "AUTH_FAILED", "message": "Unable to authenticate right now"}})
		return
	}
	h.setCookies(c, res)
	c.JSON(http.StatusOK, gin.H{"user": toAuthUser(res.User), "authenticated": true})
}
func (h *AuthHandler) Refresh(c *gin.Context) {
	cookie, e := c.Request.Cookie("cv_refresh")
	if e != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "SESSION_INVALID", "message": "Refresh session is missing or expired"}})
		return
	}
	res, e := h.Service.Refresh(c.Request.Context(), cookie.Value, c.Request.UserAgent(), c.ClientIP())
	if e != nil {
		if errors.Is(e, identity.ErrNotFound) {
			h.clearCookies(c)
			c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "SESSION_INVALID", "message": "Session is invalid or expired; sign in again"}})
			return
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{"code": "AUTH_UNAVAILABLE", "message": "Unable to refresh session right now"}})
		return
	}
	h.setCookies(c, res)
	c.JSON(http.StatusOK, gin.H{"user": toAuthUser(res.User), "authenticated": true})
}
func (h *AuthHandler) Logout(c *gin.Context) {
	if cookie, e := c.Request.Cookie("cv_refresh"); e == nil {
		if revokeErr := h.Service.Logout(c.Request.Context(), cookie.Value); revokeErr != nil {
			h.clearCookies(c)
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{"code": "LOGOUT_FAILED", "message": "Unable to revoke the session right now"}})
			return
		}
	}
	h.clearCookies(c)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) LogoutAll(c *gin.Context) {
	principal, ok := httpapi.PrincipalFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "UNAUTHENTICATED", "message": "Authentication required"}})
		return
	}
	if err := h.Service.LogoutAll(c.Request.Context(), principal.UserID); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{"code": "LOGOUT_FAILED", "message": "Unable to revoke all sessions right now"}})
		return
	}
	h.clearCookies(c)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var in struct {
		Email string `json:"email" binding:"required,email,max=254"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		badRequest(c, "INVALID_REQUEST", "A valid email address is required")
		return
	}
	if err := h.Service.RequestPasswordReset(c.Request.Context(), in.Email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "REQUEST_FAILED", "message": "Unable to process password reset request"}})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "If an account exists for that address, password reset instructions will be sent."})
}
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var in struct {
		Token    string `json:"token" binding:"required"`
		Password string `json:"password" binding:"required,min=12,max=1024"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		badRequest(c, "INVALID_REQUEST", "A valid reset token and password of at least 12 characters are required")
		return
	}
	if err := h.Service.ResetPassword(c.Request.Context(), in.Token, in.Password); err != nil {
		if errors.Is(err, identity.ErrNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "RESET_INVALID", "message": "Password reset link is invalid or expired"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "RESET_FAILED", "message": "Unable to reset password"}})
		return
	}
	h.clearCookies(c)
	c.JSON(http.StatusOK, gin.H{"message": "Password updated. Sign in again with your new password."})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	var in struct {
		Token string `json:"token" binding:"required"`
	}
	if e := c.ShouldBindJSON(&in); e != nil {
		badRequest(c, "INVALID_TOKEN", "Verification token is required")
		return
	}
	if e := h.Service.VerifyEmail(c.Request.Context(), in.Token); e != nil {
		if errors.Is(e, identity.ErrNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "VERIFICATION_INVALID", "message": "Verification link is invalid or expired"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "VERIFICATION_FAILED", "message": "Unable to verify email right now"}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Email verified. You can now sign in."})
}
func (h *AuthHandler) Me(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "UNAUTHENTICATED", "message": "Authentication required"}})
		return
	}
	u, e := h.Service.Me(c.Request.Context(), p.UserID)
	if e != nil {
		if errors.Is(e, identity.ErrNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "USER_UNAVAILABLE", "message": "Account is unavailable"}})
			return
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{"code": "AUTH_UNAVAILABLE", "message": "Unable to load account right now"}})
		return
	}
	c.JSON(http.StatusOK, toAuthUser(u))
}
func (h *AuthHandler) setCookies(c *gin.Context, res identity.SessionResult) {
	same := h.cookieSameSite()
	domain := h.Config.CookieDomain
	http.SetCookie(c.Writer, &http.Cookie{Name: "cv_access", Value: res.AccessToken, Path: "/", Domain: domain, Expires: res.AccessExpiresAt, MaxAge: int(time.Until(res.AccessExpiresAt).Seconds()), HttpOnly: true, Secure: h.Config.CookieSecure, SameSite: same})
	http.SetCookie(c.Writer, &http.Cookie{Name: "cv_refresh", Value: res.RefreshToken, Path: h.Config.APIPrefix + "/auth", Domain: domain, Expires: res.RefreshExpiresAt, MaxAge: int(time.Until(res.RefreshExpiresAt).Seconds()), HttpOnly: true, Secure: h.Config.CookieSecure, SameSite: same})
}
func (h *AuthHandler) cookieSameSite() http.SameSite {
	switch h.Config.CookieSameSite {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}
func (h *AuthHandler) clearCookies(c *gin.Context) {
	for _, name := range []string{"cv_access", "cv_refresh"} {
		path := "/"
		if name == "cv_refresh" {
			path = h.Config.APIPrefix + "/auth"
		}
		http.SetCookie(c.Writer, &http.Cookie{Name: name, Value: "", Path: path, Domain: h.Config.CookieDomain, MaxAge: -1, HttpOnly: true, Secure: h.Config.CookieSecure, SameSite: h.cookieSameSite()})
	}
}
func badRequest(c *gin.Context, code, msg string) {
	c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": code, "message": msg}})
}
