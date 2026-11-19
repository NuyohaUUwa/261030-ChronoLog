import { defineStore } from 'pinia';
import api, {
  CalendarReminderDate,
  HeatmapSummary,
  InsightsSummary,
  isNetworkError,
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
  }),
  actions: {
    async fetchSummary(year?: number, month?: number) {
      if (year) this.year = year;
      if (month) this.month = month;
      this.loading = true;
      const email = useAuthStore().email;
      try {
        const res = await api.getCalendarSummary(this.year, this.month);
        this.activeDates = res.data.active_dates || [];
        this.reminderDates = res.data.reminder_dates || [];
        this.offlineMode = false;
        this.offlineCachedAt = '';
        updateOfflineCache(email, {
          calendarSummary: {
            year: this.year,
            month: this.month,
            activeDates: this.activeDates,
            reminderDates: this.reminderDates,
          },
        });
      } catch (err) {
        console.error('获取日历摘要失败:', err);
        if (isNetworkError(err)) {
          const cached = loadOfflineCache(email);
          if (
            cached?.calendarSummary &&
            cached.calendarSummary.year === this.year &&
            cached.calendarSummary.month === this.month
          ) {
            this.activeDates = cached.calendarSummary.activeDates || [];
            this.reminderDates = cached.calendarSummary.reminderDates || [];
            this.offlineMode = true;
            this.offlineCachedAt = cached.cachedAt;
          }
        }
      } finally {
        this.loading = false;
      }
    },
    async fetchTags() {
      const email = useAuthStore().email;
      try {
        const res = await api.getTags();
        this.tags = res.data.tags || [];
        updateOfflineCache(email, { tags: this.tags });
      } catch (err) {
        console.error('获取标签列表失败:', err);
        if (isNetworkError(err)) {
          const cached = loadOfflineCache(email);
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
      this.heatmapLoading = true;
      const email = useAuthStore().email;
      try {
        const res = await api.getHeatmap(this.heatmapYear);
        this.heatmap = res.data;
        updateOfflineCache(email, { heatmap: this.heatmap });
      } catch (err) {
        console.error('获取热力图统计失败:', err);
        if (isNetworkError(err)) {
          const cached = loadOfflineCache(email);
          if (cached?.heatmap && (cached.heatmap.year === this.heatmapYear || !this.heatmap)) {
            this.heatmap = cached.heatmap;
            this.offlineMode = true;
            this.offlineCachedAt = cached.cachedAt;
          }
        }
      } finally {
        this.heatmapLoading = false;
      }
    },
    async fetchInsights() {
      this.insightsLoading = true;
      const email = useAuthStore().email;
      try {
        const res = await api.getInsights();
        this.insights = res.data;
        updateOfflineCache(email, { insights: this.insights });
      } catch (err) {
        console.error('获取统计洞察失败:', err);
        if (isNetworkError(err)) {
          const cached = loadOfflineCache(email);
          if (cached?.insights) {
            this.insights = cached.insights;
            this.offlineMode = true;
            this.offlineCachedAt = cached.cachedAt;
          }
        }
      } finally {
        this.insightsLoading = false;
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
