package handlers

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/trace/backend/internal/services"
)

type AnalyzeHandler struct {
	resumeParser *services.ResumeParser
	exaClient    *services.ExaClient
}

func NewAnalyzeHandler(rp *services.ResumeParser, ec *services.ExaClient) *AnalyzeHandler {
	return &AnalyzeHandler{
		resumeParser: rp,
		exaClient:    ec,
	}
}

// HandleAnalyze processes POST /api/analyze (multipart form: company, job_title, resume PDF)
func (h *AnalyzeHandler) HandleAnalyze(c *gin.Context) {
	company := c.PostForm("company")
	jobTitle := c.PostForm("job_title")

	if company == "" || jobTitle == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company and job_title are required"})
		return
	}

	// Read uploaded resume PDF
	file, _, err := c.Request.FormFile("resume")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "resume PDF is required"})
		return
	}
	defer file.Close()

	pdfBytes, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read resume file"})
		return
	}

	// Parse resume with Claude (run concurrently with Apollo search)
	type resumeResult struct {
		data interface{}
		err  error
	}
	type contactResult struct {
		data interface{}
		err  error
	}

	resumeCh := make(chan resumeResult, 1)
	contactCh := make(chan contactResult, 1)

	go func() {
		resume, err := h.resumeParser.ParseResume(pdfBytes)
		resumeCh <- resumeResult{resume, err}
	}()

	go func() {
		contacts, err := h.exaClient.FindContacts(company, jobTitle)
		contactCh <- contactResult{contacts, err}
	}()

	rRes := <-resumeCh
	cRes := <-contactCh

	if rRes.err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to parse resume: " + rRes.err.Error()})
		return
	}
	if cRes.err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to find contacts: " + cRes.err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"resume":   rRes.data,
		"contacts": cRes.data,
	})
}
