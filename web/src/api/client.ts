import axios from 'axios';
import { Capacitor } from '@capacitor/core';
import router from '../router';

const NATIVE_DEBUG_DEFAULT_API_BASE_URL = 'http://127.0.0.1:18080/api/v1';
const NATIVE_SERVER_OVERRIDE_KEY = 'chronolog_api_base_url';
export const NETWORK_ERROR_MESSAGE = '无法连接到服务端，请检查本机服务与 USB 端口映射或网络连接';
export const REMOTE_NETWORK_ERROR_MESSAGE = '无法连接到服务端，请检查网络连接、服务端状态或 CORS 白名单配置';
const MISSING_RELEASE_API_BASE_URL_MESSAGE = '未配置服务端地址（VITE_API_BASE_URL），请重新构建应用';

let unauthorizedHandler: (() => void) | null = null;

export function registerUnauthorizedHandler(handler: () => void) {
  unauthorizedHandler = handler;
}

function normalizeBaseUrl(raw?: string): string {
  return (raw || '').trim().replace(/\/+$/, '');
}

export function formatApiBaseUrlInput(raw: string): string {
  const trimmed = normalizeBaseUrl(raw);
  if (!trimmed) return '';
  if (!/^https?:\/\//i.test(trimmed)) {
    throw new Error('服务端地址必须以 http:// 或 https:// 开头');
  }
  return trimmed.endsWith('/api/v1') ? trimmed : `${trimmed}/api/v1`;
}

export function getBuildDefaultApiBaseUrl(): string {
  const configured = normalizeBaseUrl(import.meta.env.VITE_API_BASE_URL);
  if (!Capacitor.isNativePlatform()) {
    return configured || '/api/v1';
  }
  if (configured) {
    return configured;
  }
  const isReleaseMode =
    import.meta.env.MODE === 'android-release' || import.meta.env.VITE_ANDROID_ENV === 'release';
  if (isReleaseMode) {
    return '';
  }
  return NATIVE_DEBUG_DEFAULT_API_BASE_URL;
}

export function resolveApiBaseUrl(): string {
  if (!Capacitor.isNativePlatform()) {
    return getBuildDefaultApiBaseUrl();
  }
  try {
    const override = normalizeBaseUrl(localStorage.getItem(NATIVE_SERVER_OVERRIDE_KEY) || '');
    if (override && /^https?:\/\//i.test(override)) {
      return override;
    }
  } catch {
    // ignore storage read error
  }
  return getBuildDefaultApiBaseUrl();
}

export function setNativeApiBaseUrl(raw: string): string {
  const formatted = formatApiBaseUrlInput(raw);
  if (!formatted) {
    localStorage.removeItem(NATIVE_SERVER_OVERRIDE_KEY);
  } else {
    localStorage.setItem(NATIVE_SERVER_OVERRIDE_KEY, formatted);
  }
  const resolved = resolveApiBaseUrl();
  apiClient.defaults.baseURL = resolved;
  return resolved;
}

export function isNativePlatform(): boolean {
  return Capacitor.isNativePlatform();
}

export const API_BASE_URL = resolveApiBaseUrl();

export function isNetworkError(err: unknown): boolean {
  if (!axios.isAxiosError(err)) return false;
  if (err.response) return false;
  return (
    err.code === 'ERR_NETWORK' ||
    err.code === 'ECONNABORTED' ||
    err.code === 'ETIMEDOUT' ||
    err.message === 'Network Error' ||
    !err.response
  );
}

export function getApiErrorMessage(err: unknown, fallback = '请求失败，请稍后重试'): string {
  if (isNetworkError(err)) {
    const currentBase = resolveApiBaseUrl();
    const isLocalTarget = /^http:\/\/(127\.0\.0\.1|localhost)(:|\/|$)/i.test(currentBase);
    return isLocalTarget || !Capacitor.isNativePlatform()
      ? NETWORK_ERROR_MESSAGE
      : REMOTE_NETWORK_ERROR_MESSAGE;
  }
  if (axios.isAxiosError(err)) {
    const serverMsg = (err.response?.data as { error?: { message?: string } } | undefined)?.error?.message;
    if (serverMsg) return serverMsg;
    if (err.message) return err.message;
  } else if (err instanceof Error && err.message) {
    return err.message;
  }
  return fallback;
}

export interface Reminder {
  id: string;
  title: string;
  remind_at: string;
  status: 'pending' | 'completed' | 'cancelled';
  notification_status: 'pending' | 'sent' | 'failed';
  reason?: string;
}

export interface Note {
  id: string;
  created_at: string;
  updated_at: string;
  raw_content: string;
  processing_status: 'processing' | 'ready' | 'failed';
  failure_reason?: string;
  tags: string[];
  reminders: Reminder[];
  polished_content: string;
}

export interface TagCount {
  tag: string;
  count: number;
}

export interface CalendarReminderDate {
  date: string;
  count: number;
  has_pending: boolean;
}

export interface CalendarSummary {
  active_dates: string[];
  reminder_dates: CalendarReminderDate[];
}

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
});

apiClient.interceptors.request.use((config) => {
  const currentBaseUrl = resolveApiBaseUrl();
  if (Capacitor.isNativePlatform() && !currentBaseUrl) {
    return Promise.reject(new Error(MISSING_RELEASE_API_BASE_URL_MESSAGE));
  }
  config.baseURL = currentBaseUrl;
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('user_email');
      localStorage.removeItem('is_admin');
      localStorage.removeItem('ai_mode');
      localStorage.removeItem('notifications_mode');
      unauthorizedHandler?.();
      const currentRoute = router.currentRoute.value;
      if (currentRoute.path !== '/login') {
        const redirectPath = currentRoute.fullPath || '/';
        router.replace({ path: '/login', query: { redirect: redirectPath } });
      }
    }
    return Promise.reject(error);
  }
);

export default {
  // 认证
  register(email: string, password: string, adminKey?: string) {
    return apiClient.post('/auth/register', { email, password, admin_key: adminKey || undefined });
  },
  login(email: string, password: string) {
    return apiClient.post('/auth/login', { email, password });
  },
  getMe() {
    return apiClient.get('/auth/me');
  },
  updateSettings(data: { ntfy_topic: string }) {
    return apiClient.put('/auth/settings', data);
  },

  // 笔记
  createNote(rawContent: string) {
    return apiClient.post<{ id: string; status: string }>('/notes', { raw_content: rawContent });
  },
  listNotes(params: { date?: string; tag?: string; keyword?: string; page?: number; limit?: number }) {
    return apiClient.get<{ items: Note[]; total: number; page: number; limit: number }>('/notes', { params });
  },
  getNote(id: string) {
    return apiClient.get<Note>(`/notes/${id}`);
  },
  updateNote(id: string, data: { polished_content?: string; tags?: string[]; reminders?: Reminder[]; updated_at: string }) {
    return apiClient.put<Note>(`/notes/${id}`, data);
  },
  deleteNote(id: string) {
    return apiClient.delete(`/notes/${id}`);
  },
  retryNote(id: string) {
    return apiClient.post<{ id: string; status: string }>(`/notes/${id}/retry`);
  },
  completeReminder(noteId: string, remId: string) {
    return apiClient.post<{ message: string; note_id: string; rem_id: string; updated_at: string; reminders: Reminder[] }>(`/notes/${noteId}/reminders/${remId}/complete`);
  },
  cancelReminder(noteId: string, remId: string) {
    return apiClient.post<{ message: string; note_id: string; rem_id: string; updated_at: string; reminders: Reminder[] }>(`/notes/${noteId}/reminders/${remId}/cancel`);
  },
  reopenReminder(noteId: string, remId: string) {
    return apiClient.post<{ message: string; note_id: string; rem_id: string; updated_at: string; reminders: Reminder[] }>(`/notes/${noteId}/reminders/${remId}/reopen`);
  },

  // 日历与标签
  getCalendarSummary(year?: number, month?: number) {
    return apiClient.get<CalendarSummary>('/calendar/summary', { params: { year, month } });
  },
  getTags() {
    return apiClient.get<{ tags: TagCount[] }>('/tags');
  },

  // 提示词（管理员）
  getPrompts() {
    return apiClient.get<{ yaml: string }>('/prompts');
  },
  updatePrompts(yamlContent: string) {
    return apiClient.put('/prompts', { yaml: yamlContent });
  },
  testPrompt(rawContent: string) {
    return apiClient.post('/prompts/test', { raw_content: rawContent });
  },

  // AI 基础配置与模型管理（管理员专属）
  getAIConfig() {
    return apiClient.get<{
      mode: string;
      base_url: string;
      model: string;
      timeout_seconds: number;
      has_api_key: boolean;
      api_key_masked: string;
    }>('/system/ai-config');
  },
  updateAIConfig(data: {
    mode: string;
    base_url: string;
    api_key?: string;
    model: string;
    timeout_seconds?: number;
  }) {
    return apiClient.put<{
      message: string;
      mode: string;
      base_url: string;
      model: string;
      timeout_seconds: number;
      has_api_key: boolean;
      api_key_masked: string;
    }>('/system/ai-config', data);
  },
  testAIConfig(data?: {
    mode?: string;
    base_url?: string;
    api_key?: string;
    model?: string;
  }) {
    return apiClient.post<{ status: string; latency_ms: number; reply: string }>('/system/ai-config/test', data || {});
  },
};
