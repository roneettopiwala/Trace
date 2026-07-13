package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/trace/backend/internal/models"
)

type ExaClient struct {
	apiKey     string
	httpClient *http.Client
}

func NewExaClient(apiKey string) *ExaClient {
	return &ExaClient{
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

type exaRequest struct {
	Query          string      `json:"query"`
	Type           string      `json:"type"`
	NumResults     int         `json:"numResults"`
	Category       string      `json:"category,omitempty"`
	IncludeDomains []string    `json:"includeDomains,omitempty"`
	Contents       exaContents `json:"contents"`
}

type exaContents struct {
	Text exaText `json:"text"`
}

type exaText struct {
	MaxCharacters int `json:"maxCharacters"`
}

type exaResponse struct {
	Results []exaResult `json:"results"`
}

type exaResult struct {
	URL     string `json:"url"`
	Title   string `json:"title"`
	Text    string `json:"text"`
}

// FindContacts searches Exa for relevant LinkedIn profiles at the given company
func (e *ExaClient) FindContacts(company, jobTitle string) ([]models.Contact, error) {
	log.Printf("🔍 Exa search: company=%s jobTitle=%s", company, jobTitle)

	queries := buildExaQueries(company, jobTitle)
	var allContacts []models.Contact
	seen := map[string]bool{}

	for _, q := range queries {
		results, err := e.search(q.query, q.category)
		if err != nil {
			log.Printf("⚠️  Exa search failed for query '%s': %v", q.query, err)
			continue
		}
		for _, r := range results {
			contact := parseExaResult(r, company, q.category)
			if contact == nil {
				continue
			}
			key := strings.ToLower(contact.Name + contact.LinkedInURL)
			if !seen[key] {
				seen[key] = true
				allContacts = append(allContacts, *contact)
			}
		}
	}

	log.Printf("✅ Exa returned %d total contacts", len(allContacts))
	return allContacts, nil
}

// search calls the Exa /search endpoint
func (e *ExaClient) search(query, category string) ([]exaResult, error) {
	body := exaRequest{
		Query:          query,
		Type:           "neural",
		NumResults:     5,
		Category:       category,
		IncludeDomains: []string{"linkedin.com"},
		Contents: exaContents{
			Text: exaText{MaxCharacters: 300},
		},
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", "https://api.exa.ai/search", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", e.apiKey)

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("exa request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("exa returned status %d", resp.StatusCode)
	}

	var result exaResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode exa response: %w", err)
	}

	return result.Results, nil
}

// parseExaResult extracts a Contact from an Exa LinkedIn result
func parseExaResult(r exaResult, company, category string) *models.Contact {
	// Only process LinkedIn profile URLs
	if !strings.Contains(r.URL, "linkedin.com/in/") {
		return nil
	}

	name := extractNameFromTitle(r.Title)
	if name == "" {
		return nil
	}

	// Exa text format: "# Name\n\nJob Title at Company\n\nLocation..."
	// Role is in the second paragraph
	role := extractRoleFromText(r.Text)
	if role == "" {
		role = extractRoleFromTitle(r.Title)
	}

	return &models.Contact{
		Name:        name,
		Title:       role,
		Email:       "",
		LinkedInURL: r.URL,
		Company:     company,
		Category:    category,
	}
}

// extractRoleFromText parses the job title out of Exa's LinkedIn text snippet
func extractRoleFromText(text string) string {
	// Split on double newline — second paragraph is the job title
	paragraphs := strings.Split(text, "\n\n")
	if len(paragraphs) < 2 {
		return ""
	}
	role := strings.TrimSpace(paragraphs[1])
	// Remove leading "# " markdown heading if present
	role = strings.TrimPrefix(role, "# ")
	// Strip " at Company" suffix if it's there
	if idx := strings.Index(strings.ToLower(role), " at "); idx > 0 {
		role = strings.TrimSpace(role[:idx])
	}
	// Ignore garbage like "500 connections" or location strings
	if len(role) > 80 || strings.Contains(role, "connections") || strings.Contains(role, "followers") {
		return ""
	}
	return role
}

// extractNameFromTitle parses "John Smith - Engineer at Stripe | LinkedIn"
func extractNameFromTitle(title string) string {
	// Remove " | LinkedIn" suffix
	title = strings.Split(title, " | LinkedIn")[0]
	title = strings.Split(title, " - LinkedIn")[0]

	// Name is everything before the first " - "
	parts := strings.SplitN(title, " - ", 2)
	name := strings.TrimSpace(parts[0])

	// Sanity check: names shouldn't be too long or contain special chars
	if len(name) == 0 || len(name) > 60 {
		return ""
	}
	return name
}

// extractRoleFromTitle parses the role portion of a LinkedIn title
func extractRoleFromTitle(title string) string {
	title = strings.Split(title, " | LinkedIn")[0]
	parts := strings.SplitN(title, " - ", 2)
	if len(parts) > 1 {
		return strings.TrimSpace(parts[1])
	}
	return ""
}

func containsAny(s string, keywords ...string) bool {
	for _, kw := range keywords {
		if strings.Contains(s, kw) {
			return true
		}
	}
	return false
}

type exaQuery struct {
	query    string
	category string
}

// buildExaQueries generates targeted Exa search queries based on the job title
func buildExaQueries(company, jobTitle string) []exaQuery {
	lower := strings.ToLower(jobTitle)

	// Always search for recruiters
	queries := []exaQuery{
		{
			query:    fmt.Sprintf(`technical recruiter "%s"`, company),
			category: "recruiter",
		},
	}

	// Add role-specific hiring manager query
	var managerQuery string
	switch {
	case containsAny(lower, "software", "engineer", "developer", "swe", "backend", "frontend", "fullstack"):
		managerQuery = fmt.Sprintf(`engineering manager "%s"`, company)
	case containsAny(lower, "product manager", "pm", "apm"):
		managerQuery = fmt.Sprintf(`director of product "%s"`, company)
	case containsAny(lower, "data scientist", "data engineer", "ml", "machine learning"):
		managerQuery = fmt.Sprintf(`head of data science "%s"`, company)
	case containsAny(lower, "design", "ux", "ui"):
		managerQuery = fmt.Sprintf(`head of design "%s"`, company)
	case containsAny(lower, "marketing", "growth"):
		managerQuery = fmt.Sprintf(`director of marketing "%s"`, company)
	default:
		managerQuery = fmt.Sprintf(`director manager "%s"`, company)
	}

	queries = append(queries, exaQuery{
		query:    managerQuery,
		category: "hiring_manager",
	})

	return queries
}
