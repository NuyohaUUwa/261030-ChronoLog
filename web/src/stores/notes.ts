import axios from 'axios';
import { defineStore } from 'pinia';
import api, {
  CreateNoteOptions,
  getApiErrorMessage,
  isNetworkError,
  Note,
  Reminder,
  resolveApiBaseUrl,
  UpdateNotePayload,
} from '../api/client';
import { useCalendarStore } from './calendar';
import { useAuthStore } from './auth';
import {
  enqueueOutboxDraft,
  loadOfflineCache,
  loadOutboxDrafts,
  OutboxDraft,
  patchNoteInOfflineCache,
  removeNoteFromOfflineCache,
  removeOutboxDraftById,
  updateOfflineCache,
} from '../utils/offlineCache';

interface SessionSnapshot {
  sessionNonce: number;
  ownerEmail: string;
  ownerToken: string;
  ownerServer: string;
}

function captureSession(sessionNonce: number): SessionSnapshot {
  const authStore = useAuthStore();
  return {
    sessionNonce,
    ownerEmail: (authStore.email || '').trim(),
    ownerToken: authStore.token || '',
    ownerServer: resolveApiBaseUrl(),
  };
}

function isSessionMatch(currentNonce: number, ctx: SessionSnapshot): boolean {
  const authStore = useAuthStore();
  return (
    currentNonce === ctx.sessionNonce &&
    authStore.token === ctx.ownerToken &&
    (authStore.email || '').trim().toLowerCase() === ctx.ownerEmail.toLowerCase() &&
    resolveApiBaseUrl() === ctx.ownerServer
  );
}

function clearPollingTimers(pollingMap: Record<string, number>): void {
  for (const noteId of Object.keys(pollingMap)) {
    clearInterval(pollingMap[noteId]);
    delete pollingMap[noteId];
  }
}

export function formatNotesErrorMessage(err: unknown, fallback = '操作失败，请稍后重试'): string {
  if (axios.isAxiosError(err) && !err.response) {
    if (err.code === 'ECONNABORTED' || err.code === 'ETIMEDOUT' || /timeout/i.test(err.message || '')) {
      return '请求响应超时，请确认网络畅通后点击重试';
    }
    if (isNetworkError(err)) {
      return getApiErrorMessage(err, fallback);
    }
  }
  if (axios.isAxiosError(err) && err.response) {
    const status = err.response.status;
    const serverMsg = (err.response.data as { error?: { message?: string } } | undefined)?.error?.message?.trim();
    if (status === 401) {
      return serverMsg ? `${serverMsg}，请重新登录后再试` : '登录状态已过期，请重新登录后再试';
    }
    if (status === 403) {
      return serverMsg
        ? `${serverMsg}（当前账号暂无此操作权限，请确认账号状态）`
        : '当前账号暂无此操作权限，请确认登录状态或联系管理员';
    }
    if (status === 404) {
      return serverMsg
        ? `${serverMsg}（目标内容可能已被删除，请刷新列表确认）`
        : '未找到目标内容，可能已被删除，请刷新列表后确认';
    }
    if (status === 409) {
      return serverMsg
        ? `${serverMsg}（内容已被更新，请刷新最新状态后再试）`
        : '内容版本发生冲突，请刷新最新内容后再试';
    }
    if (status === 429) {
      return serverMsg
        ? `${serverMsg}（操作过于频繁，请稍候片刻再试）`
        : '请求过于频繁，请稍候片刻后再试';
    }
    if (status >= 500) {
      return serverMsg
        ? `${serverMsg}（服务端暂时异常，请稍后点击重试）`
        : '服务端暂时异常，请稍后点击重试';
    }
    if (serverMsg) {
      return serverMsg;
    }
    return fallback;
  }
  if (err instanceof Error && err.message) {
    return err.message;
  }
  return getApiErrorMessage(err, fallback);
}

export const useNotesStore = defineStore('notes', {
  state: () => ({
    notes: [] as Note[],
    total: 0,
    page: 1,
    limit: 20,
    selectedDate: '',
    selectedTag: '',
    searchKeyword: '',
    loading: false,
    errorMessage: '',
    lastFailedMore: false,
    requestId: 0,
    sessionNonce: 0,
    syncBatchId: 0,
    selectedNote: null as Note | null,
    pollingMap: {} as Record<string, number>,
    offlineMode: false,
    offlineCachedAt: '',
    outboxDrafts: [] as OutboxDraft[],
    syncingOutbox: false,
    outboxSyncError: '',
    outboxSyncNotice: '',
  }),
  getters: {
    hasMore(state): boolean {
      return state.notes.length < state.total;
    },
  },
  actions: {
    abortAndBindSession(): number {
      clearPollingTimers(this.pollingMap);
      this.requestId++;
      this.syncBatchId++;
      this.syncingOutbox = false;
      this.sessionNonce++;
      return this.sessionNonce;
    },

    loadOutbox() {
      const email = useAuthStore().email;
      const serverUrl = resolveApiBaseUrl();
      this.outboxDrafts = email ? loadOutboxDrafts(email, serverUrl) : [];
    },

    saveToOutbox(input: { rawContent: string; mood?: string; unlockAt?: string }): OutboxDraft | null {
      const email = useAuthStore().email;
      const serverUrl = resolveApiBaseUrl();
      const saved = enqueueOutboxDraft(email, input, serverUrl);
      this.loadOutbox();
      this.outboxSyncNotice = '';
      if (!saved) {
        this.outboxSyncError = '本地存储空间不足或不可用，离线草稿保存失败';
        return null;
      }
      this.outboxSyncError = '';
      return saved;
    },

    deleteOutboxDraft(localId: string) {
      const email = useAuthStore().email;
      const serverUrl = resolveApiBaseUrl();
      this.outboxDrafts = removeOutboxDraftById(email, localId, serverUrl);
      if (this.outboxDrafts.some((d) => d.localId === localId)) {
        this.outboxSyncError = '本地存储不可用，删除离线草稿失败';
        return;
      }
      if (this.outboxDrafts.length === 0) {
        this.outboxSyncError = '';
      }
    },

    clearOutboxNotices() {
      this.outboxSyncError = '';
      this.outboxSyncNotice = '';
    },

    applyCreatedNoteResponse(
      rawContent: string,
      options: CreateNoteOptions | undefined,
      resData: { id: string; status: string; deduplicated?: boolean },
      ctx: SessionSnapshot
    ) {
      const newId = resData.id;
      const status: Note['processing_status'] =
        resData.status === 'ready' || resData.status === 'failed' || resData.status === 'processing'
          ? resData.status
          : 'processing';

      this.offlineMode = false;
      this.offlineCachedAt = '';
      this.errorMessage = '';

      const existingIdx = this.notes.findIndex((n) => n.id === newId);
      if (existingIdx !== -1) {
        this.notes[existingIdx] = {
          ...this.notes[existingIdx],
          processing_status: status,
        };
        patchNoteInOfflineCache(ctx.ownerEmail, this.notes[existingIdx], ctx.ownerServer);
      } else {
        const nowIso = new Date().toISOString();
        const optimisticNote: Note = {
          id: newId,
          created_at: nowIso,
          updated_at: nowIso,
          raw_content: rawContent,
          processing_status: status,
          tags: options?.tags ? [...options.tags] : [],
          reminders: [],
          polished_content: status === 'ready' ? rawContent.trim() : '',
          unlock_at: options?.unlock_at || undefined,
          mood: options?.mood || undefined,
        };
        this.notes.unshift(optimisticNote);
        if (!resData.deduplicated) {
          this.total++;
        }
      }

      if (status === 'processing') {
        this.startPollingNote(newId);
      } else if (existingIdx === -1) {
        void this.refreshNote(newId).catch(() => {});
      }

      const calendarStore = useCalendarStore();
      calendarStore.refreshAllLinkedStats();
    },

    async syncOutboxDrafts() {
      const ctx = captureSession(this.sessionNonce);
      if (this.syncingOutbox || this.outboxDrafts.length === 0 || !ctx.ownerEmail || !ctx.ownerToken) {
        return;
      }

      const batchId = ++this.syncBatchId;
      this.syncingOutbox = true;
      this.outboxSyncError = '';
      this.outboxSyncNotice = '';

      // 按创建时间先后顺序重发，确保服务端记录顺序自然
      const queue = [...this.outboxDrafts].reverse();
      let syncedCount = 0;

      try {
        for (const draft of queue) {
          if (!isSessionMatch(this.sessionNonce, ctx)) {
            break;
          }

          try {
            const noteOptions: CreateNoteOptions = {
              mood: draft.mood || undefined,
              unlock_at: draft.unlockAt || undefined,
              client_request_id: draft.localId,
            };
            const res = await api.createNote(draft.rawContent, noteOptions, {
              baseURL: ctx.ownerServer,
              headers: { Authorization: `Bearer ${ctx.ownerToken}` },
            });

            if (!isSessionMatch(this.sessionNonce, ctx)) {
              // 会话/账号/服务端已切换：仅按原所有者和原服务端移除已落盘草稿，绝不污染当前会话状态
              removeOutboxDraftById(ctx.ownerEmail, draft.localId, ctx.ownerServer);
              break;
            }

            this.outboxDrafts = removeOutboxDraftById(ctx.ownerEmail, draft.localId, ctx.ownerServer);
            if (this.outboxDrafts.length === 0) {
              this.outboxSyncError = '';
            }
            this.applyCreatedNoteResponse(draft.rawContent, noteOptions, res.data, ctx);
            syncedCount++;
          } catch (err: unknown) {
            if (!isSessionMatch(this.sessionNonce, ctx)) {
              break;
            }
            this.outboxSyncError = formatNotesErrorMessage(err, '同步离线草稿失败，请检查网络连接后重试');
            break;
          }
        }

        if (!isSessionMatch(this.sessionNonce, ctx)) {
          return;
        }

        if (syncedCount > 0) {
          this.offlineMode = false;
          this.offlineCachedAt = '';
          this.errorMessage = '';
          if (!this.selectedDate && !this.selectedTag && !this.searchKeyword) {
            await this.fetchNotes(true);
            if (!isSessionMatch(this.sessionNonce, ctx)) {
              return;
            }
          }
          if (this.outboxDrafts.length === 0) {
            this.outboxSyncNotice = `已将 ${syncedCount} 条离线草稿全部同步上云`;
          } else {
            this.outboxSyncNotice = `已同步 ${syncedCount} 条草稿，仍有 ${this.outboxDrafts.length} 条待同步`;
          }
        }
      } finally {
        if (this.syncBatchId === batchId) {
          this.syncingOutbox = false;
        }
      }
    },

    async fetchNotes(resetPage = true) {
      const requestId = ++this.requestId;
      const ctx = captureSession(this.sessionNonce);
      this.lastFailedMore = false;
      if (resetPage) {
        this.page = 1;
      }
      const isUnfilteredFirstPage =
        !this.selectedDate && !this.selectedTag && !this.searchKeyword && this.page === 1;
      const wasOfflineMode = this.offlineMode;
      this.offlineMode = false;
      this.offlineCachedAt = '';
      this.loading = true;
      this.errorMessage = '';
      this.loadOutbox();

      try {
        const res = await api.listNotes({
          date: this.selectedDate || undefined,
          tag: this.selectedTag || undefined,
          keyword: this.searchKeyword || undefined,
          page: this.page,
          limit: this.limit,
        });
        if (requestId !== this.requestId || !isSessionMatch(this.sessionNonce, ctx)) return;
        this.notes = res.data.items || [];
        this.total = res.data.total || 0;
        this.offlineMode = false;
        this.offlineCachedAt = '';

        if (isUnfilteredFirstPage) {
          updateOfflineCache(
            ctx.ownerEmail,
            {
              notes: this.notes,
              notesTotal: this.total,
            },
            ctx.ownerServer
          );
        }

        for (const note of this.notes) {
          if (note.processing_status === 'processing') {
            this.startPollingNote(note.id);
          }
        }
      } catch (err: unknown) {
        if (requestId !== this.requestId || !isSessionMatch(this.sessionNonce, ctx)) return;
        console.error('获取笔记列表失败:', err);
        this.errorMessage = formatNotesErrorMessage(err, '加载笔记列表失败，请检查网络或后端服务');

        if (isUnfilteredFirstPage && isNetworkError(err)) {
          const cached = loadOfflineCache(ctx.ownerEmail, ctx.ownerServer);
          if (cached && Array.isArray(cached.notes)) {
            this.notes = cached.notes;
            this.total = typeof cached.notesTotal === 'number' ? cached.notesTotal : cached.notes.length;
            this.offlineMode = true;
            this.offlineCachedAt = cached.cachedAt;
          }
        } else if (wasOfflineMode || this.selectedDate || this.selectedTag || this.searchKeyword) {
          // 防止离线缓存或旧列表与当前筛选条件错位展示
          this.notes = [];
          this.total = 0;
        }
      } finally {
        if (requestId === this.requestId && isSessionMatch(this.sessionNonce, ctx)) {
          this.loading = false;
        }
      }
    },

    async loadMore() {
      if (this.loading || this.notes.length >= this.total) return;
      const targetPage = this.page + 1;
      const requestId = ++this.requestId;
      const ctx = captureSession(this.sessionNonce);
      this.errorMessage = '';
      this.lastFailedMore = false;
      this.loading = true;
      try {
        const res = await api.listNotes({
          date: this.selectedDate || undefined,
          tag: this.selectedTag || undefined,
          keyword: this.searchKeyword || undefined,
          page: targetPage,
          limit: this.limit,
        });
        if (requestId !== this.requestId || !isSessionMatch(this.sessionNonce, ctx)) return;
        const items = res.data.items || [];
        const ids = new Set(this.notes.map((n) => n.id));
        const newItems = items.filter((n) => !ids.has(n.id));
        this.notes.push(...newItems);
        for (const n of newItems) {
          if (n.processing_status === 'processing') {
            this.startPollingNote(n.id);
          }
        }
        this.total = res.data.total || 0;
        this.page = targetPage;
        this.offlineMode = false;
        this.offlineCachedAt = '';

        if (!this.selectedDate && !this.selectedTag && !this.searchKeyword) {
          updateOfflineCache(
            ctx.ownerEmail,
            {
              notes: this.notes,
              notesTotal: this.total,
            },
            ctx.ownerServer
          );
        }
      } catch (err: unknown) {
        if (requestId !== this.requestId || !isSessionMatch(this.sessionNonce, ctx)) return;
        this.lastFailedMore = true;
        console.error('加载更多失败:', err);
        this.errorMessage = formatNotesErrorMessage(err, '加载更多笔记失败，请稍后重试');
      } finally {
        if (requestId === this.requestId && isSessionMatch(this.sessionNonce, ctx)) {
          this.loading = false;
        }
      }
    },

    retryFetch() {
      return this.lastFailedMore ? this.loadMore() : this.fetchNotes();
    },

    async createNote(rawContent: string, options?: CreateNoteOptions) {
      const ctx = captureSession(this.sessionNonce);
      const requestOverride = ctx.ownerToken
        ? {
            baseURL: ctx.ownerServer,
            headers: { Authorization: `Bearer ${ctx.ownerToken}` },
          }
        : undefined;
      const res = await api.createNote(rawContent, options, requestOverride);
      if (!isSessionMatch(this.sessionNonce, ctx)) {
        return res.data;
      }
      this.applyCreatedNoteResponse(rawContent, options, res.data, ctx);
      return res.data;
    },

    startPollingNote(noteId: string) {
      if (this.pollingMap[noteId]) return;

      const ctx = captureSession(this.sessionNonce);
      let count = 0;
      const maxCount = 20;
      let inFlight = false;
      let timer = 0;

      const pollOnce = async () => {
        if (inFlight || this.pollingMap[noteId] !== timer || !isSessionMatch(this.sessionNonce, ctx)) {
          if (!isSessionMatch(this.sessionNonce, ctx)) {
            this.stopPollingNote(noteId);
          }
          return;
        }
        inFlight = true;
        count++;
        try {
          const res = await api.getNote(noteId);
          if (this.pollingMap[noteId] !== timer || !isSessionMatch(this.sessionNonce, ctx)) return;
          const updated = res.data;
          const idx = this.notes.findIndex((n) => n.id === noteId);
          if (idx !== -1) {
            this.notes[idx] = updated;
          }
          if (this.selectedNote?.id === noteId) {
            this.selectedNote = updated;
          }
          patchNoteInOfflineCache(ctx.ownerEmail, updated, ctx.ownerServer);

          if (updated.processing_status !== 'processing' || count >= maxCount) {
            this.stopPollingNote(noteId);
            const calendarStore = useCalendarStore();
            calendarStore.refreshAllLinkedStats();
            useAuthStore().fetchMe();
            if (!this.selectedDate && !this.selectedTag && !this.searchKeyword) {
              updateOfflineCache(
                ctx.ownerEmail,
                {
                  notes: this.notes,
                  notesTotal: this.total,
                },
                ctx.ownerServer
              );
            }
          }
        } catch {
          if (this.pollingMap[noteId] === timer) {
            this.stopPollingNote(noteId);
          }
        } finally {
          inFlight = false;
        }
      };

      const timerHost = typeof window !== 'undefined' ? window : globalThis;
      timer = Number(
        timerHost.setInterval(() => {
          void pollOnce();
        }, 1500)
      );

      this.pollingMap[noteId] = timer;
      void pollOnce();
    },

    async refreshNote(noteId: string) {
      const ctx = captureSession(this.sessionNonce);
      const res = await api.getNote(noteId);
      const latest = res.data;
      if (!isSessionMatch(this.sessionNonce, ctx)) {
        return latest;
      }
      const idx = this.notes.findIndex((n) => n.id === noteId);
      if (idx !== -1) {
        this.notes[idx] = latest;
      }
      if (this.selectedNote?.id === noteId) {
        this.selectedNote = latest;
      }
      patchNoteInOfflineCache(ctx.ownerEmail, latest, ctx.ownerServer);
      return latest;
    },

    stopPollingNote(noteId: string) {
      if (this.pollingMap[noteId]) {
        clearInterval(this.pollingMap[noteId]);
        delete this.pollingMap[noteId];
      }
    },

    resetState() {
      clearPollingTimers(this.pollingMap);
      this.requestId++;
      this.syncBatchId++;
      this.sessionNonce++;
      this.notes = [];
      this.total = 0;
      this.page = 1;
      this.selectedDate = '';
      this.selectedTag = '';
      this.searchKeyword = '';
      this.loading = false;
      this.errorMessage = '';
      this.lastFailedMore = false;
      this.selectedNote = null;
      this.offlineMode = false;
      this.offlineCachedAt = '';
      this.outboxDrafts = [];
      this.syncingOutbox = false;
      this.outboxSyncError = '';
      this.outboxSyncNotice = '';
    },

    async deleteNote(id: string) {
      const ctx = captureSession(this.sessionNonce);
      await api.deleteNote(id);
      if (!isSessionMatch(this.sessionNonce, ctx)) return;
      this.notes = this.notes.filter((n) => n.id !== id);
      this.total = Math.max(0, this.total - 1);
      if (this.selectedNote?.id === id) {
        this.selectedNote = null;
      }
      this.stopPollingNote(id);
      removeNoteFromOfflineCache(ctx.ownerEmail, id, ctx.ownerServer);

      useCalendarStore().refreshAllLinkedStats();
    },

    async retryNote(id: string) {
      const ctx = captureSession(this.sessionNonce);
      await api.retryNote(id);
      if (!isSessionMatch(this.sessionNonce, ctx)) return;
      let noteForCache: Note | null = null;
      const idx = this.notes.findIndex((n) => n.id === id);
      if (idx !== -1) {
        this.notes[idx].processing_status = 'processing';
        this.notes[idx].failure_reason = '';
        noteForCache = this.notes[idx];
      }
      if (this.selectedNote?.id === id) {
        this.selectedNote.processing_status = 'processing';
        this.selectedNote.failure_reason = '';
        noteForCache = noteForCache || this.selectedNote;
      }
      if (noteForCache) {
        patchNoteInOfflineCache(ctx.ownerEmail, noteForCache, ctx.ownerServer);
      }
      this.startPollingNote(id);
    },

    applyReminderResult(
      noteId: string,
      remId: string,
      fallbackStatus: Reminder['status'],
      data: { updated_at?: string; reminders?: Reminder[] } | undefined,
      ctx: SessionSnapshot
    ) {
      const applyToNote = (target: Note) => {
        if (data?.updated_at) {
          target.updated_at = data.updated_at;
        }
        if (data?.reminders) {
          target.reminders = data.reminders;
        } else {
          const rem = target.reminders.find((r) => r.id === remId);
          if (rem) rem.status = fallbackStatus;
        }
      };

      const noteInList = this.notes.find((n) => n.id === noteId);
      if (noteInList) {
        applyToNote(noteInList);
      }
      if (this.selectedNote?.id === noteId && this.selectedNote !== noteInList) {
        applyToNote(this.selectedNote);
      }

      let noteForCache: Note | undefined = noteInList || (this.selectedNote?.id === noteId ? this.selectedNote : undefined);
      if (!noteForCache) {
        const cachedNote = loadOfflineCache(ctx.ownerEmail, ctx.ownerServer)?.notes?.find(
          (n) => n.id === noteId
        );
        if (cachedNote) {
          noteForCache = { ...cachedNote, reminders: [...(cachedNote.reminders || [])] };
          applyToNote(noteForCache);
        }
      }
      if (noteForCache) {
        patchNoteInOfflineCache(ctx.ownerEmail, noteForCache, ctx.ownerServer);
      }

      const calendarStore = useCalendarStore();
      calendarStore.refreshAllLinkedStats();
    },

    async completeReminder(noteId: string, remId: string) {
      const ctx = captureSession(this.sessionNonce);
      const res = await api.completeReminder(noteId, remId);
      if (!isSessionMatch(this.sessionNonce, ctx)) return;
      this.applyReminderResult(noteId, remId, 'completed', res.data, ctx);
    },

    async cancelReminder(noteId: string, remId: string) {
      const ctx = captureSession(this.sessionNonce);
      const res = await api.cancelReminder(noteId, remId);
      if (!isSessionMatch(this.sessionNonce, ctx)) return;
      this.applyReminderResult(noteId, remId, 'cancelled', res.data, ctx);
    },

    async reopenReminder(noteId: string, remId: string) {
      const ctx = captureSession(this.sessionNonce);
      const res = await api.reopenReminder(noteId, remId);
      if (!isSessionMatch(this.sessionNonce, ctx)) return;
      this.applyReminderResult(noteId, remId, 'pending', res.data, ctx);
    },

    async updateNote(id: string, payload: UpdateNotePayload) {
      const ctx = captureSession(this.sessionNonce);
      const res = await api.updateNote(id, payload);
      const updated = res.data;
      if (!isSessionMatch(this.sessionNonce, ctx)) {
        return updated;
      }
      const idx = this.notes.findIndex((n) => n.id === id);
      if (idx !== -1) {
        this.notes[idx] = updated;
      }
      if (this.selectedNote?.id === id) {
        this.selectedNote = updated;
      }
      patchNoteInOfflineCache(ctx.ownerEmail, updated, ctx.ownerServer);
      useCalendarStore().refreshAllLinkedStats();
      return updated;
    },

    setSelectedDate(date: string) {
      this.selectedDate = date;
      this.page = 1;
      this.fetchNotes();
    },

    setSelectedTag(tag: string) {
      this.selectedTag = tag;
      this.page = 1;
      this.fetchNotes();
    },

    setSearchKeyword(keyword: string) {
      this.searchKeyword = keyword;
      this.page = 1;
      this.fetchNotes();
    },

    applyFilterSnapshot(snapshot: { date?: string; tag?: string; keyword?: string }) {
      this.selectedDate = snapshot.date ?? '';
      this.selectedTag = snapshot.tag ?? '';
      this.searchKeyword = snapshot.keyword ?? '';
      this.page = 1;
      return this.fetchNotes(true);
    },

    clearFilters() {
      this.selectedDate = '';
      this.selectedTag = '';
      this.searchKeyword = '';
      this.page = 1;
      this.fetchNotes();
    },
  },
});
