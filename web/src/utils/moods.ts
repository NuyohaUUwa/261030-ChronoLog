export type MoodIconName = 'sun' | 'zap' | 'cloud-rain' | 'sparkles' | 'moon' | 'circle-dot';

export interface MoodMeta {
  id: string;
  emoji: string;
  iconName: MoodIconName;
  label: string;
  badgeClass: string;
  barColor: string;
}

export const MOOD_OPTIONS: MoodMeta[] = [
  {
    id: 'sunny',
    emoji: '☀️',
    iconName: 'sun',
    label: '晴朗',
    badgeClass: 'cl-mood-badge cl-mood-sunny',
    barColor: '#d97706',
  },
  {
    id: 'focus',
    emoji: '⚡',
    iconName: 'zap',
    label: '专注',
    badgeClass: 'cl-mood-badge cl-mood-focus',
    barColor: '#0f766e',
  },
  {
    id: 'rain',
    emoji: '🌧️',
    iconName: 'cloud-rain',
    label: '沉思',
    badgeClass: 'cl-mood-badge cl-mood-rain',
    barColor: '#0284c7',
  },
  {
    id: 'rainbow',
    emoji: '🌈',
    iconName: 'sparkles',
    label: '灵感',
    badgeClass: 'cl-mood-badge cl-mood-rainbow',
    barColor: '#7c3aed',
  },
  {
    id: 'night',
    emoji: '🌙',
    iconName: 'moon',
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
    iconName: 'circle-dot',
    label: moodId || key,
    badgeClass: 'cl-mood-badge cl-mood-neutral',
    barColor: '#556173',
  };
}
