package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/trace/backend/internal/models"
)

type EmailGenerator struct {
	client anthropic.Client
}

func NewEmailGenerator(apiKey string) *EmailGenerator {
	client := anthropic.NewClient(option.WithAPIKey(apiKey))
	return &EmailGenerator{client: client}
}

type emailOutput struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// GenerateEmails creates a personalized cold email for each selected contact
func (g *EmailGenerator) GenerateEmails(req models.GenerateEmailsRequest) ([]models.EmailDraft, error) {
	log.Printf("✉️  Generating %d emails...", len(req.Contacts))

	drafts := make([]models.EmailDraft, 0, len(req.Contacts))

	for _, contact := range req.Contacts {
		draft, err := g.generateOne(req.Resume, contact, req.JobTitle, req.Company)
		if err != nil {
			log.Printf("⚠️  Failed to generate email for %s: %v", contact.Name, err)
			continue
		}
		drafts = append(drafts, models.EmailDraft{
			Contact: contact,
			Subject: draft.Subject,
			Body:    draft.Body,
		})
	}

	return drafts, nil
}

func (g *EmailGenerator) generateOne(resume models.ResumeData, contact models.Contact, jobTitle, company string) (*emailOutput, error) {
	skillsStr := strings.Join(resume.Skills, ", ")

	prompt := fmt.Sprintf(`You are helping %s write a personalized cold email to %s (%s at %s).

Context about the sender:
- Name: %s
- School: %s
- Skills: %s
- Background: %s

Context about the opportunity:
- Applied role: %s at %s
- Recipient category: %s

Write a short, genuine, non-generic cold email. Guidelines:
- Subject line: compelling and specific (not generic)
- 3-4 short paragraphs max
- Opening: reference something specific about their role or company
- Middle: briefly mention 1-2 relevant skills/experiences that connect to the role
- Close: clear, low-pressure ask (a 15-min call or any advice they can share)
- Tone: professional but human
- Do NOT use filler phrases like "I hope this email finds you well" or "I'm reaching out because"

Return only valid JSON with no markdown or extra text:
{"subject":"email subject line","body":"full email body with \\n for line breaks"}`,
		resume.Name, contact.Name, contact.Title, contact.Company,
		resume.Name, resume.School, skillsStr, resume.ExperienceSummary,
		jobTitle, company,
		contact.Category,
	)

	message, err := g.client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_6,
		MaxTokens: 1024,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(prompt))},
	})
	if err != nil {
		return nil, fmt.Errorf("claude email generation failed: %w", err)
	}

	var rawJSON string
	for _, block := range message.Content {
		if block.Type == "text" {
			rawJSON = block.Text
			break
		}
	}

	var output emailOutput
	if err := json.Unmarshal([]byte(rawJSON), &output); err != nil {
		return nil, fmt.Errorf("failed to parse email JSON: %w", err)
	}

	return &output, nil
}
