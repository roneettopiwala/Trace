package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/trace/backend/internal/models"
	"github.com/trace/backend/internal/services"
)

type EmailHandler struct {
	generator *services.EmailGenerator
}

func NewEmailHandler(eg *services.EmailGenerator) *EmailHandler {
	return &EmailHandler{generator: eg}
}

// HandleGenerateEmails processes POST /api/emails/generate
func (h *EmailHandler) HandleGenerateEmails(c *gin.Context) {
	var req models.GenerateEmailsRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if len(req.Contacts) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least one contact is required"})
		return
	}

	drafts, err := h.generator.GenerateEmails(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate emails: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.GenerateEmailsResponse{Emails: drafts})
}
