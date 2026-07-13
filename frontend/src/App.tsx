import { useState } from 'react';
import { StepIndicator } from './components/StepIndicator';
import { InputStep } from './components/InputStep';
import { ContactsStep } from './components/ContactsStep';
import { EmailsStep } from './components/EmailsStep';
import { analyzeJob, generateEmails } from './lib/api';
import type { AnalyzeResponse, Contact, EmailDraft, Step } from './types';

export default function App() {
  const [step, setStep] = useState<Step>('input');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Stored between steps
  const [analyzeData, setAnalyzeData] = useState<AnalyzeResponse | null>(null);
  const [jobInfo, setJobInfo] = useState({ company: '', jobTitle: '' });
  const [emailDrafts, setEmailDrafts] = useState<EmailDraft[]>([]);

  async function handleAnalyze(company: string, jobTitle: string, resume: File) {
    setLoading(true);
    setError(null);
    try {
      const data = await analyzeJob(company, jobTitle, resume);
      setAnalyzeData(data);
      setJobInfo({ company, jobTitle });
      setStep('contacts');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Something went wrong');
    } finally {
      setLoading(false);
    }
  }

  async function handleGenerateEmails(selected: Contact[]) {
    if (!analyzeData) return;
    setLoading(true);
    setError(null);
    try {
      const data = await generateEmails(analyzeData.resume, selected, jobInfo.jobTitle, jobInfo.company);
      setEmailDrafts(data.emails);
      setStep('emails');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to generate emails');
    } finally {
      setLoading(false);
    }
  }

  function restart() {
    setStep('input');
    setAnalyzeData(null);
    setEmailDrafts([]);
    setError(null);
    setJobInfo({ company: '', jobTitle: '' });
  }

  return (
    <div className="min-h-screen bg-black text-white">
      {/* Subtle gradient background */}
      <div className="fixed inset-0 pointer-events-none">
        <div className="absolute top-0 left-1/2 -translate-x-1/2 w-[800px] h-[400px] bg-white/3 blur-[120px] rounded-full" />
      </div>

      {/* Nav */}
      <nav className="relative z-10 flex items-center justify-between px-8 py-5 border-b border-white/8">
        <div className="flex items-center gap-2">
          <div className="w-6 h-6 bg-white rounded-md flex items-center justify-center">
            <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
              <path d="M2 7h10M7 2l5 5-5 5" stroke="black" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
            </svg>
          </div>
          <span className="font-semibold text-white text-sm tracking-tight">Trace</span>
        </div>
        {step !== 'input' && (
          <StepIndicator current={step} />
        )}
        <div className="w-24" /> {/* spacer for centering */}
      </nav>

      {/* Main content */}
      <main className="relative z-10 px-6 py-16">
        {step === 'input' && (
          <InputStep
            onSubmit={handleAnalyze}
            loading={loading}
            error={error}
          />
        )}

        {step === 'contacts' && analyzeData && (
          <ContactsStep
            contacts={analyzeData.contacts}
            resume={analyzeData.resume}
            company={jobInfo.company}
            jobTitle={jobInfo.jobTitle}
            onNext={handleGenerateEmails}
            onBack={() => setStep('input')}
            loading={loading}
            error={error}
          />
        )}

        {step === 'emails' && emailDrafts.length > 0 && (
          <EmailsStep
            emails={emailDrafts}
            onBack={() => setStep('contacts')}
            onRestart={restart}
          />
        )}
      </main>
    </div>
  );
}
