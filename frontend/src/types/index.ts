
//contact returned from backend

export interface Contact {
    name: string;
    role: string;
    linkedin_url: string;
    match_reason?: string;

}
// Response from /api/search
export interface SearchResponse {
    alumni: Contact[];
    recruiters: Contact[];
    common_ground: Contact[];
  }

 // Request to /api/search
export interface SearchRequest {
    company: string;
    job_title: string;
    user_school?: string;
  } 

// Job data scraped from page
export interface JobData {
    company: string | null;
    jobTitle: string | null;
    autoDetected: boolean;
  }