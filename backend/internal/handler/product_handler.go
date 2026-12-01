package handler

import (
	"ishadam-admin/internal/models"
	"ishadam-admin/internal/repository"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	adminPath string
	repo      *repository.ProductRepository
	catRepo   *repository.CategoryRepository
}

func NewProductHandler(adminPath string, repo *repository.ProductRepository, catRepo *repository.CategoryRepository) *ProductHandler {
	return &ProductHandler{adminPath: adminPath, repo: repo, catRepo: catRepo}
}

func (h *ProductHandler) List(c *gin.Context) {
	items, err := h.repo.List()
	if err != nil {
		c.String(http.StatusInternalServerError, "failed to load products")
		return
	}
	categories, _ := h.catRepo.ListByType("product")

	c.HTML(http.StatusOK, "products.html", gin.H{
		"Title":      "Products",
		"Active":     "products",
		"AdminPath":  h.adminPath,
		"Products":   items,
		"Categories": categories,
	})
}

func (h *ProductHandler) Create(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("name"))
	catID, _ := strconv.Atoi(c.PostForm("category_id"))
	price, _ := strconv.ParseFloat(c.PostForm("price"), 64)
	stock, _ := strconv.Atoi(c.PostForm("stock"))
	status := strings.TrimSpace(c.PostForm("status"))
	if status != "inactive" {
		status = "active"
	}

	if name != "" && catID > 0 {
		_ = h.repo.Create(&models.Product{
			Name:        name,
			CategoryID:  uint(catID),
			Price:       price,
			Stock:       stock,
			Status:      status,
			ImageURL:    strings.TrimSpace(c.PostForm("image_url")),
			Description: strings.TrimSpace(c.PostForm("description")),
		})
	}
	c.Redirect(http.StatusSeeOther, h.adminPath+"/products")
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.Redirect(http.StatusSeeOther, h.adminPath+"/products")
		return
	}

	name := strings.TrimSpace(c.PostForm("name"))
	catID, _ := strconv.Atoi(c.PostForm("category_id"))
	price, _ := strconv.ParseFloat(c.PostForm("price"), 64)
	stock, _ := strconv.Atoi(c.PostForm("stock"))
	status := strings.TrimSpace(c.PostForm("status"))
	if status != "inactive" {
		status = "active"
	}

	if name != "" && catID > 0 {
		_ = h.repo.Update(uint(id), map[string]any{
			"name":        name,
			"category_id": uint(catID),
			"price":       price,
			"stock":       stock,
			"status":      status,
			"image_url":   strings.TrimSpace(c.PostForm("image_url")),
			"description": strings.TrimSpace(c.PostForm("description")),
		})
	}
	c.Redirect(http.StatusSeeOther, h.adminPath+"/products")
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err == nil && id > 0 {
		_ = h.repo.Delete(uint(id))
	}
	c.Redirect(http.StatusSeeOther, h.adminPath+"/products")
}
