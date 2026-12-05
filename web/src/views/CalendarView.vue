<template>
  <div class="max-w-5xl mx-auto px-4 py-5 md:py-6 space-y-5">
    <!-- 顶部：年度记录热力图 -->
    <ActivityHeatmap :compact="false" />

    <!-- 主区：桌面端左侧日历 + 右侧当日笔记流，移动端自然堆叠 -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
      <aside class="lg:col-span-5 lg:sticky lg:top-20">
        <DualCalendar />
      </aside>

      <main class="lg:col-span-7 space-y-3.5 min-w-0">
        <div class="flex items-center justify-between px-0.5">
          <h2 class="text-sm font-semibold cl-text flex items-center gap-2">
            <span class="tabular-nums">
              {{ notesStore.selectedDate ? `${notesStore.selectedDate} 的记录` : '全部历史记录' }}
            </span>
            <span class="text-xs cl-text-muted font-normal tabular-nums">{{ notesStore.total }} 条</span>
          </h2>
          <button
            v-if="notesStore.selectedDate"
            type="button"
            @click="notesStore.setSelectedDate('')"
            class="text-xs cl-accent-text hover:underline font-medium"
          >
            查看全部日期
          </button>
        </div>

        <!-- 当前活动过滤器 -->
        <div
          v-if="notesStore.selectedDate || notesStore.selectedTag || notesStore.searchKeyword"
          class="flex items-center justify-between cl-accent-soft border border-brand-500/25 px-3.5 py-2 rounded-xl text-xs"
        >
          <div class="flex items-center flex-wrap gap-2">
            <Filter class="w-3.5 h-3.5 cl-accent-text shrink-0" />
            <span v-if="notesStore.selectedDate" class="font-medium tabular-nums">{{ notesStore.selectedDate }}</span>
            <span v-if="notesStore.selectedTag" class="font-medium">#{{ notesStore.selectedTag }}</span>
            <span v-if="notesStore.searchKeyword" class="font-medium">"{{ notesStore.searchKeyword }}"</span>
          </div>
          <button
            type="button"
            @click="notesStore.clearFilters"
            class="text-xs cl-accent-text hover:opacity-80 underline font-medium shrink-0"
          >
            重置筛选
          </button>
        </div>

        <!-- 加载失败但已有卡片时的警告条 -->
        <div
          v-if="notesStore.errorMessage && notesStore.notes.length > 0"
          role="alert"
          class="bg-amber-500/12 border border-amber-500/30 rounded-xl px-3.5 py-2.5 flex items-center justify-between text-xs text-amber-800 dark:text-amber-300"
        >
          <div class="flex items-center gap-2 min-w-0">
            <AlertTriangle class="w-4 h-4 text-amber-600 dark:text-amber-400 shrink-0" />
            <span class="break-words">{{ notesStore.errorMessage }}</span>
          </div>
          <button
            type="button"
            @click="notesStore.retryFetch()"
            class="underline font-medium hover:opacity-80 shrink-0 ml-2"
          >
            重试
          </button>
        </div>

        <!-- 空白错误态 -->
        <div
          v-else-if="notesStore.errorMessage && notesStore.notes.length === 0"
          role="alert"
          class="cl-card rounded-2xl p-6 text-center space-y-3 border-red-500/25"
        >
          <AlertTriangle class="w-7 h-7 text-red-500 mx-auto" />
          <div class="text-sm font-medium text-red-600 dark:text-red-300">{{ notesStore.errorMessage }}</div>
          <button
            type="button"
            @click="notesStore.retryFetch()"
            class="px-4 py-1.5 bg-red-600 hover:bg-red-700 text-white text-xs font-medium rounded-lg transition-colors inline-flex items-center gap-1.5"
          >
            <RefreshCw class="w-3.5 h-3.5" />
            <span>重新加载</span>
          </button>
        </div>

        <!-- 骨架屏 -->
        <div v-if="notesStore.loading && notesStore.notes.length === 0" class="space-y-3.5">
          <div v-for="idx in 2" :key="idx" class="cl-card rounded-2xl p-5 space-y-3 animate-pulse">
            <div class="h-3 w-24 rounded cl-subtle"></div>
            <div class="h-3.5 w-full rounded cl-subtle"></div>
            <div class="h-3.5 w-3/4 rounded cl-subtle"></div>
          </div>
        </div>

        <!-- 空态 -->
        <div
          v-else-if="!notesStore.loading && !notesStore.errorMessage && notesStore.notes.length === 0"
          class="cl-card rounded-2xl p-10 text-center space-y-1.5"
        >
          <CalendarIcon class="w-6 h-6 cl-text-muted opacity-45 mx-auto" />
          <p class="text-sm font-medium cl-text">当日暂无记录</p>
          <p class="text-xs cl-text-muted">点击左侧日历有圆点标记的日期查看对应足迹</p>
        </div>

        <template v-if="notesStore.notes.length > 0">
          <NoteCard
            v-for="note in notesStore.notes"
            :key="note.id"
            :note="note"
          />

          <div v-if="notesStore.notes.length < notesStore.total" class="pt-2 text-center">
            <button
              type="button"
              @click="notesStore.loadMore"
              :disabled="notesStore.loading"
              class="px-5 py-2 cl-card hover:cl-subtle cl-text-secondary rounded-xl text-xs font-medium transition-colors tabular-nums"
            >
              {{ notesStore.loading ? '正在加载...' : `加载更多（${notesStore.notes.length} / ${notesStore.total}）` }}
            </button>
          </div>
        </template>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue';
import { AlertTriangle, Calendar as CalendarIcon, Filter, RefreshCw } from 'lucide-vue-next';
import { useNotesStore } from '../stores/notes';
import { useCalendarStore } from '../stores/calendar';
import ActivityHeatmap from '../components/ActivityHeatmap.vue';
import DualCalendar from '../components/DualCalendar.vue';
import NoteCard from '../components/NoteCard.vue';

const notesStore = useNotesStore();
const calendarStore = useCalendarStore();

onMounted(() => {
  void notesStore.fetchNotes();
  void calendarStore.fetchHeatmap();
});
</script>
