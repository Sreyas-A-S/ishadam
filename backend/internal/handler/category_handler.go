package handler

import (
	"ishadam-admin/internal/models"
	"ishadam-admin/internal/repository"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	adminPath string
	repo      *repository.CategoryRepository
}

func NewCategoryHandler(adminPath string, repo *repository.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{adminPath: adminPath, repo: repo}
}

func (h *CategoryHandler) List(c *gin.Context) {
	items, err := h.repo.List()
	if err != nil {
		c.String(http.StatusInternalServerError, "failed to load categories")
		return
	}

	c.HTML(http.StatusOK, "categories.html", gin.H{
		"Title":      "Categories",
		"Active":     "categories",
		"AdminPath":  h.adminPath,
		"Categories": items,
	})
}

func (h *CategoryHandler) Create(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("name"))
	catType := strings.TrimSpace(c.PostForm("type"))
	if catType != "service" && catType != "crystal" {
		catType = "product"
	}
	slug := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	var parentID *uint
	if pid, err := strconv.ParseUint(c.PostForm("parent_id"), 10, 64); err == nil && pid > 0 {
		v := uint(pid)
		parentID = &v
	}

	if name != "" {
		_ = h.repo.Create(&models.Category{
			Name:     name,
			Slug:     slug,
			Type:     catType,
			ParentID: parentID,
		})
	}
	c.Redirect(http.StatusSeeOther, h.adminPath+"/categories")
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.Redirect(http.StatusSeeOther, h.adminPath+"/categories")
		return
	}

	name := strings.TrimSpace(c.PostForm("name"))
	catType := strings.TrimSpace(c.PostForm("type"))
	if catType != "service" {
		catType = "product"
	}
	slug := strings.ToLower(strings.ReplaceAll(name, " ", "-"))

	if name != "" {
		_ = h.repo.Update(uint(id), map[string]any{
			"name": name,
			"slug": slug,
			"type": catType,
		})
	}
	c.Redirect(http.StatusSeeOther, h.adminPath+"/categories")
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err == nil && id > 0 {
		_ = h.repo.Delete(uint(id))
	}
	c.Redirect(http.StatusSeeOther, h.adminPath+"/categories")
}
