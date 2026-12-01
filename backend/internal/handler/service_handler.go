package handler

import (
	"ishadam-admin/internal/models"
	"ishadam-admin/internal/repository"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type ServiceHandler struct {
	adminPath string
	repo      *repository.ServiceRepository
	catRepo   *repository.CategoryRepository
}

func NewServiceHandler(adminPath string, repo *repository.ServiceRepository, catRepo *repository.CategoryRepository) *ServiceHandler {
	return &ServiceHandler{adminPath: adminPath, repo: repo, catRepo: catRepo}
}

func (h *ServiceHandler) List(c *gin.Context) {
	items, err := h.repo.List()
	if err != nil {
		c.String(http.StatusInternalServerError, "failed to load services")
		return
	}
	categories, _ := h.catRepo.ListByType("service")

	c.HTML(http.StatusOK, "services.html", gin.H{
		"Title":      "Services",
		"Active":     "services",
		"AdminPath":  h.adminPath,
		"Services":   items,
		"Categories": categories,
	})
}

func (h *ServiceHandler) Create(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("name"))
	catID, _ := strconv.Atoi(c.PostForm("category_id"))
	price, _ := strconv.ParseFloat(c.PostForm("price"), 64)
	status := strings.TrimSpace(c.PostForm("status"))
	if status != "inactive" {
		status = "active"
	}

	if name != "" && catID > 0 {
		_ = h.repo.Create(&models.Service{
			Name:        name,
			CategoryID:  uint(catID),
			Price:       price,
			Duration:    strings.TrimSpace(c.PostForm("duration")),
			Status:      status,
			Description: strings.TrimSpace(c.PostForm("description")),
		})
	}
	c.Redirect(http.StatusSeeOther, h.adminPath+"/services")
}

func (h *ServiceHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.Redirect(http.StatusSeeOther, h.adminPath+"/services")
		return
	}

	name := strings.TrimSpace(c.PostForm("name"))
	catID, _ := strconv.Atoi(c.PostForm("category_id"))
	price, _ := strconv.ParseFloat(c.PostForm("price"), 64)
	status := strings.TrimSpace(c.PostForm("status"))
	if status != "inactive" {
		status = "active"
	}

	if name != "" && catID > 0 {
		_ = h.repo.Update(uint(id), map[string]any{
			"name":        name,
			"category_id": uint(catID),
			"price":       price,
			"duration":    strings.TrimSpace(c.PostForm("duration")),
			"status":      status,
			"description": strings.TrimSpace(c.PostForm("description")),
		})
	}
	c.Redirect(http.StatusSeeOther, h.adminPath+"/services")
}

func (h *ServiceHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err == nil && id > 0 {
		_ = h.repo.Delete(uint(id))
	}
	c.Redirect(http.StatusSeeOther, h.adminPath+"/services")
}
