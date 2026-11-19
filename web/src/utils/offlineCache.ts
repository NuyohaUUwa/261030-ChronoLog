import type {
  CalendarReminderDate,
  HeatmapSummary,
  InsightsSummary,
  Note,
  TagCount,
} from '../api/client';

const CACHE_KEY_PREFIX = 'chronolog_cache_';
const OUTBOX_KEY_PREFIX = 'chronolog_outbox_';
const COMPOSER_DRAFT_KEY_PREFIX = 'chronolog_draft_';
const MAX_CACHED_NOTES = 100;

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

function normalizeEmailKey(email?: string): string {
  return (email || '').trim().toLowerCase();
}

export function getOfflineCacheKey(email?: string): string {
  const normalized = normalizeEmailKey(email);
  return normalized ? `${CACHE_KEY_PREFIX}${normalized}` : '';
}

export function getOutboxKey(email?: string): string {
  const normalized = normalizeEmailKey(email);
  return normalized ? `${OUTBOX_KEY_PREFIX}${normalized}` : '';
}

export function getComposerDraftKey(email?: string): string {
  const normalized = normalizeEmailKey(email);
  return normalized ? `${COMPOSER_DRAFT_KEY_PREFIX}${normalized}` : '';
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

function safeRemoveKey(key: string): void {
  if (!key || typeof localStorage === 'undefined') return;
  try {
    localStorage.removeItem(key);
  } catch {
    // ignore storage errors
  }
}

export function loadOfflineCache(email?: string): OfflineCacheSnapshot | null {
  const key = getOfflineCacheKey(email);
  const parsed = safeReadJson<OfflineCacheSnapshot>(key);
  if (!parsed || typeof parsed !== 'object' || typeof parsed.cachedAt !== 'string') {
    return null;
  }
  return parsed;
}

export function updateOfflineCache(
  email: string | undefined,
  patch: Partial<Omit<OfflineCacheSnapshot, 'cachedAt'>>
): OfflineCacheSnapshot | null {
  const key = getOfflineCacheKey(email);
  if (!key) return null;

  const existing = loadOfflineCache(email) || { cachedAt: '' };
  const next: OfflineCacheSnapshot = {
    ...existing,
    ...patch,
    cachedAt: new Date().toISOString(),
  };

  if (Array.isArray(next.notes) && next.notes.length > MAX_CACHED_NOTES) {
    next.notes = next.notes.slice(0, MAX_CACHED_NOTES);
  }

  safeWriteJson(key, next);
  return next;
}

export function loadOutboxDrafts(email?: string): OutboxDraft[] {
  const key = getOutboxKey(email);
  const parsed = safeReadJson<unknown>(key);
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

export function saveOutboxDrafts(email: string | undefined, drafts: OutboxDraft[]): boolean {
  const key = getOutboxKey(email);
  if (!key) return false;
  if (drafts.length === 0) {
    safeRemoveKey(key);
    return true;
  }
  return safeWriteJson(key, drafts);
}

export function enqueueOutboxDraft(
  email: string | undefined,
  input: { rawContent: string; mood?: string; unlockAt?: string }
): OutboxDraft | null {
  const key = getOutboxKey(email);
  const trimmed = (input.rawContent || '').trim();
  if (!key || !trimmed) return null;

  const current = loadOutboxDrafts(email);
  const draft: OutboxDraft = {
    localId: `outbox_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`,
    rawContent: input.rawContent,
    ...(input.mood ? { mood: input.mood } : {}),
    ...(input.unlockAt ? { unlockAt: input.unlockAt } : {}),
    createdAt: new Date().toISOString(),
  };

  const next = [draft, ...current];
  saveOutboxDrafts(email, next);
  return draft;
}

export function removeOutboxDraftById(email: string | undefined, localId: string): OutboxDraft[] {
  const current = loadOutboxDrafts(email);
  const next = current.filter((item) => item.localId !== localId);
  saveOutboxDrafts(email, next);
  return next;
}

export function loadComposerDraft(email?: string): ComposerDraft | null {
  const key = getComposerDraftKey(email);
  const parsed = safeReadJson<Partial<ComposerDraft>>(key);
  if (!parsed || typeof parsed !== 'object') return null;

  const rawContent = typeof parsed.rawContent === 'string' ? parsed.rawContent : '';
  const mood = typeof parsed.mood === 'string' ? parsed.mood : '';
  const isCapsule = Boolean(parsed.isCapsule);
  const preset =
    parsed.capsulePreset === 3 ||
    parsed.capsulePreset === 7 ||
    parsed.capsulePreset === 30 ||
    parsed.capsulePreset === 'custom'
      ? parsed.capsulePreset
      : 7;
  const customUnlockInput = typeof parsed.customUnlockInput === 'string' ? parsed.customUnlockInput : '';
  const unlockAt = typeof parsed.unlockAt === 'string' ? parsed.unlockAt : '';
  const updatedAt = typeof parsed.updatedAt === 'string' ? parsed.updatedAt : '';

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

export function saveComposerDraft(email: string | undefined, draft: ComposerDraft): void {
  const key = getComposerDraftKey(email);
  if (!key) return;
  if (!draft.rawContent.trim() && !draft.mood && !draft.isCapsule && !draft.unlockAt) {
    safeRemoveKey(key);
    return;
  }
  safeWriteJson(key, draft);
}

export function clearComposerDraft(email?: string): void {
  const key = getComposerDraftKey(email);
  safeRemoveKey(key);
}

export function formatOfflineTimestamp(isoStr?: string): string {
  if (!isoStr) return '未知时间';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return isoStr;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}
