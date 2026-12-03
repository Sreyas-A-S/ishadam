package handler

import (
	"ishadam-admin/internal/models"
	"ishadam-admin/internal/repository"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type CrystalHandler struct {
	adminPath string
	repo      *repository.CrystalRepository
}

func NewCrystalHandler(adminPath string, repo *repository.CrystalRepository) *CrystalHandler {
	return &CrystalHandler{adminPath: adminPath, repo: repo}
}

func (h *CrystalHandler) List(c *gin.Context) {
	items, _ := h.repo.List()
	allCats, _ := h.repo.ListCrystalCategories()

	type subCatView struct {
		ID       uint
		Name     string
		ParentID uint
	}
	var topCats []models.Category
	var subCats []subCatView
	for _, cat := range allCats {
		if cat.ParentID == nil {
			topCats = append(topCats, cat)
		} else {
			subCats = append(subCats, subCatView{
				ID:       cat.ID,
				Name:     cat.Name,
				ParentID: *cat.ParentID,
			})
		}
	}

	c.HTML(http.StatusOK, "crystals.html", gin.H{
		"Title":      "Crystals",
		"Active":     "crystals",
		"AdminPath":  h.adminPath,
		"Crystals":   items,
		"Categories": topCats,
		"Subcats":    subCats,
		"Error":      c.Query("err"),
	})
}

func (h *CrystalHandler) Create(c *gin.Context) {
	title := strings.TrimSpace(c.PostForm("title"))
	catID, _ := strconv.ParseUint(c.PostForm("category_id"), 10, 64)
	subIDVal, _ := strconv.ParseUint(c.PostForm("subcategory_id"), 10, 64)
	price, _ := strconv.ParseFloat(c.PostForm("price"), 64)
	status := c.PostForm("status")
	if status != "inactive" {
		status = "active"
	}

	var subID *uint
	if subIDVal > 0 {
		v := uint(subIDVal)
		subID = &v
	}

	var imageURL string
	if fh, err := c.FormFile("image"); err == nil && fh.Size > 0 {
		savedURL, err := SaveSecureWebP(fh, "../assets/images/crystals")
		if err != nil {
			c.Redirect(http.StatusSeeOther, h.adminPath+"/crystals?err="+err.Error())
			return
		}
		imageURL = savedURL
	}

	if title != "" && catID > 0 {
		_ = h.repo.Create(&models.Crystal{
			Title:         title,
			CategoryID:    uint(catID),
			SubcategoryID: subID,
			Price:         price,
			Description:   c.PostForm("description"),
			ImageURL:      imageURL,
			Status:        status,
		})
	}
	c.Redirect(http.StatusSeeOther, h.adminPath+"/crystals")
}

func (h *CrystalHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	item, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.Redirect(http.StatusSeeOther, h.adminPath+"/crystals")
		return
	}

	if title := strings.TrimSpace(c.PostForm("title")); title != "" {
		item.Title = title
	}
	if catID, err := strconv.ParseUint(c.PostForm("category_id"), 10, 64); err == nil && catID > 0 {
		item.CategoryID = uint(catID)
	}
	if subIDVal, err := strconv.ParseUint(c.PostForm("subcategory_id"), 10, 64); err == nil && subIDVal > 0 {
		v := uint(subIDVal)
		item.SubcategoryID = &v
	} else {
		item.SubcategoryID = nil
	}
	item.Description = c.PostForm("description")
	if price, err := strconv.ParseFloat(c.PostForm("price"), 64); err == nil {
		item.Price = price
	}
	if status := c.PostForm("status"); status == "active" || status == "inactive" {
		item.Status = status
	}

	if fh, err := c.FormFile("image"); err == nil && fh.Size > 0 {
		savedURL, err := SaveSecureWebP(fh, "../assets/images/crystals")
		if err != nil {
			c.Redirect(http.StatusSeeOther, h.adminPath+"/crystals?err="+err.Error())
			return
		}
		item.ImageURL = savedURL
	}

	_ = h.repo.Update(item)
	c.Redirect(http.StatusSeeOther, h.adminPath+"/crystals")
}

func (h *CrystalHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if id > 0 {
		_ = h.repo.Delete(uint(id))
	}
	c.Redirect(http.StatusSeeOther, h.adminPath+"/crystals")
}
