<template>
  <div
    class="cl-toast-region fixed z-40 pointer-events-none flex flex-col gap-2"
    role="region"
    aria-label="操作反馈通知"
    aria-live="polite"
  >
    <TransitionGroup name="cl-toast">
      <div
        v-for="toast in uiStore.toasts"
        :key="toast.id"
        :class="[
          'cl-toast-item pointer-events-auto flex items-center gap-2.5 px-3.5 py-2.5 rounded-[var(--cl-radius-inner,12px)] border shadow-lg',
          alertClass(toast.type),
        ]"
      >
        <component :is="iconFor(toast.type)" class="w-4 h-4 shrink-0" aria-hidden="true" />
        <p class="text-xs sm:text-sm font-medium leading-snug flex-1 min-w-0 break-words">
          {{ toast.message }}
        </p>

        <button
          v-if="toast.actionLabel && toast.onAction"
          type="button"
          :disabled="busyIds.has(toast.id)"
          @click="handleAction(toast)"
          class="cl-btn-ghost cl-touch-target shrink-0 px-2.5 py-1.5 rounded-[var(--cl-radius-control,8px)] text-xs font-semibold underline underline-offset-2 disabled:opacity-50"
        >
          {{ busyIds.has(toast.id) ? '处理中...' : toast.actionLabel }}
        </button>

        <button
          type="button"
          @click="uiStore.dismissToast(toast.id)"
          aria-label="关闭通知"
          title="关闭通知"
          class="cl-btn-ghost cl-touch-target shrink-0 inline-flex items-center justify-center rounded-[var(--cl-radius-control,8px)] opacity-80 hover:opacity-100"
        >
          <X class="w-4 h-4" />
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue';
import { AlertCircle, AlertTriangle, CheckCircle2, Info, X } from 'lucide-vue-next';
import { ToastItem, ToastType, useUiStore } from '../../stores/ui';

const uiStore = useUiStore();
const busyIds = reactive(new Set<string>());

function alertClass(type: ToastType): string {
  if (type === 'error') return 'cl-alert-danger';
  return `cl-alert-${type}`;
}

function iconFor(type: ToastType) {
  switch (type) {
    case 'success':
      return CheckCircle2;
    case 'warning':
      return AlertTriangle;
    case 'error':
      return AlertCircle;
    default:
      return Info;
  }
}

async function handleAction(toast: ToastItem) {
  if (!toast.onAction || busyIds.has(toast.id)) return;
  busyIds.add(toast.id);
  try {
    await toast.onAction();
    uiStore.dismissToast(toast.id);
  } catch (err) {
    console.error('Toast 操作执行失败', err);
    uiStore.pushToast({
      type: 'error',
      message: '撤销或恢复操作未成功，请刷新后重试',
    });
  } finally {
    busyIds.delete(toast.id);
  }
}
</script>

<style>
:where(.cl-toast-region) {
  left: 0.75rem;
  right: 0.75rem;
  bottom: calc(4.25rem + env(safe-area-inset-bottom, 0px) + var(--cl-keyboard-inset, 0px));
}

@media (min-width: 768px) {
  :where(.cl-toast-region) {
    left: auto;
    right: 1.5rem;
    bottom: 1.5rem;
    width: 100%;
    max-width: 24rem;
  }
}

:where(.cl-toast-item.cl-alert-success) {
  background-color: var(--cl-success-bg, #ecfdf5);
  border-color: var(--cl-success-border, rgba(5, 150, 105, 0.28));
  color: var(--cl-success-text, #065f46);
}

:where(.cl-toast-item.cl-alert-warning) {
  background-color: var(--cl-warning-bg, #fffbeb);
  border-color: var(--cl-warning-border, rgba(217, 119, 6, 0.3));
  color: var(--cl-warning-text, #92400e);
}

:where(.cl-toast-item.cl-alert-danger) {
  background-color: var(--cl-danger-bg, #fef2f2);
  border-color: var(--cl-danger-border, rgba(220, 38, 38, 0.28));
  color: var(--cl-danger-text, #b91c1c);
}

:where(.cl-toast-item.cl-alert-info) {
  background-color: var(--cl-info-bg, #f0f9ff);
  border-color: var(--cl-info-border, rgba(2, 132, 199, 0.28));
  color: var(--cl-info-text, #075985);
}

:where(.cl-toast-item .cl-touch-target) {
  min-width: 44px;
  min-height: 44px;
}

@media (min-width: 768px) {
  :where(.cl-toast-item .cl-touch-target) {
    min-width: 32px;
    min-height: 32px;
  }
}

.cl-toast-enter-active,
.cl-toast-leave-active {
  transition:
    opacity var(--cl-duration-base, 200ms) var(--cl-ease-out, cubic-bezier(0.16, 1, 0.3, 1)),
    transform var(--cl-duration-base, 200ms) var(--cl-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}

.cl-toast-enter-from,
.cl-toast-leave-to {
  opacity: 0;
  transform: translateY(8px);
}

@media (prefers-reduced-motion: reduce) {
  .cl-toast-enter-active,
  .cl-toast-leave-active {
    transition-duration: 0.01ms;
  }
  .cl-toast-enter-from,
  .cl-toast-leave-to {
    transform: none;
  }
}
</style>
