package services

import (
	"fmt"
	"sync"

	"github.com/trace/backend/internal/models"
	repository "github.com/trace/backend/internal/repo" 
)

// SearchManager handles concurrent LinkedIn searches across 3 categories
type SearchManager struct {

	cache *repository.CacheRepository

	googleClient *GoogleSearchClient
}

// NewSearchManager creates a new SearchManager instance
func NewSearchManager(cache *repository.CacheRepository, googleClient *GoogleSearchClient) *SearchManager {
	return &SearchManager{
		cache:        cache,
		googleClient: googleClient,
	}
}


// Search runs all 3 search queries in parallel and returns combined results
func (sm *SearchManager) Search(req models.SearchRequest) models.SearchResponse {
	var wg sync.WaitGroup

	// Channels to collect results from each goroutine
	alumniChan := make(chan []models.Contact, 1)
	recruitersChan := make(chan []models.Contact, 1)
	commonGroundChan := make(chan []models.Contact, 1)

	// Launch 3 concurrent searches
	wg.Add(3)

	go func() {
		defer wg.Done()
		alumniChan <- sm.searchAlumni(req.Company, req.UserSchool)
	}()

	go func() {
		defer wg.Done()
		recruitersChan <- sm.searchRecruiters(req.Company)
	}()

	go func() {
		defer wg.Done()
		commonGroundChan <- sm.searchCommonGround(req.Company)
	}()

	// Wait for all searches to complete
	wg.Wait()

	// Close channels after all goroutines finish
	close(alumniChan)
	close(recruitersChan)
	close(commonGroundChan)

	// Collect results
	return models.SearchResponse{
		Alumni:       <-alumniChan,
		Recruiters:   <-recruitersChan,
		CommonGround: <-commonGroundChan,
	}
}

// searchAlumni finds school alumni at the target company
func (sm *SearchManager) searchAlumni(company, school string) []models.Contact {
	// Check cache first
	if cached, found := sm.cache.GetCache(company, "alumni"); found {
		return cached
	}

	// Build search query
	query := fmt.Sprintf(`site:linkedin.com/in "%s" "%s"`, school, company)
	if school == "" {
		query = fmt.Sprintf(`site:linkedin.com/in "%s"`, company)
	}

	// Call Google API
	contacts, err := sm.googleClient.SearchLinkedIn(query)
	if err != nil {
		return []models.Contact{} // Return empty on error
	}

	// Save to cache
	sm.cache.SetCache(company, "alumni", contacts)

	return contacts
}


// searchRecruiters finds recruiters and talent acquisition at the company
func (sm *SearchManager) searchRecruiters(company string) []models.Contact {
	// Check cache first
	if cached, found := sm.cache.GetCache(company, "recruiters"); found {
		return cached
	}

	// Build search query
	query := fmt.Sprintf(`site:linkedin.com/in recruiter OR "talent acquisition" "%s"`, company)

	// Call Google API
	contacts, err := sm.googleClient.SearchLinkedIn(query)
	if err != nil {
		return []models.Contact{}
	}

	// Save to cache
	sm.cache.SetCache(company, "recruiters", contacts)

	return contacts
}

// searchCommonGround finds people with shared interests at the company
func (sm *SearchManager) searchCommonGround(company string) []models.Contact {
	// Check cache first
	if cached, found := sm.cache.GetCache(company, "common_ground"); found {
		return cached
	}

	// Build search query (searching for common interests)
	query := fmt.Sprintf(`site:linkedin.com/in "%s"`, company)

	// Call Google API
	contacts, err := sm.googleClient.SearchLinkedIn(query)
	if err != nil {
		return []models.Contact{}
	}

	// Save to cache
	sm.cache.SetCache(company, "common_ground", contacts)

	return contacts
}

