import axios from 'axios';
import { defineStore } from 'pinia';
import api, {
  GenerateReviewPayload,
  getApiErrorMessage,
  isNetworkError,
  RegenerateReviewPayload,
  resolveApiBaseUrl,
  ReviewItem,
  UpdateReviewPayload,
} from '../api/client';
import { useAuthStore } from './auth';

interface ReviewSessionSnapshot {
  sessionNonce: number;
  ownerEmail: string;
  ownerToken: string;
  ownerServer: string;
}

function captureSession(sessionNonce: number): ReviewSessionSnapshot {
  const authStore = useAuthStore();
  return {
    sessionNonce,
    ownerEmail: (authStore.email || '').trim(),
    ownerToken: authStore.token || '',
    ownerServer: resolveApiBaseUrl(),
  };
}

function isSessionMatch(currentNonce: number, ctx: ReviewSessionSnapshot): boolean {
  const authStore = useAuthStore();
  return (
    currentNonce === ctx.sessionNonce &&
    authStore.token === ctx.ownerToken &&
    (authStore.email || '').trim().toLowerCase() === ctx.ownerEmail.toLowerCase() &&
    resolveApiBaseUrl() === ctx.ownerServer
  );
}

export function formatReviewsErrorMessage(err: unknown, fallback = '复盘操作失败，请稍后重试'): string {
  if (axios.isAxiosError(err) && !err.response) {
    if (err.code === 'ECONNABORTED' || err.code === 'ETIMEDOUT' || /timeout/i.test(err.message || '')) {
      return '请求响应超时，AI 生成或保存可能耗时较长，请确认网络后重试';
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
        ? `${serverMsg}（当前账号暂无此操作权限，请确认账号状态或 AI 配额）`
        : '当前账号暂无此操作权限，请确认账号状态或配额';
    }
    if (status === 404) {
      return serverMsg
        ? `${serverMsg}（该复盘可能已被删除，请刷新归档列表）`
        : '未找到该复盘记录，可能已被删除，请刷新归档列表';
    }
    if (status === 409) {
      return serverMsg
        ? `${serverMsg}（复盘内容已被更新，请刷新后重试）`
        : '复盘版本发生冲突，请刷新后重试';
    }
    if (status === 429) {
      return serverMsg
        ? `${serverMsg}（操作过于频繁，请稍候片刻再试）`
        : '请求过于频繁，请稍候片刻后再试';
    }
    if (status >= 500) {
      return serverMsg
        ? `${serverMsg}（服务端暂时异常，请稍后重试）`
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

function toActionableReviewError(err: unknown, fallback: string): Error {
  const message = formatReviewsErrorMessage(err, fallback);
  if (err instanceof Error && err.message === message) {
    return err;
  }
  const wrapped = new Error(message);
  if (axios.isAxiosError(err) && err.response) {
    (wrapped as { response?: unknown }).response = err.response;
  }
  return wrapped;
}

let inFlightGenerate: { sessionNonce: number; promise: Promise<ReviewItem> } | null = null;
const inFlightUpdate = new Map<string, { sessionNonce: number; promise: Promise<ReviewItem> }>();
const inFlightRegenerate = new Map<string, { sessionNonce: number; promise: Promise<ReviewItem> }>();
const inFlightDelete = new Map<string, { sessionNonce: number; promise: Promise<void> }>();

function getFirstActiveId<T>(
  map: Map<string, { sessionNonce: number; promise: Promise<T> }>,
  sessionNonce: number
): string {
  for (const [id, entry] of map.entries()) {
    if (entry.sessionNonce === sessionNonce) {
      return id;
    }
  }
  return '';
}

export const useReviewsStore = defineStore('reviews', {
  state: () => ({
    reviews: [] as ReviewItem[],
    total: 0,
    activeReviewId: '',
    loading: false,
    generating: false,
    regeneratingId: '',
    savingId: '',
    deletingId: '',
    errorMessage: '',
    requestId: 0,
    sessionNonce: 0,
  }),
  getters: {
    activeReview(state): ReviewItem | null {
      if (!state.activeReviewId) return state.reviews[0] || null;
      return state.reviews.find((item) => item.id === state.activeReviewId) || state.reviews[0] || null;
    },
    isGenerating(state): boolean {
      return state.generating;
    },
    isSaving(state): boolean {
      return Boolean(state.savingId);
    },
    isDeleting(state): boolean {
      return Boolean(state.deletingId);
    },
    isRegenerating(state): boolean {
      return Boolean(state.regeneratingId);
    },
  },
  actions: {
    selectReview(id: string) {
      this.activeReviewId = id;
    },

    async fetchReviews() {
      const requestId = ++this.requestId;
      const ctx = captureSession(this.sessionNonce);
      this.loading = true;
      this.errorMessage = '';
      try {
        const res = await api.listReviews();
        if (requestId !== this.requestId || !isSessionMatch(this.sessionNonce, ctx)) return;
        this.reviews = res.data.reviews || [];
        this.total = typeof res.data.total === 'number' ? res.data.total : this.reviews.length;
        if (this.reviews.length === 0) {
          this.activeReviewId = '';
        } else if (!this.reviews.some((item) => item.id === this.activeReviewId)) {
          this.activeReviewId = this.reviews[0].id;
        }
      } catch (err: unknown) {
        if (requestId !== this.requestId || !isSessionMatch(this.sessionNonce, ctx)) return;
        this.errorMessage = formatReviewsErrorMessage(err, '加载复盘列表失败，请检查网络连接或稍后重试');
      } finally {
        if (requestId === this.requestId && isSessionMatch(this.sessionNonce, ctx)) {
          this.loading = false;
        }
      }
    },

    async fetchReview(id: string) {
      const ctx = captureSession(this.sessionNonce);
      try {
        const res = await api.getReview(id);
        const latest = res.data;
        if (!isSessionMatch(this.sessionNonce, ctx)) return latest;
        const idx = this.reviews.findIndex((item) => item.id === latest.id);
        if (idx !== -1) {
          this.reviews[idx] = latest;
        } else {
          this.reviews.unshift(latest);
          this.total = Math.max(this.total, this.reviews.length);
        }
        this.activeReviewId = latest.id;
        return latest;
      } catch (err: unknown) {
        throw toActionableReviewError(err, '加载复盘详情失败，请检查网络连接或刷新列表后重试');
      }
    },

    async generateReview(payload: GenerateReviewPayload): Promise<ReviewItem> {
      if (inFlightGenerate && inFlightGenerate.sessionNonce === this.sessionNonce) {
        return inFlightGenerate.promise;
      }
      if (this.generating) {
        throw new Error('复盘正在生成中，请稍候完成');
      }

      const ctx = captureSession(this.sessionNonce);
      this.generating = true;

      let task!: Promise<ReviewItem>;
      task = (async (): Promise<ReviewItem> => {
        try {
          const res = await api.generateReview(payload);
          const created = res.data;
          if (!isSessionMatch(this.sessionNonce, ctx)) return created;
          const idx = this.reviews.findIndex((item) => item.id === created.id);
          if (idx !== -1) {
            this.reviews[idx] = created;
          } else {
            this.reviews.unshift(created);
            this.total++;
          }
          this.activeReviewId = created.id;
          return created;
        } catch (err: unknown) {
          throw toActionableReviewError(err, '生成复盘失败，请检查该时间范围内是否有笔记或稍后重试');
        } finally {
          if (inFlightGenerate?.promise === task) {
            inFlightGenerate = null;
          }
          if (isSessionMatch(this.sessionNonce, ctx)) {
            this.generating = false;
          }
        }
      })();

      inFlightGenerate = { sessionNonce: ctx.sessionNonce, promise: task };
      return task;
    },

    async updateReview(id: string, payload: UpdateReviewPayload): Promise<ReviewItem> {
      const deletingEntry = inFlightDelete.get(id);
      if ((deletingEntry && deletingEntry.sessionNonce === this.sessionNonce) || this.deletingId === id) {
        throw new Error('该复盘正在删除中，无法保存修改');
      }
      const existingUpdate = inFlightUpdate.get(id);
      if (existingUpdate && existingUpdate.sessionNonce === this.sessionNonce) {
        return existingUpdate.promise;
      }
      if (this.savingId === id) {
        throw new Error('正在保存复盘修改，请勿重复提交');
      }

      const ctx = captureSession(this.sessionNonce);
      this.savingId = id;

      let task!: Promise<ReviewItem>;
      task = (async (): Promise<ReviewItem> => {
        try {
          const res = await api.updateReview(id, payload);
          const updated = res.data;
          if (!isSessionMatch(this.sessionNonce, ctx)) return updated;
          const idx = this.reviews.findIndex((item) => item.id === id);
          if (idx !== -1) {
            this.reviews[idx] = updated;
          }
          return updated;
        } catch (err: unknown) {
          throw toActionableReviewError(err, '保存复盘修改失败，请检查网络或稍后重试');
        } finally {
          if (inFlightUpdate.get(id)?.promise === task) {
            inFlightUpdate.delete(id);
          }
          if (isSessionMatch(this.sessionNonce, ctx) && this.savingId === id) {
            this.savingId = getFirstActiveId(inFlightUpdate, ctx.sessionNonce);
          }
        }
      })();

      inFlightUpdate.set(id, { sessionNonce: ctx.sessionNonce, promise: task });
      return task;
    },

    async regenerateReview(id: string, payload?: RegenerateReviewPayload): Promise<ReviewItem> {
      const deletingEntry = inFlightDelete.get(id);
      if ((deletingEntry && deletingEntry.sessionNonce === this.sessionNonce) || this.deletingId === id) {
        throw new Error('该复盘正在删除中，无法重新生成');
      }
      const existingRegenerate = inFlightRegenerate.get(id);
      if (existingRegenerate && existingRegenerate.sessionNonce === this.sessionNonce) {
        return existingRegenerate.promise;
      }
      if (this.regeneratingId === id) {
        throw new Error('正在重新生成复盘，请勿重复点击');
      }

      const ctx = captureSession(this.sessionNonce);
      this.regeneratingId = id;

      let task!: Promise<ReviewItem>;
      task = (async (): Promise<ReviewItem> => {
        try {
          const res = await api.regenerateReview(id, payload);
          const updated = res.data;
          if (!isSessionMatch(this.sessionNonce, ctx)) return updated;
          const idx = this.reviews.findIndex((item) => item.id === id);
          if (idx !== -1) {
            this.reviews[idx] = updated;
          } else {
            this.reviews.unshift(updated);
          }
          this.activeReviewId = updated.id;
          return updated;
        } catch (err: unknown) {
          throw toActionableReviewError(err, '重新生成复盘失败，请检查网络或稍后重试');
        } finally {
          if (inFlightRegenerate.get(id)?.promise === task) {
            inFlightRegenerate.delete(id);
          }
          if (isSessionMatch(this.sessionNonce, ctx) && this.regeneratingId === id) {
            this.regeneratingId = getFirstActiveId(inFlightRegenerate, ctx.sessionNonce);
          }
        }
      })();

      inFlightRegenerate.set(id, { sessionNonce: ctx.sessionNonce, promise: task });
      return task;
    },

    async deleteReview(id: string): Promise<void> {
      const existingDelete = inFlightDelete.get(id);
      if (existingDelete && existingDelete.sessionNonce === this.sessionNonce) {
        return existingDelete.promise;
      }
      if (this.deletingId === id) {
        throw new Error('正在删除复盘，请勿重复操作');
      }

      const ctx = captureSession(this.sessionNonce);
      this.deletingId = id;

      let task!: Promise<void>;
      task = (async (): Promise<void> => {
        try {
          await api.deleteReview(id);
          if (!isSessionMatch(this.sessionNonce, ctx)) return;
          const idx = this.reviews.findIndex((item) => item.id === id);
          this.reviews = this.reviews.filter((item) => item.id !== id);
          this.total = Math.max(0, this.total - 1);
          if (this.activeReviewId === id) {
            const fallback = this.reviews[idx] || this.reviews[idx - 1] || this.reviews[0];
            this.activeReviewId = fallback ? fallback.id : '';
          }
        } catch (err: unknown) {
          throw toActionableReviewError(err, '删除复盘失败，请检查网络或刷新列表后重试');
        } finally {
          if (inFlightDelete.get(id)?.promise === task) {
            inFlightDelete.delete(id);
          }
          if (isSessionMatch(this.sessionNonce, ctx) && this.deletingId === id) {
            this.deletingId = getFirstActiveId(inFlightDelete, ctx.sessionNonce);
          }
        }
      })();

      inFlightDelete.set(id, { sessionNonce: ctx.sessionNonce, promise: task });
      return task;
    },

    resetState() {
      this.requestId++;
      this.sessionNonce++;
      inFlightGenerate = null;
      inFlightUpdate.clear();
      inFlightRegenerate.clear();
      inFlightDelete.clear();
      this.reviews = [];
      this.total = 0;
      this.activeReviewId = '';
      this.loading = false;
      this.generating = false;
      this.regeneratingId = '';
      this.savingId = '';
      this.deletingId = '';
      this.errorMessage = '';
    },
  },
});
