import { defineStore } from 'pinia';

export type ToastType = 'success' | 'warning' | 'error' | 'info';

export interface ToastItem {
  id: string;
  type: ToastType;
  message: string;
  actionLabel?: string;
  onAction?: () => void | Promise<void>;
  durationMs: number;
}

export interface PushToastOptions {
  type?: ToastType;
  message: string;
  actionLabel?: string;
  onAction?: () => void | Promise<void>;
  durationMs?: number;
}

export type ConfirmVariant = 'danger' | 'warning' | 'primary';

export interface ConfirmDialogOptions {
  title: string;
  message: string;
  confirmLabel?: string;
  cancelLabel?: string;
  variant?: ConfirmVariant;
  onConfirm?: () => Promise<void> | void;
}

export interface ConfirmDialogState {
  title: string;
  message: string;
  confirmLabel: string;
  cancelLabel: string;
  variant: ConfirmVariant;
  busy: boolean;
  errorMessage: string;
  onConfirm?: () => Promise<void> | void;
}

const MAX_VISIBLE_TOASTS = 4;
const toastTimers = new Map<string, ReturnType<typeof setTimeout>>();
let toastSeq = 0;
let pendingConfirmResolve: ((confirmed: boolean) => void) | null = null;

function clearToastTimer(id: string): void {
  const timer = toastTimers.get(id);
  if (timer !== undefined) {
    clearTimeout(timer);
    toastTimers.delete(id);
  }
}

function extractConfirmErrorMessage(err: unknown): string {
  if (typeof err === 'string' && err.trim()) {
    return err.trim();
  }
  if (err && typeof err === 'object') {
    const maybeAxios = err as {
      response?: { data?: { error?: unknown; message?: unknown } };
      message?: unknown;
    };
    const apiError = maybeAxios.response?.data?.error;
    if (typeof apiError === 'string' && apiError.trim()) {
      return apiError.trim();
    }
    const apiMsg = maybeAxios.response?.data?.message;
    if (typeof apiMsg === 'string' && apiMsg.trim()) {
      return apiMsg.trim();
    }
    if (typeof maybeAxios.message === 'string' && maybeAxios.message.trim()) {
      return maybeAxios.message.trim();
    }
  }
  return '操作未能完成，请检查网络或稍后重试';
}

export const useUiStore = defineStore('ui', {
  state: () => ({
    captureDraft: '',
    captureDraftNonce: 0,
    highlightNoteId: '',
    highlightNonce: 0,
    isQuickCaptureFocused: false,
    isEditableFocused: false,
    focusCaptureNonce: 0,
    pendingFocusCapture: false,
    composerDraftReloadNonce: 0,
    toasts: [] as ToastItem[],
    confirmState: null as ConfirmDialogState | null,
  }),
  getters: {
    isInputFocused: (state) => state.isQuickCaptureFocused || state.isEditableFocused,
  },
  actions: {
    insertCaptureDraft(text: string) {
      this.captureDraft = text;
      this.captureDraftNonce++;
    },
    triggerHighlightNote(noteId: string) {
      this.highlightNoteId = noteId;
      this.highlightNonce++;
    },
    clearHighlightNote() {
      this.highlightNoteId = '';
    },
    setQuickCaptureFocused(focused: boolean) {
      this.isQuickCaptureFocused = focused;
    },
    setEditableFocused(focused: boolean) {
      this.isEditableFocused = focused;
    },
    requestFocusQuickCapture() {
      this.pendingFocusCapture = true;
      this.focusCaptureNonce++;
    },
    consumePendingFocusCapture(): boolean {
      const pending = this.pendingFocusCapture;
      this.pendingFocusCapture = false;
      return pending;
    },
    requestComposerDraftReload() {
      this.composerDraftReloadNonce++;
    },
    pushToast(options: PushToastOptions): string {
      const id = `toast-${++toastSeq}`;
      const durationMs =
        options.durationMs !== undefined
          ? options.durationMs
          : options.onAction
            ? 6000
            : 4000;

      while (this.toasts.length >= MAX_VISIBLE_TOASTS) {
        const oldest = this.toasts[0];
        if (!oldest) break;
        this.dismissToast(oldest.id);
      }

      const item: ToastItem = {
        id,
        type: options.type || 'info',
        message: options.message,
        actionLabel: options.actionLabel,
        onAction: options.onAction,
        durationMs,
      };
      this.toasts.push(item);

      if (durationMs > 0) {
        const timer = setTimeout(() => {
          toastTimers.delete(id);
          this.dismissToast(id);
        }, durationMs);
        toastTimers.set(id, timer);
      }

      return id;
    },
    dismissToast(id: string) {
      clearToastTimer(id);
      const idx = this.toasts.findIndex((item) => item.id === id);
      if (idx !== -1) {
        this.toasts.splice(idx, 1);
      }
    },
    clearToasts() {
      for (const id of Array.from(toastTimers.keys())) {
        clearToastTimer(id);
      }
      this.toasts = [];
    },
    openConfirm(options: ConfirmDialogOptions): Promise<boolean> {
      if (pendingConfirmResolve) {
        const prevResolve = pendingConfirmResolve;
        pendingConfirmResolve = null;
        this.confirmState = null;
        prevResolve(false);
      }

      this.confirmState = {
        title: options.title,
        message: options.message,
        confirmLabel: options.confirmLabel || '确认继续',
        cancelLabel: options.cancelLabel || '取消',
        variant: options.variant || 'primary',
        busy: false,
        errorMessage: '',
        onConfirm: options.onConfirm,
      };

      return new Promise<boolean>((resolve) => {
        pendingConfirmResolve = resolve;
      });
    },
    async resolveConfirm(confirmed: boolean): Promise<void> {
      const active = this.confirmState;
      if (!active) {
        if (pendingConfirmResolve) {
          const resolve = pendingConfirmResolve;
          pendingConfirmResolve = null;
          resolve(false);
        }
        return;
      }

      if (active.busy) {
        return;
      }

      if (!confirmed) {
        this.confirmState = null;
        const resolve = pendingConfirmResolve;
        pendingConfirmResolve = null;
        resolve?.(false);
        return;
      }

      if (active.onConfirm) {
        active.busy = true;
        active.errorMessage = '';
        try {
          await active.onConfirm();
          if (this.confirmState !== active) {
            return;
          }
          this.confirmState = null;
          const resolve = pendingConfirmResolve;
          pendingConfirmResolve = null;
          resolve?.(true);
        } catch (err: unknown) {
          if (this.confirmState !== active) {
            return;
          }
          active.busy = false;
          active.errorMessage = extractConfirmErrorMessage(err);
        }
        return;
      }

      this.confirmState = null;
      const resolve = pendingConfirmResolve;
      pendingConfirmResolve = null;
      resolve?.(true);
    },
    resetState() {
      this.captureDraft = '';
      this.captureDraftNonce = 0;
      this.highlightNoteId = '';
      this.highlightNonce = 0;
      this.isQuickCaptureFocused = false;
      this.isEditableFocused = false;
      this.focusCaptureNonce = 0;
      this.pendingFocusCapture = false;
      this.composerDraftReloadNonce = 0;
      this.clearToasts();
      this.confirmState = null;
      if (pendingConfirmResolve) {
        const resolve = pendingConfirmResolve;
        pendingConfirmResolve = null;
        resolve(false);
      }
    },
  },
});
