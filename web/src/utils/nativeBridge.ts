import type { ThemeMode } from '../stores/theme';

export interface ChronoLogNativeBridge {
  setStatusBarTheme?: (isDark: boolean, colorHex: string) => void;
  requestNotificationPermission?: () => boolean;
  hasNotificationPermission?: () => boolean;
  showNativeNotification?: (title: string, body: string, noteId: string) => boolean;
  consumePendingDeepLinkNoteId?: () => string;
  getAppVersion?: () => string;
  sharePngDataUrl?: (dataUrl: string, fileName: string) => boolean;
}

declare global {
  interface Window {
    ChronoLogNative?: ChronoLogNativeBridge;
  }
}

export interface StatusBarThemeSpec {
  isDark: boolean;
  colorHex: string;
}

export const THEME_STATUS_BAR_MAP: Record<ThemeMode, StatusBarThemeSpec> = {
  aurora: { isDark: false, colorHex: '#f2fbf7' },
  midnight: { isDark: true, colorHex: '#070c17' },
  parchment: { isDark: false, colorHex: '#f7efe0' },
};

export function hasNativeBridge(): boolean {
  return typeof window !== 'undefined' && typeof window.ChronoLogNative === 'object' && window.ChronoLogNative !== null;
}

export function syncNativeStatusBar(theme: ThemeMode): void {
  if (typeof document === 'undefined') return;
  const spec = THEME_STATUS_BAR_MAP[theme] || THEME_STATUS_BAR_MAP.aurora;

  const metaTheme = document.querySelector('meta[name="theme-color"]');
  if (metaTheme) {
    metaTheme.setAttribute('content', spec.colorHex);
  }

  try {
    window.ChronoLogNative?.setStatusBarTheme?.(spec.isDark, spec.colorHex);
  } catch (err) {
    console.warn('同步原生状态栏主题失败:', err);
  }
}

export function consumePendingDeepLinkNoteId(): string {
  try {
    const raw = window.ChronoLogNative?.consumePendingDeepLinkNoteId?.();
    return typeof raw === 'string' ? raw.trim() : '';
  } catch (err) {
    console.warn('读取待处理深链失败:', err);
    return '';
  }
}

export function hasNativeNotificationPermission(): boolean {
  try {
    if (typeof window.ChronoLogNative?.hasNotificationPermission === 'function') {
      return Boolean(window.ChronoLogNative.hasNotificationPermission());
    }
    return false;
  } catch {
    return false;
  }
}

export function requestNativeNotificationPermission(): boolean {
  try {
    if (typeof window.ChronoLogNative?.requestNotificationPermission === 'function') {
      return Boolean(window.ChronoLogNative.requestNotificationPermission());
    }
    return false;
  } catch (err) {
    console.warn('申请原生通知权限失败:', err);
    return false;
  }
}

export function showNativeNotification(
  title: string,
  body: string,
  noteId: string
): { supported: boolean; sent: boolean } {
  if (typeof window.ChronoLogNative?.showNativeNotification !== 'function') {
    return { supported: false, sent: false };
  }
  try {
    const sent = Boolean(window.ChronoLogNative.showNativeNotification(title, body, noteId));
    return { supported: true, sent };
  } catch (err) {
    console.warn('调用原生通知失败:', err);
    return { supported: true, sent: false };
  }
}

export function getNativeAppVersion(): string {
  try {
    if (typeof window === 'undefined') return '';
    const raw = window.ChronoLogNative?.getAppVersion?.();
    return typeof raw === 'string' ? raw.trim() : '';
  } catch {
    return '';
  }
}

export function shareNativePng(
  dataUrl: string,
  fileName: string
): { supported: boolean; shared: boolean } {
  if (typeof window === 'undefined' || typeof window.ChronoLogNative?.sharePngDataUrl !== 'function') {
    return { supported: false, shared: false };
  }
  try {
    const shared = Boolean(window.ChronoLogNative.sharePngDataUrl(dataUrl, fileName));
    return { supported: true, shared };
  } catch (err) {
    console.warn('调用原生分享卡片失败:', err);
    return { supported: true, shared: false };
  }
}
