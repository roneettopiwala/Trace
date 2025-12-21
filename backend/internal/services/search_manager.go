package services

import (
	"sync"
	"time"

	"github.com/trace/backend/internal/models"
	repository "github.com/trace/backend/internal/repo" 
)

// SearchManager handles concurrent LinkedIn searches across 3 categories
type SearchManager struct {

	cache *repository.CacheRepository
	// Future: Add API clients, cache, etc.
}

// NewSearchManager creates a new SearchManager instance
func NewSearchManager(cache *repository.CacheRepository) *SearchManager {
	return &SearchManager{cache: cache}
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
// TODO: Replace with real Google Custom Search API call
func (sm *SearchManager) searchAlumni(company, school string) []models.Contact {



	if cached, found := sm.cache.GetCache(company, "alumni"); found {
		return cached
	}
	// Simulate API latency
	time.Sleep(200 * time.Millisecond)

	// Mock data - will be replaced with real API calls
	contacts := []models.Contact{
		{
			Name:        "Sarah Chen",
			Role:        "Software Engineer",
			LinkedInURL: "https://linkedin.com/in/sarahchen",
		},
		{
			Name:        "James Wilson",
			Role:        "Product Manager",
			LinkedInURL: "https://linkedin.com/in/jameswilson",
		},
	}

	sm.cache.SetCache(company, "alumni", contacts)

	return contacts
}

// searchRecruiters finds recruiters and talent acquisition at the company
// TODO: Replace with real Google Custom Search API call
func (sm *SearchManager) searchRecruiters(company string) []models.Contact {

	if cached, found := sm.cache.GetCache(company, "recruiters"); found {
		return cached
	}
	// Simulate API latency
	time.Sleep(200 * time.Millisecond)

	// Mock data
	contacts := []models.Contact{
		{
			Name:        "Mike Johnson",
			Role:        "Talent Acquisition",
			LinkedInURL: "https://linkedin.com/in/mikejohnson",
		},
		{
			Name:        "Emily Davis",
			Role:        "Technical Recruiter",
			LinkedInURL: "https://linkedin.com/in/emilydavis",
		},
	}

	sm.cache.SetCache(company, "recruiters", contacts)
	

	return contacts
}

// searchCommonGround finds people with shared interests/background
// TODO: Replace with real Google Custom Search API call
func (sm *SearchManager) searchCommonGround(company string) []models.Contact {

	if cached, found := sm.cache.GetCache(company, "common_ground"); found {
		return cached
	}
	// Simulate API latency
	time.Sleep(200 * time.Millisecond)

	// Mock data - includes MatchReason for shared interests
	contacts := []models.Contact{
		{
			Name:        "David Park",
			Role:        "Senior Developer",
			LinkedInURL: "https://linkedin.com/in/davidpark",
			MatchReason: "Powerlifting enthusiast",
		},
		{
			Name:        "Lisa Wang",
			Role:        "Engineering Manager",
			LinkedInURL: "https://linkedin.com/in/lisawang",
			MatchReason: "Open source contributor",
		},
	}

	sm.cache.SetCache(company, "common_ground", contacts)

	return contacts

}

