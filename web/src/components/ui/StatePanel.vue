<template>
  <!-- 加载骨架态 -->
  <div
    v-if="variant === 'loading'"
    role="status"
    aria-live="polite"
    class="cl-state-loading"
  >
    <span class="sr-only">{{ title || '正在加载内容，请稍候...' }}</span>

    <div
      v-if="skeletonKind === 'heatmap'"
      class="cl-card rounded-[var(--cl-radius-outer,16px)] p-4 sm:p-5 min-h-[220px] flex flex-col justify-between gap-4"
    >
      <div class="flex items-center justify-between gap-3">
        <div class="h-4 w-36 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
        <div class="h-7 w-28 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
      </div>
      <div class="grid grid-cols-12 gap-1.5 flex-1 items-center">
        <div
          v-for="col in 12"
          :key="col"
          class="h-24 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse"
        />
      </div>
      <div class="flex items-center justify-between">
        <div class="h-3 w-44 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
        <div class="h-3 w-20 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
      </div>
    </div>

    <div
      v-else-if="skeletonKind === 'calendar'"
      class="cl-card rounded-[var(--cl-radius-outer,16px)] p-4 sm:p-5 min-h-[340px] space-y-4"
    >
      <div class="flex items-center justify-between">
        <div class="h-5 w-28 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
        <div class="flex items-center gap-2">
          <div class="h-9 w-9 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
          <div class="h-9 w-14 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
          <div class="h-9 w-9 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
        </div>
      </div>
      <div class="grid grid-cols-7 gap-2">
        <div
          v-for="cell in 35"
          :key="cell"
          class="h-10 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse"
        />
      </div>
    </div>

    <div v-else-if="skeletonKind === 'list'" class="space-y-2.5">
      <div
        v-for="idx in skeletonCount"
        :key="idx"
        class="cl-card rounded-[var(--cl-radius-inner,12px)] p-3.5 min-h-[64px] flex items-center justify-between gap-3"
      >
        <div class="space-y-2 flex-1 min-w-0">
          <div class="h-4 w-2/3 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
          <div class="h-3 w-1/3 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
        </div>
        <div class="h-6 w-14 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse shrink-0" />
      </div>
    </div>

    <div v-else class="space-y-4">
      <div
        v-for="idx in skeletonCount"
        :key="idx"
        class="cl-card rounded-[var(--cl-radius-outer,16px)] p-4 sm:p-5 min-h-[144px] space-y-3"
      >
        <div class="flex items-center justify-between gap-3">
          <div class="h-4 w-32 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
          <div class="h-4 w-16 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
        </div>
        <div class="space-y-2 pt-1">
          <div class="h-4 w-full rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
          <div class="h-4 w-5/6 rounded-[var(--cl-radius-control,8px)] cl-subtle animate-pulse" />
        </div>
        <div class="flex items-center gap-2 pt-1">
          <div class="h-5 w-14 rounded-full cl-subtle animate-pulse" />
          <div class="h-5 w-16 rounded-full cl-subtle animate-pulse" />
        </div>
      </div>
    </div>
  </div>

  <!-- 错误状态 -->
  <div
    v-else-if="variant === 'error'"
    role="alert"
    class="cl-state-panel cl-alert-danger rounded-[var(--cl-radius-outer,16px)] border p-4 sm:p-5"
  >
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div class="flex items-start gap-3 min-w-0">
        <AlertCircle class="w-5 h-5 shrink-0 mt-0.5" aria-hidden="true" />
        <div class="min-w-0">
          <p class="text-sm font-semibold leading-snug">
            {{ title || '数据加载失败' }}
          </p>
          <p v-if="description" class="mt-1 text-xs sm:text-sm opacity-90 leading-relaxed break-words">
            {{ description }}
          </p>
        </div>
      </div>
      <button
        v-if="actionLabel"
        type="button"
        @click="$emit('action')"
        class="cl-btn-secondary cl-touch-target shrink-0 inline-flex items-center justify-center gap-1.5 px-3.5 py-2 rounded-[var(--cl-radius-control,8px)] text-xs sm:text-sm font-medium transition-colors"
      >
        <RefreshCw class="w-3.5 h-3.5" aria-hidden="true" />
        <span>{{ actionLabel }}</span>
      </button>
    </div>
  </div>

  <!-- 空状态 -->
  <div
    v-else
    class="cl-state-panel cl-card rounded-[var(--cl-radius-outer,16px)] p-6 sm:p-8 text-center"
  >
    <div class="mx-auto w-11 h-11 rounded-[var(--cl-radius-inner,12px)] cl-subtle flex items-center justify-center cl-text-muted mb-3">
      <Inbox class="w-5 h-5" aria-hidden="true" />
    </div>
    <p class="text-sm sm:text-base font-semibold cl-text">
      {{ title || '暂无内容' }}
    </p>
    <p v-if="description" class="mt-1.5 text-xs sm:text-sm cl-text-muted leading-relaxed max-w-md mx-auto break-words">
      {{ description }}
    </p>
    <div v-if="$slots.default" class="mt-3">
      <slot />
    </div>
    <div v-if="actionLabel" class="mt-4 flex justify-center">
      <button
        type="button"
        @click="$emit('action')"
        class="cl-btn-primary cl-touch-target inline-flex items-center justify-center gap-1.5 px-4 py-2 rounded-[var(--cl-radius-control,8px)] text-sm font-medium transition-colors"
      >
        {{ actionLabel }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { AlertCircle, Inbox, RefreshCw } from 'lucide-vue-next';

withDefaults(
  defineProps<{
    variant: 'empty' | 'loading' | 'error';
    title?: string;
    description?: string;
    actionLabel?: string;
    skeletonKind?: 'cards' | 'list' | 'heatmap' | 'calendar';
    skeletonCount?: number;
  }>(),
  {
    skeletonKind: 'cards',
    skeletonCount: 3,
  }
);

defineEmits<{
  (e: 'action'): void;
}>();
</script>

<style>
:where(.cl-state-panel.cl-alert-danger) {
  background-color: var(--cl-danger-bg, #fef2f2);
  border-color: var(--cl-danger-border, rgba(220, 38, 38, 0.28));
  color: var(--cl-danger-text, #b91c1c);
}

:where(.cl-state-panel .cl-btn-primary) {
  background-color: var(--cl-accent-solid, #047857);
  color: var(--cl-accent-on-solid, #ffffff);
}

:where(.cl-state-panel .cl-btn-secondary) {
  background-color: var(--cl-surface-solid, #ffffff);
  color: var(--cl-text-primary, #0f172a);
  border: 1px solid var(--cl-border, rgba(15, 23, 42, 0.1));
}

:where(.cl-state-panel .cl-touch-target) {
  min-height: 44px;
}

@media (min-width: 768px) {
  :where(.cl-state-panel .cl-touch-target) {
    min-height: 36px;
  }
}
</style>
