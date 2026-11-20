import type {
  CalendarReminderDate,
  HeatmapSummary,
  InsightsSummary,
  Note,
  TagCount,
} from '../api/client';

const LEGACY_CACHE_KEY_PREFIX = 'chronolog_cache_';
const LEGACY_OUTBOX_KEY_PREFIX = 'chronolog_outbox_';
const LEGACY_COMPOSER_DRAFT_KEY_PREFIX = 'chronolog_draft_';

const CACHE_KEY_PREFIX_V2 = 'chronolog_cache_v2_';
const OUTBOX_KEY_PREFIX_V2 = 'chronolog_outbox_v2_';
const COMPOSER_DRAFT_KEY_PREFIX_V2 = 'chronolog_draft_v2_';

const NATIVE_DEBUG_DEFAULT_API_BASE_URL = 'http://127.0.0.1:18080/api/v1';
const NATIVE_SERVER_OVERRIDE_KEY = 'chronolog_api_base_url';
const MAX_CACHED_NOTES = 100;

let defaultServerUrlResolver: (() => string) | null = null;

export function registerDefaultServerUrlResolver(resolver: (() => string) | null): void {
  defaultServerUrlResolver = resolver;
}

export interface OfflineCalendarSummaryCache {
  year: number;
  month: number;
  activeDates: string[];
  reminderDates: CalendarReminderDate[];
}

export interface OfflineCacheSnapshot {
  cachedAt: string;
  notes?: Note[];
  notesTotal?: number;
  tags?: TagCount[];
  calendarSummary?: OfflineCalendarSummaryCache;
  heatmap?: HeatmapSummary | null;
  insights?: InsightsSummary | null;
}

export interface OutboxDraft {
  localId: string;
  rawContent: string;
  mood?: string;
  unlockAt?: string;
  createdAt: string;
}

export interface ComposerDraft {
  rawContent: string;
  mood: string;
  isCapsule: boolean;
  capsulePreset: 3 | 7 | 30 | 'custom';
  customUnlockInput: string;
  unlockAt: string;
  updatedAt: string;
}

export interface LegacyOfflineMigrationInfo {
  email: string;
  hasCache: boolean;
  hasOutbox: boolean;
  hasComposerDraft: boolean;
  outboxCount: number;
  cachedNotesCount: number;
  hasAny: boolean;
}

export interface LegacyMigrationResult {
  ok: boolean;
  adoptedCache: boolean;
  adoptedOutboxCount: number;
  adoptedComposerDraft: boolean;
}

function normalizeEmailKey(email?: string): string {
  return (email || '').trim().toLowerCase();
}

function resolveFallbackServerUrl(): string {
  const env = (import.meta as { env?: Record<string, string | undefined> }).env;
  const configured = (env?.VITE_API_BASE_URL || '').trim().replace(/\/+$/, '');
  const isNative = Boolean(
    typeof window !== 'undefined' &&
      (window as { Capacitor?: { isNativePlatform?: () => boolean } }).Capacitor?.isNativePlatform?.()
  );
  if (!isNative) {
    return configured || '/api/v1';
  }
  if (typeof localStorage !== 'undefined') {
    try {
      const override = (localStorage.getItem(NATIVE_SERVER_OVERRIDE_KEY) || '').trim().replace(/\/+$/, '');
      if (override && /^https?:\/\//i.test(override)) {
        return override;
      }
    } catch {
      // ignore storage read error
    }
  }
  if (configured) {
    return configured;
  }
  const isReleaseMode = env?.MODE === 'android-release' || env?.VITE_ANDROID_ENV === 'release';
  return isReleaseMode ? '' : NATIVE_DEBUG_DEFAULT_API_BASE_URL;
}

export function normalizeServerUrl(rawServerUrl?: string): string {
  const raw = (
    rawServerUrl !== undefined
      ? rawServerUrl
      : defaultServerUrlResolver
        ? defaultServerUrlResolver()
        : resolveFallbackServerUrl()
  ).trim();
  if (!raw) return '';
  const noTrailing = raw.replace(/\/+$/, '');
  if (/^https?:\/\//i.test(noTrailing)) {
    try {
      const parsed = new URL(noTrailing);
      const cleanPath = parsed.pathname.replace(/\/+$/, '');
      return `${parsed.protocol.toLowerCase()}//${parsed.host.toLowerCase()}${cleanPath}`;
    } catch {
      return noTrailing.toLowerCase();
    }
  }
  return noTrailing;
}

function buildScopedKey(prefix: string, email?: string, serverUrl?: string): string {
  const normalizedEmail = normalizeEmailKey(email);
  const normalizedServer = normalizeServerUrl(serverUrl);
  if (!normalizedEmail || !normalizedServer) return '';
  return `${prefix}${encodeURIComponent(normalizedServer)}__${normalizedEmail}`;
}

export function getOfflineCacheKey(email?: string, serverUrl?: string): string {
  return buildScopedKey(CACHE_KEY_PREFIX_V2, email, serverUrl);
}

export function getOutboxKey(email?: string, serverUrl?: string): string {
  return buildScopedKey(OUTBOX_KEY_PREFIX_V2, email, serverUrl);
}

export function getComposerDraftKey(email?: string, serverUrl?: string): string {
  return buildScopedKey(COMPOSER_DRAFT_KEY_PREFIX_V2, email, serverUrl);
}

export function getLegacyOfflineCacheKey(email?: string): string {
  const normalized = normalizeEmailKey(email);
  return normalized ? `${LEGACY_CACHE_KEY_PREFIX}${normalized}` : '';
}

export function getLegacyOutboxKey(email?: string): string {
  const normalized = normalizeEmailKey(email);
  return normalized ? `${LEGACY_OUTBOX_KEY_PREFIX}${normalized}` : '';
}

export function getLegacyComposerDraftKey(email?: string): string {
  const normalized = normalizeEmailKey(email);
  return normalized ? `${LEGACY_COMPOSER_DRAFT_KEY_PREFIX}${normalized}` : '';
}

function safeReadJson<T>(key: string): T | null {
  if (!key || typeof localStorage === 'undefined') return null;
  try {
    const raw = localStorage.getItem(key);
    if (!raw) return null;
    return JSON.parse(raw) as T;
  } catch {
    return null;
  }
}

function safeWriteJson(key: string, value: unknown): boolean {
  if (!key || typeof localStorage === 'undefined') return false;
  try {
    localStorage.setItem(key, JSON.stringify(value));
    return true;
  } catch (err) {
    console.warn('写入离线存储失败:', err);
    return false;
  }
}

function safeRemoveKey(key: string): boolean {
  if (!key || typeof localStorage === 'undefined') return false;
  try {
    localStorage.removeItem(key);
    return true;
  } catch (err) {
    console.warn('删除离线存储失败:', err);
    return false;
  }
}

function parseOfflineCacheSnapshot(parsed: unknown): OfflineCacheSnapshot | null {
  if (!parsed || typeof parsed !== 'object') return null;
  const candidate = parsed as Partial<OfflineCacheSnapshot>;
  if (typeof candidate.cachedAt !== 'string') {
    return null;
  }
  return candidate as OfflineCacheSnapshot;
}

function parseOutboxDraftsArray(parsed: unknown): OutboxDraft[] {
  if (!Array.isArray(parsed)) return [];
  return parsed.filter((item): item is OutboxDraft => {
    if (!item || typeof item !== 'object') return false;
    const candidate = item as Partial<OutboxDraft>;
    return (
      typeof candidate.localId === 'string' &&
      candidate.localId.length > 0 &&
      typeof candidate.rawContent === 'string' &&
      candidate.rawContent.trim().length > 0 &&
      typeof candidate.createdAt === 'string'
    );
  });
}

function parseComposerDraft(parsed: unknown): ComposerDraft | null {
  if (!parsed || typeof parsed !== 'object') return null;
  const candidate = parsed as Partial<ComposerDraft>;

  const rawContent = typeof candidate.rawContent === 'string' ? candidate.rawContent : '';
  const mood = typeof candidate.mood === 'string' ? candidate.mood : '';
  const isCapsule = Boolean(candidate.isCapsule);
  const preset =
    candidate.capsulePreset === 3 ||
    candidate.capsulePreset === 7 ||
    candidate.capsulePreset === 30 ||
    candidate.capsulePreset === 'custom'
      ? candidate.capsulePreset
      : 7;
  const customUnlockInput = typeof candidate.customUnlockInput === 'string' ? candidate.customUnlockInput : '';
  const unlockAt = typeof candidate.unlockAt === 'string' ? candidate.unlockAt : '';
  const updatedAt = typeof candidate.updatedAt === 'string' ? candidate.updatedAt : '';

  if (!rawContent && !mood && !isCapsule && !unlockAt) {
    return null;
  }

  return {
    rawContent,
    mood,
    isCapsule,
    capsulePreset: preset,
    customUnlockInput,
    unlockAt,
    updatedAt,
  };
}

export function loadOfflineCache(email?: string, serverUrl?: string): OfflineCacheSnapshot | null {
  const key = getOfflineCacheKey(email, serverUrl);
  return parseOfflineCacheSnapshot(safeReadJson<unknown>(key));
}

export function updateOfflineCache(
  email: string | undefined,
  patch: Partial<Omit<OfflineCacheSnapshot, 'cachedAt'>>,
  serverUrl?: string
): OfflineCacheSnapshot | null {
  const key = getOfflineCacheKey(email, serverUrl);
  if (!key) return null;

  const existing = loadOfflineCache(email, serverUrl) || { cachedAt: '' };
  const next: OfflineCacheSnapshot = {
    ...existing,
    ...patch,
    cachedAt: new Date().toISOString(),
  };

  if (Array.isArray(next.notes) && next.notes.length > MAX_CACHED_NOTES) {
    next.notes = next.notes.slice(0, MAX_CACHED_NOTES);
  }

  if (!safeWriteJson(key, next)) {
    return null;
  }
  return next;
}

export function patchNoteInOfflineCache(
  email: string | undefined,
  note: Note,
  serverUrl?: string
): boolean {
  const key = getOfflineCacheKey(email, serverUrl);
  if (!key || !note?.id) return false;
  const existing = loadOfflineCache(email, serverUrl);
  if (!existing || !Array.isArray(existing.notes)) return false;

  const idx = existing.notes.findIndex((item) => item.id === note.id);
  if (idx === -1) return false;

  const nextNotes = existing.notes.slice();
  nextNotes[idx] = { ...note };
  const nextSnapshot: OfflineCacheSnapshot = {
    ...existing,
    notes: nextNotes,
    cachedAt: new Date().toISOString(),
  };
  return safeWriteJson(key, nextSnapshot);
}

export function removeNoteFromOfflineCache(
  email: string | undefined,
  noteId: string,
  serverUrl?: string
): boolean {
  const key = getOfflineCacheKey(email, serverUrl);
  if (!key || !noteId) return false;
  const existing = loadOfflineCache(email, serverUrl);
  if (!existing || !Array.isArray(existing.notes)) return false;

  const nextNotes = existing.notes.filter((item) => item.id !== noteId);
  if (nextNotes.length === existing.notes.length) return false;

  const removedCount = existing.notes.length - nextNotes.length;
  const nextTotal =
    typeof existing.notesTotal === 'number'
      ? Math.max(0, existing.notesTotal - removedCount)
      : nextNotes.length;
  const nextSnapshot: OfflineCacheSnapshot = {
    ...existing,
    notes: nextNotes,
    notesTotal: nextTotal,
    cachedAt: new Date().toISOString(),
  };
  return safeWriteJson(key, nextSnapshot);
}

export function loadOutboxDrafts(email?: string, serverUrl?: string): OutboxDraft[] {
  const key = getOutboxKey(email, serverUrl);
  return parseOutboxDraftsArray(safeReadJson<unknown>(key));
}

export function saveOutboxDrafts(
  email: string | undefined,
  drafts: OutboxDraft[],
  serverUrl?: string
): boolean {
  const key = getOutboxKey(email, serverUrl);
  if (!key) return false;
  if (drafts.length === 0) {
    return safeRemoveKey(key);
  }
  return safeWriteJson(key, drafts);
}

export function enqueueOutboxDraft(
  email: string | undefined,
  input: { rawContent: string; mood?: string; unlockAt?: string },
  serverUrl?: string
): OutboxDraft | null {
  const key = getOutboxKey(email, serverUrl);
  const trimmed = (input.rawContent || '').trim();
  if (!key || !trimmed) return null;

  const current = loadOutboxDrafts(email, serverUrl);
  const draft: OutboxDraft = {
    localId: `outbox_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`,
    rawContent: input.rawContent,
    ...(input.mood ? { mood: input.mood } : {}),
    ...(input.unlockAt ? { unlockAt: input.unlockAt } : {}),
    createdAt: new Date().toISOString(),
  };

  const next = [draft, ...current];
  if (!saveOutboxDrafts(email, next, serverUrl)) {
    return null;
  }
  return draft;
}

export function removeOutboxDraftById(
  email: string | undefined,
  localId: string,
  serverUrl?: string
): OutboxDraft[] {
  const current = loadOutboxDrafts(email, serverUrl);
  const next = current.filter((item) => item.localId !== localId);
  if (next.length === current.length) {
    return current;
  }
  if (!saveOutboxDrafts(email, next, serverUrl)) {
    return current;
  }
  return next;
}

export function loadComposerDraft(email?: string, serverUrl?: string): ComposerDraft | null {
  const key = getComposerDraftKey(email, serverUrl);
  return parseComposerDraft(safeReadJson<unknown>(key));
}

export function saveComposerDraft(
  email: string | undefined,
  draft: ComposerDraft,
  serverUrl?: string
): boolean {
  const key = getComposerDraftKey(email, serverUrl);
  if (!key) return false;
  if (!draft.rawContent.trim() && !draft.mood && !draft.isCapsule && !draft.unlockAt) {
    return safeRemoveKey(key);
  }
  return safeWriteJson(key, draft);
}

export function clearComposerDraft(email?: string, serverUrl?: string): boolean {
  const key = getComposerDraftKey(email, serverUrl);
  return safeRemoveKey(key);
}

export function getLegacyOfflineMigrationInfo(email?: string): LegacyOfflineMigrationInfo {
  const normalized = normalizeEmailKey(email);
  if (!normalized) {
    return {
      email: '',
      hasCache: false,
      hasOutbox: false,
      hasComposerDraft: false,
      outboxCount: 0,
      cachedNotesCount: 0,
      hasAny: false,
    };
  }

  const legacyCache = parseOfflineCacheSnapshot(safeReadJson<unknown>(getLegacyOfflineCacheKey(normalized)));
  const legacyOutbox = parseOutboxDraftsArray(safeReadJson<unknown>(getLegacyOutboxKey(normalized)));
  const legacyComposerDraft = parseComposerDraft(safeReadJson<unknown>(getLegacyComposerDraftKey(normalized)));

  const hasCache = Boolean(legacyCache);
  const hasOutbox = legacyOutbox.length > 0;
  const hasComposerDraft = Boolean(legacyComposerDraft);

  return {
    email: normalized,
    hasCache,
    hasOutbox,
    hasComposerDraft,
    outboxCount: legacyOutbox.length,
    cachedNotesCount: Array.isArray(legacyCache?.notes) ? legacyCache.notes.length : 0,
    hasAny: hasCache || hasOutbox || hasComposerDraft,
  };
}

export function adoptLegacyOfflineData(
  email?: string,
  targetServerUrl?: string
): LegacyMigrationResult {
  const normalizedEmail = normalizeEmailKey(email);
  const normalizedServer = normalizeServerUrl(targetServerUrl);
  if (!normalizedEmail || !normalizedServer || typeof localStorage === 'undefined') {
    return {
      ok: false,
      adoptedCache: false,
      adoptedOutboxCount: 0,
      adoptedComposerDraft: false,
    };
  }

  const legacyCacheKey = getLegacyOfflineCacheKey(normalizedEmail);
  const legacyOutboxKey = getLegacyOutboxKey(normalizedEmail);
  const legacyDraftKey = getLegacyComposerDraftKey(normalizedEmail);

  const legacyCache = parseOfflineCacheSnapshot(safeReadJson<unknown>(legacyCacheKey));
  const legacyOutbox = parseOutboxDraftsArray(safeReadJson<unknown>(legacyOutboxKey));
  const legacyComposerDraft = parseComposerDraft(safeReadJson<unknown>(legacyDraftKey));

  const targetCacheKey = getOfflineCacheKey(normalizedEmail, normalizedServer);
  const targetOutboxKey = getOutboxKey(normalizedEmail, normalizedServer);
  const targetDraftKey = getComposerDraftKey(normalizedEmail, normalizedServer);

  let prevTargetCacheRaw: string | null = null;
  let prevTargetOutboxRaw: string | null = null;
  let prevTargetDraftRaw: string | null = null;
  try {
    prevTargetCacheRaw = localStorage.getItem(targetCacheKey);
    prevTargetOutboxRaw = localStorage.getItem(targetOutboxKey);
    prevTargetDraftRaw = localStorage.getItem(targetDraftKey);
  } catch {
    return {
      ok: false,
      adoptedCache: false,
      adoptedOutboxCount: 0,
      adoptedComposerDraft: false,
    };
  }

  const rollbackTargets = () => {
    try {
      if (prevTargetCacheRaw === null) localStorage.removeItem(targetCacheKey);
      else localStorage.setItem(targetCacheKey, prevTargetCacheRaw);

      if (prevTargetOutboxRaw === null) localStorage.removeItem(targetOutboxKey);
      else localStorage.setItem(targetOutboxKey, prevTargetOutboxRaw);

      if (prevTargetDraftRaw === null) localStorage.removeItem(targetDraftKey);
      else localStorage.setItem(targetDraftKey, prevTargetDraftRaw);
    } catch {
      // ignore rollback errors
    }
  };

  let adoptedOutboxCount = 0;
  if (legacyOutbox.length > 0) {
    const existingOutbox = loadOutboxDrafts(normalizedEmail, normalizedServer);
    const existingIds = new Set(existingOutbox.map((d) => d.localId));
    const uniqueLegacy = legacyOutbox.filter((d) => !existingIds.has(d.localId));
    const mergedOutbox = [...existingOutbox, ...uniqueLegacy];
    if (!saveOutboxDrafts(normalizedEmail, mergedOutbox, normalizedServer)) {
      rollbackTargets();
      return {
        ok: false,
        adoptedCache: false,
        adoptedOutboxCount: 0,
        adoptedComposerDraft: false,
      };
    }
    adoptedOutboxCount = uniqueLegacy.length;
  }

  let adoptedComposerDraft = false;
  if (legacyComposerDraft) {
    const existingDraft = loadComposerDraft(normalizedEmail, normalizedServer);
    if (!existingDraft) {
      if (!saveComposerDraft(normalizedEmail, legacyComposerDraft, normalizedServer)) {
        rollbackTargets();
        return {
          ok: false,
          adoptedCache: false,
          adoptedOutboxCount: 0,
          adoptedComposerDraft: false,
        };
      }
      adoptedComposerDraft = true;
    }
  }

  let adoptedCache = false;
  if (legacyCache) {
    const existingCache = loadOfflineCache(normalizedEmail, normalizedServer);
    const mergedCache: OfflineCacheSnapshot = existingCache
      ? {
          ...legacyCache,
          ...existingCache,
          cachedAt: existingCache.cachedAt || legacyCache.cachedAt,
        }
      : legacyCache;
    if (!existingCache || (!existingCache.notes && legacyCache.notes)) {
      adoptedCache = true;
    }
    if (!safeWriteJson(targetCacheKey, mergedCache)) {
      rollbackTargets();
      return {
        ok: false,
        adoptedCache: false,
        adoptedOutboxCount: 0,
        adoptedComposerDraft: false,
      };
    }
  }

  safeRemoveKey(legacyCacheKey);
  safeRemoveKey(legacyOutboxKey);
  safeRemoveKey(legacyDraftKey);

  return {
    ok: true,
    adoptedCache,
    adoptedOutboxCount,
    adoptedComposerDraft,
  };
}

export function discardLegacyOfflineData(email?: string): boolean {
  const normalizedEmail = normalizeEmailKey(email);
  if (!normalizedEmail) return false;
  const r1 = safeRemoveKey(getLegacyOfflineCacheKey(normalizedEmail));
  const r2 = safeRemoveKey(getLegacyOutboxKey(normalizedEmail));
  const r3 = safeRemoveKey(getLegacyComposerDraftKey(normalizedEmail));
  return r1 && r2 && r3;
}

export function formatOfflineTimestamp(isoStr?: string): string {
  if (!isoStr) return '未知时间';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return isoStr;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}
