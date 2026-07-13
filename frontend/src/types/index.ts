export interface ResumeData {
  name: string;
  email: string;
  school: string;
  skills: string[];
  experience_summary: string;
  years_experience: number;
}

export interface Contact {
  name: string;
  title: string;
  email: string;
  linkedin_url: string;
  company: string;
  category: 'recruiter' | 'hiring_manager' | string;
}

export interface AnalyzeResponse {
  resume: ResumeData;
  contacts: Contact[];
}

export interface EmailDraft {
  contact: Contact;
  subject: string;
  body: string;
}

export interface GenerateEmailsResponse {
  emails: EmailDraft[];
}

export type Step = 'input' | 'contacts' | 'emails';
