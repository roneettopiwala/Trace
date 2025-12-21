package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/trace/backend/internal/models"
	"github.com/trace/backend/internal/services"
)

// SearchHandler handles HTTP requests for contact searches
type SearchHandler struct {
	searchManager *services.SearchManager
}

// NewSearchHandler creates a new SearchHandler with dependencies
func NewSearchHandler(sm *services.SearchManager) *SearchHandler {
	return &SearchHandler{
		searchManager: sm,
	}
}

// HandleSearch processes POST /api/search requests
func (h *SearchHandler) HandleSearch(c *gin.Context) {
	var req models.SearchRequest

	// Bind and validate JSON body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: company and job_title are required",
		})
		return
	}

	// Run concurrent searches
	response := h.searchManager.Search(req)

	c.JSON(http.StatusOK, response)
}

