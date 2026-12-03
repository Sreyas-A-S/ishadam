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
	key := "pw:" + c.ClientIP()
	if blocked, remaining := h.limiter.IsBlocked(key); blocked {
		mins := int(remaining.Minutes()) + 1
		h.renderPasswordPage(c, http.StatusTooManyRequests, fmt.Sprintf("Too many failed attempts. Try again in %d minute(s).", mins), "")
		return
	}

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
		h.limiter.RecordFailure(key)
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

	h.limiter.Reset(key)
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

func (h *AuthHandler) CaptchaRefresh(c *gin.Context) {
	id, _ := h.captcha.Generate()
	c.JSON(http.StatusOK, gin.H{
		"id":        id,
		"image_url": h.cfg.AdminPath + "/captcha/" + id,
	})
}

func (h *AuthHandler) CaptchaImage(c *gin.Context) {
	id := c.Param("id")
	question, ok := h.captcha.GetQuestion(id)
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}

	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="160" height="44" viewBox="0 0 160 44">
  <rect width="160" height="44" rx="8" fill="#173722"/>
  <path d="M8 14 Q45 4 85 20 T152 12" stroke="#8C6B1C" stroke-width="1.2" fill="none" opacity="0.5"/>
  <path d="M12 34 Q55 24 95 36 T148 26" stroke="#D4AF37" stroke-width="1" fill="none" opacity="0.35"/>
  <circle cx="28" cy="10" r="1.5" fill="#D4AF37" opacity="0.45"/>
  <circle cx="132" cy="34" r="1.5" fill="#D4AF37" opacity="0.45"/>
  <text x="80" y="28" text-anchor="middle" font-family="monospace" font-size="20" font-weight="bold" letter-spacing="2" fill="#FBF9F5" transform="rotate(-2 80 22)">%s</text>
</svg>`, question)

	c.Header("Cache-Control", "no-store, no-cache, must-revalidate")
	c.Data(http.StatusOK, "image/svg+xml; charset=utf-8", []byte(svg))
}
