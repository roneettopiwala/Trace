package repository

import (
	"encoding/json"
	"time"

	"github.com/trace/backend/internal/models"
	"gorm.io/gorm"
)

type CacheRepository struct {
	db *gorm.DB
}


func NewCacheRepository(db *gorm.DB) *CacheRepository {
	return &CacheRepository{db: db}
}


func (r *CacheRepository) GetCache(company, searchType string) ([]models.Contact, bool) {
	var cache models.SearchCache

	result := r.db.Where(
		"company = ? AND search_type = ? AND expires_at > ?",
		company, searchType, time.Now(),
	).First(&cache)

	// Cache miss - return false
	if result.Error != nil {
		return nil, false
	}

	// Cache hit - parse JSON
	var contacts []models.Contact
	json.Unmarshal([]byte(cache.Results), &contacts)

	return contacts, true
}


func (r *CacheRepository) SetCache(company, searchType string, contacts []models.Contact) error {

	jsonData, err := json.Marshal(contacts)
	if err != nil {
		return err
	}

	cache := models.SearchCache{
		Company: company,
		SearchType: searchType,
		Results: string(jsonData),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	result := r.db.Where("company = ? AND search_type = ?", company, searchType).
	Assign(cache).
	FirstOrCreate(&cache)


	return result.Error


}

