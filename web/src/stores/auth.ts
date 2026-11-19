import { defineStore } from 'pinia';
import api, { AuthUserPayload } from '../api/client';
import router from '../router';
import { useNotesStore } from './notes';
import { useCalendarStore } from './calendar';
import { useUiStore } from './ui';

function parseStoredInt(key: string, fallback: number): number {
  const raw = localStorage.getItem(key);
  if (raw === null || raw === '') return fallback;
  const parsed = Number(raw);
  return Number.isFinite(parsed) ? parsed : fallback;
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('token') || '',
    email: localStorage.getItem('user_email') || '',
    isAdmin: localStorage.getItem('is_admin') === 'true',
    aiMode: localStorage.getItem('ai_mode') || 'mock',
    notificationsMode: localStorage.getItem('notifications_mode') || 'mock',
    ntfyTopic: localStorage.getItem('ntfy_topic') || '',
    notifyChannel: localStorage.getItem('notify_channel') || 'bark',
    webhookUrl: localStorage.getItem('webhook_url') || '',
    notifyEmail: localStorage.getItem('notify_email') || '',
    timezone: localStorage.getItem('timezone') || 'Asia/Shanghai',
    dailyAiQuota: parseStoredInt('daily_ai_quota', 50),
    aiCallsToday: parseStoredInt('ai_calls_today', 0),
    loading: false,
  }),
  getters: {
    isAuthenticated: (state) => !!state.token,
  },
  actions: {
    async register(email: string, password: string, adminKey?: string) {
      this.loading = true;
      try {
        const res = await api.register(email, password, adminKey);
        this.setAuthData(res.data);
        return res.data;
      } finally {
        this.loading = false;
      }
    },
    async login(email: string, password: string) {
      this.loading = true;
      try {
        const res = await api.login(email, password);
        this.setAuthData(res.data);
        return res.data;
      } finally {
        this.loading = false;
      }
    },
    syncUserFields(data: AuthUserPayload) {
      this.email = data.email;
      this.isAdmin = data.is_admin;
      localStorage.setItem('user_email', data.email);
      localStorage.setItem('is_admin', data.is_admin ? 'true' : 'false');

      if (data.ntfy_topic !== undefined) {
        this.ntfyTopic = data.ntfy_topic;
        localStorage.setItem('ntfy_topic', data.ntfy_topic);
      }
      if (data.notify_channel !== undefined) {
        this.notifyChannel = data.notify_channel || 'bark';
        localStorage.setItem('notify_channel', this.notifyChannel);
      }
      if (data.webhook_url !== undefined) {
        this.webhookUrl = data.webhook_url;
        localStorage.setItem('webhook_url', data.webhook_url);
      }
      if (data.notify_email !== undefined) {
        this.notifyEmail = data.notify_email;
        localStorage.setItem('notify_email', data.notify_email);
      }
      if (data.timezone !== undefined) {
        this.timezone = data.timezone || 'Asia/Shanghai';
        localStorage.setItem('timezone', this.timezone);
      }
      if (typeof data.daily_ai_quota === 'number') {
        this.dailyAiQuota = data.daily_ai_quota;
        localStorage.setItem('daily_ai_quota', String(data.daily_ai_quota));
      }
      if (typeof data.ai_calls_today === 'number') {
        this.aiCallsToday = data.ai_calls_today;
        localStorage.setItem('ai_calls_today', String(data.ai_calls_today));
      }
      if (data.ai_mode) {
        this.aiMode = data.ai_mode;
        localStorage.setItem('ai_mode', data.ai_mode);
      }
      if (data.notifications_mode) {
        this.notificationsMode = data.notifications_mode;
        localStorage.setItem('notifications_mode', data.notifications_mode);
      }
    },
    setAuthData(data: AuthUserPayload & { token: string }) {
      if (this.email && this.email.toLowerCase() !== data.email.toLowerCase()) {
        useNotesStore().resetState();
        useCalendarStore().resetState();
        useUiStore().resetState();
      }
      this.token = data.token;
      localStorage.setItem('token', data.token);
      this.syncUserFields(data);
      useNotesStore().loadOutbox();
    },
    applySettings(data: {
      ntfy_topic: string;
      notify_channel: string;
      webhook_url: string;
      notify_email: string;
      timezone: string;
    }) {
      this.ntfyTopic = data.ntfy_topic;
      this.notifyChannel = data.notify_channel || 'bark';
      this.webhookUrl = data.webhook_url || '';
      this.notifyEmail = data.notify_email || '';
      this.timezone = data.timezone || 'Asia/Shanghai';
      localStorage.setItem('ntfy_topic', this.ntfyTopic);
      localStorage.setItem('notify_channel', this.notifyChannel);
      localStorage.setItem('webhook_url', this.webhookUrl);
      localStorage.setItem('notify_email', this.notifyEmail);
      localStorage.setItem('timezone', this.timezone);
    },
    async fetchMe() {
      if (!this.token) return;
      try {
        const res = await api.getMe();
        this.syncUserFields(res.data);
      } catch (e) {
        console.error('获取个人信息失败', e);
      }
    },
    clearLocalAuth() {
      // 仅清理当前会话凭证与内存状态，保留按账号隔离的本地离线缓存与未发草稿箱
      this.token = '';
      this.email = '';
      this.isAdmin = false;
      this.aiMode = 'mock';
      this.notificationsMode = 'mock';
      this.ntfyTopic = '';
      this.notifyChannel = 'bark';
      this.webhookUrl = '';
      this.notifyEmail = '';
      this.timezone = 'Asia/Shanghai';
      this.dailyAiQuota = 50;
      this.aiCallsToday = 0;
      localStorage.removeItem('token');
      localStorage.removeItem('user_email');
      localStorage.removeItem('is_admin');
      localStorage.removeItem('ai_mode');
      localStorage.removeItem('notifications_mode');
      localStorage.removeItem('ntfy_topic');
      localStorage.removeItem('notify_channel');
      localStorage.removeItem('webhook_url');
      localStorage.removeItem('notify_email');
      localStorage.removeItem('timezone');
      localStorage.removeItem('daily_ai_quota');
      localStorage.removeItem('ai_calls_today');
      useNotesStore().resetState();
      useCalendarStore().resetState();
      useUiStore().resetState();
    },
    logout() {
      this.clearLocalAuth();
      if (router.currentRoute.value.path !== '/login') {
        router.replace('/login');
      }
    },
  },
});
