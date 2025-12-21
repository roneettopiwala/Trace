# PLAN OF ACTION: Step 3 - Frontend Scraper (Chrome Extension)

## Overview

Build a Chrome Extension (Manifest V3) using React + Vite + TypeScript that:
1. Detects when user is on a job posting page (Greenhouse, Lever)
2. Scrapes company name and job title using a "Selector Map" pattern
3. Sends data to backend and displays results in a popup with 3 tabs

---

## Project Structure

```
frontend/
├── public/
│   └── manifest.json         # Chrome Extension config (Manifest V3)
├── src/
│   ├── content/
│   │   └── content.ts        # Content script - runs on job pages
│   ├── popup/
│   │   ├── Popup.tsx         # Main popup component
│   │   ├── components/
│   │   │   ├── TabView.tsx   # Alumni/Recruiters/CommonGround tabs
│   │   │   └── ContactCard.tsx  # Single contact display
│   │   └── main.tsx          # Popup entry point
│   ├── background/
│   │   └── background.ts     # Service worker (future use)
│   ├── lib/
│   │   ├── api.ts            # Backend API calls
│   │   └── selectors.ts      # Selector Map for scraping
│   └── types/
│       └── index.ts          # Shared TypeScript types
├── index.html                # Popup HTML
├── vite.config.ts
├── tailwind.config.js
├── tsconfig.json
└── package.json
```

---

## Key Components

### 1. Manifest V3 (`manifest.json`)

```json
{
  "manifest_version": 3,
  "name": "Trace - Headhunting Assistant",
  "version": "1.0.0",
  "permissions": ["activeTab", "storage", "scripting"],
  "host_permissions": [
    "<all_urls>",
    "http://localhost:8080/*"
  ],
  "action": {
    "default_popup": "index.html"
  }
}
```

**Note:** We use `<all_urls>` so the extension works on ANY job site. The content script runs on-demand when popup opens (not automatically on every page).

---

### 2. Hybrid Scraping Strategy (`lib/selectors.ts`)

**Problem:** We can't predict every job site a user might visit.

**Solution:** Use a 2-tier approach:

#### Tier 1: Known Sites (Auto-scrape)

Selector map for popular job boards:

```typescript
const SELECTORS: SelectorMap = {
  "boards.greenhouse.io": { company: ".company-name", jobTitle: ".job-title" },
  "jobs.lever.co": { company: ".company-header", jobTitle: ".posting-headline h2" },
  "myworkdayjobs.com": { company: ".css-...", jobTitle: ".css-..." },
  "linkedin.com": { company: ".company-name", jobTitle: ".job-title" },
  // Easy to add more sites over time
};
```

#### Tier 2: Unknown Sites (Manual Input Fallback)

If site isn't in the map, show input fields in popup:

```
┌──────────────────────────────────┐
│  📝 We couldn't detect this job  │
│                                  │
│  Company: [_______________]      │
│  Job Title: [_______________]    │
│                                  │
│  [Search Contacts]               │
└──────────────────────────────────┘
```

**Why this approach?**
- ✅ **Works on ANY site** - manual fallback always available
- ✅ **Great UX on known sites** - auto-fill, no typing
- ✅ **Extensible** - add new sites to selector map over time
- ✅ **User can override** - even on known sites, can edit if wrong

---

### 3. Content Script (`content/content.ts`)

Runs when popup requests data:

```typescript
// 1. Detect current site
const domain = window.location.hostname;

// 2. Check if we have selectors for this site
const selectors = SELECTORS[domain];

if (selectors) {
  // Known site - auto-scrape
  const company = document.querySelector(selectors.company)?.textContent?.trim();
  const jobTitle = document.querySelector(selectors.jobTitle)?.textContent?.trim();
  return { company, jobTitle, autoDetected: true };
} else {
  // Unknown site - return null, popup will show manual input
  return { company: null, jobTitle: null, autoDetected: false };
}
```

---

### 4. Popup UI (`popup/Popup.tsx`)

**State 1: Known site → Auto-search immediately!**
```
┌──────────────────────────────────┐
│  🔍 Trace - Shopify              │
│  Backend Intern                  │
├──────────────────────────────────┤
│  ⏳ Loading contacts...          │  ← API call starts automatically
└──────────────────────────────────┘

        ↓ (after ~200ms)

┌──────────────────────────────────┐
│  🔍 Trace - Shopify              │
│  Backend Intern                  │
├──────────────────────────────────┤
│ [Alumni] [Recruiters] [Common]   │
├──────────────────────────────────┤
│ │ 👤 Sarah Chen                │ │
│ │    Software Engineer         │ │
│ │    [View LinkedIn]           │ │
└──────────────────────────────────┘
```

**State 2: Unknown site → Manual input required**
```
┌──────────────────────────────────┐
│  🔍 Trace                        │
├──────────────────────────────────┤
│  Company: [_______________]      │
│  Job Title: [_______________]    │
│                                  │
│  [Search Contacts]               │
├──────────────────────────────────┤
│  ℹ️ We couldn't detect this job │
│     Enter details manually       │
└──────────────────────────────────┘
```

**Key UX features:**
- **Known sites:** Auto-search on popup open (no clicks needed!)
- **Unknown sites:** Manual input with search button
- Clean, minimal UI - just show what's needed

---

## Tech Stack

| Tool | Purpose |
|------|---------|
| **Vite** | Fast build tool, good Chrome extension support |
| **React 18** | UI components |
| **TypeScript** | Type safety |
| **Tailwind CSS** | Styling |
| **shadcn/ui** | Pre-built accessible components |
| **@crxjs/vite-plugin** | Vite plugin for Chrome extensions |

---

## Backend CORS Update

Before the extension can talk to the backend, we need to add CORS middleware. I'll add this to `main.go`:

```go
import "github.com/gin-contrib/cors"

// In main():
router.Use(cors.New(cors.Config{
    AllowOrigins: []string{"chrome-extension://*"},
    AllowMethods: []string{"GET", "POST"},
    AllowHeaders: []string{"Content-Type"},
}))
```

---

## Data Flow

```
User visits ANY job page
              ↓
User clicks extension icon → Popup opens
              ↓
Popup runs content script on current page
              ↓
        ┌─────────────────────┬─────────────────────┐
        │ Known site?         │ Unknown site?       │
        ↓                     ↓                     │
   Auto-scrape data       Show manual input form    │
        ↓                     ↓                     │
   AUTO-SEARCH immediately    User types & clicks   │
        ↓                     "Search Contacts"     │
        └──────────┬──────────┘                     │
                   ↓                                │
      POST /api/search → Backend                    │
                   ↓                                │
      Display results in 3 tabs                     │
```

**Known sites = Zero clicks!** Open popup → see contacts instantly.

---

## Deliverables

After approval, I will guide you through creating:

1. Initialize Vite + React + TypeScript project
2. Configure Tailwind CSS
3. Set up Chrome extension manifest
4. Create Selector Map (`lib/selectors.ts`)
5. Create Content Script (`content/content.ts`)
6. Create Popup UI with tabs
7. Add CORS to backend
8. Test end-to-end

---

## How to Test

1. Build extension: `npm run build`
2. Go to `chrome://extensions`
3. Enable "Developer mode"
4. Click "Load unpacked" → select `frontend/dist`
5. Visit a Greenhouse job page
6. Click extension icon → see contacts!

---

## Trade-offs

1. **@crxjs/vite-plugin vs manual setup**
   - *Chosen:* Plugin - handles manifest generation, HMR in development
   - *Trade-off:* Extra dependency, but saves significant config time

2. **Content script vs popup-only scraping**
   - *Chosen:* Content script - runs automatically when page loads
   - *Trade-off:* Slightly more complex, but better UX (data ready when popup opens)

3. **Tailwind + shadcn vs plain CSS**
   - *Chosen:* Tailwind + shadcn - fast development, consistent design
   - *Trade-off:* Larger bundle size, but acceptable for extension

---

## Do you approve this plan?

Please reply **"Yes"** to proceed with implementation, or provide feedback for adjustments.
