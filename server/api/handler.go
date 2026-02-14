package api

import (
	"net"
	"net-sentinel/model"
	"net-sentinel/monitor"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db        *gorm.DB
	scheduler *monitor.Scheduler
}

func NewHandler(db *gorm.DB, scheduler *monitor.Scheduler) *Handler {
	return &Handler{db: db, scheduler: scheduler}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.GET("/nodes", h.ListNodes)
		api.POST("/nodes", h.CreateNode)
		api.PUT("/nodes/:id", h.UpdateNode)
		api.DELETE("/nodes/:id", h.DeleteNode)
		api.POST("/nodes/reorder", h.ReorderNodes)
		api.GET("/stats", h.GetStats)
		api.POST("/trigger", h.Trigger)
	}
}

func (h *Handler) ListNodes(c *gin.Context) {
	var nodes []model.Node
	if err := h.db.Order("sort_order asc, id asc").Find(&nodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, nodes)
}

func (h *Handler) CreateNode(c *gin.Context) {
	var node model.Node
	if err := c.ShouldBindJSON(&node); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if node.Name == "" || node.Host == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and host are required"})
		return
	}

	if ip := net.ParseIP(node.Host); ip == nil {
		if _, err := net.LookupHost(node.Host); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid host"})
			return
		}
	}

	if err := h.db.Create(&node).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Immediately check the new node
	go func() {
		results := monitor.CheckNode(&node)
		for _, r := range results {
			h.db.Create(&r)
		}
	}()

	c.JSON(http.StatusCreated, node)
}

func (h *Handler) UpdateNode(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var node model.Node
	if err := h.db.First(&node, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "node not found"})
		return
	}

	var input model.Node
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	node.Name = input.Name
	node.Host = input.Host
	node.Port = input.Port
	node.SortOrder = input.SortOrder

	if err := h.db.Save(&node).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, node)
}

func (h *Handler) DeleteNode(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.db.Delete(&model.Node{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.db.Where("node_id = ?", id).Delete(&model.PingResult{})
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *Handler) GetStats(c *gin.Context) {
	since := time.Now().Add(-1 * time.Hour)

	var results []model.PingResult
	if err := h.db.Where("created_at > ?", since).Order("created_at asc").Find(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, results)
}

func (h *Handler) Trigger(c *gin.Context) {
	go h.scheduler.RunAll()
	c.JSON(http.StatusOK, gin.H{"message": "triggered"})
}

func (h *Handler) ReorderNodes(c *gin.Context) {
	var input struct {
		NodeIDs []uint `json:"node_ids"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, nodeID := range input.NodeIDs {
		h.db.Model(&model.Node{}).Where("id = ?", nodeID).Update("sort_order", i)
	}

	c.JSON(http.StatusOK, gin.H{"message": "reordered"})
}
