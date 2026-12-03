package handler

import (
	"fmt"
	"ishadam-admin/internal/config"
	"ishadam-admin/internal/middleware"
	"ishadam-admin/internal/repository"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	cfg       *config.Config
	adminRepo *repository.AdminRepository
	limiter   *middleware.BruteForceLimiter
	captcha   *middleware.CaptchaStore
}

func NewAuthHandler(cfg *config.Config, adminRepo *repository.AdminRepository, limiter *middleware.BruteForceLimiter, captcha *middleware.CaptchaStore) *AuthHandler {
	return &AuthHandler{
		cfg:       cfg,
		adminRepo: adminRepo,
		limiter:   limiter,
		captcha:   captcha,
	}
}

func (h *AuthHandler) LoginPage(c *gin.Context) {
	if token, err := c.Cookie(middleware.SessionCookieName); err == nil && middleware.VerifySessionToken(token, h.cfg.SessionSecret) {
		c.Redirect(http.StatusSeeOther, h.cfg.AdminPath)
		return
	}
	h.renderLogin(c, http.StatusOK, "")
}

func (h *AuthHandler) LoginSubmit(c *gin.Context) {
	ip := c.ClientIP()
	if blocked, remaining := h.limiter.IsBlocked(ip); blocked {
		mins := int(remaining.Minutes()) + 1
		h.renderLogin(c, http.StatusTooManyRequests, fmt.Sprintf("Too many failed attempts. Try again in %d minute(s).", mins))
		return
	}

	captchaID := c.PostForm("captcha_id")
	captchaAns := c.PostForm("captcha_answer")
	if !h.captcha.Verify(captchaID, captchaAns) {
		h.limiter.RecordFailure(ip)
		h.renderLogin(c, http.StatusUnauthorized, "Invalid captcha answer.")
		return
	}

	username := strings.TrimSpace(c.PostForm("username"))
	password := c.PostForm("password")

	user, err := h.adminRepo.FindByUsername(username)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		h.limiter.RecordFailure(ip)
		h.renderLogin(c, http.StatusUnauthorized, "Invalid username or password.")
		return
	}

	h.limiter.Reset(ip)
	token := middleware.CreateSessionToken(username, h.cfg.SessionSecret, 12*time.Hour)
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(middleware.SessionCookieName, token, int((12 * time.Hour).Seconds()), h.cfg.AdminPath, "", h.cfg.CookieSecure, true)
	c.Redirect(http.StatusSeeOther, h.cfg.AdminPath)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(middleware.SessionCookieName, "", -1, h.cfg.AdminPath, "", h.cfg.CookieSecure, true)
	c.Redirect(http.StatusSeeOther, h.cfg.AdminPath+"/login")
}

func (h *AuthHandler) ChangePasswordPage(c *gin.Context) {
	h.renderPasswordPage(c, http.StatusOK, "", "")
}

func (h *AuthHandler) ChangePasswordSubmit(c *gin.Context) {
	currentPassword := c.PostForm("current_password")
	newPassword := c.PostForm("new_password")
	confirmPassword := c.PostForm("confirm_password")

	if len(newPassword) < 8 {
		h.renderPasswordPage(c, http.StatusBadRequest, "New password must be at least 8 characters.", "")
		return
	}
	if newPassword != confirmPassword {
		h.renderPasswordPage(c, http.StatusBadRequest, "New password and confirmation do not match.", "")
		return
	}

	user, err := h.adminRepo.FindByUsername("admin")
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)) != nil {
		h.renderPasswordPage(c, http.StatusUnauthorized, "Current password is incorrect.", "")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		h.renderPasswordPage(c, http.StatusInternalServerError, "Failed to hash new password.", "")
		return
	}

	if err := h.adminRepo.UpdatePassword(user.Username, string(hash)); err != nil {
		h.renderPasswordPage(c, http.StatusInternalServerError, "Failed to update password.", "")
		return
	}

	h.renderPasswordPage(c, http.StatusOK, "", "Password updated successfully.")
}

func (h *AuthHandler) renderPasswordPage(c *gin.Context, status int, errMsg, successMsg string) {
	c.HTML(status, "password.html", gin.H{
		"Title":     "Change Password",
		"Active":    "password",
		"AdminPath": h.cfg.AdminPath,
		"Error":     errMsg,
		"Success":   successMsg,
	})
}

func (h *AuthHandler) renderLogin(c *gin.Context, status int, errMsg string) {
	id, question := h.captcha.Generate()
	c.HTML(status, "login.html", gin.H{
		"AdminPath":       h.cfg.AdminPath,
		"CaptchaID":       id,
		"CaptchaQuestion": question,
		"Error":           errMsg,
	})
}
