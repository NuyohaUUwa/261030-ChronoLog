<template>
  <div class="max-w-5xl mx-auto px-4 py-6 space-y-6">
    <!-- 顶部：W-E02 时光记事热力图 -->
    <ActivityHeatmap :compact="false" />

    <!-- 中部：双模月度日历 -->
    <DualCalendar />

    <!-- 当日笔记流 -->
    <div class="space-y-4">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-semibold cl-text flex items-center space-x-2">
          <span>{{ notesStore.selectedDate ? `${notesStore.selectedDate} 的足迹记录` : '全部历史足迹记录' }}</span>
          <span class="text-xs cl-text-muted font-normal">({{ notesStore.notes.length }} 条)</span>
        </h3>
        <button
          v-if="notesStore.selectedDate"
          type="button"
          @click="notesStore.setSelectedDate('')"
          class="text-xs cl-accent-text hover:underline font-medium"
        >
          查看所有日期
        </button>
      </div>

      <!-- 当前活动过滤器横幅 -->
      <div
        v-if="notesStore.selectedDate || notesStore.selectedTag || notesStore.searchKeyword"
        class="flex items-center justify-between cl-accent-soft border border-brand-500/30 px-4 py-2 rounded-xl text-xs"
      >
        <div class="flex items-center flex-wrap gap-2">
          <Filter class="w-3.5 h-3.5 cl-accent-text" />
          <span>当前筛选:</span>
          <span v-if="notesStore.selectedDate" class="font-semibold">{{ notesStore.selectedDate }}</span>
          <span v-if="notesStore.selectedTag" class="font-semibold">#{{ notesStore.selectedTag }}</span>
          <span v-if="notesStore.searchKeyword" class="font-semibold">"{{ notesStore.searchKeyword }}"</span>
        </div>
        <button
          type="button"
          @click="notesStore.clearFilters"
          class="text-xs cl-accent-text hover:opacity-80 underline font-medium shrink-0"
        >
          重置筛选
        </button>
      </div>

      <!-- 加载失败但已有卡片时的浮动警告条 -->
      <div
        v-if="notesStore.errorMessage && notesStore.notes.length > 0"
        class="bg-amber-500/15 border border-amber-500/30 rounded-xl px-4 py-2.5 flex items-center justify-between text-xs text-amber-700 dark:text-amber-300"
      >
        <div class="flex items-center space-x-2">
          <AlertTriangle class="w-4 h-4 text-amber-500 shrink-0" />
          <span>{{ notesStore.errorMessage }}</span>
        </div>
        <button
          type="button"
          @click="notesStore.retryFetch()"
          class="underline font-medium hover:opacity-80 shrink-0 ml-2"
        >
          重试加载
        </button>
      </div>

      <!-- 异常提示横幅 -->
      <div
        v-else-if="notesStore.errorMessage && notesStore.notes.length === 0"
        class="bg-red-500/10 border border-red-500/30 rounded-2xl p-6 text-center space-y-3"
      >
        <AlertTriangle class="w-8 h-8 text-red-500 mx-auto" />
        <div class="text-sm font-medium text-red-600 dark:text-red-300">{{ notesStore.errorMessage }}</div>
        <button
          @click="notesStore.retryFetch()"
          class="px-4 py-1.5 bg-red-600 hover:bg-red-700 text-white text-xs font-medium rounded-lg transition-colors inline-flex items-center space-x-1.5 shadow-sm"
        >
          <RotateCcw class="w-3.5 h-3.5" />
          <span>重新加载</span>
        </button>
      </div>

      <div v-if="notesStore.loading && notesStore.notes.length === 0" class="py-12 text-center cl-text-muted text-sm">
        正在加载日历足迹...
      </div>

      <div v-if="!notesStore.loading && !notesStore.errorMessage && notesStore.notes.length === 0" class="cl-card rounded-2xl p-8 text-center cl-text-muted text-sm">
        所选日期暂无笔记打卡或待办提醒
      </div>

      <template v-if="notesStore.notes.length > 0">
        <NoteCard
          v-for="note in notesStore.notes"
          :key="note.id"
          :note="note"
        />

        <div v-if="notesStore.notes.length < notesStore.total" class="pt-2 text-center">
          <button
            @click="notesStore.loadMore"
            :disabled="notesStore.loading"
            class="px-5 py-2.5 cl-card hover:opacity-90 cl-text-secondary rounded-xl text-xs font-medium transition-all"
          >
            {{ notesStore.loading ? '正在加载...' : `加载更多 (已展示 ${notesStore.notes.length} / 共 ${notesStore.total} 条)` }}
          </button>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue';
import { AlertTriangle, RotateCcw, Filter } from 'lucide-vue-next';
import { useNotesStore } from '../stores/notes';
import { useCalendarStore } from '../stores/calendar';
import ActivityHeatmap from '../components/ActivityHeatmap.vue';
import DualCalendar from '../components/DualCalendar.vue';
import NoteCard from '../components/NoteCard.vue';

const notesStore = useNotesStore();
const calendarStore = useCalendarStore();

onMounted(() => {
  notesStore.fetchNotes();
  calendarStore.fetchHeatmap();
});
</script>
