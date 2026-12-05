<template>
  <header class="cl-page-header mb-5 sm:mb-6">
    <div v-if="backTo" class="mb-1.5">
      <router-link
        :to="backTo"
        class="cl-btn-ghost cl-touch-target inline-flex items-center gap-1.5 px-2 -ml-2 rounded-control text-xs sm:text-sm font-medium cl-text-muted hover:cl-text transition-colors sm:min-h-0 sm:min-w-0"
      >
        <ArrowLeft class="w-4 h-4 shrink-0" aria-hidden="true" />
        <span>{{ backLabel || '返回' }}</span>
      </router-link>
    </div>

    <div class="flex flex-col sm:flex-row sm:items-end justify-between gap-3">
      <div class="min-w-0">
        <div class="flex items-center flex-wrap gap-2.5">
          <h1 class="text-[21px] sm:text-2xl font-semibold tracking-[-0.025em] cl-text leading-tight">
            {{ title }}
          </h1>
          <slot name="meta" />
        </div>
        <p v-if="subtitle" class="mt-1 text-xs sm:text-[13px] cl-text-muted leading-relaxed">
          {{ subtitle }}
        </p>
      </div>

      <div v-if="$slots.actions" class="flex flex-wrap items-center gap-2 shrink-0">
        <slot name="actions" />
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ArrowLeft } from 'lucide-vue-next';

defineProps<{
  title: string;
  subtitle?: string;
  backTo?: string;
  backLabel?: string;
}>();
</script>

<style>
:where(.cl-page-header .cl-touch-target) {
  min-height: 44px;
}

@media (min-width: 640px) {
  :where(.cl-page-header .cl-touch-target) {
    min-height: 0;
  }
}
</style>
