// =============================================
// TYPES
// =============================================

export interface PageData {
  url: string;
  title: string;
  metaTags: Record<string, string>;
  jsonLd: string | null;
  h1: string | null;
}

export interface JobInfo {
  company: string | null;
  jobTitle: string | null;
  confidence: 'high' | 'medium' | 'low';
}

// =============================================
// MAIN FUNCTION: Extract job info from page
// =============================================

export function extractJobInfo(page: PageData): JobInfo {
  let company: string | null = null;
  let jobTitle: string | null = null;
  let confidence: 'high' | 'medium' | 'low' = 'low';

  // Try Method 1: JSON-LD (best quality)
  const fromJsonLd = tryJsonLd(page.jsonLd);
  if (fromJsonLd.company) company = fromJsonLd.company;
  if (fromJsonLd.jobTitle) jobTitle = fromJsonLd.jobTitle;
  if (fromJsonLd.company && fromJsonLd.jobTitle) confidence = 'high';

  // Try Method 2: Meta tags
  const fromMeta = tryMetaTags(page.metaTags);
  if (!company && fromMeta.company) company = fromMeta.company;
  if (!jobTitle && fromMeta.jobTitle) jobTitle = fromMeta.jobTitle;

  // Try Method 3: Page title
  const fromTitle = tryPageTitle(page.title);
  if (!company && fromTitle.company) company = fromTitle.company;
  if (!jobTitle && fromTitle.jobTitle) jobTitle = fromTitle.jobTitle;

  // Try Method 4: URL
  const fromUrl = tryUrl(page.url);
  if (!company && fromUrl) company = fromUrl;

  // Try Method 5: H1 tag
  if (!jobTitle && page.h1) jobTitle = page.h1;

  // Set confidence
  if (confidence !== 'high' && company && jobTitle) {
    confidence = 'medium';
  }

  return { company, jobTitle, confidence };
}

// =============================================
// METHOD 1: Extract from JSON-LD
// =============================================

function tryJsonLd(jsonLd: string | null): { company: string | null; jobTitle: string | null } {
  if (!jsonLd) return { company: null, jobTitle: null };

  try {
    const data = JSON.parse(jsonLd);
    const schemas = Array.isArray(data) ? data : [data];

    for (const item of schemas) {
      if (item['@type'] === 'JobPosting') {
        return {
          company: item.hiringOrganization?.name || null,
          jobTitle: item.title || null,
        };
      }
    }
  } catch {
    // Invalid JSON, ignore
  }

  return { company: null, jobTitle: null };
}

// =============================================
// METHOD 2: Extract from meta tags
// =============================================

function tryMetaTags(meta: Record<string, string>): { company: string | null; jobTitle: string | null } {
  const company = cleanText(meta['og:site_name']);
  const titleParsed = parseTitle(meta['og:title'] || '');

  return {
    company: company || titleParsed.company,
    jobTitle: titleParsed.jobTitle,
  };
}

// =============================================
// METHOD 3: Extract from page title
// =============================================

function tryPageTitle(title: string): { company: string | null; jobTitle: string | null } {
  return parseTitle(title);
}

// =============================================
// METHOD 4: Extract company from URL
// =============================================

function tryUrl(url: string): string | null {
  try {
    const parsed = new URL(url);
    const host = parsed.hostname;
    const path = parsed.pathname.split('/').filter(Boolean);

    // Workday: acme.wd5.myworkdayjobs.com → "Acme"
    if (host.includes('workday') || host.includes('myworkdayjobs')) {
      return capitalize(host.split('.')[0]);
    }

    // Lever: jobs.lever.co/stripe → "Stripe"
    if (host.includes('lever.co') && path[0]) {
      return capitalize(path[0]);
    }

    // Greenhouse: boards.greenhouse.io/airbnb → "Airbnb"
    if (host.includes('greenhouse.io') && path[0]) {
      return capitalize(path[0]);
    }

    // Ashby: jobs.ashbyhq.com/notion → "Notion"
    if (host.includes('ashbyhq.com') && path[0]) {
      return capitalize(path[0]);
    }

    return null;
  } catch {
    return null;
  }
}

// =============================================
// CHECK: Is this a job page?
// =============================================

export function isJobPage(page: PageData): boolean {
  const checks = [
    // URL contains job-related words
    /\/(job|career|position|apply|posting)/i.test(page.url),
    // Title contains job-related words
    /job|career|apply|hiring|position/i.test(page.title),
    // Has JobPosting schema
    page.jsonLd?.includes('JobPosting') || false,
  ];

  // True if 2+ checks pass
  return checks.filter(Boolean).length >= 2;
}

// =============================================
// HELPERS
// =============================================

// Parse titles like "Engineer at Google" or "Engineer | Google"
function parseTitle(title: string): { company: string | null; jobTitle: string | null } {
  if (!title) return { company: null, jobTitle: null };

  // "Job Application for X at Y"
  const match1 = title.match(/Job Application for (.+) at (.+)/i);
  if (match1) {
    return { jobTitle: match1[1].trim(), company: cleanText(match1[2]) };
  }

  // "X at Y"
  const match2 = title.match(/^(.+?) at (.+?)$/i);
  if (match2) {
    return { jobTitle: match2[1].trim(), company: cleanText(match2[2]) };
  }

  // "X | Y"
  if (title.includes(' | ')) {
    const parts = title.split(' | ');
    return { jobTitle: parts[0].trim(), company: cleanText(parts[1]) };
  }

  // "X - Y"
  if (title.includes(' - ')) {
    const parts = title.split(' - ');
    return { jobTitle: parts[0].trim(), company: cleanText(parts[1]) };
  }

  return { company: null, jobTitle: null };
}

// Clean company name: remove "Careers", "Jobs", etc.
function cleanText(text: string | null | undefined): string | null {
  if (!text) return null;
  return text.replace(/\s*(Careers|Jobs|Hiring).*$/i, '').trim() || null;
}

// "acme-corp" → "Acme Corp"
function capitalize(text: string): string {
  return text.replace(/[-_]/g, ' ').replace(/\b\w/g, c => c.toUpperCase());
}
