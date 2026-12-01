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

func (h *AuthHandler) renderLogin(c *gin.Context, status int, errMsg string) {
	id, question := h.captcha.Generate()
	c.HTML(status, "login.html", gin.H{
		"AdminPath":       h.cfg.AdminPath,
		"CaptchaID":       id,
		"CaptchaQuestion": question,
		"Error":           errMsg,
	})
}
