import type { AnalyzeResponse, Contact, GenerateEmailsResponse, ResumeData } from '../types';

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080';

export async function analyzeJob(
  company: string,
  jobTitle: string,
  resumeFile: File,
): Promise<AnalyzeResponse> {
  const form = new FormData();
  form.append('company', company);
  form.append('job_title', jobTitle);
  form.append('resume', resumeFile);

  const res = await fetch(`${API_URL}/api/analyze`, {
    method: 'POST',
    body: form,
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err.error || 'Failed to analyze job');
  }

  return res.json();
}

export async function generateEmails(
  resume: ResumeData,
  contacts: Contact[],
  jobTitle: string,
  company: string,
): Promise<GenerateEmailsResponse> {
  const res = await fetch(`${API_URL}/api/emails/generate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ resume, contacts, job_title: jobTitle, company }),
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err.error || 'Failed to generate emails');
  }

  return res.json();
}
