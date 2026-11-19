import { defineStore } from 'pinia';
import { syncNativeStatusBar } from '../utils/nativeBridge';

export type ThemeMode = 'aurora' | 'midnight' | 'parchment';

export interface ThemeOption {
  id: ThemeMode;
  icon: string;
  label: string;
  shortLabel: string;
  desc: string;
}

export const THEME_STORAGE_KEY = 'chronolog_theme';

export const THEME_OPTIONS: ThemeOption[] = [
  {
    id: 'aurora',
    icon: '🌅',
    label: '晨曦极光',
    shortLabel: '极光',
    desc: '柔和极光毛玻璃与翡翠清氧',
  },
  {
    id: 'midnight',
    icon: '🌌',
    label: '星夜深邃',
    shortLabel: '星夜',
    desc: '深蓝夜空护眼高对比模式',
  },
  {
    id: 'parchment',
    icon: '📜',
    label: '暖阳手账',
    shortLabel: '手账',
    desc: '温润羊皮纸与复古书卷感',
  },
];

function isValidTheme(raw: string | null): raw is ThemeMode {
  return raw === 'aurora' || raw === 'midnight' || raw === 'parchment';
}

export function applyThemeToDom(theme: ThemeMode) {
  if (typeof document === 'undefined') return;
  const root = document.documentElement;
  root.setAttribute('data-theme', theme);
  root.classList.toggle('dark', theme === 'midnight');
  syncNativeStatusBar(theme);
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
      this.theme = next;
      try {
        localStorage.setItem(THEME_STORAGE_KEY, next);
      } catch {
        // ignore storage errors
      }
      applyThemeToDom(next);
    },
    cycleTheme() {
      const idx = THEME_OPTIONS.findIndex((item) => item.id === this.theme);
      const next = THEME_OPTIONS[(idx + 1) % THEME_OPTIONS.length];
      this.setTheme(next.id);
    },
  },
});
