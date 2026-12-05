import axios, { AxiosRequestConfig } from 'axios';
import { Capacitor } from '@capacitor/core';
import { getActivePinia } from 'pinia';
import router from '../router';
import { registerDefaultServerUrlResolver } from '../utils/offlineCache';

const NATIVE_DEBUG_DEFAULT_API_BASE_URL = 'http://127.0.0.1:18080/api/v1';
const NATIVE_SERVER_OVERRIDE_KEY = 'chronolog_api_base_url';
export const NETWORK_ERROR_MESSAGE = '无法连接到服务端，请检查本机服务与 USB 端口映射或网络连接';
export const REMOTE_NETWORK_ERROR_MESSAGE = '无法连接到服务端，请检查网络连接、服务端状态或 CORS 白名单配置';
const MISSING_RELEASE_API_BASE_URL_MESSAGE = '未配置服务端地址（VITE_API_BASE_URL），请重新构建应用';

let unauthorizedHandler: (() => void) | null = null;
let serverChangeHandler: ((nextBaseUrl: string, prevBaseUrl: string) => void) | null = null;

export function registerUnauthorizedHandler(handler: () => void) {
  unauthorizedHandler = handler;
}

export function registerServerChangeHandler(
  handler: (nextBaseUrl: string, prevBaseUrl: string) => void
) {
  serverChangeHandler = handler;
}

function getRuntimeEnv(): Record<string, string | undefined> {
  return (import.meta as { env?: Record<string, string | undefined> }).env || {};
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
  const env = getRuntimeEnv();
  const configured = normalizeBaseUrl(env.VITE_API_BASE_URL);
  if (!Capacitor.isNativePlatform()) {
    return configured || '/api/v1';
  }
  if (configured) {
    return configured;
  }
  const isReleaseMode = env.MODE === 'android-release' || env.VITE_ANDROID_ENV === 'release';
  if (isReleaseMode) {
    return '';
  }
  return NATIVE_DEBUG_DEFAULT_API_BASE_URL;
}

export function resolveApiBaseUrl(): string {
  if (!Capacitor.isNativePlatform()) {
    return getBuildDefaultApiBaseUrl();
  }
  if (typeof localStorage !== 'undefined') {
    try {
      const override = normalizeBaseUrl(localStorage.getItem(NATIVE_SERVER_OVERRIDE_KEY) || '');
      if (override && /^https?:\/\//i.test(override)) {
        return override;
      }
    } catch {
      // ignore storage read error
    }
  }
  return getBuildDefaultApiBaseUrl();
}

registerDefaultServerUrlResolver(resolveApiBaseUrl);

function resetClientStoresOnServerChange(nextBaseUrl: string, prevBaseUrl: string) {
  if (serverChangeHandler) {
    serverChangeHandler(nextBaseUrl, prevBaseUrl);
    return;
  }
  const active = getActivePinia() as
    | { _s?: Map<string, { resetState?: () => void }> }
    | undefined;
  if (active?._s) {
    for (const storeId of ['notes', 'calendar', 'reviews', 'ui']) {
      active._s.get(storeId)?.resetState?.();
    }
  }
}

export function setNativeApiBaseUrl(raw: string): string {
  const prevResolved = resolveApiBaseUrl();
  let prevOverride = '';
  if (typeof localStorage !== 'undefined') {
    try {
      prevOverride = normalizeBaseUrl(localStorage.getItem(NATIVE_SERVER_OVERRIDE_KEY) || '');
    } catch {
      // ignore storage read error
    }
  }
  const formatted = formatApiBaseUrlInput(raw);
  if (typeof localStorage !== 'undefined') {
    if (!formatted) {
      localStorage.removeItem(NATIVE_SERVER_OVERRIDE_KEY);
    } else {
      localStorage.setItem(NATIVE_SERVER_OVERRIDE_KEY, formatted);
    }
  }
  const resolved = resolveApiBaseUrl();
  apiClient.defaults.baseURL = resolved;
  if (prevResolved !== resolved || prevOverride !== formatted) {
    resetClientStoresOnServerChange(resolved, prevResolved);
  }
  return resolved;
}

export function isNativePlatform(): boolean {
  return Capacitor.isNativePlatform();
}

export function getAndroidBuildEnv(): 'release' | 'debug' | 'web' {
  if (!Capacitor.isNativePlatform()) {
    return 'web';
  }
  const env = getRuntimeEnv();
  const isReleaseMode = env.MODE === 'android-release' || env.VITE_ANDROID_ENV === 'release';
  return isReleaseMode ? 'release' : 'debug';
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
  start_at?: string;
  end_at?: string;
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
  unlock_at?: string;
  mood?: string;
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

export interface HeatmapDay {
  date: string;
  notes_count: number;
  reminders_count: number;
  completed_count: number;
  level: number;
}

export interface HeatmapSummary {
  year: number;
  days: HeatmapDay[];
  total_notes: number;
  active_days: number;
  current_streak: number;
  longest_streak: number;
}

export interface OverviewNoteItem {
  id: string;
  date: string;
  created_at: string;
  preview: string;
  tags: string[];
  mood?: string;
  is_locked_capsule: boolean;
  completed_reminders_count: number;
  pending_reminders_count: number;
}

export interface OverviewReminderItem {
  note_id: string;
  rem_id: string;
  title: string;
  remind_at: string;
  start_at?: string;
  end_at?: string;
  date: string;
  is_overdue: boolean;
  tags: string[];
  note_preview: string;
}

export interface CalendarEventNote {
  id: string;
  date: string;
  created_at: string;
  preview: string;
  tags: string[];
  mood?: string;
  is_locked_capsule: boolean;
  pending_todos: number;
  completed_todos: number;
}

export interface CalendarEventTodo {
  note_id: string;
  rem_id: string;
  title: string;
  remind_at: string;
  start_at: string;
  end_at?: string;
  start_date: string;
  end_date: string;
  is_multi_day: boolean;
  is_time_range: boolean;
  status: 'pending' | 'completed' | 'cancelled';
  is_overdue: boolean;
  reason?: string;
  tags: string[];
  note_preview: string;
}

export interface CalendarEventsResponse {
  start_date: string;
  end_date: string;
  notes: CalendarEventNote[];
  todos: CalendarEventTodo[];
}

export interface CalendarOverview {
  today: string;
  recent_days: number;
  past_stats: {
    notes_last_7d: number;
    active_days_last_7d: number;
    completed_todos_last_7d: number;
  };
  recent_notes: OverviewNoteItem[];
  upcoming_reminders: OverviewReminderItem[];
  pending_total: number;
  overdue_count: number;
}

export interface DailyAnalyticsPoint {
  date: string;
  weekday: number;
  notes_count: number;
  words_count: number;
  reminders_total: number;
  reminders_completed: number;
  reminders_pending: number;
  reminders_cancelled: number;
  moods: Record<string, number>;
  top_tags: TagCount[];
  peak_hour: number;
}

export interface WeekdayAnalyticsItem {
  weekday: number;
  label: string;
  notes_count: number;
  words_count: number;
  reminders_completed: number;
}

export interface MoodAnalyticsItem {
  mood: string;
  count: number;
}

export interface AnalyticsSummary {
  total_notes: number;
  active_days: number;
  activity_rate: number;
  avg_notes_per_active_day: number;
  total_words: number;
  avg_words_per_note: number;
  reminders_total: number;
  reminders_completed: number;
  reminders_pending: number;
  reminders_cancelled: number;
  completion_rate: number;
  capsule_count: number;
  peak_hour: number;
}

export interface DateAnalyticsResponse {
  start_date: string;
  end_date: string;
  span_days: number;
  summary: AnalyticsSummary;
  daily_series: DailyAnalyticsPoint[];
  weekday_distribution: WeekdayAnalyticsItem[];
  mood_distribution: MoodAnalyticsItem[];
  tag_distribution: TagCount[];
}

export type ReviewTemplateId = 'weekly_report' | 'daily_summary' | 'personal_review';

export interface ReviewItem {
  id: string;
  title: string;
  template: ReviewTemplateId;
  start_date: string;
  end_date: string;
  tag?: string;
  custom_prompt?: string;
  note_count: number;
  todo_completed_count: number;
  todo_pending_count: number;
  created_at: string;
  updated_at: string;
  content: string;
}

export interface GenerateReviewPayload {
  template: ReviewTemplateId;
  start_date: string;
  end_date: string;
  tag?: string;
  custom_prompt?: string;
}

export interface UpdateReviewPayload {
  title?: string;
  content?: string;
}

export interface RegenerateReviewPayload {
  template?: ReviewTemplateId;
  custom_prompt?: string;
}

export type NotifyChannelMode = 'inherit' | 'custom';

export interface AuthUserPayload {
  token?: string;
  email: string;
  is_admin: boolean;
  ntfy_topic?: string;
  notify_channel?: string;
  notify_channel_mode?: NotifyChannelMode;
  default_notify_channel?: string;
  webhook_url?: string;
  notify_email?: string;
  timezone?: string;
  daily_ai_quota?: number;
  ai_calls_today?: number;
  ai_mode?: string;
  notifications_mode?: string;
  created_at?: string;
}

export interface SystemUserSummary {
  email: string;
  is_admin: boolean;
  notify_channel: string;
  notify_channel_mode?: NotifyChannelMode;
  default_notify_channel?: string;
  daily_ai_quota: number;
  ai_calls_today: number;
  is_disabled: boolean;
  notes_count: number;
  created_at: string;
}

export interface CreateNoteOptions {
  unlock_at?: string;
  mood?: string;
  client_request_id?: string;
  tags?: string[];
  reminders?: Array<{
    id?: string;
    title: string;
    remind_at?: string;
    start_at?: string;
    end_at?: string;
    status?: Reminder['status'];
    reason?: string;
  }>;
}

export interface ApiRequestOverride {
  baseURL?: string;
  headers?: Record<string, string>;
}

interface PinnedAxiosRequestConfig extends AxiosRequestConfig {
  _explicitBaseURL?: boolean;
  _explicitAuthorization?: boolean;
}

export interface UpdateNotePayload {
  polished_content?: string;
  tags?: string[];
  reminders?: Reminder[];
  unlock_at?: string;
  mood?: string;
  updated_at: string;
}

export const apiClient = axios.create({
  baseURL: API_BASE_URL,
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
});

function readAuthHeader(headers: unknown): string {
  if (!headers || typeof headers !== 'object') return '';
  const maybeHeaders = headers as {
    get?: (name: string) => unknown;
    Authorization?: unknown;
    authorization?: unknown;
  };
  if (typeof maybeHeaders.get === 'function') {
    const val = maybeHeaders.get('Authorization') ?? maybeHeaders.get('authorization');
    if (typeof val === 'string') return val;
  }
  if (typeof maybeHeaders.Authorization === 'string') return maybeHeaders.Authorization;
  if (typeof maybeHeaders.authorization === 'string') return maybeHeaders.authorization;
  return '';
}

apiClient.interceptors.request.use((config) => {
  const pinned = config as PinnedAxiosRequestConfig;
  if (!pinned._explicitBaseURL) {
    const currentBaseUrl = resolveApiBaseUrl();
    if (Capacitor.isNativePlatform() && !currentBaseUrl) {
      return Promise.reject(new Error(MISSING_RELEASE_API_BASE_URL_MESSAGE));
    }
    config.baseURL = currentBaseUrl;
  } else if (Capacitor.isNativePlatform() && !config.baseURL) {
    return Promise.reject(new Error(MISSING_RELEASE_API_BASE_URL_MESSAGE));
  }

  if (!pinned._explicitAuthorization) {
    const token = typeof localStorage !== 'undefined' ? localStorage.getItem('token') : null;
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
  }
  return config;
});

apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      const reqConfig = error.config as PinnedAxiosRequestConfig | undefined;
      const sentAuth = readAuthHeader(reqConfig?.headers);
      const currentToken = typeof localStorage !== 'undefined' ? localStorage.getItem('token') || '' : '';
      const sentBaseUrl = typeof reqConfig?.baseURL === 'string' ? reqConfig.baseURL : '';
      const currentBaseUrl = resolveApiBaseUrl();
      const isStalePinnedRequest =
        Boolean(reqConfig?._explicitAuthorization || reqConfig?._explicitBaseURL) &&
        ((currentToken && sentAuth && sentAuth !== `Bearer ${currentToken}`) ||
          (currentBaseUrl && sentBaseUrl && sentBaseUrl !== currentBaseUrl));

      if (!isStalePinnedRequest) {
        if (typeof localStorage !== 'undefined') {
          localStorage.removeItem('token');
          localStorage.removeItem('user_email');
          localStorage.removeItem('is_admin');
          localStorage.removeItem('ai_mode');
          localStorage.removeItem('notifications_mode');
          localStorage.removeItem('notify_channel');
          localStorage.removeItem('notify_channel_mode');
          localStorage.removeItem('default_notify_channel');
          localStorage.removeItem('webhook_url');
          localStorage.removeItem('notify_email');
          localStorage.removeItem('timezone');
          localStorage.removeItem('daily_ai_quota');
          localStorage.removeItem('ai_calls_today');
        }
        unauthorizedHandler?.();
        const currentRoute = router.currentRoute.value;
        if (currentRoute.path !== '/login') {
          const redirectPath = currentRoute.fullPath || '/';
          router.replace({ path: '/login', query: { redirect: redirectPath } });
        }
      }
    }
    return Promise.reject(error);
  }
);

export default {
  // 认证
  register(email: string, password: string, adminKey?: string) {
    return apiClient.post<AuthUserPayload & { token: string }>('/auth/register', {
      email,
      password,
      admin_key: adminKey || undefined,
    });
  },
  login(email: string, password: string) {
    return apiClient.post<AuthUserPayload & { token: string }>('/auth/login', { email, password });
  },
  getMe() {
    return apiClient.get<AuthUserPayload>('/auth/me');
  },
  updateSettings(data: {
    ntfy_topic?: string;
    notify_channel?: string;
    webhook_url?: string;
    notify_email?: string;
    timezone?: string;
  }) {
    return apiClient.put<{
      message: string;
      ntfy_topic: string;
      notify_channel: string;
      notify_channel_mode?: NotifyChannelMode;
      default_notify_channel?: string;
      webhook_url: string;
      notify_email: string;
      timezone: string;
    }>('/auth/settings', data);
  },
  testNotify(data?: {
    notify_channel?: string;
    ntfy_topic?: string;
    webhook_url?: string;
    notify_email?: string;
  }) {
    return apiClient.post<{
      status: string;
      mode: string;
      channel: string;
      message: string;
    }>('/auth/settings/test-notify', data || {});
  },

  // 笔记
  createNote(rawContent: string, options?: CreateNoteOptions, requestConfig?: ApiRequestOverride) {
    const config: PinnedAxiosRequestConfig | undefined = requestConfig
      ? {
          ...requestConfig,
          _explicitBaseURL: typeof requestConfig.baseURL === 'string',
          _explicitAuthorization: Boolean(requestConfig.headers?.Authorization),
        }
      : undefined;
    return apiClient.post<{ id: string; status: string; deduplicated?: boolean }>(
      '/notes',
      {
        raw_content: rawContent,
        ...(options?.unlock_at ? { unlock_at: options.unlock_at } : {}),
        ...(options?.mood ? { mood: options.mood } : {}),
        ...(options?.client_request_id ? { client_request_id: options.client_request_id } : {}),
        ...(options?.tags && options.tags.length > 0 ? { tags: options.tags } : {}),
        ...(options?.reminders && options.reminders.length > 0 ? { reminders: options.reminders } : {}),
      },
      config
    );
  },
  listNotes(params: { date?: string; tag?: string; keyword?: string; page?: number; limit?: number }) {
    return apiClient.get<{ items: Note[]; total: number; page: number; limit: number }>('/notes', { params });
  },
  getNote(id: string) {
    return apiClient.get<Note>(`/notes/${id}`);
  },
  updateNote(id: string, data: UpdateNotePayload) {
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

  // 日历、热力图与标签
  getCalendarSummary(year?: number, month?: number) {
    return apiClient.get<CalendarSummary>('/calendar/summary', { params: { year, month } });
  },
  getHeatmap(year?: number) {
    return apiClient.get<HeatmapSummary>('/calendar/heatmap', {
      params: year ? { year } : undefined,
    });
  },
  getCalendarOverview() {
    return apiClient.get<CalendarOverview>('/calendar/overview');
  },
  getCalendarAnalytics(params?: { start_date?: string; end_date?: string }) {
    return apiClient.get<DateAnalyticsResponse>('/calendar/analytics', { params });
  },
  getCalendarEvents(params: { start_date: string; end_date: string }) {
    return apiClient.get<CalendarEventsResponse>('/calendar/events', { params });
  },
  getTags() {
    return apiClient.get<{ tags: TagCount[] }>('/tags');
  },

  // AI 复盘与工作周报
  listReviews() {
    return apiClient.get<{ reviews: ReviewItem[]; total: number }>('/reviews');
  },
  getReview(id: string) {
    return apiClient.get<ReviewItem>(`/reviews/${id}`);
  },
  generateReview(data: GenerateReviewPayload) {
    return apiClient.post<ReviewItem>('/reviews/generate', data, { timeout: 90000 });
  },
  updateReview(id: string, data: UpdateReviewPayload) {
    return apiClient.put<ReviewItem>(`/reviews/${id}`, data);
  },
  deleteReview(id: string) {
    return apiClient.delete<{ status: string; id: string }>(`/reviews/${id}`);
  },
  regenerateReview(id: string, data?: RegenerateReviewPayload) {
    return apiClient.post<ReviewItem>(`/reviews/${id}/regenerate`, data || {}, { timeout: 90000 });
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

  // 用户账号与 AI 配额管理（管理员专属）
  getSystemUsers() {
    return apiClient.get<{ users: SystemUserSummary[]; total: number }>('/system/users');
  },
  updateUserQuota(data: { email: string; daily_ai_quota?: number; is_disabled?: boolean }) {
    return apiClient.put<{
      message: string;
      email: string;
      daily_ai_quota: number;
      ai_calls_today: number;
      is_disabled: boolean;
    }>('/system/users/quota', data);
  },

  // 系统维护与健康检查
  rebuildIndex(email?: string) {
    return apiClient.post<{
      status: string;
      users_rebuilt: number;
      notes_rebuilt: number;
      message?: string;
    }>('/system/rebuild-index', email ? { email } : {});
  },
  checkHealth() {
    return apiClient.get<{
      status: string;
      version?: string;
      time: string;
      ai_mode: string;
      notifications_mode: string;
    }>('/health');
  },
};
