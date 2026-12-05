import { defineStore } from 'pinia';
import api, { AuthUserPayload, NotifyChannelMode, resolveApiBaseUrl } from '../api/client';
import router from '../router';
import { useNotesStore } from './notes';
import { useCalendarStore } from './calendar';
import { useReviewsStore } from './reviews';
import { useUiStore } from './ui';

function readStorage(key: string): string | null {
  if (typeof localStorage === 'undefined') return null;
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function writeStorage(key: string, value: string): void {
  if (typeof localStorage === 'undefined') return;
  try {
    localStorage.setItem(key, value);
  } catch {
    // ignore storage errors
  }
}

function removeStorage(key: string): void {
  if (typeof localStorage === 'undefined') return;
  try {
    localStorage.removeItem(key);
  } catch {
    // ignore storage errors
  }
}

function parseStoredInt(key: string, fallback: number): number {
  const raw = readStorage(key);
  if (raw === null || raw === '') return fallback;
  const parsed = Number(raw);
  return Number.isFinite(parsed) ? parsed : fallback;
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: readStorage('token') || '',
    email: readStorage('user_email') || '',
    isAdmin: readStorage('is_admin') === 'true',
    aiMode: readStorage('ai_mode') || 'mock',
    notificationsMode: readStorage('notifications_mode') || 'mock',
    ntfyTopic: readStorage('ntfy_topic') || '',
    notifyChannel: readStorage('notify_channel') || 'bark',
    notifyChannelMode: (readStorage('notify_channel_mode') === 'custom'
      ? 'custom'
      : 'inherit') as NotifyChannelMode,
    defaultNotifyChannel: readStorage('default_notify_channel') || '',
    webhookUrl: readStorage('webhook_url') || '',
    notifyEmail: readStorage('notify_email') || '',
    timezone: readStorage('timezone') || 'Asia/Shanghai',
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
      writeStorage('user_email', data.email);
      writeStorage('is_admin', data.is_admin ? 'true' : 'false');

      if (data.ntfy_topic !== undefined) {
        this.ntfyTopic = data.ntfy_topic;
        writeStorage('ntfy_topic', data.ntfy_topic);
      }
      if (data.default_notify_channel !== undefined) {
        this.defaultNotifyChannel = data.default_notify_channel || '';
        writeStorage('default_notify_channel', this.defaultNotifyChannel);
      }
      if (data.notify_channel_mode === 'inherit' || data.notify_channel_mode === 'custom') {
        this.notifyChannelMode = data.notify_channel_mode;
        writeStorage('notify_channel_mode', this.notifyChannelMode);
      } else if (data.notify_channel !== undefined) {
        this.notifyChannelMode = data.notify_channel ? 'custom' : 'inherit';
        writeStorage('notify_channel_mode', this.notifyChannelMode);
      }
      if (data.notify_channel !== undefined) {
        this.notifyChannel = data.notify_channel || this.defaultNotifyChannel || 'bark';
        writeStorage('notify_channel', this.notifyChannel);
      }
      if (data.webhook_url !== undefined) {
        this.webhookUrl = data.webhook_url;
        writeStorage('webhook_url', data.webhook_url);
      }
      if (data.notify_email !== undefined) {
        this.notifyEmail = data.notify_email;
        writeStorage('notify_email', data.notify_email);
      }
      if (data.timezone !== undefined) {
        this.timezone = data.timezone || 'Asia/Shanghai';
        writeStorage('timezone', this.timezone);
      }
      if (typeof data.daily_ai_quota === 'number') {
        this.dailyAiQuota = data.daily_ai_quota;
        writeStorage('daily_ai_quota', String(data.daily_ai_quota));
      }
      if (typeof data.ai_calls_today === 'number') {
        this.aiCallsToday = data.ai_calls_today;
        writeStorage('ai_calls_today', String(data.ai_calls_today));
      }
      if (data.ai_mode) {
        this.aiMode = data.ai_mode;
        writeStorage('ai_mode', data.ai_mode);
      }
      if (data.notifications_mode) {
        this.notificationsMode = data.notifications_mode;
        writeStorage('notifications_mode', data.notifications_mode);
      }
    },
    setAuthData(data: AuthUserPayload & { token: string }) {
      const notesStore = useNotesStore();
      if (this.email && this.email.toLowerCase() !== data.email.toLowerCase()) {
        notesStore.resetState();
        useCalendarStore().resetState();
        useReviewsStore().resetState();
        useUiStore().resetState();
      } else {
        notesStore.abortAndBindSession();
      }
      this.token = data.token;
      writeStorage('token', data.token);
      this.syncUserFields(data);
      notesStore.loadOutbox();
    },
    applySettings(data: {
      ntfy_topic: string;
      notify_channel: string;
      notify_channel_mode?: NotifyChannelMode;
      default_notify_channel?: string;
      webhook_url: string;
      notify_email: string;
      timezone: string;
    }) {
      this.ntfyTopic = data.ntfy_topic;
      if (data.default_notify_channel !== undefined) {
        this.defaultNotifyChannel = data.default_notify_channel || '';
        writeStorage('default_notify_channel', this.defaultNotifyChannel);
      }
      if (data.notify_channel_mode === 'inherit' || data.notify_channel_mode === 'custom') {
        this.notifyChannelMode = data.notify_channel_mode;
      } else {
        this.notifyChannelMode =
          data.notify_channel && data.notify_channel !== 'inherit' ? 'custom' : 'inherit';
      }
      this.notifyChannel =
        (data.notify_channel && data.notify_channel !== 'inherit' ? data.notify_channel : '') ||
        this.defaultNotifyChannel ||
        'bark';
      this.webhookUrl = data.webhook_url || '';
      this.notifyEmail = data.notify_email || '';
      this.timezone = data.timezone || 'Asia/Shanghai';
      writeStorage('ntfy_topic', this.ntfyTopic);
      writeStorage('notify_channel', this.notifyChannel);
      writeStorage('notify_channel_mode', this.notifyChannelMode);
      writeStorage('webhook_url', this.webhookUrl);
      writeStorage('notify_email', this.notifyEmail);
      writeStorage('timezone', this.timezone);
    },
    async fetchMe() {
      if (!this.token) return;
      const expectedToken = this.token;
      const expectedEmail = this.email;
      const expectedServer = resolveApiBaseUrl();
      try {
        const res = await api.getMe();
        if (
          this.token !== expectedToken ||
          (expectedEmail && this.email.toLowerCase() !== expectedEmail.toLowerCase()) ||
          resolveApiBaseUrl() !== expectedServer
        ) {
          return;
        }
        this.syncUserFields(res.data);
      } catch (e) {
        console.error('获取个人信息失败', e);
      }
    },
    clearLocalAuth() {
      // 仅清理当前会话凭证与内存状态，保留按服务端+账号隔离的本地离线缓存与未发草稿箱
      this.token = '';
      this.email = '';
      this.isAdmin = false;
      this.aiMode = 'mock';
      this.notificationsMode = 'mock';
      this.ntfyTopic = '';
      this.notifyChannel = 'bark';
      this.notifyChannelMode = 'inherit';
      this.defaultNotifyChannel = '';
      this.webhookUrl = '';
      this.notifyEmail = '';
      this.timezone = 'Asia/Shanghai';
      this.dailyAiQuota = 50;
      this.aiCallsToday = 0;
      removeStorage('token');
      removeStorage('user_email');
      removeStorage('is_admin');
      removeStorage('ai_mode');
      removeStorage('notifications_mode');
      removeStorage('ntfy_topic');
      removeStorage('notify_channel');
      removeStorage('notify_channel_mode');
      removeStorage('default_notify_channel');
      removeStorage('webhook_url');
      removeStorage('notify_email');
      removeStorage('timezone');
      removeStorage('daily_ai_quota');
      removeStorage('ai_calls_today');
      useNotesStore().resetState();
      useCalendarStore().resetState();
      useReviewsStore().resetState();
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
