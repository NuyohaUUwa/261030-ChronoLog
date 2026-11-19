import { defineStore } from 'pinia';
import api, {
  CreateNoteOptions,
  getApiErrorMessage,
  isNetworkError,
  Note,
  UpdateNotePayload,
} from '../api/client';
import { useCalendarStore } from './calendar';
import { useAuthStore } from './auth';
import {
  enqueueOutboxDraft,
  loadOfflineCache,
  loadOutboxDrafts,
  OutboxDraft,
  removeOutboxDraftById,
  updateOfflineCache,
} from '../utils/offlineCache';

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
    selectedNote: null as Note | null,
    pollingMap: {} as Record<string, number>,
    offlineMode: false,
    offlineCachedAt: '',
    outboxDrafts: [] as OutboxDraft[],
    syncingOutbox: false,
    outboxSyncError: '',
    outboxSyncNotice: '',
  }),
  actions: {
    loadOutbox() {
      const email = useAuthStore().email;
      this.outboxDrafts = email ? loadOutboxDrafts(email) : [];
    },

    saveToOutbox(input: { rawContent: string; mood?: string; unlockAt?: string }): OutboxDraft | null {
      const email = useAuthStore().email;
      const saved = enqueueOutboxDraft(email, input);
      this.loadOutbox();
      this.outboxSyncError = '';
      this.outboxSyncNotice = '';
      return saved;
    },

    deleteOutboxDraft(localId: string) {
      const email = useAuthStore().email;
      this.outboxDrafts = removeOutboxDraftById(email, localId);
      if (this.outboxDrafts.length === 0) {
        this.outboxSyncError = '';
      }
    },

    clearOutboxNotices() {
      this.outboxSyncError = '';
      this.outboxSyncNotice = '';
    },

    async syncOutboxDrafts() {
      if (this.syncingOutbox || this.outboxDrafts.length === 0) return;
      this.syncingOutbox = true;
      this.outboxSyncError = '';
      this.outboxSyncNotice = '';

      // 按创建时间先后顺序重发，确保服务端记录顺序自然
      const queue = [...this.outboxDrafts].reverse();
      let syncedCount = 0;

      try {
        for (const draft of queue) {
          try {
            await this.createNote(draft.rawContent, {
              mood: draft.mood || undefined,
              unlock_at: draft.unlockAt || undefined,
            });
            this.deleteOutboxDraft(draft.localId);
            syncedCount++;
          } catch (err: unknown) {
            this.outboxSyncError = getApiErrorMessage(err, '同步离线草稿失败，请检查网络连接');
            break;
          }
        }

        if (syncedCount > 0) {
          this.offlineMode = false;
          this.offlineCachedAt = '';
          this.errorMessage = '';
          if (!this.selectedDate && !this.selectedTag && !this.searchKeyword) {
            await this.fetchNotes(true);
          }
          if (this.outboxDrafts.length === 0) {
            this.outboxSyncNotice = `已将 ${syncedCount} 条离线草稿全部同步上云`;
          } else {
            this.outboxSyncNotice = `已同步 ${syncedCount} 条草稿，仍有 ${this.outboxDrafts.length} 条待同步`;
          }
        }
      } finally {
        this.syncingOutbox = false;
      }
    },

    async fetchNotes(resetPage = true) {
      const requestId = ++this.requestId;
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
      const email = useAuthStore().email;
      this.loadOutbox();

      try {
        const res = await api.listNotes({
          date: this.selectedDate || undefined,
          tag: this.selectedTag || undefined,
          keyword: this.searchKeyword || undefined,
          page: this.page,
          limit: this.limit,
        });
        if (requestId !== this.requestId) return;
        this.notes = res.data.items || [];
        this.total = res.data.total || 0;
        this.offlineMode = false;
        this.offlineCachedAt = '';

        if (isUnfilteredFirstPage) {
          updateOfflineCache(email, {
            notes: this.notes,
            notesTotal: this.total,
          });
        }

        for (const note of this.notes) {
          if (note.processing_status === 'processing') {
            this.startPollingNote(note.id);
          }
        }
      } catch (err: unknown) {
        if (requestId !== this.requestId) return;
        console.error('获取笔记列表失败:', err);
        this.errorMessage = getApiErrorMessage(err, '加载笔记列表失败，请检查网络或后端服务');

        if (isUnfilteredFirstPage && isNetworkError(err)) {
          const cached = loadOfflineCache(email);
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
        if (requestId === this.requestId) this.loading = false;
      }
    },

    async loadMore() {
      if (this.loading || this.notes.length >= this.total) return;
      const targetPage = this.page + 1;
      const requestId = ++this.requestId;
      this.errorMessage = '';
      this.lastFailedMore = false;
      this.loading = true;
      const email = useAuthStore().email;
      try {
        const res = await api.listNotes({
          date: this.selectedDate || undefined,
          tag: this.selectedTag || undefined,
          keyword: this.searchKeyword || undefined,
          page: targetPage,
          limit: this.limit,
        });
        if (requestId !== this.requestId) return;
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
          updateOfflineCache(email, {
            notes: this.notes,
            notesTotal: this.total,
          });
        }
      } catch (err: unknown) {
        if (requestId !== this.requestId) return;
        this.lastFailedMore = true;
        console.error('加载更多失败:', err);
        this.errorMessage = getApiErrorMessage(err, '加载更多笔记失败');
      } finally {
        if (requestId === this.requestId) this.loading = false;
      }
    },

    retryFetch() {
      return this.lastFailedMore ? this.loadMore() : this.fetchNotes();
    },

    async createNote(rawContent: string, options?: CreateNoteOptions) {
      const res = await api.createNote(rawContent, options);
      const newId = res.data.id;
      const nowIso = new Date().toISOString();
      const optimisticNote: Note = {
        id: newId,
        created_at: nowIso,
        updated_at: nowIso,
        raw_content: rawContent,
        processing_status: 'processing',
        tags: [],
        reminders: [],
        polished_content: '',
        unlock_at: options?.unlock_at || undefined,
        mood: options?.mood || undefined,
      };
      this.offlineMode = false;
      this.offlineCachedAt = '';
      this.errorMessage = '';
      this.notes.unshift(optimisticNote);
      this.total++;
      this.startPollingNote(newId);

      const calendarStore = useCalendarStore();
      calendarStore.fetchSummary();
      calendarStore.fetchHeatmap();
      calendarStore.fetchInsights();

      return res.data;
    },

    startPollingNote(noteId: string) {
      if (this.pollingMap[noteId]) return;

      let count = 0;
      const maxCount = 20;
      let inFlight = false;
      let timer = 0;

      const pollOnce = async () => {
        if (inFlight || this.pollingMap[noteId] !== timer) return;
        inFlight = true;
        count++;
        try {
          const res = await api.getNote(noteId);
          if (this.pollingMap[noteId] !== timer) return;
          const updated = res.data;
          const idx = this.notes.findIndex((n) => n.id === noteId);
          if (idx !== -1) {
            this.notes[idx] = updated;
          }
          if (this.selectedNote?.id === noteId) {
            this.selectedNote = updated;
          }

          if (updated.processing_status !== 'processing' || count >= maxCount) {
            this.stopPollingNote(noteId);
            const calendarStore = useCalendarStore();
            calendarStore.refreshAllLinkedStats();
            useAuthStore().fetchMe();
            if (!this.selectedDate && !this.selectedTag && !this.searchKeyword) {
              updateOfflineCache(useAuthStore().email, {
                notes: this.notes,
                notesTotal: this.total,
              });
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

      timer = window.setInterval(() => {
        void pollOnce();
      }, 1500);

      this.pollingMap[noteId] = timer;
      void pollOnce();
    },

    async refreshNote(noteId: string) {
      const res = await api.getNote(noteId);
      const latest = res.data;
      const idx = this.notes.findIndex((n) => n.id === noteId);
      if (idx !== -1) {
        this.notes[idx] = latest;
      }
      if (this.selectedNote?.id === noteId) {
        this.selectedNote = latest;
      }
      return latest;
    },

    stopPollingNote(noteId: string) {
      if (this.pollingMap[noteId]) {
        clearInterval(this.pollingMap[noteId]);
        delete this.pollingMap[noteId];
      }
    },

    resetState() {
      for (const noteId of Object.keys(this.pollingMap)) {
        clearInterval(this.pollingMap[noteId]);
        delete this.pollingMap[noteId];
      }
      this.requestId++;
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
      await api.deleteNote(id);
      this.notes = this.notes.filter((n) => n.id !== id);
      this.total = Math.max(0, this.total - 1);
      if (this.selectedNote?.id === id) {
        this.selectedNote = null;
      }
      this.stopPollingNote(id);

      useCalendarStore().refreshAllLinkedStats();
    },

    async retryNote(id: string) {
      await api.retryNote(id);
      const idx = this.notes.findIndex((n) => n.id === id);
      if (idx !== -1) {
        this.notes[idx].processing_status = 'processing';
        this.notes[idx].failure_reason = '';
      }
      this.startPollingNote(id);
    },

    async completeReminder(noteId: string, remId: string) {
      const res = await api.completeReminder(noteId, remId);
      const note = this.notes.find((n) => n.id === noteId);
      if (note) {
        if (res.data?.updated_at) {
          note.updated_at = res.data.updated_at;
        }
        if (res.data?.reminders) {
          note.reminders = res.data.reminders;
        } else {
          const rem = note.reminders.find((r) => r.id === remId);
          if (rem) rem.status = 'completed';
        }
      }
      const calendarStore = useCalendarStore();
      calendarStore.fetchSummary();
      calendarStore.fetchHeatmap();
      calendarStore.fetchInsights();
    },

    async cancelReminder(noteId: string, remId: string) {
      const res = await api.cancelReminder(noteId, remId);
      const note = this.notes.find((n) => n.id === noteId);
      if (note) {
        if (res.data?.updated_at) {
          note.updated_at = res.data.updated_at;
        }
        if (res.data?.reminders) {
          note.reminders = res.data.reminders;
        } else {
          const rem = note.reminders.find((r) => r.id === remId);
          if (rem) rem.status = 'cancelled';
        }
      }
      const calendarStore = useCalendarStore();
      calendarStore.fetchSummary();
      calendarStore.fetchHeatmap();
      calendarStore.fetchInsights();
    },

    async reopenReminder(noteId: string, remId: string) {
      const res = await api.reopenReminder(noteId, remId);
      const note = this.notes.find((n) => n.id === noteId);
      if (note) {
        if (res.data?.updated_at) {
          note.updated_at = res.data.updated_at;
        }
        if (res.data?.reminders) {
          note.reminders = res.data.reminders;
        } else {
          const rem = note.reminders.find((r) => r.id === remId);
          if (rem) rem.status = 'pending';
        }
      }
      const calendarStore = useCalendarStore();
      calendarStore.fetchSummary();
      calendarStore.fetchHeatmap();
      calendarStore.fetchInsights();
    },

    async updateNote(id: string, payload: UpdateNotePayload) {
      const res = await api.updateNote(id, payload);
      const updated = res.data;
      const idx = this.notes.findIndex((n) => n.id === id);
      if (idx !== -1) {
        this.notes[idx] = updated;
      }
      if (this.selectedNote?.id === id) {
        this.selectedNote = updated;
      }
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

    clearFilters() {
      this.selectedDate = '';
      this.selectedTag = '';
      this.searchKeyword = '';
      this.page = 1;
      this.fetchNotes();
    },
  },
});
