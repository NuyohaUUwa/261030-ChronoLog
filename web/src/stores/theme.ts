import { defineStore } from 'pinia';
import { syncNativeStatusBar } from '../utils/nativeBridge';

export type ThemeMode = 'aurora' | 'midnight' | 'parchment';

export interface ThemePreview {
  bg: string;
  surface: string;
  subtle: string;
  accent: string;
  ink: string;
}

export interface ThemeOption {
  id: ThemeMode;
  icon: string;
  label: string;
  shortLabel: string;
  desc: string;
  preview: ThemePreview;
}

export const THEME_STORAGE_KEY = 'chronolog_theme';

export const THEME_OPTIONS: ThemeOption[] = [
  {
    id: 'aurora',
    icon: 'sun',
    label: '晨曦浅境',
    shortLabel: '浅境',
    desc: '澄澈冷白与深松石青点缀',
    preview: {
      bg: '#f6f7f9',
      surface: '#ffffff',
      subtle: '#eef1f4',
      accent: '#0f766e',
      ink: '#111827',
    },
  },
  {
    id: 'parchment',
    icon: 'book',
    label: '暖阳纸韵',
    shortLabel: '纸韵',
    desc: '温润象牙手账与陶土棕墨色',
    preview: {
      bg: '#f5f0e6',
      surface: '#fcfbf7',
      subtle: '#ede6d8',
      accent: '#a44614',
      ink: '#211a13',
    },
  },
  {
    id: 'midnight',
    icon: 'moon',
    label: '星夜墨境',
    shortLabel: '墨境',
    desc: '深邃石墨黑底与柔光翠青对比',
    preview: {
      bg: '#0b0d11',
      surface: '#13161d',
      subtle: '#1c212c',
      accent: '#2dd4bf',
      ink: '#f3f4f6',
    },
  },
];

function isValidTheme(raw: string | null): raw is ThemeMode {
  return raw === 'aurora' || raw === 'midnight' || raw === 'parchment';
}

export function applyThemeToDom(theme: ThemeMode) {
  if (typeof document === 'undefined') return;
  const resolved: ThemeMode = isValidTheme(theme) ? theme : 'aurora';
  const root = document.documentElement;
  root.setAttribute('data-theme', resolved);
  root.classList.toggle('dark', resolved === 'midnight');
  root.style.colorScheme = resolved === 'midnight' ? 'dark' : 'light';
  syncNativeStatusBar(resolved);
}

function getInitialTheme(): ThemeMode {
  try {
    const saved = localStorage.getItem(THEME_STORAGE_KEY);
    if (isValidTheme(saved)) {
      return saved;
    }
  } catch {
    // ignore storage errors
  }
  return 'aurora';
}

export const useThemeStore = defineStore('theme', {
  state: () => {
    const initial = getInitialTheme();
    applyThemeToDom(initial);
    return {
      theme: initial as ThemeMode,
    };
  },
  getters: {
    currentOption(state): ThemeOption {
      return THEME_OPTIONS.find((item) => item.id === state.theme) || THEME_OPTIONS[0];
    },
  },
  actions: {
    initTheme() {
      applyThemeToDom(this.theme);
    },
    setTheme(next: ThemeMode) {
      const resolved: ThemeMode = isValidTheme(next) ? next : 'aurora';
      this.theme = resolved;
      try {
        localStorage.setItem(THEME_STORAGE_KEY, resolved);
      } catch {
        // ignore storage errors
      }
      applyThemeToDom(resolved);
    },
    cycleTheme() {
      const idx = THEME_OPTIONS.findIndex((item) => item.id === this.theme);
      const next = THEME_OPTIONS[(idx + 1) % THEME_OPTIONS.length];
      this.setTheme(next.id);
    },
  },
});
