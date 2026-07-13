package models

import "time"

// AnalyzeRequest is received as multipart form data
type AnalyzeRequest struct {
	Company  string `form:"company" binding:"required"`
	JobTitle string `form:"job_title" binding:"required"`
}

// ResumeData is extracted from the uploaded PDF by Claude
type ResumeData struct {
	Name              string   `json:"name"`
	Email             string   `json:"email"`
	School            string   `json:"school"`
	Skills            []string `json:"skills"`
	ExperienceSummary string   `json:"experience_summary"`
	YearsExperience   int      `json:"years_experience"`
}

// Contact represents a person found via Apollo.io
type Contact struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Email       string `json:"email"`
	LinkedInURL string `json:"linkedin_url"`
	Company     string `json:"company"`
	Category    string `json:"category"` // "recruiter", "hiring_manager", "alumni", "common_ground"
}

// AnalyzeResponse is returned after parsing resume + finding contacts
type AnalyzeResponse struct {
	Resume   ResumeData `json:"resume"`
	Contacts []Contact  `json:"contacts"`
}

// GenerateEmailsRequest contains selected contacts and context
type GenerateEmailsRequest struct {
	Resume   ResumeData `json:"resume"`
	Contacts []Contact  `json:"contacts"`
	JobTitle string     `json:"job_title"`
	Company  string     `json:"company"`
}

// EmailDraft is a generated cold email for one contact
type EmailDraft struct {
	Contact Contact `json:"contact"`
	Subject string  `json:"subject"`
	Body    string  `json:"body"`
}

// GenerateEmailsResponse contains all drafted emails
type GenerateEmailsResponse struct {
	Emails []EmailDraft `json:"emails"`
}

// SearchCache for caching Apollo results in Postgres
type SearchCache struct {
	ID         uint      `gorm:"primaryKey"`
	Company    string    `gorm:"size:255;uniqueIndex:idx_company_type"`
	SearchType string    `gorm:"size:50;uniqueIndex:idx_company_type"`
	Results    string    `gorm:"type:jsonb"`
	CreatedAt  time.Time
	ExpiresAt  time.Time
}
