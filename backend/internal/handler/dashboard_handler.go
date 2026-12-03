package handler

import (
	"encoding/json"
	"ishadam-admin/internal/repository"
	"net/http"
	"sync"
	"time"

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

var (
	quoteMu     sync.Mutex
	cachedDate  string
	cachedQuote = "Peace comes from within. Do not seek it without."
	cachedAuth  = "Buddha"
)

func (h *DashboardHandler) DailyQuote(c *gin.Context) {
	today := time.Now().Format("2006-01-02")

	quoteMu.Lock()
	if cachedDate == today {
		q, a := cachedQuote, cachedAuth
		quoteMu.Unlock()
		c.JSON(http.StatusOK, gin.H{"quote": q, "author": a})
		return
	}
	quoteMu.Unlock()

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("https://zenquotes.io/api/today")
	if err == nil {
		defer resp.Body.Close()
		var items []struct {
			Q string `json:"q"`
			A string `json:"a"`
		}
		if json.NewDecoder(resp.Body).Decode(&items) == nil && len(items) > 0 && items[0].Q != "" {
			quoteMu.Lock()
			cachedDate = today
			cachedQuote = items[0].Q
			cachedAuth = items[0].A
			quoteMu.Unlock()
			c.JSON(http.StatusOK, gin.H{"quote": items[0].Q, "author": items[0].A})
			return
		}
	}

	quoteMu.Lock()
	cachedDate = today
	q, a := cachedQuote, cachedAuth
	quoteMu.Unlock()
	c.JSON(http.StatusOK, gin.H{"quote": q, "author": a})
}
