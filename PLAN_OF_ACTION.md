# PLAN OF ACTION: Google Custom Search API Integration

## Overview

Replace mock contact data with real LinkedIn profile searches using Google Custom Search JSON API.

---

## What We're Building

Currently, our backend returns **fake contacts**:
```go
return []models.Contact{
    { Name: "Sarah Chen", Role: "Software Engineer", ... },  // FAKE
}
```

After this step, we'll return **real LinkedIn profiles** found via Google:
```go
// Search: "site:linkedin.com/in software engineer Shopify"
return []models.Contact{
    { Name: "John Smith", Role: "Software Engineer at Shopify", LinkedInURL: "linkedin.com/in/johnsmith" },  // REAL
}
```

---

## How Google Custom Search Works

1. **Create a Programmable Search Engine** (free)
   - Restricted to `linkedin.com/in/*`
   
2. **Get API Key** from Google Cloud Console

3. **Make API calls:**
   ```
   GET https://www.googleapis.com/customsearch/v1
     ?key=YOUR_API_KEY
     &cx=YOUR_SEARCH_ENGINE_ID
     &q=site:linkedin.com/in software engineer Shopify
   ```

4. **Parse results** → Extract name, role, LinkedIn URL

---

## Search Queries for Each Category

| Category | Search Query |
|----------|--------------|
| **Alumni** | `site:linkedin.com/in "UCLA" "Shopify"` |
| **Recruiters** | `site:linkedin.com/in recruiter OR "talent acquisition" "Shopify"` |
| **Common Ground** | `site:linkedin.com/in "Shopify" "powerlifting" OR "open source"` |

---

## New Files to Create

```
backend/
├── internal/
│   ├── services/
│   │   ├── search_manager.go    # UPDATE: Use real API
│   │   └── google_search.go     # NEW: Google API client
│   └── config/
│       └── config.go            # NEW: Load API keys from env
└── .env                         # UPDATE: Add Google API keys
```

---

## Changes Summary

### 1. Create Google Search Client (`google_search.go`)
- Function: `SearchLinkedIn(query string) → []SearchResult`
- Makes HTTP request to Google Custom Search API
- Parses JSON response
- Returns structured results

### 2. Update Search Manager (`search_manager.go`)
- Replace mock data with real Google API calls
- Build search queries for each category:
  - Alumni: Include user's school
  - Recruiters: Search for recruiter/talent roles
  - Common Ground: Search for shared interests

### 3. Add Configuration (`config.go`)
- Load `GOOGLE_API_KEY` from environment
- Load `GOOGLE_SEARCH_ENGINE_ID` from environment

### 4. Update `.env`
```env
DATABASE_URL=...
GOOGLE_API_KEY=your_api_key_here
GOOGLE_SEARCH_ENGINE_ID=your_cx_here
```

---

## API Rate Limits & Costs

| Plan | Queries/Day | Cost |
|------|-------------|------|
| Free | 100 | $0 |
| Paid | 10,000+ | $5 per 1,000 queries |

**For MVP:** Free tier (100/day) is enough for testing.

---

## Setup Instructions (You'll Need to Do)

### Step 1: Create Programmable Search Engine
1. Go to: https://programmablesearchengine.google.com/
2. Click "Add" to create new search engine
3. Sites to search: `linkedin.com/in/*`
4. Name: "Trace LinkedIn Search"
5. Copy the **Search Engine ID** (cx)

### Step 2: Get API Key
1. Go to: https://console.cloud.google.com/
2. Create new project (or use existing)
3. Enable "Custom Search API"
4. Create credentials → API Key
5. Copy the **API Key**

### Step 3: Add to `.env`
```env
GOOGLE_API_KEY=AIza...
GOOGLE_SEARCH_ENGINE_ID=a1b2c3...
```

---

## Deliverables

After approval, I will:

1. Create `internal/config/config.go` - Load env vars
2. Create `internal/services/google_search.go` - API client
3. Update `internal/services/search_manager.go` - Use real searches
4. Update `.env.example` with new variables

---

## Trade-offs

| Decision | Reasoning |
|----------|-----------|
| **Google CSE vs LinkedIn API** | LinkedIn API requires partnership approval. Google CSE works immediately. |
| **100 free queries/day** | Enough for MVP testing. Cache reduces API calls. |
| **Simple query strings** | Complex boolean queries may not work well with free tier. |

---

## Do you approve this plan?

Reply **"Yes"** to proceed, or provide feedback.
