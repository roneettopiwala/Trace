import { useState, useEffect } from 'react';
import type { SearchResponse, JobData } from './types';
import { searchContacts } from './lib/api';
import { extractJobInfo, isJobPage } from './lib/selectors';
import type { PageData } from './lib/selectors';

function App() {
  // State
  const [jobData, setJobData] = useState<JobData>({ company: null, jobTitle: null, autoDetected: false });
  const [results, setResults] = useState<SearchResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<'alumni' | 'recruiters' | 'common_ground'>('alumni');

  // On load, try to detect job info from current page
  useEffect(() => {
    detectJobInfo();
  }, []);

  // =============================================
  // DETECT JOB INFO FROM CURRENT PAGE
  // =============================================
  async function detectJobInfo() {
    try {
      // Step 1: Get current tab
      const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
      if (!tab.id || !tab.url) return;

      // Step 2: Gather page data (runs in the page)
      const results = await chrome.scripting.executeScript({
        target: { tabId: tab.id },
        func: gatherPageData,
      });

      const rawData = results[0]?.result;
      if (!rawData) return;

      // Step 3: Create PageData object
      const pageData: PageData = { ...rawData, url: tab.url };

      // Step 4: Extract job info using smart heuristics
      const extracted = extractJobInfo(pageData);

      // Step 5: Decide if we should auto-detect
      const shouldAutoDetect = 
        isJobPage(pageData) &&
        extracted.confidence !== 'low' &&
        extracted.company !== null &&
        extracted.jobTitle !== null;

      // Step 6: Update state
      setJobData({
        company: extracted.company,
        jobTitle: extracted.jobTitle,
        autoDetected: shouldAutoDetect,
      });

      // Step 7: Auto-search if confident
      if (shouldAutoDetect && extracted.company && extracted.jobTitle) {
        searchForContacts(extracted.company, extracted.jobTitle);
      }
    } catch (err) {
      console.error('Failed to detect job info:', err);
    }
  }

  // =============================================
  // SEARCH FOR CONTACTS
  // =============================================
  async function searchForContacts(company: string, jobTitle: string) {
    setLoading(true);
    setError(null);

    try {
      const response = await searchContacts({ company, job_title: jobTitle });
      setResults(response);
    } catch {
      setError('Failed to search contacts');
    } finally {
      setLoading(false);
    }
  }

  // =============================================
  // UI
  // =============================================
  return (
    <div className="w-[400px] min-h-[500px] bg-gray-900 text-white p-4">
      <h1 className="text-xl font-bold mb-4">🔍 Trace</h1>

      {/* Job Info Section */}
      <div className="mb-4 p-3 bg-gray-800 rounded-lg">
        {jobData.autoDetected ? (
          // Auto-detected: show as text
          <>
            <p className="text-lg font-medium">{jobData.company}</p>
            <p className="text-gray-400">{jobData.jobTitle}</p>
            <p className="text-xs text-green-500 mt-2">✓ Auto-detected</p>
          </>
        ) : (
          // Not detected: show input form
          <>
            <input
              type="text"
              placeholder="Company"
              value={jobData.company || ''}
              onChange={(e) => setJobData({ ...jobData, company: e.target.value })}
              className="w-full bg-gray-700 p-2 rounded mb-2 text-white"
            />
            <input
              type="text"
              placeholder="Job Title"
              value={jobData.jobTitle || ''}
              onChange={(e) => setJobData({ ...jobData, jobTitle: e.target.value })}
              className="w-full bg-gray-700 p-2 rounded mb-2 text-white"
            />
            <button
              onClick={() => jobData.company && jobData.jobTitle && searchForContacts(jobData.company, jobData.jobTitle)}
              disabled={!jobData.company || !jobData.jobTitle}
              className="w-full bg-blue-600 hover:bg-blue-700 disabled:bg-gray-600 p-2 rounded font-medium"
            >
              Search Contacts
            </button>
          </>
        )}
      </div>

      {/* Loading State */}
      {loading && <p className="text-center text-gray-400">Loading...</p>}

      {/* Error State */}
      {error && <p className="text-center text-red-400">{error}</p>}

      {/* Results */}
      {results && (
        <>
          {/* Tab Buttons */}
          <div className="flex mb-4 border-b border-gray-700">
            {(['alumni', 'recruiters', 'common_ground'] as const).map((tab) => (
              <button
                key={tab}
                onClick={() => setActiveTab(tab)}
                className={`flex-1 py-2 text-sm ${
                  activeTab === tab ? 'border-b-2 border-blue-500 text-white' : 'text-gray-400'
                }`}
              >
                {tab === 'common_ground' ? 'Common' : tab.charAt(0).toUpperCase() + tab.slice(1)}
                <span className="ml-1 text-xs">({results[tab].length})</span>
              </button>
            ))}
          </div>

          {/* Contact Cards */}
          <div className="space-y-2">
            {results[activeTab].map((contact, i) => (
              <div key={i} className="p-3 bg-gray-800 rounded-lg">
                <p className="font-medium">{contact.name}</p>
                <p className="text-sm text-gray-400">{contact.role}</p>
                {contact.match_reason && (
                  <p className="text-xs text-blue-400 mt-1">✨ {contact.match_reason}</p>
                )}
                <a
                  href={contact.linkedin_url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-sm text-blue-500 hover:underline"
                >
                  View LinkedIn →
                </a>
              </div>
            ))}
          </div>
        </>
      )}
    </div>
  );
}

// =============================================
// HELPER: Runs inside the page to gather data
// =============================================
function gatherPageData(): Omit<PageData, 'url'> {
  // Get all meta tags
  const metaTags: Record<string, string> = {};
  document.querySelectorAll('meta').forEach((meta) => {
    const name = meta.getAttribute('property') || meta.getAttribute('name');
    const content = meta.getAttribute('content');
    if (name && content) {
      metaTags[name] = content;
    }
  });

  // Get JSON-LD data (structured data for SEO)
  const jsonLdScript = document.querySelector('script[type="application/ld+json"]');
  const jsonLd = jsonLdScript?.textContent || null;

  // Get H1 tag (often contains job title)
  const h1 = document.querySelector('h1')?.textContent?.trim() || null;

  return {
    title: document.title,
    metaTags,
    jsonLd,
    h1,
  };
}

export default App;
