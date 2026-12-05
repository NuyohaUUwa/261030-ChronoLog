const FALLBACK_APP_VERSION = '1.2.0';

/**
 * 构建期由 Vite 从 web/package.json 注入的统一前端版本号（Node 测试环境下安全回退）
 */
export const APP_VERSION: string =
  typeof __APP_VERSION__ === 'string' && __APP_VERSION__.trim()
    ? __APP_VERSION__.trim()
    : FALLBACK_APP_VERSION;

export function formatVersionTag(rawVersion?: string): string {
  const cleaned = (rawVersion || '').trim().replace(/^v/i, '');
  if (!cleaned) return `v${APP_VERSION}`;
  return `v${cleaned}`;
}

export function resolveClientAppVersion(nativeVersion?: string): string {
  const cleanedNative = (nativeVersion || '').trim();
  if (cleanedNative) {
    return formatVersionTag(cleanedNative);
  }
  return formatVersionTag(APP_VERSION);
}
