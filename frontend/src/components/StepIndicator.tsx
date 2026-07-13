import type { Step } from '../types';

const STEPS: { id: Step; label: string }[] = [
  { id: 'input', label: 'Job Details' },
  { id: 'contacts', label: 'Find People' },
  { id: 'emails', label: 'Draft Emails' },
];

interface Props {
  current: Step;
}

export function StepIndicator({ current }: Props) {
  const currentIndex = STEPS.findIndex((s) => s.id === current);

  return (
    <div className="flex items-center gap-0">
      {STEPS.map((step, i) => {
        const isDone = i < currentIndex;
        const isActive = i === currentIndex;

        return (
          <div key={step.id} className="flex items-center">
            <div className="flex items-center gap-2">
              <div
                className={`w-6 h-6 rounded-full flex items-center justify-center text-xs font-medium border transition-all duration-300 ${
                  isDone
                    ? 'bg-white border-white text-black'
                    : isActive
                    ? 'border-white text-white bg-white/10'
                    : 'border-white/20 text-white/30'
                }`}
              >
                {isDone ? (
                  <svg width="12" height="12" viewBox="0 0 12 12" fill="none">
                    <path d="M2 6l3 3 5-5" stroke="black" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
                  </svg>
                ) : (
                  i + 1
                )}
              </div>
              <span
                className={`text-sm font-medium ${
                  isActive ? 'text-white' : isDone ? 'text-white/60' : 'text-white/30'
                }`}
              >
                {step.label}
              </span>
            </div>
            {i < STEPS.length - 1 && (
              <div
                className={`w-12 h-px mx-3 transition-all duration-300 ${
                  isDone ? 'bg-white/40' : 'bg-white/10'
                }`}
              />
            )}
          </div>
        );
      })}
    </div>
  );
}
