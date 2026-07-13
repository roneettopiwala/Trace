import { useState } from 'react';
import type { EmailDraft } from '../types';

interface Props {
  emails: EmailDraft[];
  onBack: () => void;
  onRestart: () => void;
}

export function EmailsStep({ emails, onBack, onRestart }: Props) {
  const [activeIndex, setActiveIndex] = useState(0);
  const [copied, setCopied] = useState<number | null>(null);
  const [editedBodies, setEditedBodies] = useState<Record<number, string>>(() =>
    Object.fromEntries(emails.map((e, i) => [i, e.body]))
  );

  const active = emails[activeIndex];
  const body = editedBodies[activeIndex] ?? active.body;

  function copy(i: number) {
    const draft = emails[i];
    const text = `Subject: ${draft.subject}\n\n${editedBodies[i] ?? draft.body}`;
    navigator.clipboard.writeText(text).then(() => {
      setCopied(i);
      setTimeout(() => setCopied(null), 2000);
    });
  }

  function updateBody(val: string) {
    setEditedBodies((prev) => ({ ...prev, [activeIndex]: val }));
  }

  return (
    <div className="w-full max-w-4xl mx-auto">
      {/* Header */}
      <div className="mb-8">
        <button onClick={onBack} className="text-white/40 hover:text-white/70 text-sm flex items-center gap-1 mb-6">
          <svg width="16" height="16" viewBox="0 0 16 16" fill="none">
            <path d="M10 12L6 8l4-4" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
          </svg>
          Back
        </button>
        <h2 className="text-2xl font-semibold text-white mb-1">Your cold emails</h2>
        <p className="text-white/40 text-sm">Review, edit, then copy and send from your own inbox.</p>
      </div>

      <div className="flex gap-6 min-h-[520px]">
        {/* Sidebar: contact list */}
        <div className="w-56 shrink-0 space-y-1">
          {emails.map((draft, i) => (
            <button
              key={i}
              onClick={() => setActiveIndex(i)}
              className={`w-full text-left rounded-xl px-3 py-3 transition-all ${
                i === activeIndex
                  ? 'bg-white/10 border border-white/15'
                  : 'hover:bg-white/5 border border-transparent'
              }`}
            >
              <div className="flex items-center gap-2.5">
                <div className="w-7 h-7 shrink-0 rounded-full bg-white/10 flex items-center justify-center text-xs font-medium text-white/60">
                  {draft.contact.name.charAt(0).toUpperCase()}
                </div>
                <div className="min-w-0">
                  <p className="text-sm font-medium text-white truncate">{draft.contact.name}</p>
                  <p className="text-xs text-white/35 truncate">{draft.contact.title}</p>
                </div>
              </div>
            </button>
          ))}
          <div className="pt-4">
            <button
              onClick={onRestart}
              className="w-full text-xs text-white/30 hover:text-white/60 py-2 border border-white/8 hover:border-white/15 rounded-lg"
            >
              Start over
            </button>
          </div>
        </div>

        {/* Email panel */}
        <div className="flex-1 min-w-0">
          {active && (
            <div className="rounded-2xl border border-white/10 bg-white/3 overflow-hidden h-full flex flex-col">
              {/* Email header */}
              <div className="px-6 py-4 border-b border-white/8 flex items-start justify-between gap-4">
                <div className="min-w-0">
                  <div className="flex items-center gap-2 mb-1">
                    <span className="text-xs text-white/30 uppercase tracking-widest">To</span>
                    <span className="text-sm text-white font-medium">{active.contact.name}</span>
                    {active.contact.email && (
                      <span className="text-xs text-white/35 font-mono">({active.contact.email})</span>
                    )}
                  </div>
                  <div className="flex items-center gap-2">
                    <span className="text-xs text-white/30 uppercase tracking-widest">Subject</span>
                    <span className="text-sm text-white/70">{active.subject}</span>
                  </div>
                </div>
                <button
                  onClick={() => copy(activeIndex)}
                  className={`shrink-0 text-xs px-3 py-1.5 rounded-lg border transition-all ${
                    copied === activeIndex
                      ? 'bg-white/10 border-white/20 text-white'
                      : 'border-white/10 text-white/40 hover:border-white/20 hover:text-white/70'
                  }`}
                >
                  {copied === activeIndex ? '✓ Copied' : 'Copy all'}
                </button>
              </div>

              {/* Email body — editable */}
              <textarea
                value={body}
                onChange={(e) => updateBody(e.target.value)}
                className="flex-1 w-full bg-transparent px-6 py-5 text-sm text-white/80 leading-relaxed resize-none focus:outline-none placeholder-white/20"
                spellCheck
              />
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
