import { defineStore } from 'pinia';
import api, {
  CalendarReminderDate,
  HeatmapSummary,
  InsightsSummary,
  isNetworkError,
  resolveApiBaseUrl,
  TagCount,
} from '../api/client';
import { useAuthStore } from './auth';
import { loadOfflineCache, updateOfflineCache } from '../utils/offlineCache';

export const useCalendarStore = defineStore('calendar', {
  state: () => ({
    year: new Date().getFullYear(),
    month: new Date().getMonth() + 1,
    heatmapYear: new Date().getFullYear(),
    activeDates: [] as string[],
    reminderDates: [] as CalendarReminderDate[],
    tags: [] as TagCount[],
    heatmap: null as HeatmapSummary | null,
    insights: null as InsightsSummary | null,
    loading: false,
    heatmapLoading: false,
    insightsLoading: false,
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
    async fetchInsights() {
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

      this.insightsLoading = true;
      try {
        const res = await api.getInsights();
        if (!isSameSession()) return;
        this.insights = res.data;
        updateOfflineCache(email, { insights: this.insights }, serverUrl);
      } catch (err) {
        if (!isSameSession()) return;
        console.error('获取统计洞察失败:', err);
        if (isNetworkError(err)) {
          const cached = loadOfflineCache(email, serverUrl);
          if (cached?.insights) {
            this.insights = cached.insights;
            this.offlineMode = true;
            this.offlineCachedAt = cached.cachedAt;
          }
        }
      } finally {
        if (isSameSession()) {
          this.insightsLoading = false;
        }
      }
    },
    refreshAllLinkedStats() {
      this.fetchSummary();
      this.fetchTags();
      this.fetchHeatmap();
      this.fetchInsights();
    },
    resetState() {
      const now = new Date();
      this.sessionNonce++;
      this.year = now.getFullYear();
      this.month = now.getMonth() + 1;
      this.heatmapYear = now.getFullYear();
      this.activeDates = [];
      this.reminderDates = [];
      this.tags = [];
      this.heatmap = null;
      this.insights = null;
      this.loading = false;
      this.heatmapLoading = false;
      this.insightsLoading = false;
      this.offlineMode = false;
      this.offlineCachedAt = '';
    },
  },
});
