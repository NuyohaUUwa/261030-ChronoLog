import { defineStore } from 'pinia';
import api, {
  GenerateReviewPayload,
  getApiErrorMessage,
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
        this.errorMessage = getApiErrorMessage(err, '加载复盘列表失败，请稍后重试');
      } finally {
        if (requestId === this.requestId && isSessionMatch(this.sessionNonce, ctx)) {
          this.loading = false;
        }
      }
    },

    async fetchReview(id: string) {
      const ctx = captureSession(this.sessionNonce);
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
    },

    async generateReview(payload: GenerateReviewPayload) {
      const ctx = captureSession(this.sessionNonce);
      this.generating = true;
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
      } finally {
        if (isSessionMatch(this.sessionNonce, ctx)) {
          this.generating = false;
        }
      }
    },

    async updateReview(id: string, payload: UpdateReviewPayload) {
      const ctx = captureSession(this.sessionNonce);
      this.savingId = id;
      try {
        const res = await api.updateReview(id, payload);
        const updated = res.data;
        if (!isSessionMatch(this.sessionNonce, ctx)) return updated;
        const idx = this.reviews.findIndex((item) => item.id === id);
        if (idx !== -1) {
          this.reviews[idx] = updated;
        }
        return updated;
      } finally {
        if (isSessionMatch(this.sessionNonce, ctx) && this.savingId === id) {
          this.savingId = '';
        }
      }
    },

    async regenerateReview(id: string, payload?: RegenerateReviewPayload) {
      const ctx = captureSession(this.sessionNonce);
      this.regeneratingId = id;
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
      } finally {
        if (isSessionMatch(this.sessionNonce, ctx) && this.regeneratingId === id) {
          this.regeneratingId = '';
        }
      }
    },

    async deleteReview(id: string) {
      const ctx = captureSession(this.sessionNonce);
      this.deletingId = id;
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
      } finally {
        if (isSessionMatch(this.sessionNonce, ctx) && this.deletingId === id) {
          this.deletingId = '';
        }
      }
    },

    resetState() {
      this.requestId++;
      this.sessionNonce++;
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
