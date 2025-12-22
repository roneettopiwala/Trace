import type { SearchRequest, SearchResponse } from "../types";

const API_URL = 'http://localhost:8080';


//call backedn to search for contacts

// Call backend to search for contacts
export async function searchContacts(request: SearchRequest): Promise<SearchResponse> {
    const response = await fetch(`${API_URL}/api/search`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(request),
    });
  
    if (!response.ok) {
      throw new Error('Failed to search contacts');
    }
  
    return response.json();
  }