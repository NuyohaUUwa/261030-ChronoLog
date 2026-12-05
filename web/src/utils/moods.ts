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
    badgeClass: 'cl-mood-badge cl-mood-sunny',
    barColor: '#d97706',
  },
  {
    id: 'focus',
    emoji: '⚡',
    label: '专注',
    badgeClass: 'cl-mood-badge cl-mood-focus',
    barColor: '#047857',
  },
  {
    id: 'rain',
    emoji: '🌧️',
    label: '沉思',
    badgeClass: 'cl-mood-badge cl-mood-rain',
    barColor: '#0284c7',
  },
  {
    id: 'rainbow',
    emoji: '🌈',
    label: '灵感',
    badgeClass: 'cl-mood-badge cl-mood-rainbow',
    barColor: '#7c3aed',
  },
  {
    id: 'night',
    emoji: '🌙',
    label: '静思',
    badgeClass: 'cl-mood-badge cl-mood-night',
    barColor: '#4f46e5',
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
    badgeClass: 'cl-mood-badge cl-mood-neutral',
    barColor: '#526071',
  };
}
