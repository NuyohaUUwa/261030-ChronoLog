<template>
  <Teleport to="body">
    <Transition name="cl-dialog">
      <div
        v-if="uiStore.confirmState"
        class="cl-dialog-backdrop fixed inset-0 z-50 flex items-end sm:items-center justify-center p-3 sm:p-4 bg-slate-950/50 backdrop-blur-[3px]"
        @click.self="onCancel"
        @keydown.esc.prevent="onCancel"
        @keydown.tab="onTabTrap"
      >
        <div
          ref="dialogRef"
          role="dialog"
          aria-modal="true"
          aria-labelledby="cl-confirm-title"
          aria-describedby="cl-confirm-desc"
          tabindex="-1"
          class="cl-popover w-full max-w-md rounded-outer p-5 sm:p-6 outline-none"
        >
        <div class="flex items-start gap-3">
          <div
            :class="[
              'w-10 h-10 rounded-[var(--cl-radius-inner,12px)] flex items-center justify-center shrink-0 border',
              iconContainerClass,
            ]"
            aria-hidden="true"
          >
            <AlertTriangle v-if="uiStore.confirmState.variant !== 'primary'" class="w-5 h-5" />
            <Info v-else class="w-5 h-5" />
          </div>
          <div class="min-w-0 flex-1">
            <h2 id="cl-confirm-title" class="text-base font-semibold cl-text leading-snug">
              {{ uiStore.confirmState.title }}
            </h2>
            <p id="cl-confirm-desc" class="mt-1.5 text-sm cl-text-secondary leading-relaxed break-words">
              {{ uiStore.confirmState.message }}
            </p>
          </div>
        </div>

        <div
          v-if="uiStore.confirmState.errorMessage"
          role="alert"
          class="cl-alert-danger mt-4 px-3 py-2 rounded-[var(--cl-radius-control,8px)] border text-xs leading-relaxed break-words"
        >
          {{ uiStore.confirmState.errorMessage }}
        </div>

        <div class="mt-5 flex flex-col-reverse sm:flex-row sm:justify-end gap-2">
          <button
            ref="cancelBtnRef"
            type="button"
            :disabled="uiStore.confirmState.busy"
            @click="onCancel"
            class="cl-btn-secondary cl-touch-target inline-flex items-center justify-center px-4 py-2 rounded-[var(--cl-radius-control,8px)] text-sm font-medium transition-colors disabled:opacity-50"
          >
            {{ uiStore.confirmState.cancelLabel }}
          </button>

          <button
            ref="confirmBtnRef"
            type="button"
            :disabled="uiStore.confirmState.busy"
            @click="onConfirm"
            :class="[
              confirmButtonClass,
              'cl-touch-target inline-flex items-center justify-center gap-1.5 px-4 py-2 rounded-[var(--cl-radius-control,8px)] text-sm font-medium transition-colors disabled:opacity-60',
            ]"
          >
            <Loader2 v-if="uiStore.confirmState.busy" class="w-4 h-4 animate-spin" aria-hidden="true" />
            <span>{{ uiStore.confirmState.busy ? '正在处理...' : uiStore.confirmState.confirmLabel }}</span>
          </button>
        </div>
      </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import { AlertTriangle, Info, Loader2 } from 'lucide-vue-next';
import { useUiStore } from '../../stores/ui';

const uiStore = useUiStore();
const dialogRef = ref<HTMLElement | null>(null);
const cancelBtnRef = ref<HTMLButtonElement | null>(null);
const confirmBtnRef = ref<HTMLButtonElement | null>(null);
let previouslyFocused: HTMLElement | null = null;

const iconContainerClass = computed(() => {
  const variant = uiStore.confirmState?.variant;
  if (variant === 'danger') return 'cl-alert-danger';
  if (variant === 'warning') return 'cl-alert-warning';
  return 'cl-alert-info';
});

const confirmButtonClass = computed(() => {
  const variant = uiStore.confirmState?.variant;
  if (variant === 'danger') return 'cl-btn-danger';
  return 'cl-btn-primary';
});

function getFocusableElements(): HTMLElement[] {
  const root = dialogRef.value;
  if (!root) return [];
  const candidates = root.querySelectorAll<HTMLElement>(
    'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"]):not([disabled])'
  );
  return Array.from(candidates).filter(
    (el) => el.offsetParent !== null || el === document.activeElement
  );
}

function onTabTrap(event: KeyboardEvent) {
  const focusable = getFocusableElements();
  if (focusable.length === 0) {
    event.preventDefault();
    dialogRef.value?.focus();
    return;
  }
  const first = focusable[0];
  const last = focusable[focusable.length - 1];
  const current = document.activeElement as HTMLElement | null;

  if (event.shiftKey) {
    if (!current || current === first || !dialogRef.value?.contains(current)) {
      event.preventDefault();
      last.focus();
    }
  } else if (!current || current === last || !dialogRef.value?.contains(current)) {
    event.preventDefault();
    first.focus();
  }
}

function onCancel() {
  if (uiStore.confirmState?.busy) return;
  void uiStore.resolveConfirm(false);
}

function onConfirm() {
  if (uiStore.confirmState?.busy) return;
  void uiStore.resolveConfirm(true);
}

watch(
  () => Boolean(uiStore.confirmState),
  (isOpen, wasOpen) => {
    if (isOpen && !wasOpen) {
      previouslyFocused =
        typeof document !== 'undefined' && document.activeElement instanceof HTMLElement
          ? document.activeElement
          : null;
      void nextTick(() => {
        if (cancelBtnRef.value) {
          cancelBtnRef.value.focus();
        } else {
          dialogRef.value?.focus();
        }
      });
    } else if (!isOpen && wasOpen) {
      const target = previouslyFocused;
      previouslyFocused = null;
      if (target && target.isConnected) {
        void nextTick(() => {
          target.focus();
        });
      }
    }
  }
);
</script>

<style>
:where(.cl-dialog-backdrop .cl-btn-primary) {
  background-color: var(--cl-accent-solid, #047857);
  color: var(--cl-accent-on-solid, #ffffff);
}

:where(.cl-dialog-backdrop .cl-btn-danger) {
  background-color: var(--cl-danger-solid, #dc2626);
  color: #ffffff;
}

:where(.cl-dialog-backdrop .cl-btn-secondary) {
  background-color: var(--cl-surface-subtle, #eff3f2);
  color: var(--cl-text-primary, #0f172a);
  border: 1px solid var(--cl-border, rgba(15, 23, 42, 0.1));
}

:where(.cl-dialog-backdrop .cl-alert-danger) {
  background-color: var(--cl-danger-bg, #fef2f2);
  border-color: var(--cl-danger-border, rgba(220, 38, 38, 0.28));
  color: var(--cl-danger-text, #b91c1c);
}

:where(.cl-dialog-backdrop .cl-alert-warning) {
  background-color: var(--cl-warning-bg, #fffbeb);
  border-color: var(--cl-warning-border, rgba(217, 119, 6, 0.3));
  color: var(--cl-warning-text, #92400e);
}

:where(.cl-dialog-backdrop .cl-alert-info) {
  background-color: var(--cl-info-bg, #f0f9ff);
  border-color: var(--cl-info-border, rgba(2, 132, 199, 0.28));
  color: var(--cl-info-text, #075985);
}

:where(.cl-dialog-backdrop .cl-touch-target) {
  min-height: 44px;
}

@media (min-width: 768px) {
  :where(.cl-dialog-backdrop .cl-touch-target) {
    min-height: 38px;
  }
}

.cl-dialog-enter-active,
.cl-dialog-leave-active {
  transition: opacity var(--cl-duration-fast, 150ms) var(--cl-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}

.cl-dialog-enter-from,
.cl-dialog-leave-to {
  opacity: 0;
}

@media (prefers-reduced-motion: reduce) {
  .cl-dialog-enter-active,
  .cl-dialog-leave-active {
    transition-duration: 0.01ms;
  }
}
</style>
