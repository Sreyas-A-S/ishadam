package handler

import (
	"ishadam-admin/internal/repository"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	adminPath string
	catRepo   *repository.CategoryRepository
	prodRepo  *repository.ProductRepository
	svcRepo   *repository.ServiceRepository
}

func NewDashboardHandler(
	adminPath string,
	catRepo *repository.CategoryRepository,
	prodRepo *repository.ProductRepository,
	svcRepo *repository.ServiceRepository,
) *DashboardHandler {
	return &DashboardHandler{
		adminPath: adminPath,
		catRepo:   catRepo,
		prodRepo:  prodRepo,
		svcRepo:   svcRepo,
	}
}

func (h *DashboardHandler) Index(c *gin.Context) {
	catCount, _ := h.catRepo.Count()
	prodCount, _ := h.prodRepo.Count()
	svcCount, _ := h.svcRepo.Count()

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"Title":         "Dashboard",
		"Active":        "dashboard",
		"AdminPath":     h.adminPath,
		"CategoryCount": catCount,
		"ProductCount":  prodCount,
		"ServiceCount":  svcCount,
	})
}
