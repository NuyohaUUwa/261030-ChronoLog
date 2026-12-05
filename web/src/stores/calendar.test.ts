import { afterEach, beforeEach, describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { createPinia, setActivePinia } from 'pinia';
import { Capacitor } from '@capacitor/core';
import api, {
  CalendarOverview,
  DateAnalyticsResponse,
  resolveApiBaseUrl,
  setNativeApiBaseUrl,
} from '../api/client';
import { useAuthStore } from './auth';
import { useCalendarStore } from './calendar';
import { registerDefaultServerUrlResolver } from '../utils/offlineCache';

class MockStorage implements Storage {
  private map = new Map<string, string>();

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
    this.map.set(key, String(value));
  }
}

function makeOverview(overrides: Partial<CalendarOverview> = {}): CalendarOverview {
  return {
    today: '2026-12-05',
    recent_days: 7,
    past_stats: {
      notes_last_7d: 5,
      active_days_last_7d: 3,
      completed_todos_last_7d: 2,
    },
    recent_notes: [
      {
        id: 'note-1',
        date: '2026-12-05',
        created_at: '2026-12-05T09:00:00+08:00',
        preview: '完成日历总览联调',
        tags: ['工作'],
        mood: 'focus',
        is_locked_capsule: false,
        completed_reminders_count: 1,
        pending_reminders_count: 1,
      },
    ],
    upcoming_reminders: [
      {
        note_id: 'note-1',
        rem_id: 'rem-1',
        title: '提交阶段验收',
        remind_at: '2026-12-05T18:00:00+08:00',
        date: '2026-12-05',
        is_overdue: false,
        tags: ['工作'],
        note_preview: '完成日历总览联调',
      },
    ],
    pending_total: 1,
    overdue_count: 0,
    ...overrides,
  };
}

function makeAnalytics(overrides: Partial<DateAnalyticsResponse> = {}): DateAnalyticsResponse {
  return {
    start_date: '2026-11-06',
    end_date: '2026-12-05',
    span_days: 30,
    summary: {
      total_notes: 12,
      active_days: 8,
      activity_rate: 26.7,
      avg_notes_per_active_day: 1.5,
      total_words: 1800,
      avg_words_per_note: 150,
      reminders_total: 6,
      reminders_completed: 4,
      reminders_pending: 1,
      reminders_cancelled: 1,
      completion_rate: 66.7,
      capsule_count: 1,
      peak_hour: 21,
    },
    daily_series: [
      {
        date: '2026-12-05',
        weekday: 5,
        notes_count: 2,
        words_count: 320,
        reminders_total: 2,
        reminders_completed: 1,
        reminders_pending: 1,
        reminders_cancelled: 0,
        moods: { focus: 2 },
        top_tags: [{ tag: '工作', count: 2 }],
        peak_hour: 21,
      },
    ],
    weekday_distribution: [
      { weekday: 1, label: '周一', notes_count: 2, words_count: 300, reminders_completed: 1 },
      { weekday: 2, label: '周二', notes_count: 2, words_count: 300, reminders_completed: 1 },
      { weekday: 3, label: '周三', notes_count: 2, words_count: 300, reminders_completed: 1 },
      { weekday: 4, label: '周四', notes_count: 2, words_count: 300, reminders_completed: 0 },
      { weekday: 5, label: '周五', notes_count: 2, words_count: 300, reminders_completed: 1 },
      { weekday: 6, label: '周六', notes_count: 1, words_count: 150, reminders_completed: 0 },
      { weekday: 0, label: '周日', notes_count: 1, words_count: 150, reminders_completed: 0 },
    ],
    mood_distribution: [{ mood: 'focus', count: 6 }],
    tag_distribution: [{ tag: '工作', count: 8 }],
    ...overrides,
  };
}

let origGetCalendarSummary: typeof api.getCalendarSummary;
let origGetTags: typeof api.getTags;
let origGetHeatmap: typeof api.getHeatmap;
let origGetCalendarOverview: typeof api.getCalendarOverview;
let origGetCalendarAnalytics: typeof api.getCalendarAnalytics;
let origGetCalendarEvents: typeof api.getCalendarEvents;
let origListNotes: typeof api.listNotes;

describe('calendarStore (overview, analytics, linked refresh & session isolation)', () => {
  beforeEach(() => {
    (globalThis as unknown as { localStorage: Storage }).localStorage = new MockStorage();
    Capacitor.isNativePlatform = () => true;
    registerDefaultServerUrlResolver(resolveApiBaseUrl);
    setActivePinia(createPinia());

    origGetCalendarSummary = api.getCalendarSummary;
    origGetTags = api.getTags;
    origGetHeatmap = api.getHeatmap;
    origGetCalendarOverview = api.getCalendarOverview;
    origGetCalendarAnalytics = api.getCalendarAnalytics;
    origGetCalendarEvents = api.getCalendarEvents;
    origListNotes = api.listNotes;

    api.getCalendarSummary = (async () => ({
      data: { active_dates: [], reminder_dates: [] },
    })) as unknown as typeof api.getCalendarSummary;
    api.getTags = (async () => ({
      data: { tags: [] },
    })) as unknown as typeof api.getTags;
    api.getHeatmap = (async () => ({
      data: { year: 2026, days: [], total_notes: 0, active_days: 0, current_streak: 0, longest_streak: 0 },
    })) as unknown as typeof api.getHeatmap;
    api.getCalendarOverview = (async () => ({
      data: makeOverview(),
    })) as unknown as typeof api.getCalendarOverview;
    api.getCalendarAnalytics = (async () => ({
      data: makeAnalytics(),
    })) as unknown as typeof api.getCalendarAnalytics;

    setNativeApiBaseUrl('https://server-a.chronolog.test/api/v1');
    useAuthStore().setAuthData({
      token: 'tok-alice',
      email: 'alice@example.com',
      is_admin: false,
    });
  });

  afterEach(() => {
    useCalendarStore().resetState();
    api.getCalendarSummary = origGetCalendarSummary;
    api.getTags = origGetTags;
    api.getHeatmap = origGetHeatmap;
    api.getCalendarOverview = origGetCalendarOverview;
    api.getCalendarAnalytics = origGetCalendarAnalytics;
  });

  it('fetchOverview sets overviewRequested, populates overview, and retains stale data while surfacing overviewError on failure', async () => {
    const calendarStore = useCalendarStore();
    assert.equal(calendarStore.overviewRequested, false);
    assert.equal(calendarStore.overview, null);

    const firstOverview = makeOverview({ pending_total: 4, overdue_count: 1 });
    api.getCalendarOverview = (async () => ({
      data: firstOverview,
    })) as unknown as typeof api.getCalendarOverview;

    await calendarStore.fetchOverview();
    assert.equal(calendarStore.overviewRequested, true);
    assert.equal(calendarStore.overviewLoading, false);
    assert.equal(calendarStore.overviewError, '');
    assert.deepEqual(calendarStore.overview, firstOverview);

    api.getCalendarOverview = (async () => {
      throw {
        isAxiosError: true,
        message: 'Internal Server Error',
        response: { status: 500, data: { error: { message: '总览服务暂不可用' } } },
      };
    }) as unknown as typeof api.getCalendarOverview;

    await calendarStore.fetchOverview();
    assert.equal(calendarStore.overviewRequested, true);
    assert.equal(calendarStore.overviewLoading, false);
    assert.equal(calendarStore.overviewError, '总览服务暂不可用');
    assert.deepEqual(calendarStore.overview, firstOverview);
  });

  it('fetchOverview enforces overviewRequestId and sessionNonce/resetState isolation against stale responses', async () => {
    const calendarStore = useCalendarStore();
    const authStore = useAuthStore();

    let releaseFirst!: () => void;
    let releaseSecond!: () => void;
    const gate1 = new Promise<void>((r) => {
      releaseFirst = r;
    });
    const gate2 = new Promise<void>((r) => {
      releaseSecond = r;
    });

    let callNum = 0;
    const staleData = makeOverview({ pending_total: 99 });
    const latestData = makeOverview({ pending_total: 2 });

    api.getCalendarOverview = (async () => {
      callNum++;
      if (callNum === 1) {
        await gate1;
        return { data: staleData };
      }
      await gate2;
      return { data: latestData };
    }) as unknown as typeof api.getCalendarOverview;

    const p1 = calendarStore.fetchOverview();
    const p2 = calendarStore.fetchOverview();
    assert.equal(calendarStore.overviewLoading, true);

    // Resolve newer request first
    releaseSecond();
    await p2;
    assert.equal(calendarStore.overviewLoading, false);
    assert.deepEqual(calendarStore.overview, latestData);

    // Resolve older stale request afterwards -> must be ignored
    releaseFirst();
    await p1;
    assert.equal(calendarStore.overviewLoading, false);
    assert.deepEqual(calendarStore.overview, latestData);

    // Stale in-flight failure after resetState / account switch must not pollute new session
    let releaseStaleSession!: () => void;
    const gate3 = new Promise<void>((r) => {
      releaseStaleSession = r;
    });
    api.getCalendarOverview = (async () => {
      await gate3;
      throw {
        isAxiosError: true,
        message: 'stale fail',
        response: { status: 500, data: { error: { message: '旧会话错误' } } },
      };
    }) as unknown as typeof api.getCalendarOverview;

    const p3 = calendarStore.fetchOverview();
    authStore.setAuthData({
      token: 'tok-bob',
      email: 'bob@example.com',
      is_admin: false,
    });
    assert.equal(calendarStore.overviewRequested, false);
    assert.equal(calendarStore.overview, null);

    releaseStaleSession();
    await p3;
    assert.equal(calendarStore.overviewError, '');
    assert.equal(calendarStore.overview, null);
    assert.equal(calendarStore.overviewLoading, false);
  });

  it('fetchAnalytics sets analyticsRequested, stores date bounds, retains stale data on error, and enforces request/session isolation', async () => {
    const calendarStore = useCalendarStore();
    const authStore = useAuthStore();

    const receivedParams: Array<{ start_date?: string; end_date?: string } | undefined> = [];
    const rangeAnalytics = makeAnalytics({
      start_date: '2026-12-01',
      end_date: '2026-12-05',
      span_days: 5,
    });

    api.getCalendarAnalytics = (async (params?: { start_date?: string; end_date?: string }) => {
      receivedParams.push(params);
      return { data: rangeAnalytics };
    }) as unknown as typeof api.getCalendarAnalytics;

    await calendarStore.fetchAnalytics('2026-12-01', '2026-12-05');
    assert.equal(calendarStore.analyticsRequested, true);
    assert.equal(calendarStore.analyticsStartDate, '2026-12-01');
    assert.equal(calendarStore.analyticsEndDate, '2026-12-05');
    assert.equal(calendarStore.analyticsLoading, false);
    assert.equal(calendarStore.analyticsError, '');
    assert.deepEqual(receivedParams[0], { start_date: '2026-12-01', end_date: '2026-12-05' });
    assert.deepEqual(calendarStore.analytics, rangeAnalytics);

    // Calling without dates passes undefined and clears stored date bounds
    await calendarStore.fetchAnalytics();
    assert.equal(calendarStore.analyticsStartDate, '');
    assert.equal(calendarStore.analyticsEndDate, '');
    assert.equal(receivedParams[1], undefined);

    // Failure retains stale analytics and sets analyticsError
    api.getCalendarAnalytics = (async () => {
      throw {
        isAxiosError: true,
        message: 'Bad Request',
        response: { status: 400, data: { error: { message: '日期范围超出 366 天限制' } } },
      };
    }) as unknown as typeof api.getCalendarAnalytics;

    await calendarStore.fetchAnalytics('2025-01-01', '2026-12-05');
    assert.equal(calendarStore.analyticsError, '日期范围超出 366 天限制');
    assert.deepEqual(calendarStore.analytics, rangeAnalytics);

    // Concurrent analyticsRequestId + sessionNonce isolation
    let releaseOld!: () => void;
    let releaseNew!: () => void;
    const oldGate = new Promise<void>((r) => {
      releaseOld = r;
    });
    const newGate = new Promise<void>((r) => {
      releaseNew = r;
    });
    let analyticsCall = 0;
    const freshAnalytics = makeAnalytics({ start_date: '2026-11-20', end_date: '2026-12-05', span_days: 16 });

    api.getCalendarAnalytics = (async () => {
      analyticsCall++;
      if (analyticsCall === 1) {
        await oldGate;
        return { data: makeAnalytics({ span_days: 999 }) };
      }
      await newGate;
      return { data: freshAnalytics };
    }) as unknown as typeof api.getCalendarAnalytics;

    const pOld = calendarStore.fetchAnalytics('2026-10-01', '2026-12-05');
    const pNew = calendarStore.fetchAnalytics('2026-11-20', '2026-12-05');
    releaseNew();
    await pNew;
    assert.deepEqual(calendarStore.analytics, freshAnalytics);

    releaseOld();
    await pOld;
    assert.deepEqual(calendarStore.analytics, freshAnalytics);
    assert.equal(calendarStore.analyticsStartDate, '2026-11-20');
    assert.equal(calendarStore.analyticsEndDate, '2026-12-05');

    // Session switch discards in-flight response
    let releaseCrossSession!: () => void;
    const crossGate = new Promise<void>((r) => {
      releaseCrossSession = r;
    });
    api.getCalendarAnalytics = (async () => {
      await crossGate;
      return { data: makeAnalytics({ span_days: 77 }) };
    }) as unknown as typeof api.getCalendarAnalytics;

    const pCross = calendarStore.fetchAnalytics('2026-12-01', '2026-12-05');
    authStore.setAuthData({
      token: 'tok-bob',
      email: 'bob@example.com',
      is_admin: false,
    });
    releaseCrossSession();
    await pCross;
    assert.equal(calendarStore.analytics, null);
    assert.equal(calendarStore.analyticsRequested, false);
    assert.equal(calendarStore.analyticsStartDate, '');
    assert.equal(calendarStore.analyticsEndDate, '');
  });

  it('refreshAllLinkedStats only calls overview/analytics when requested and resetState clears all new fields', async () => {
    const calendarStore = useCalendarStore();

    let summaryCalls = 0;
    let tagsCalls = 0;
    let heatmapCalls = 0;
    let overviewCalls = 0;
    const analyticsCalls: Array<{ start_date?: string; end_date?: string } | undefined> = [];

    api.getCalendarSummary = (async () => {
      summaryCalls++;
      return { data: { active_dates: [], reminder_dates: [] } };
    }) as unknown as typeof api.getCalendarSummary;
    api.getTags = (async () => {
      tagsCalls++;
      return { data: { tags: [] } };
    }) as unknown as typeof api.getTags;
    api.getHeatmap = (async () => {
      heatmapCalls++;
      return { data: { year: 2026, days: [], total_notes: 0, active_days: 0, current_streak: 0, longest_streak: 0 } };
    }) as unknown as typeof api.getHeatmap;
    api.getCalendarOverview = (async () => {
      overviewCalls++;
      return { data: makeOverview({ pending_total: overviewCalls }) };
    }) as unknown as typeof api.getCalendarOverview;
    api.getCalendarAnalytics = (async (params?: { start_date?: string; end_date?: string }) => {
      analyticsCalls.push(params);
      return { data: makeAnalytics() };
    }) as unknown as typeof api.getCalendarAnalytics;

    // 1. Neither overview nor analytics requested yet
    calendarStore.refreshAllLinkedStats();
    await new Promise((r) => setTimeout(r, 10));
    assert.equal(summaryCalls, 1);
    assert.equal(tagsCalls, 1);
    assert.equal(heatmapCalls, 1);
    assert.equal(overviewCalls, 0);
    assert.equal(analyticsCalls.length, 0);

    // 2. Activate overview only
    await calendarStore.fetchOverview();
    assert.equal(overviewCalls, 1);
    calendarStore.refreshAllLinkedStats();
    await new Promise((r) => setTimeout(r, 10));
    assert.equal(overviewCalls, 2);
    assert.equal(analyticsCalls.length, 0);

    // 3. Activate analytics with explicit date bounds -> refreshAllLinkedStats preserves date bounds
    await calendarStore.fetchAnalytics('2026-11-15', '2026-12-05');
    assert.equal(analyticsCalls.length, 1);
    calendarStore.refreshAllLinkedStats();
    await new Promise((r) => setTimeout(r, 10));
    assert.equal(overviewCalls, 3);
    assert.equal(analyticsCalls.length, 2);
    assert.deepEqual(analyticsCalls[1], { start_date: '2026-11-15', end_date: '2026-12-05' });

    // 4. resetState clears overview/analytics/errors/bounds/flags and prevents future linked refresh calls
    calendarStore.overviewError = 'err-o';
    calendarStore.analyticsError = 'err-a';
    const prevNonce = calendarStore.sessionNonce;
    calendarStore.resetState();

    assert.ok(calendarStore.sessionNonce > prevNonce);
    assert.equal(calendarStore.overview, null);
    assert.equal(calendarStore.overviewLoading, false);
    assert.equal(calendarStore.overviewError, '');
    assert.equal(calendarStore.overviewRequested, false);
    assert.equal(calendarStore.analytics, null);
    assert.equal(calendarStore.analyticsLoading, false);
    assert.equal(calendarStore.analyticsError, '');
    assert.equal(calendarStore.analyticsRequested, false);
    assert.equal(calendarStore.analyticsStartDate, '');
    assert.equal(calendarStore.analyticsEndDate, '');

    calendarStore.refreshAllLinkedStats();
    await new Promise((r) => setTimeout(r, 10));
    assert.equal(overviewCalls, 3);
    assert.equal(analyticsCalls.length, 2);
  });

  it('fetchEvents fetches range events and gracefully falls back to listNotes on 404', async () => {
    const authStore = useAuthStore();
    authStore.token = 'tok-events';
    authStore.email = 'events@test.local';
    const calendarStore = useCalendarStore();

    api.getCalendarEvents = (async () => ({
      data: {
        start_date: '2026-12-01',
        end_date: '2026-12-31',
        notes: [],
        todos: [
          {
            note_id: 'n1',
            rem_id: 'r1',
            title: '跨天冲刺',
            remind_at: '2026-12-04T09:00:00+08:00',
            start_at: '2026-12-04T09:00:00+08:00',
            end_at: '2026-12-06T18:00:00+08:00',
            start_date: '2026-12-04',
            end_date: '2026-12-06',
            is_multi_day: true,
            is_time_range: true,
            status: 'pending',
            is_overdue: false,
            tags: ['项目'],
            note_preview: '冲刺计划',
          },
        ],
      },
    })) as unknown as typeof api.getCalendarEvents;

    await calendarStore.fetchEvents('2026-12-01', '2026-12-31');
    assert.equal(calendarStore.eventsFallbackMode, false);
    assert.equal(calendarStore.events?.todos.length, 1);
    assert.equal(calendarStore.events?.todos[0].is_multi_day, true);

    // 404 fallback when running against older backend binary
    const err404 = Object.assign(new Error('Not Found'), {
      isAxiosError: true,
      response: { status: 404 },
    });
    api.getCalendarEvents = (async () => {
      throw err404;
    }) as unknown as typeof api.getCalendarEvents;
    api.listNotes = (async () => ({
      data: {
        total: 1,
        page: 1,
        limit: 100,
        items: [
          {
            id: 'n_fb',
            created_at: '2026-12-05T10:00:00+08:00',
            updated_at: '2026-12-05T10:00:00+08:00',
            raw_content: '回退测试笔记',
            polished_content: '回退测试笔记',
            processing_status: 'ready',
            tags: ['测试'],
            reminders: [
              {
                id: 'r_fb',
                title: '回退待办',
                remind_at: '2026-12-05T14:00:00+08:00',
                start_at: '2026-12-05T14:00:00+08:00',
                end_at: '2026-12-05T16:00:00+08:00',
                status: 'pending',
                notification_status: 'pending',
              },
            ],
          },
        ],
      },
    })) as unknown as typeof api.listNotes;

    await calendarStore.fetchEvents('2026-12-01', '2026-12-31');
    assert.equal(calendarStore.eventsFallbackMode, true);
    assert.equal(calendarStore.events?.notes.length, 1);
    assert.equal(calendarStore.events?.todos.length, 1);
    assert.equal(calendarStore.events?.todos[0].is_time_range, true);

    calendarStore.resetState();
    assert.equal(calendarStore.events, null);
    assert.equal(calendarStore.eventsRequested, false);
    assert.equal(calendarStore.eventsFallbackMode, false);

    api.getCalendarEvents = origGetCalendarEvents;
    api.listNotes = origListNotes;
  });
});
