import { afterEach, beforeEach, describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { createPinia, setActivePinia } from 'pinia';
import { Capacitor } from '@capacitor/core';
import type { AxiosAdapter, InternalAxiosRequestConfig } from 'axios';
import api, {
  apiClient,
  CreateNoteOptions,
  Note,
  resolveApiBaseUrl,
  setNativeApiBaseUrl,
  UpdateNotePayload,
  UpdateReviewPayload,
} from '../api/client';
import { useAuthStore } from './auth';
import { useCalendarStore } from './calendar';
import { useNotesStore } from './notes';
import { useReviewsStore } from './reviews';
import { useUiStore } from './ui';
import {
  loadOfflineCache,
  loadOutboxDrafts,
  registerDefaultServerUrlResolver,
  updateOfflineCache,
} from '../utils/offlineCache';

class MockStorage implements Storage {
  private map = new Map<string, string>();
  failSet = false;

  get length(): number {
    return this.map.size;
  }

  clear(): void {
    this.map.clear();
  }

  getItem(key: string): string | null {
    return this.map.has(key) ? this.map.get(key)! : null;
  }

  key(index: number): string | null {
    return Array.from(this.map.keys())[index] ?? null;
  }

  removeItem(key: string): void {
    this.map.delete(key);
  }

  setItem(key: string, value: string): void {
    if (this.failSet) {
      throw new Error('QuotaExceededError');
    }
    this.map.set(key, String(value));
  }
}

function makeNote(id: string, overrides: Partial<Note> = {}): Note {
  return {
    id,
    created_at: '2026-11-20T01:00:00Z',
    updated_at: '2026-11-20T01:00:00Z',
    raw_content: `raw ${id}`,
    processing_status: 'ready',
    tags: ['life'],
    reminders: [
      {
        id: 'rem-1',
        title: 'check',
        remind_at: '2026-11-20T10:00:00Z',
        status: 'pending',
        notification_status: 'pending',
      },
    ],
    polished_content: `polished ${id}`,
    ...overrides,
  };
}

let mockStorage: MockStorage;
let origCreateNote: typeof api.createNote;
let origListNotes: typeof api.listNotes;
let origGetNote: typeof api.getNote;
let origUpdateNote: typeof api.updateNote;
let origDeleteNote: typeof api.deleteNote;
let origRetryNote: typeof api.retryNote;
let origCompleteReminder: typeof api.completeReminder;
let origCancelReminder: typeof api.cancelReminder;
let origReopenReminder: typeof api.reopenReminder;
let origGetCalendarSummary: typeof api.getCalendarSummary;
let origGetTags: typeof api.getTags;
let origGetHeatmap: typeof api.getHeatmap;
let origGetMe: typeof api.getMe;
let origListReviews: typeof api.listReviews;
let origGenerateReview: typeof api.generateReview;
let origUpdateReview: typeof api.updateReview;
let origDeleteReview: typeof api.deleteReview;
let origRegenerateReview: typeof api.regenerateReview;
let origAdapter: typeof apiClient.defaults.adapter;

describe('notes/auth/calendar stores & client isolation', () => {
  beforeEach(() => {
    mockStorage = new MockStorage();
    (globalThis as unknown as { localStorage: Storage }).localStorage = mockStorage;
    Capacitor.isNativePlatform = () => true;
    registerDefaultServerUrlResolver(resolveApiBaseUrl);

    setActivePinia(createPinia());

    origCreateNote = api.createNote;
    origListNotes = api.listNotes;
    origGetNote = api.getNote;
    origUpdateNote = api.updateNote;
    origDeleteNote = api.deleteNote;
    origRetryNote = api.retryNote;
    origCompleteReminder = api.completeReminder;
    origCancelReminder = api.cancelReminder;
    origReopenReminder = api.reopenReminder;
    origGetCalendarSummary = api.getCalendarSummary;
    origGetTags = api.getTags;
    origGetHeatmap = api.getHeatmap;
    origGetMe = api.getMe;
    origListReviews = api.listReviews;
    origGenerateReview = api.generateReview;
    origUpdateReview = api.updateReview;
    origDeleteReview = api.deleteReview;
    origRegenerateReview = api.regenerateReview;
    origAdapter = apiClient.defaults.adapter;

    api.getCalendarSummary = (async () => ({ data: { active_dates: [], reminder_dates: [] } })) as unknown as typeof api.getCalendarSummary;
    api.getTags = (async () => ({ data: { tags: [] } })) as unknown as typeof api.getTags;
    api.getHeatmap = (async () => ({
      data: { year: 2026, days: [], total_notes: 0, active_days: 0, current_streak: 0, longest_streak: 0 },
    })) as unknown as typeof api.getHeatmap;
    api.getMe = (async () => ({
      data: { email: useAuthStore().email, is_admin: false },
    })) as unknown as typeof api.getMe;

    setNativeApiBaseUrl('https://server-a.chronolog.test/api/v1');
  });

  afterEach(() => {
    const notesStore = useNotesStore();
    notesStore.resetState();
    api.createNote = origCreateNote;
    api.listNotes = origListNotes;
    api.getNote = origGetNote;
    api.updateNote = origUpdateNote;
    api.deleteNote = origDeleteNote;
    api.retryNote = origRetryNote;
    api.completeReminder = origCompleteReminder;
    api.cancelReminder = origCancelReminder;
    api.reopenReminder = origReopenReminder;
    api.getCalendarSummary = origGetCalendarSummary;
    api.getTags = origGetTags;
    api.getHeatmap = origGetHeatmap;
    api.getMe = origGetMe;
    api.listReviews = origListReviews;
    api.generateReview = origGenerateReview;
    api.updateReview = origUpdateReview;
    api.deleteReview = origDeleteReview;
    api.regenerateReview = origRegenerateReview;
    apiClient.defaults.adapter = origAdapter;
  });

  it('P1 #1: saveToOutbox sets outboxSyncError and returns null when storage fails', () => {
    const authStore = useAuthStore();
    const notesStore = useNotesStore();
    authStore.setAuthData({
      token: 'tok-a',
      email: 'alice@example.com',
      is_admin: false,
    });

    const first = notesStore.saveToOutbox({ rawContent: 'kept draft' });
    assert.ok(first);
    assert.equal(notesStore.outboxDrafts.length, 1);

    mockStorage.failSet = true;
    const failed = notesStore.saveToOutbox({
      rawContent: 'quota exceeded draft',
      mood: 'tired',
    });
    assert.equal(failed, null);
    assert.equal(notesStore.outboxSyncError, '本地存储空间不足或不可用，离线草稿保存失败');
    assert.equal(notesStore.outboxSyncNotice, '');
    assert.equal(notesStore.outboxDrafts.length, 1);
    assert.equal(notesStore.outboxDrafts[0].rawContent, 'kept draft');
  });

  it('P1 #2: aborts outbox sync cleanly on account switch without polluting new session and pins request context', async () => {
    const authStore = useAuthStore();
    const notesStore = useNotesStore();

    const serverA = 'https://server-a.chronolog.test/api/v1';
    const serverB = 'https://server-b.chronolog.test/api/v1';
    setNativeApiBaseUrl(serverA);

    authStore.setAuthData({
      token: 'token-alice',
      email: 'alice@example.com',
      is_admin: false,
    });

    const d1 = notesStore.saveToOutbox({ rawContent: 'Alice draft 1' });
    const d2 = notesStore.saveToOutbox({ rawContent: 'Alice draft 2' });
    assert.ok(d1 && d2);

    const capturedCalls: Array<{
      url?: string;
      baseURL?: string;
      authHeader?: string;
      clientRequestId?: string;
    }> = [];

    let releaseFirstRequest!: () => void;
    const firstRequestPaused = new Promise<void>((resolve) => {
      releaseFirstRequest = resolve;
    });
    let firstStarted!: () => void;
    const firstRequestStarted = new Promise<void>((resolve) => {
      firstStarted = resolve;
    });

    // Test real axios interceptors using custom adapter
    apiClient.defaults.adapter = (async (config: InternalAxiosRequestConfig) => {
      const payload = typeof config.data === 'string' ? JSON.parse(config.data) : config.data;
      const authHeader =
        typeof config.headers?.get === 'function'
          ? String(config.headers.get('Authorization') ?? '')
          : String((config.headers as Record<string, unknown>)?.Authorization ?? '');
      capturedCalls.push({
        url: config.url,
        baseURL: config.baseURL,
        authHeader,
        clientRequestId: payload?.client_request_id,
      });

      if (capturedCalls.length === 1) {
        firstStarted();
        await firstRequestPaused;
      }

      return {
        data: { id: `note-${capturedCalls.length}`, status: 'ready', deduplicated: false },
        status: 202,
        statusText: 'Accepted',
        headers: {},
        config,
      };
    }) as AxiosAdapter;

    const syncPromise = notesStore.syncOutboxDrafts();
    await firstRequestStarted;

    // Switch account AND server while first request is in-flight
    setNativeApiBaseUrl(serverB);
    authStore.setAuthData({
      token: 'token-bob',
      email: 'bob@example.com',
      is_admin: false,
    });

    const bobDraft = notesStore.saveToOutbox({ rawContent: 'Bob draft 1' });
    assert.ok(bobDraft);

    releaseFirstRequest();
    await syncPromise;

    // Only 1 request was ever sent (for Alice draft 1), pinned to Server A + Alice's token
    assert.equal(capturedCalls.length, 1);
    assert.equal(capturedCalls[0].baseURL, serverA);
    assert.equal(capturedCalls[0].authHeader, 'Bearer token-alice');
    assert.equal(capturedCalls[0].clientRequestId, d1.localId);

    // Alice's draft 1 (already persisted by server) was removed from Alice@ServerA outbox, draft 2 stays
    const aliceRemaining = loadOutboxDrafts('alice@example.com', serverA);
    assert.deepEqual(
      aliceRemaining.map((d) => d.localId),
      [d2.localId]
    );

    // Bob's memory state and outbox are completely clean & unpolluted
    assert.equal(notesStore.notes.length, 0);
    assert.equal(notesStore.total, 0);
    assert.equal(notesStore.errorMessage, '');
    assert.equal(notesStore.outboxSyncError, '');
    assert.equal(notesStore.syncingOutbox, false);
    assert.deepEqual(
      notesStore.outboxDrafts.map((d) => d.localId),
      [bobDraft.localId]
    );
  });

  it('P1 #2: stale 401 from pinned request does not clear new account token, and fetchNotes/createNote honor sessionNonce', async () => {
    const authStore = useAuthStore();
    const notesStore = useNotesStore();

    setNativeApiBaseUrl('https://server-a.chronolog.test/api/v1');
    authStore.setAuthData({ token: 'tok-a', email: 'a@example.com', is_admin: false });

    let releaseFetch!: () => void;
    const fetchGate = new Promise<void>((r) => {
      releaseFetch = r;
    });
    api.listNotes = (async () => {
      await fetchGate;
      return { data: { items: [makeNote('stale-note')], total: 1, page: 1, limit: 20 } };
    }) as unknown as typeof api.listNotes;

    const fetchPromise = notesStore.fetchNotes();
    authStore.setAuthData({ token: 'tok-b', email: 'b@example.com', is_admin: false });
    releaseFetch();
    await fetchPromise;

    assert.equal(notesStore.notes.length, 0);
    assert.equal(loadOfflineCache('b@example.com', 'https://server-a.chronolog.test/api/v1'), null);

    // Verify stale 401 on pinned request does not log out Bob
    apiClient.defaults.adapter = (async (config: InternalAxiosRequestConfig) => {
      const err = Object.assign(new Error('Unauthorized'), {
        isAxiosError: true,
        config,
        response: { status: 401, data: {} },
      });
      throw err;
    }) as AxiosAdapter;

    await assert.rejects(() =>
      api.createNote(
        'stale',
        { client_request_id: 'old_id' },
        { baseURL: 'https://server-a.chronolog.test/api/v1', headers: { Authorization: 'Bearer tok-a' } }
      )
    );
    assert.equal(authStore.token, 'tok-b');
    assert.equal(mockStorage.getItem('token'), 'tok-b');
  });

  it('P1 #3: setNativeApiBaseUrl resets notes/calendar/reviews/ui memory state', () => {
    const authStore = useAuthStore();
    const notesStore = useNotesStore();
    const calendarStore = useCalendarStore();
    const reviewsStore = useReviewsStore();
    const uiStore = useUiStore();

    authStore.setAuthData({ token: 'tok-a', email: 'same@example.com', is_admin: false });
    notesStore.notes = [makeNote('n1')];
    notesStore.total = 1;
    notesStore.offlineMode = true;
    calendarStore.activeDates = ['2026-11-20'];
    reviewsStore.reviews = [
      {
        id: 'rev-1',
        title: '周报',
        template: 'weekly_report',
        start_date: '2026-11-16',
        end_date: '2026-11-20',
        note_count: 3,
        todo_completed_count: 2,
        todo_pending_count: 1,
        created_at: '2026-11-20T09:00:00Z',
        updated_at: '2026-11-20T09:00:00Z',
        content: '# 周报',
      },
    ];
    reviewsStore.total = 1;
    reviewsStore.activeReviewId = 'rev-1';
    uiStore.triggerHighlightNote('note-1');

    const prevNonce = notesStore.sessionNonce;
    setNativeApiBaseUrl('https://server-b.chronolog.test/api/v1');

    assert.equal(notesStore.notes.length, 0);
    assert.equal(notesStore.total, 0);
    assert.equal(notesStore.offlineMode, false);
    assert.ok(notesStore.sessionNonce > prevNonce);
    assert.equal(calendarStore.activeDates.length, 0);
    assert.equal(reviewsStore.reviews.length, 0);
    assert.equal(reviewsStore.activeReviewId, '');
    assert.equal(uiStore.highlightNoteId, '');
  });

  it('P2 #1: syncOutboxDrafts sends client_request_id and handles deduplicated 200 without duplicating total', async () => {
    const authStore = useAuthStore();
    const notesStore = useNotesStore();
    const server = 'https://server-a.chronolog.test/api/v1';
    setNativeApiBaseUrl(server);
    authStore.setAuthData({ token: 'tok-a', email: 'a@example.com', is_admin: false });

    const draft = notesStore.saveToOutbox({ rawContent: 'idempotent text' });
    assert.ok(draft);

    // Pre-existing note already loaded on first page (e.g., from retry after lost response)
    notesStore.notes = [makeNote('srv-note-1', { processing_status: 'ready' })];
    notesStore.total = 1;

    const sentIds: Array<string | undefined> = [];
    api.createNote = (async (_raw: string, opts?: CreateNoteOptions) => {
      sentIds.push(opts?.client_request_id);
      return { data: { id: 'srv-note-1', status: 'ready', deduplicated: true } };
    }) as unknown as typeof api.createNote;

    api.listNotes = (async () => ({
      data: {
        items: [makeNote('srv-note-1', { processing_status: 'ready' })],
        total: 1,
        page: 1,
        limit: 20,
      },
    })) as unknown as typeof api.listNotes;

    await notesStore.syncOutboxDrafts();

    assert.deepEqual(sentIds, [draft.localId]);
    assert.equal(notesStore.outboxDrafts.length, 0);
    assert.equal(notesStore.notes.length, 1);
    assert.equal(notesStore.total, 1);
  });

  it('P2 #2: delete, update, reminder mutations, retry, and refresh sync server-scoped offline cache', async () => {
    const authStore = useAuthStore();
    const notesStore = useNotesStore();
    const server = 'https://server-a.chronolog.test/api/v1';
    setNativeApiBaseUrl(server);
    authStore.setAuthData({ token: 'tok-a', email: 'cache@example.com', is_admin: false });

    const n1 = makeNote('n1');
    const n2 = makeNote('n2', { processing_status: 'failed', failure_reason: 'err' });
    notesStore.notes = [n1, n2];
    notesStore.total = 2;
    updateOfflineCache('cache@example.com', { notes: [n1, n2], notesTotal: 2 }, server);

    // 1. updateNote
    api.updateNote = (async (id: string, payload: UpdateNotePayload) => ({
      data: makeNote(id, {
        polished_content: payload.polished_content || 'updated',
        tags: payload.tags || ['edited'],
        updated_at: '2026-11-20T02:00:00Z',
      }),
    })) as unknown as typeof api.updateNote;
    await notesStore.updateNote('n1', {
      polished_content: 'updated n1',
      tags: ['edited'],
      updated_at: n1.updated_at,
    });
    assert.equal(loadOfflineCache('cache@example.com', server)?.notes?.[0].polished_content, 'updated n1');

    // 2. completeReminder / cancelReminder / reopenReminder
    api.completeReminder = (async (noteId: string, remId: string) => ({
      data: {
        message: 'ok',
        note_id: noteId,
        rem_id: remId,
        updated_at: '2026-11-20T02:01:00Z',
        reminders: [{ ...n1.reminders[0], status: 'completed' }],
      },
    })) as unknown as typeof api.completeReminder;
    await notesStore.completeReminder('n1', 'rem-1');
    assert.equal(
      loadOfflineCache('cache@example.com', server)?.notes?.[0].reminders[0].status,
      'completed'
    );

    api.cancelReminder = (async (noteId: string, remId: string) => ({
      data: {
        message: 'ok',
        note_id: noteId,
        rem_id: remId,
        updated_at: '2026-11-20T02:02:00Z',
        reminders: [{ ...n1.reminders[0], status: 'cancelled' }],
      },
    })) as unknown as typeof api.cancelReminder;
    await notesStore.cancelReminder('n1', 'rem-1');
    assert.equal(
      loadOfflineCache('cache@example.com', server)?.notes?.[0].reminders[0].status,
      'cancelled'
    );

    api.reopenReminder = (async (noteId: string, remId: string) => ({
      data: {
        message: 'ok',
        note_id: noteId,
        rem_id: remId,
        updated_at: '2026-11-20T02:03:00Z',
        reminders: [{ ...n1.reminders[0], status: 'pending' }],
      },
    })) as unknown as typeof api.reopenReminder;
    await notesStore.reopenReminder('n1', 'rem-1');
    assert.equal(
      loadOfflineCache('cache@example.com', server)?.notes?.[0].reminders[0].status,
      'pending'
    );

    // 3. refreshNote
    api.getNote = (async (id: string) => ({
      data: makeNote(id, { polished_content: 'refreshed n1' }),
    })) as unknown as typeof api.getNote;
    await notesStore.refreshNote('n1');
    assert.equal(loadOfflineCache('cache@example.com', server)?.notes?.[0].polished_content, 'refreshed n1');

    // 4. retryNote: first verify immediate 'processing' cache patch while poll is pending, then 'ready' when poll resolves
    let releasePoll!: () => void;
    const pollGate = new Promise<void>((r) => {
      releasePoll = r;
    });
    api.retryNote = (async (id: string) => ({ data: { id, status: 'processing' } })) as unknown as typeof api.retryNote;
    api.getNote = (async (id: string) => {
      await pollGate;
      return {
        data: makeNote(id, { processing_status: 'ready', polished_content: 'retried ok' }),
      };
    }) as unknown as typeof api.getNote;
    await notesStore.retryNote('n2');
    assert.equal(
      loadOfflineCache('cache@example.com', server)?.notes?.find((n) => n.id === 'n2')?.processing_status,
      'processing'
    );
    releasePoll();
    await new Promise((r) => setTimeout(r, 10));
    notesStore.stopPollingNote('n2');
    assert.equal(
      loadOfflineCache('cache@example.com', server)?.notes?.find((n) => n.id === 'n2')?.processing_status,
      'ready'
    );
    assert.equal(
      loadOfflineCache('cache@example.com', server)?.notes?.find((n) => n.id === 'n2')?.polished_content,
      'retried ok'
    );

    // 5. deleteNote
    api.deleteNote = (async () => ({ data: {} })) as unknown as typeof api.deleteNote;
    await notesStore.deleteNote('n1');
    const afterDelete = loadOfflineCache('cache@example.com', server);
    assert.deepEqual(
      afterDelete?.notes?.map((n) => n.id),
      ['n2']
    );
    assert.equal(afterDelete?.notesTotal, 1);

    // 6. stale deleteNote after session switch does not modify new session cache
    let releaseStaleDelete!: () => void;
    const staleDeleteGate = new Promise<void>((r) => {
      releaseStaleDelete = r;
    });
    api.deleteNote = (async () => {
      await staleDeleteGate;
      return { data: {} };
    }) as unknown as typeof api.deleteNote;
    const staleDeletePromise = notesStore.deleteNote('n2');
    authStore.setAuthData({ token: 'tok-other', email: 'other@example.com', is_admin: false });
    updateOfflineCache('other@example.com', { notes: [makeNote('n2')], notesTotal: 1 }, server);
    releaseStaleDelete();
    await staleDeletePromise;
    assert.equal(loadOfflineCache('other@example.com', server)?.notes?.length, 1);
    assert.equal(loadOfflineCache('cache@example.com', server)?.notes?.length, 1);
  });

  it('P2 #4: authStore tracks notify_channel_mode and default_notify_channel cleanly', () => {
    const authStore = useAuthStore();
    authStore.setAuthData({
      token: 'tok',
      email: 'u@example.com',
      is_admin: false,
      notify_channel: 'ntfy',
      notify_channel_mode: 'inherit',
      default_notify_channel: 'ntfy',
    });

    assert.equal(authStore.notifyChannelMode, 'inherit');
    assert.equal(authStore.defaultNotifyChannel, 'ntfy');
    assert.equal(authStore.notifyChannel, 'ntfy');

    authStore.applySettings({
      ntfy_topic: 't1',
      notify_channel: 'webhook',
      notify_channel_mode: 'custom',
      default_notify_channel: 'ntfy',
      webhook_url: 'https://hook.example.com/1',
      notify_email: '',
      timezone: 'Asia/Shanghai',
    });
    assert.equal(authStore.notifyChannelMode, 'custom');
    assert.equal(authStore.notifyChannel, 'webhook');

    authStore.applySettings({
      ntfy_topic: 't1',
      notify_channel: 'ntfy',
      notify_channel_mode: 'inherit',
      default_notify_channel: 'ntfy',
      webhook_url: '',
      notify_email: '',
      timezone: 'Asia/Shanghai',
    });
    assert.equal(authStore.notifyChannelMode, 'inherit');
    assert.equal(authStore.notifyChannel, 'ntfy');

    authStore.clearLocalAuth();
    assert.equal(authStore.notifyChannelMode, 'inherit');
    assert.equal(authStore.defaultNotifyChannel, '');
  });

  it('Stage 2: reviewsStore supports CRUD, regenerate, and session isolation on account switch/logout', async () => {
    const authStore = useAuthStore();
    const reviewsStore = useReviewsStore();
    authStore.setAuthData({ token: 'tok-a', email: 'a@example.com', is_admin: false });

    const sample = {
      id: 'rev-1',
      title: '本周工作周报',
      template: 'weekly_report' as const,
      start_date: '2026-12-01',
      end_date: '2026-12-04',
      note_count: 5,
      todo_completed_count: 3,
      todo_pending_count: 1,
      created_at: '2026-12-04T10:00:00Z',
      updated_at: '2026-12-04T10:00:00Z',
      content: '## 本周产出\n- 完成阶段二前端改造',
    };

    api.listReviews = (async () => ({
      data: { reviews: [sample], total: 1 },
    })) as unknown as typeof api.listReviews;

    await reviewsStore.fetchReviews();
    assert.equal(reviewsStore.reviews.length, 1);
    assert.equal(reviewsStore.activeReview?.id, 'rev-1');

    api.generateReview = (async () => ({
      data: { ...sample, id: 'rev-2', title: '今日总结', template: 'daily_summary' as const },
    })) as unknown as typeof api.generateReview;

    await reviewsStore.generateReview({
      template: 'daily_summary',
      start_date: '2026-12-04',
      end_date: '2026-12-04',
    });
    assert.equal(reviewsStore.reviews.length, 2);
    assert.equal(reviewsStore.total, 2);
    assert.equal(reviewsStore.activeReviewId, 'rev-2');

    api.updateReview = (async (_id: string, payload: UpdateReviewPayload) => ({
      data: { ...sample, id: 'rev-2', title: payload.title || '今日总结', content: payload.content || sample.content },
    })) as unknown as typeof api.updateReview;
    await reviewsStore.updateReview('rev-2', { title: '修订后的今日总结', content: '新正文' });
    assert.equal(reviewsStore.activeReview?.title, '修订后的今日总结');

    api.regenerateReview = (async () => ({
      data: { ...sample, id: 'rev-2', title: '重新生成的今日总结', content: '重生正文' },
    })) as unknown as typeof api.regenerateReview;
    await reviewsStore.regenerateReview('rev-2', { template: 'daily_summary' });
    assert.equal(reviewsStore.activeReview?.content, '重生正文');

    api.deleteReview = (async (id: string) => ({
      data: { status: 'deleted', id },
    })) as unknown as typeof api.deleteReview;
    await reviewsStore.deleteReview('rev-2');
    assert.equal(reviewsStore.reviews.length, 1);
    assert.equal(reviewsStore.activeReviewId, 'rev-1');

    // Account switch resets reviews state cleanly
    authStore.setAuthData({ token: 'tok-b', email: 'b@example.com', is_admin: false });
    assert.equal(reviewsStore.reviews.length, 0);
    assert.equal(reviewsStore.activeReviewId, '');
  });
});
