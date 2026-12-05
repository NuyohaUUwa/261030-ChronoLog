export interface MoodMeta {
  id: string;
  emoji: string;
  label: string;
  badgeClass: string;
  barColor: string;
}

export const MOOD_OPTIONS: MoodMeta[] = [
  {
    id: 'sunny',
    emoji: '☀️',
    label: '晴朗',
    badgeClass: 'bg-amber-100/90 text-amber-800 border-amber-300/70 dark:bg-amber-900/40 dark:text-amber-200 dark:border-amber-700/60',
    barColor: '#f59e0b',
  },
  {
    id: 'focus',
    emoji: '⚡',
    label: '专注',
    badgeClass: 'bg-emerald-100/90 text-emerald-800 border-emerald-300/70 dark:bg-emerald-900/40 dark:text-emerald-200 dark:border-emerald-700/60',
    barColor: '#10b981',
  },
  {
    id: 'rain',
    emoji: '🌧️',
    label: '沉思',
    badgeClass: 'bg-sky-100/90 text-sky-800 border-sky-300/70 dark:bg-sky-900/40 dark:text-sky-200 dark:border-sky-700/60',
    barColor: '#0ea5e9',
  },
  {
    id: 'rainbow',
    emoji: '🌈',
    label: '灵感',
    badgeClass: 'bg-violet-100/90 text-violet-800 border-violet-300/70 dark:bg-violet-900/40 dark:text-violet-200 dark:border-violet-700/60',
    barColor: '#8b5cf6',
  },
  {
    id: 'night',
    emoji: '🌙',
    label: '静思',
    badgeClass: 'bg-indigo-100/90 text-indigo-800 border-indigo-300/70 dark:bg-indigo-900/40 dark:text-indigo-200 dark:border-indigo-700/60',
    barColor: '#6366f1',
  },
];

export function getMoodMeta(moodId?: string): MoodMeta | null {
  const key = (moodId || '').trim().toLowerCase();
  if (!key) return null;
  const found = MOOD_OPTIONS.find((m) => m.id === key);
  if (found) return found;
  return {
    id: key,
    emoji: '✨',
    label: moodId || key,
    badgeClass: 'bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-200 dark:border-slate-700',
    barColor: '#64748b',
  };
}
