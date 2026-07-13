import { useState, useRef, type DragEvent, type ChangeEvent } from 'react';

interface Props {
  onSubmit: (company: string, jobTitle: string, resume: File) => void;
  loading: boolean;
  error: string | null;
}

export function InputStep({ onSubmit, loading, error }: Props) {
  const [company, setCompany] = useState('');
  const [jobTitle, setJobTitle] = useState('');
  const [resume, setResume] = useState<File | null>(null);
  const [dragging, setDragging] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);

  function handleFile(file: File) {
    if (file.type === 'application/pdf') {
      setResume(file);
    }
  }

  function onDrop(e: DragEvent) {
    e.preventDefault();
    setDragging(false);
    const file = e.dataTransfer.files[0];
    if (file) handleFile(file);
  }

  function onFileChange(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (file) handleFile(file);
  }

  const canSubmit = company.trim() && jobTitle.trim() && resume && !loading;

  return (
    <div className="w-full max-w-lg mx-auto">
      {/* Hero */}
      <div className="mb-12 text-center">
        <h1 className="text-5xl font-semibold tracking-tight mb-4 bg-gradient-to-b from-white to-white/60 bg-clip-text text-transparent">
          Find the right people.
        </h1>
        <p className="text-white/50 text-lg">
          Upload your resume, enter the role — we'll find who to reach out to and write the email.
        </p>
      </div>

      <div className="space-y-4">
        {/* Company */}
        <div>
          <label className="block text-xs text-white/40 uppercase tracking-widest mb-2">Company</label>
          <input
            type="text"
            placeholder="e.g. Stripe"
            value={company}
            onChange={(e) => setCompany(e.target.value)}
            className="w-full bg-white/5 border border-white/10 rounded-xl px-4 py-3 text-white placeholder-white/20 focus:outline-none focus:border-white/30 focus:bg-white/8 text-sm"
          />
        </div>

        {/* Job Title */}
        <div>
          <label className="block text-xs text-white/40 uppercase tracking-widest mb-2">Job Title</label>
          <input
            type="text"
            placeholder="e.g. Software Engineer"
            value={jobTitle}
            onChange={(e) => setJobTitle(e.target.value)}
            className="w-full bg-white/5 border border-white/10 rounded-xl px-4 py-3 text-white placeholder-white/20 focus:outline-none focus:border-white/30 focus:bg-white/8 text-sm"
          />
        </div>

        {/* Resume Upload */}
        <div>
          <label className="block text-xs text-white/40 uppercase tracking-widest mb-2">Resume</label>
          <div
            onClick={() => fileRef.current?.click()}
            onDragOver={(e) => { e.preventDefault(); setDragging(true); }}
            onDragLeave={() => setDragging(false)}
            onDrop={onDrop}
            className={`relative cursor-pointer rounded-xl border-2 border-dashed p-8 text-center transition-all ${
              dragging
                ? 'border-white/40 bg-white/8'
                : resume
                ? 'border-white/20 bg-white/5'
                : 'border-white/10 bg-white/3 hover:border-white/20 hover:bg-white/5'
            }`}
          >
            <input
              ref={fileRef}
              type="file"
              accept=".pdf"
              onChange={onFileChange}
              className="hidden"
            />
            {resume ? (
              <div className="flex items-center justify-center gap-3">
                <div className="w-8 h-8 rounded-lg bg-white/10 flex items-center justify-center">
                  <svg width="16" height="16" viewBox="0 0 16 16" fill="none">
                    <path d="M3 2h7l3 3v9a1 1 0 01-1 1H3a1 1 0 01-1-1V3a1 1 0 011-1z" stroke="white" strokeWidth="1.2" strokeLinejoin="round"/>
                    <path d="M10 2v3h3" stroke="white" strokeWidth="1.2" strokeLinejoin="round"/>
                  </svg>
                </div>
                <div className="text-left">
                  <p className="text-sm text-white font-medium">{resume.name}</p>
                  <p className="text-xs text-white/40">{(resume.size / 1024).toFixed(0)} KB</p>
                </div>
                <button
                  onClick={(e) => { e.stopPropagation(); setResume(null); }}
                  className="ml-auto text-white/30 hover:text-white/60 text-lg leading-none"
                >
                  ×
                </button>
              </div>
            ) : (
              <div>
                <div className="w-10 h-10 rounded-xl bg-white/8 flex items-center justify-center mx-auto mb-3">
                  <svg width="20" height="20" viewBox="0 0 20 20" fill="none">
                    <path d="M10 13V7M10 7l-3 3M10 7l3 3" stroke="white" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
                    <path d="M3 14v1a2 2 0 002 2h10a2 2 0 002-2v-1" stroke="white" strokeWidth="1.5" strokeLinecap="round"/>
                  </svg>
                </div>
                <p className="text-sm text-white/50">Drop your PDF here or <span className="text-white underline underline-offset-2">browse</span></p>
                <p className="text-xs text-white/25 mt-1">PDF only</p>
              </div>
            )}
          </div>
        </div>

        {/* Error */}
        {error && (
          <div className="rounded-xl border border-red-500/20 bg-red-500/8 px-4 py-3 text-sm text-red-400">
            {error}
          </div>
        )}

        {/* Submit */}
        <button
          onClick={() => canSubmit && onSubmit(company.trim(), jobTitle.trim(), resume!)}
          disabled={!canSubmit}
          className={`w-full py-3 rounded-xl font-medium text-sm transition-all ${
            canSubmit
              ? 'bg-white text-black hover:bg-white/90 shadow-[0_0_40px_rgba(255,255,255,0.1)]'
              : 'bg-white/8 text-white/30 cursor-not-allowed'
          }`}
        >
          {loading ? (
            <span className="flex items-center justify-center gap-2">
              <Spinner />
              Analyzing...
            </span>
          ) : (
            'Find People →'
          )}
        </button>
      </div>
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
