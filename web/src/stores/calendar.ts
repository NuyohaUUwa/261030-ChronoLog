import { defineStore } from 'pinia';
import api, {
  CalendarReminderDate,
  HeatmapSummary,
  InsightsSummary,
  TagCount,
} from '../api/client';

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
  }),
  actions: {
    async fetchSummary(year?: number, month?: number) {
      if (year) this.year = year;
      if (month) this.month = month;
      this.loading = true;
      try {
        const res = await api.getCalendarSummary(this.year, this.month);
        this.activeDates = res.data.active_dates || [];
        this.reminderDates = res.data.reminder_dates || [];
      } catch (err) {
        console.error('获取日历摘要失败:', err);
      } finally {
        this.loading = false;
      }
    },
    async fetchTags() {
      try {
        const res = await api.getTags();
        this.tags = res.data.tags || [];
      } catch (err) {
        console.error('获取标签列表失败:', err);
      }
    },
    async fetchHeatmap(year?: number) {
      if (typeof year === 'number' && year >= 1970) {
        this.heatmapYear = year;
      }
      this.heatmapLoading = true;
      try {
        const res = await api.getHeatmap(this.heatmapYear);
        this.heatmap = res.data;
      } catch (err) {
        console.error('获取热力图统计失败:', err);
      } finally {
        this.heatmapLoading = false;
      }
    },
    async fetchInsights() {
      this.insightsLoading = true;
      try {
        const res = await api.getInsights();
        this.insights = res.data;
      } catch (err) {
        console.error('获取统计洞察失败:', err);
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
    },
  },
});
