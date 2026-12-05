import axios from 'axios';
import { defineStore } from 'pinia';
import api, {
  CalendarEventNote,
  CalendarEventsResponse,
  CalendarEventTodo,
  CalendarOverview,
  CalendarReminderDate,
  DateAnalyticsResponse,
  getApiErrorMessage,
  HeatmapSummary,
  isNetworkError,
  Note,
  resolveApiBaseUrl,
  TagCount,
} from '../api/client';
import { useAuthStore } from './auth';
import { loadOfflineCache, updateOfflineCache } from '../utils/offlineCache';
import { formatYmd } from '../utils/calendarLayout';
import { stripMarkdownToPlainText } from '../utils/markdown';

function buildFallbackEventsFromNotes(
  notes: Note[],
  startDate: string,
  endDate: string
): CalendarEventsResponse {
  const nowMs = Date.now();
  const outNotes: CalendarEventNote[] = [];
  const outTodos: CalendarEventTodo[] = [];

  for (const n of notes) {
    const unlockMs = n.unlock_at ? Date.parse(n.unlock_at) : NaN;
    const isLocked = !Number.isNaN(unlockMs) && unlockMs > nowMs;

    const ct = new Date(n.created_at);
    if (!Number.isNaN(ct.getTime())) {
      const ds = formatYmd(ct);
      if (ds >= startDate && ds <= endDate) {
        if (isLocked) {
          outNotes.push({
            id: n.id,
            date: ds,
            created_at: n.created_at,
            preview: '时光胶囊封存中，待解封后可见',
            tags: [],
            mood: '',
            is_locked_capsule: true,
            pending_todos: 0,
            completed_todos: 0,
          });
        } else {
          const rems = n.reminders || [];
          outNotes.push({
            id: n.id,
            date: ds,
            created_at: n.created_at,
            preview: stripMarkdownToPlainText(n.polished_content || n.raw_content || '').slice(0, 90),
            tags: n.tags || [],
            mood: n.mood || '',
            is_locked_capsule: false,
            pending_todos: rems.filter((r) => r.status === 'pending').length,
            completed_todos: rems.filter((r) => r.status === 'completed').length,
          });
        }
      }
    }

    if (isLocked) continue;

    const notePreview = stripMarkdownToPlainText(n.polished_content || n.raw_content || '').slice(0, 72);
    for (const r of n.reminders || []) {
      const startRaw = r.start_at || r.remind_at;
      const st = new Date(startRaw);
      if (Number.isNaN(st.getTime())) continue;
      let et = st;
      let isTimeRange = false;
      if (r.end_at) {
        const parsedEnd = new Date(r.end_at);
        if (!Number.isNaN(parsedEnd.getTime()) && parsedEnd.getTime() > st.getTime()) {
          et = parsedEnd;
          isTimeRange = true;
        }
      }
      const rStartDate = formatYmd(st);
      const rEndDate = formatYmd(et);
      if (rEndDate < startDate || rStartDate > endDate) continue;

      outTodos.push({
        note_id: n.id,
        rem_id: r.id,
        title: r.title,
        remind_at: r.remind_at || startRaw,
        start_at: startRaw,
        end_at: isTimeRange ? r.end_at : undefined,
        start_date: rStartDate,
        end_date: rEndDate,
        is_multi_day: rEndDate > rStartDate,
        is_time_range: isTimeRange,
        status: r.status || 'pending',
        is_overdue: (r.status || 'pending') === 'pending' && et.getTime() < nowMs,
        reason: r.reason,
        tags: n.tags || [],
        note_preview: notePreview,
      });
    }
  }

  outNotes.sort((a, b) => a.created_at.localeCompare(b.created_at));
  outTodos.sort((a, b) => {
    if (a.is_multi_day !== b.is_multi_day) return a.is_multi_day ? -1 : 1;
    return a.start_at.localeCompare(b.start_at);
  });

  return {
    start_date: startDate,
    end_date: endDate,
    notes: outNotes,
    todos: outTodos,
  };
}

export const useCalendarStore = defineStore('calendar', {
  state: () => ({
    year: new Date().getFullYear(),
    month: new Date().getMonth() + 1,
    heatmapYear: new Date().getFullYear(),
    activeDates: [] as string[],
    reminderDates: [] as CalendarReminderDate[],
    tags: [] as TagCount[],
    heatmap: null as HeatmapSummary | null,
    loading: false,
    heatmapLoading: false,
    overview: null as CalendarOverview | null,
    overviewLoading: false,
    overviewError: '',
    overviewRequested: false,
    overviewRequestId: 0,
    analytics: null as DateAnalyticsResponse | null,
    analyticsLoading: false,
    analyticsError: '',
    analyticsRequested: false,
    analyticsStartDate: '',
    analyticsEndDate: '',
    analyticsRequestId: 0,
    events: null as CalendarEventsResponse | null,
    eventsLoading: false,
    eventsError: '',
    eventsRequested: false,
    eventsStartDate: '',
    eventsEndDate: '',
    eventsRequestId: 0,
    eventsFallbackMode: false,
    offlineMode: false,
    offlineCachedAt: '',
    sessionNonce: 0,
  }),
  actions: {
    async fetchSummary(year?: number, month?: number) {
      if (year) this.year = year;
      if (month) this.month = month;
      const targetYear = this.year;
      const targetMonth = this.month;
      const sessionNonce = this.sessionNonce;
      const authStore = useAuthStore();
      const email = (authStore.email || '').trim();
      const token = authStore.token || '';
      const serverUrl = resolveApiBaseUrl();
      const isSameSession = () => {
        const cur = useAuthStore();
        return (
          this.sessionNonce === sessionNonce &&
          cur.token === token &&
          (cur.email || '').trim().toLowerCase() === email.toLowerCase() &&
          resolveApiBaseUrl() === serverUrl
        );
      };

      this.loading = true;
      try {
        const res = await api.getCalendarSummary(targetYear, targetMonth);
        if (!isSameSession()) return;
        this.activeDates = res.data.active_dates || [];
        this.reminderDates = res.data.reminder_dates || [];
        this.offlineMode = false;
        this.offlineCachedAt = '';
        updateOfflineCache(
          email,
          {
            calendarSummary: {
              year: targetYear,
              month: targetMonth,
              activeDates: this.activeDates,
              reminderDates: this.reminderDates,
            },
          },
          serverUrl
        );
      } catch (err) {
        if (!isSameSession()) return;
        console.error('获取日历摘要失败:', err);
        if (isNetworkError(err)) {
          const cached = loadOfflineCache(email, serverUrl);
          if (
            cached?.calendarSummary &&
            cached.calendarSummary.year === targetYear &&
            cached.calendarSummary.month === targetMonth
          ) {
            this.activeDates = cached.calendarSummary.activeDates || [];
            this.reminderDates = cached.calendarSummary.reminderDates || [];
            this.offlineMode = true;
            this.offlineCachedAt = cached.cachedAt;
          }
        }
      } finally {
        if (isSameSession()) {
          this.loading = false;
        }
      }
    },
    async fetchTags() {
      const sessionNonce = this.sessionNonce;
      const authStore = useAuthStore();
      const email = (authStore.email || '').trim();
      const token = authStore.token || '';
      const serverUrl = resolveApiBaseUrl();
      const isSameSession = () => {
        const cur = useAuthStore();
        return (
          this.sessionNonce === sessionNonce &&
          cur.token === token &&
          (cur.email || '').trim().toLowerCase() === email.toLowerCase() &&
          resolveApiBaseUrl() === serverUrl
        );
      };

      try {
        const res = await api.getTags();
        if (!isSameSession()) return;
        this.tags = res.data.tags || [];
        updateOfflineCache(email, { tags: this.tags }, serverUrl);
      } catch (err) {
        if (!isSameSession()) return;
        console.error('获取标签列表失败:', err);
        if (isNetworkError(err)) {
          const cached = loadOfflineCache(email, serverUrl);
          if (cached && Array.isArray(cached.tags)) {
            this.tags = cached.tags;
            this.offlineMode = true;
            this.offlineCachedAt = cached.cachedAt;
          }
        }
      }
    },
    async fetchHeatmap(year?: number) {
      if (typeof year === 'number' && year >= 1970) {
        this.heatmapYear = year;
      }
      const targetYear = this.heatmapYear;
      const sessionNonce = this.sessionNonce;
      const authStore = useAuthStore();
      const email = (authStore.email || '').trim();
      const token = authStore.token || '';
      const serverUrl = resolveApiBaseUrl();
      const isSameSession = () => {
        const cur = useAuthStore();
        return (
          this.sessionNonce === sessionNonce &&
          cur.token === token &&
          (cur.email || '').trim().toLowerCase() === email.toLowerCase() &&
          resolveApiBaseUrl() === serverUrl
        );
      };

      this.heatmapLoading = true;
      try {
        const res = await api.getHeatmap(targetYear);
        if (!isSameSession()) return;
        this.heatmap = res.data;
        updateOfflineCache(email, { heatmap: this.heatmap }, serverUrl);
      } catch (err) {
        if (!isSameSession()) return;
        console.error('获取热力图统计失败:', err);
        if (isNetworkError(err)) {
          const cached = loadOfflineCache(email, serverUrl);
          if (cached?.heatmap && (cached.heatmap.year === targetYear || !this.heatmap)) {
            this.heatmap = cached.heatmap;
            this.offlineMode = true;
            this.offlineCachedAt = cached.cachedAt;
          }
        }
      } finally {
        if (isSameSession()) {
          this.heatmapLoading = false;
        }
      }
    },
    async fetchOverview() {
      this.overviewRequested = true;
      const requestId = ++this.overviewRequestId;
      const sessionNonce = this.sessionNonce;
      const authStore = useAuthStore();
      const email = (authStore.email || '').trim();
      const token = authStore.token || '';
      const serverUrl = resolveApiBaseUrl();
      const isSameRequest = () => {
        const cur = useAuthStore();
        return (
          this.overviewRequestId === requestId &&
          this.sessionNonce === sessionNonce &&
          cur.token === token &&
          (cur.email || '').trim().toLowerCase() === email.toLowerCase() &&
          resolveApiBaseUrl() === serverUrl
        );
      };

      this.overviewLoading = true;
      this.overviewError = '';
      try {
        const res = await api.getCalendarOverview();
        if (!isSameRequest()) return;
        this.overview = res.data;
      } catch (err: unknown) {
        if (!isSameRequest()) return;
        console.error('获取首页总览失败:', err);
        this.overviewError = getApiErrorMessage(err, '加载近期记录与待办总览失败，请稍后重试');
      } finally {
        if (isSameRequest()) {
          this.overviewLoading = false;
        }
      }
    },
    async fetchAnalytics(startDate?: string, endDate?: string) {
      this.analyticsRequested = true;
      this.analyticsStartDate = startDate || '';
      this.analyticsEndDate = endDate || '';
      const requestId = ++this.analyticsRequestId;
      const sessionNonce = this.sessionNonce;
      const authStore = useAuthStore();
      const email = (authStore.email || '').trim();
      const token = authStore.token || '';
      const serverUrl = resolveApiBaseUrl();
      const isSameRequest = () => {
        const cur = useAuthStore();
        return (
          this.analyticsRequestId === requestId &&
          this.sessionNonce === sessionNonce &&
          cur.token === token &&
          (cur.email || '').trim().toLowerCase() === email.toLowerCase() &&
          resolveApiBaseUrl() === serverUrl
        );
      };

      this.analyticsLoading = true;
      this.analyticsError = '';
      try {
        const params: { start_date?: string; end_date?: string } = {};
        if (this.analyticsStartDate) params.start_date = this.analyticsStartDate;
        if (this.analyticsEndDate) params.end_date = this.analyticsEndDate;
        const res = await api.getCalendarAnalytics(
          Object.keys(params).length > 0 ? params : undefined
        );
        if (!isSameRequest()) return;
        this.analytics = res.data;
      } catch (err: unknown) {
        if (!isSameRequest()) return;
        console.error('获取日期统计分析失败:', err);
        this.analyticsError = getApiErrorMessage(err, '加载日期统计分析失败，请稍后重试');
      } finally {
        if (isSameRequest()) {
          this.analyticsLoading = false;
        }
      }
    },
    async fetchEvents(startDate: string, endDate: string) {
      this.eventsRequested = true;
      this.eventsStartDate = startDate;
      this.eventsEndDate = endDate;
      const requestId = ++this.eventsRequestId;
      const sessionNonce = this.sessionNonce;
      const authStore = useAuthStore();
      const email = (authStore.email || '').trim();
      const token = authStore.token || '';
      const serverUrl = resolveApiBaseUrl();
      const isSameRequest = () => {
        const cur = useAuthStore();
        return (
          this.eventsRequestId === requestId &&
          this.sessionNonce === sessionNonce &&
          cur.token === token &&
          (cur.email || '').trim().toLowerCase() === email.toLowerCase() &&
          resolveApiBaseUrl() === serverUrl
        );
      };

      this.eventsLoading = true;
      this.eventsError = '';
      try {
        const res = await api.getCalendarEvents({ start_date: startDate, end_date: endDate });
        if (!isSameRequest()) return;
        this.events = res.data;
        this.eventsFallbackMode = false;
      } catch (err: unknown) {
        if (!isSameRequest()) return;
        const status = axios.isAxiosError(err) ? err.response?.status : undefined;
        if (status === 404 && typeof api.listNotes === 'function') {
          try {
            const collected: Note[] = [];
            let page = 1;
            let total = 0;
            const maxPages = 5;
            do {
              const listRes = await api.listNotes({ page, limit: 100 });
              if (!isSameRequest()) return;
              const items = listRes.data?.items || [];
              total = listRes.data?.total || items.length;
              collected.push(...items);
              page++;
              if (items.length < 100) break;
            } while (collected.length < total && page <= maxPages);
            if (!isSameRequest()) return;
            this.events = buildFallbackEventsFromNotes(collected, startDate, endDate);
            this.eventsFallbackMode = true;
            this.eventsError = '';
            return;
          } catch (fallbackErr: unknown) {
            if (!isSameRequest()) return;
            this.eventsError = getApiErrorMessage(fallbackErr, '加载大日历事件失败，请稍后重试');
            return;
          }
        }
        console.error('获取大日历事件失败:', err);
        this.eventsError = getApiErrorMessage(err, '加载大日历事件失败，请稍后重试');
      } finally {
        if (isSameRequest()) {
          this.eventsLoading = false;
        }
      }
    },
    refreshAllLinkedStats() {
      this.fetchSummary();
      this.fetchTags();
      this.fetchHeatmap();
      if (this.overviewRequested && typeof api.getCalendarOverview === 'function') {
        void this.fetchOverview();
      }
      if (this.analyticsRequested && typeof api.getCalendarAnalytics === 'function') {
        void this.fetchAnalytics(
          this.analyticsStartDate || undefined,
          this.analyticsEndDate || undefined
        );
      }
      if (
        this.eventsRequested &&
        this.eventsStartDate &&
        this.eventsEndDate &&
        typeof api.getCalendarEvents === 'function'
      ) {
        void this.fetchEvents(this.eventsStartDate, this.eventsEndDate);
      }
    },
    resetState() {
      const now = new Date();
      this.sessionNonce++;
      this.overviewRequestId++;
      this.analyticsRequestId++;
      this.eventsRequestId++;
      this.year = now.getFullYear();
      this.month = now.getMonth() + 1;
      this.heatmapYear = now.getFullYear();
      this.activeDates = [];
      this.reminderDates = [];
      this.tags = [];
      this.heatmap = null;
      this.loading = false;
      this.heatmapLoading = false;
      this.overview = null;
      this.overviewLoading = false;
      this.overviewError = '';
      this.overviewRequested = false;
      this.analytics = null;
      this.analyticsLoading = false;
      this.analyticsError = '';
      this.analyticsRequested = false;
      this.analyticsStartDate = '';
      this.analyticsEndDate = '';
      this.events = null;
      this.eventsLoading = false;
      this.eventsError = '';
      this.eventsRequested = false;
      this.eventsStartDate = '';
      this.eventsEndDate = '';
      this.eventsFallbackMode = false;
      this.offlineMode = false;
      this.offlineCachedAt = '';
    },
  },
});
