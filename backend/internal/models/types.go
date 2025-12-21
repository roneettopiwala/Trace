package models

import "time"

// SearchRequest represents the incoming request from the Chrome extension
type SearchRequest struct {
	Company    string `json:"company" binding:"required"`
	JobTitle   string `json:"job_title" binding:"required"`
	UserSchool string `json:"user_school,omitempty"`
}

// Contact represents a single LinkedIn contact found during search
type Contact struct {
	Name        string `json:"name"`
	Role        string `json:"role"`
	LinkedInURL string `json:"linkedin_url"`
	MatchReason string `json:"match_reason,omitempty"` // Only used for CommonGround contacts
}

// SearchResponse contains all contacts found across the 3 categories
type SearchResponse struct {
	Alumni       []Contact `json:"alumni"`
	Recruiters   []Contact `json:"recruiters"`
	CommonGround []Contact `json:"common_ground"`
}

type SearchCache struct {
	ID         uint      `gorm:"primaryKey"`
	Company    string    `gorm:"size:255;uniqueIndex:idx_company_type"`
	SearchType string    `gorm:"size:50;uniqueIndex:idx_company_type"` 
	Results    string    `gorm:"type:jsonb"`
	CreatedAt  time.Time
	ExpiresAt  time.Time
}