package handler

import (
	"ishadam-admin/internal/repository"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type SettingsHandler struct {
	adminPath string
	repo      *repository.SettingsRepository
}

func NewSettingsHandler(adminPath string, repo *repository.SettingsRepository) *SettingsHandler {
	return &SettingsHandler{adminPath: adminPath, repo: repo}
}

// PublicGet serves public site settings at GET /api/v1/settings.
func (h *SettingsHandler) PublicGet(c *gin.Context) {
	s, err := h.repo.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load settings"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"instagram_url": s.InstagramURL,
		"youtube_url":   s.YouTubeURL,
		"facebook_url":  s.FacebookURL,
		"whatsapp_url":  s.WhatsAppURL,
		"phone":         s.Phone,
		"email":         s.Email,
		"location":      s.Location,
	})
}

func (h *SettingsHandler) Page(c *gin.Context) {
	s, err := h.repo.Get()
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to load settings")
		return
	}
	c.HTML(http.StatusOK, "settings.html", gin.H{
		"Title":     "Settings",
		"Active":    "settings",
		"AdminPath": h.adminPath,
		"Settings":  s,
	})
}

func (h *SettingsHandler) Update(c *gin.Context) {
	s, err := h.repo.Get()
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to load settings")
		return
	}

	s.InstagramURL = strings.TrimSpace(c.PostForm("instagram_url"))
	s.YouTubeURL = strings.TrimSpace(c.PostForm("youtube_url"))
	s.FacebookURL = strings.TrimSpace(c.PostForm("facebook_url"))
	s.WhatsAppURL = strings.TrimSpace(c.PostForm("whatsapp_url"))
	s.Phone = strings.TrimSpace(c.PostForm("phone"))
	s.Email = strings.TrimSpace(c.PostForm("email"))
	s.Location = strings.TrimSpace(c.PostForm("location"))

	if err := h.repo.Update(s); err != nil {
		c.HTML(http.StatusInternalServerError, "settings.html", gin.H{
			"Title":     "Settings",
			"Active":    "settings",
			"AdminPath": h.adminPath,
			"Settings":  s,
			"Error":     "Failed to save settings.",
		})
		return
	}

	c.HTML(http.StatusOK, "settings.html", gin.H{
		"Title":     "Settings",
		"Active":    "settings",
		"AdminPath": h.adminPath,
		"Settings":  s,
		"Success":   "Settings updated successfully.",
	})
}
