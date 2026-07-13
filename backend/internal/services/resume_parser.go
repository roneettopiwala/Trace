package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/trace/backend/internal/models"
)

type ResumeParser struct {
	client anthropic.Client
}

func NewResumeParser(apiKey string) *ResumeParser {
	client := anthropic.NewClient(option.WithAPIKey(apiKey))
	return &ResumeParser{client: client}
}

// ParseResume sends a PDF to Claude and extracts structured resume data
func (r *ResumeParser) ParseResume(pdfBytes []byte) (*models.ResumeData, error) {
	log.Println("📄 Parsing resume with Claude...")

	encoded := base64.StdEncoding.EncodeToString(pdfBytes)

	prompt := `You are a resume parser. Extract the following information from this resume and return it as valid JSON only (no markdown, no explanation):

{
  "name": "full name",
  "email": "email address or empty string",
  "school": "most recent or most notable university/college name, or empty string",
  "skills": ["skill1", "skill2"],
  "experience_summary": "2-3 sentence summary of their background and expertise",
  "years_experience": 0
}

Return only the JSON object, nothing else.`

	message, err := r.client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_6,
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				anthropic.NewDocumentBlock(anthropic.Base64PDFSourceParam{
					Data: encoded,
				}),
				anthropic.NewTextBlock(prompt),
			),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("claude resume parse failed: %w", err)
	}

	var rawJSON string
	for _, block := range message.Content {
		if block.Type == "text" {
			rawJSON = block.Text
			break
		}
	}

	if rawJSON == "" {
		return nil, fmt.Errorf("claude returned empty response")
	}

	var resume models.ResumeData
	if err := json.Unmarshal([]byte(rawJSON), &resume); err != nil {
		return nil, fmt.Errorf("failed to parse claude response as JSON: %w", err)
	}

	log.Printf("✅ Resume parsed: name=%s school=%s skills=%v", resume.Name, resume.School, resume.Skills)
	return &resume, nil
}
