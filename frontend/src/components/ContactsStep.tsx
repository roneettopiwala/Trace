import { useState } from 'react';
import type { Contact, ResumeData } from '../types';

interface Props {
  contacts: Contact[];
  resume: ResumeData;
  company: string;
  jobTitle: string;
  onNext: (selected: Contact[]) => void;
  onBack: () => void;
  loading: boolean;
  error: string | null;
}

const CATEGORY_LABEL: Record<string, string> = {
  recruiter: 'Recruiter',
  hiring_manager: 'Hiring Manager',
};

const CATEGORY_COLOR: Record<string, string> = {
  recruiter: 'bg-blue-500/10 text-blue-400 border-blue-500/20',
  hiring_manager: 'bg-purple-500/10 text-purple-400 border-purple-500/20',
};

export function ContactsStep({ contacts, resume, company, jobTitle, onNext, onBack, loading, error }: Props) {
  const [selected, setSelected] = useState<Set<number>>(new Set());

  function toggle(i: number) {
    setSelected((prev) => {
      const next = new Set(prev);
      next.has(i) ? next.delete(i) : next.add(i);
      return next;
    });
  }

  function selectAll() {
    setSelected(new Set(contacts.map((_, i) => i)));
  }

  const selectedContacts = contacts.filter((_, i) => selected.has(i));

  return (
    <div className="w-full max-w-2xl mx-auto">
      {/* Header */}
      <div className="mb-8">
        <button onClick={onBack} className="text-white/40 hover:text-white/70 text-sm flex items-center gap-1 mb-6">
          <svg width="16" height="16" viewBox="0 0 16 16" fill="none">
            <path d="M10 12L6 8l4-4" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
          </svg>
          Back
        </button>

        <div className="flex items-start justify-between gap-4">
          <div>
            <h2 className="text-2xl font-semibold text-white mb-1">
              {contacts.length} people found at {company}
            </h2>
            <p className="text-white/40 text-sm">
              For <span className="text-white/70">{jobTitle}</span> · Resume parsed as <span className="text-white/70">{resume.name || 'Unknown'}</span>
            </p>
          </div>
          <button
            onClick={selectAll}
            className="shrink-0 text-xs text-white/40 hover:text-white/70 border border-white/10 hover:border-white/20 rounded-lg px-3 py-1.5"
          >
            Select all
          </button>
        </div>
      </div>

      {/* Contact Grid */}
      {contacts.length === 0 ? (
        <div className="text-center py-16 text-white/30">
          <p className="text-lg mb-2">No contacts found</p>
          <p className="text-sm">Try a different company name or job title</p>
        </div>
      ) : (
        <div className="space-y-2 mb-8">
          {contacts.map((contact, i) => {
            const isSelected = selected.has(i);
            const catColor = CATEGORY_COLOR[contact.category] ?? 'bg-white/5 text-white/40 border-white/10';
            const catLabel = CATEGORY_LABEL[contact.category] ?? contact.category;

            return (
              <div
                key={i}
                onClick={() => toggle(i)}
                className={`relative cursor-pointer rounded-xl border p-4 transition-all ${
                  isSelected
                    ? 'border-white/25 bg-white/8'
                    : 'border-white/8 bg-white/3 hover:border-white/15 hover:bg-white/5'
                }`}
              >
                <div className="flex items-start gap-4">
                  {/* Checkbox */}
                  <div
                    className={`mt-0.5 w-5 h-5 shrink-0 rounded-md border flex items-center justify-center transition-all ${
                      isSelected ? 'bg-white border-white' : 'border-white/20 bg-transparent'
                    }`}
                  >
                    {isSelected && (
                      <svg width="11" height="11" viewBox="0 0 11 11" fill="none">
                        <path d="M2 5.5l2.5 2.5 4.5-5" stroke="black" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
                      </svg>
                    )}
                  </div>

                  {/* Avatar */}
                  <div className="w-9 h-9 shrink-0 rounded-full bg-white/10 flex items-center justify-center text-sm font-medium text-white/70">
                    {contact.name.charAt(0).toUpperCase()}
                  </div>

                  {/* Info */}
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center gap-2 flex-wrap">
                      <span className="font-medium text-white text-sm">{contact.name}</span>
                      <span className={`text-xs px-2 py-0.5 rounded-full border ${catColor}`}>
                        {catLabel}
                      </span>
                    </div>
                    <p className="text-white/50 text-xs mt-0.5 truncate">{contact.title}</p>
                    <div className="flex items-center gap-3 mt-2">
                      {contact.email && (
                        <span className="text-xs text-white/35 font-mono">{contact.email}</span>
                      )}
                      {contact.linkedin_url && (
                        <a
                          href={contact.linkedin_url}
                          target="_blank"
                          rel="noopener noreferrer"
                          onClick={(e) => e.stopPropagation()}
                          className="text-xs text-blue-400/70 hover:text-blue-400"
                        >
                          LinkedIn →
                        </a>
                      )}
                    </div>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {/* Error */}
      {error && (
        <div className="rounded-xl border border-red-500/20 bg-red-500/8 px-4 py-3 text-sm text-red-400 mb-4">
          {error}
        </div>
      )}

      {/* CTA */}
      <button
        onClick={() => selected.size > 0 && onNext(selectedContacts)}
        disabled={selected.size === 0 || loading}
        className={`w-full py-3 rounded-xl font-medium text-sm transition-all ${
          selected.size > 0 && !loading
            ? 'bg-white text-black hover:bg-white/90 shadow-[0_0_40px_rgba(255,255,255,0.1)]'
            : 'bg-white/8 text-white/30 cursor-not-allowed'
        }`}
      >
        {loading ? (
          <span className="flex items-center justify-center gap-2">
            <Spinner />
            Writing emails...
          </span>
        ) : selected.size > 0 ? (
          `Draft emails for ${selected.size} ${selected.size === 1 ? 'person' : 'people'} →`
        ) : (
          'Select at least one person'
        )}
      </button>
    </div>
  );
}

function Spinner() {
  return (
    <svg className="animate-spin" width="16" height="16" viewBox="0 0 16 16" fill="none">
      <circle cx="8" cy="8" r="6" stroke="currentColor" strokeWidth="2" strokeOpacity="0.3"/>
      <path d="M8 2a6 6 0 016 6" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
    </svg>
  );
}
