package services

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/trace/backend/internal/models"
)
// GoogleSearchClient handles API calls to Google Custom Search
type GoogleSearchClient struct {
	apiKey         string
	searchEngineID string
	httpClient     *http.Client
}

// NewGoogleSearchClient creates a new search client
func NewGoogleSearchClient(apiKey, searchEngineID string) *GoogleSearchClient {
	return &GoogleSearchClient{
		apiKey:         apiKey,
		searchEngineID: searchEngineID,
		httpClient:     &http.Client{},
	}
}

// SearchLinkedIn searches for LinkedIn profiles matching the query
func (g *GoogleSearchClient) SearchLinkedIn(query string) ([]models.Contact, error) {
	log.Printf("🔍 Searching: %s", query)

	// Build the API URL
	baseURL := "https://www.googleapis.com/customsearch/v1"
	params := url.Values{}
	params.Set("key", g.apiKey)
	params.Set("cx", g.searchEngineID)
	params.Set("q", query)
	params.Set("num", "5") // Get 5 results

	fullURL := baseURL + "?" + params.Encode()

	// Make the request
	resp, err := g.httpClient.Get(fullURL)
	if err != nil {
		log.Printf("❌ API call failed: %v", err)
		return nil, fmt.Errorf("failed to call Google API: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("📡 Response status: %d", resp.StatusCode)

	// Parse response
	var result GoogleSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("❌ Parse failed: %v", err)
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	log.Printf("✅ Found %d results", len(result.Items))

	// Convert to contacts
	contacts := make([]models.Contact, 0, len(result.Items))
	for _, item := range result.Items {
		contact := parseSearchResult(item)
		if contact != nil {
			contacts = append(contacts, *contact)
		}
	}

	return contacts, nil
}

// parseSearchResult extracts contact info from a search result
func parseSearchResult(item SearchItem) *models.Contact {
	// Extract name from title (usually "Name - Title | LinkedIn")
	name := extractName(item.Title)
	if name == "" {
		return nil
	}

	// Extract role from snippet or title
	role := extractRole(item.Title, item.Snippet)

	return &models.Contact{
		Name:        name,
		Role:        role,
		LinkedInURL: item.Link,
	}
}

// extractName gets the name from a LinkedIn title
// Example: "John Smith - Software Engineer | LinkedIn" → "John Smith"
func extractName(title string) string {
	// Remove " | LinkedIn" suffix
	title = strings.Split(title, " | LinkedIn")[0]
	title = strings.Split(title, " - LinkedIn")[0]

	// Get the part before the first " - "
	parts := strings.SplitN(title, " - ", 2)
	if len(parts) > 0 {
		return strings.TrimSpace(parts[0])
	}
	return ""
}

// extractRole gets the role from title or snippet
func extractRole(title, snippet string) string {
	// Try to get from title first
	parts := strings.SplitN(title, " - ", 2)
	if len(parts) > 1 {
		role := strings.Split(parts[1], " | LinkedIn")[0]
		return strings.TrimSpace(role)
	}

	// Fallback to snippet (first sentence)
	if snippet != "" {
		sentences := strings.SplitN(snippet, ".", 2)
		if len(sentences) > 0 {
			return strings.TrimSpace(sentences[0])
		}
	}

	return "LinkedIn Member"
}

// Google API Response structures
type GoogleSearchResponse struct {
	Items []SearchItem `json:"items"`
}

type SearchItem struct {
	Title   string `json:"title"`
	Link    string `json:"link"`
	Snippet string `json:"snippet"`
}


