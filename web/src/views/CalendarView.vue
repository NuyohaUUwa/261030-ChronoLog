<template>
  <div class="max-w-5xl mx-auto px-4 py-5 md:py-6 space-y-5">
    <PageHeader
      title="时光日历"
      subtitle="通过年度热力图与双模月历回溯每日记事与待办"
    >
      <template #actions>
        <router-link
          to="/"
          class="cl-btn-secondary cl-touch-target inline-flex items-center justify-center gap-1.5 px-3.5 py-2 rounded-control text-xs sm:text-sm font-medium transition-colors"
        >
          <PenLine class="w-4 h-4 shrink-0" aria-hidden="true" />
          <span>返回记事首页</span>
        </router-link>
      </template>
    </PageHeader>

    <!-- 顶部：年度记录热力图 -->
    <ActivityHeatmap :compact="false" />

    <!-- 主区：桌面端左侧日历 + 右侧当日笔记流，移动端自然堆叠 -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
      <aside class="lg:col-span-5 lg:sticky lg:top-20">
        <DualCalendar />
      </aside>

      <section aria-label="日历筛选记事列表" class="lg:col-span-7 space-y-3.5 min-w-0">
        <div class="flex items-center justify-between gap-2 px-0.5 flex-wrap">
          <h2 class="text-sm font-semibold cl-text flex items-center gap-2 min-w-0">
            <span class="cl-tabular truncate">
              {{ notesStore.selectedDate ? `${notesStore.selectedDate} 的记录` : '全部历史记录' }}
            </span>
            <span class="text-xs cl-text-muted font-normal cl-tabular shrink-0">
              {{ notesStore.total }} 条
            </span>
          </h2>
          <button
            v-if="notesStore.selectedDate"
            type="button"
            @click="clearDateFilterWithUndo"
            class="cl-btn-ghost cl-touch-target px-2.5 py-1 rounded-control text-xs cl-accent-text hover:underline font-medium shrink-0"
          >
            查看全部日期
          </button>
        </div>

        <!-- 当前活动过滤器 -->
        <div
          v-if="notesStore.selectedDate || notesStore.selectedTag || notesStore.searchKeyword"
          class="flex items-center justify-between gap-2 cl-accent-soft border px-3.5 py-2 rounded-inner text-xs"
          :style="{ borderColor: 'var(--cl-border)' }"
        >
          <div class="flex items-center flex-wrap gap-2 min-w-0">
            <Filter class="w-3.5 h-3.5 cl-accent-text shrink-0" aria-hidden="true" />
            <span v-if="notesStore.selectedDate" class="font-medium cl-tabular">{{ notesStore.selectedDate }}</span>
            <span v-if="notesStore.selectedTag" class="font-medium truncate max-w-[160px]">
              #{{ notesStore.selectedTag }}
            </span>
            <span v-if="notesStore.searchKeyword" class="font-medium truncate max-w-[160px]">
              "{{ notesStore.searchKeyword }}"
            </span>
          </div>
          <button
            type="button"
            @click="clearAllFiltersWithUndo"
            class="cl-btn-ghost cl-touch-target px-2.5 py-1 rounded-control text-xs cl-accent-text underline font-medium shrink-0"
          >
            重置筛选
          </button>
        </div>

        <!-- 加载失败但已有卡片时的警告条 -->
        <div
          v-if="notesStore.errorMessage && notesStore.notes.length > 0"
          role="alert"
          class="cl-alert-warning border rounded-inner px-3.5 py-2.5 flex items-center justify-between gap-2 text-xs"
        >
          <div class="flex items-center gap-2 min-w-0">
            <AlertTriangle class="w-4 h-4 shrink-0" aria-hidden="true" />
            <span class="break-words">{{ notesStore.errorMessage }}</span>
          </div>
          <button
            type="button"
            @click="notesStore.retryFetch()"
            class="cl-btn-ghost cl-touch-target px-2.5 py-1 rounded-control underline font-semibold shrink-0"
          >
            重试加载
          </button>
        </div>

        <!-- 空白错误态 -->
        <StatePanel
          v-else-if="notesStore.errorMessage && notesStore.notes.length === 0"
          variant="error"
          title="加载日历记事失败"
          :description="notesStore.errorMessage"
          action-label="重试加载"
          @action="notesStore.retryFetch()"
        />

        <!-- 骨架屏 -->
        <StatePanel
          v-if="notesStore.loading && notesStore.notes.length === 0"
          variant="loading"
          skeleton-kind="cards"
          :skeleton-count="3"
          title="正在加载当日记事..."
        />

        <!-- 空态 -->
        <StatePanel
          v-else-if="!notesStore.loading && !notesStore.errorMessage && notesStore.notes.length === 0"
          variant="empty"
          :title="hasActiveFilters ? '当前筛选条件下暂无记录' : '还没有任何记事'"
          :description="
            hasActiveFilters
              ? '点击左侧日历有圆点标记的日期查看足迹，或重置筛选查看全部记录'
              : '前往记事首页写下第一条随手记或待办提醒'
          "
          :action-label="hasActiveFilters ? '查看全部记录' : '返回记事首页'"
          @action="handleEmptyAction"
        />

        <template v-if="notesStore.notes.length > 0">
          <div
            v-for="note in notesStore.notes"
            :key="note.id"
            class="cl-note-item"
          >
            <NoteCard :note="note" />
          </div>

          <div v-if="notesStore.notes.length < notesStore.total" class="pt-2 text-center">
            <button
              type="button"
              @click="notesStore.loadMore"
              :disabled="notesStore.loading"
              class="cl-btn-secondary cl-touch-target px-5 py-2 rounded-control text-xs sm:text-sm font-medium cl-tabular inline-flex items-center justify-center gap-1.5"
            >
              <Loader2 v-if="notesStore.loading" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
              <span>
                {{ notesStore.loading ? '正在加载...' : `加载更多（${notesStore.notes.length} / ${notesStore.total}）` }}
              </span>
            </button>
          </div>
        </template>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { AlertTriangle, Filter, Loader2, PenLine } from 'lucide-vue-next';
import { useNotesStore } from '../stores/notes';
import { useCalendarStore } from '../stores/calendar';
import { useUiStore } from '../stores/ui';
import PageHeader from '../components/ui/PageHeader.vue';
import StatePanel from '../components/ui/StatePanel.vue';
import ActivityHeatmap from '../components/ActivityHeatmap.vue';
import DualCalendar from '../components/DualCalendar.vue';
import NoteCard from '../components/NoteCard.vue';

const router = useRouter();
const notesStore = useNotesStore();
const calendarStore = useCalendarStore();
const uiStore = useUiStore();

const hasActiveFilters = computed(() => {
  return Boolean(notesStore.selectedDate || notesStore.selectedTag || notesStore.searchKeyword);
});

function clearDateFilterWithUndo() {
  const prevDate = notesStore.selectedDate;
  if (!prevDate) return;
  notesStore.setSelectedDate('');
  uiStore.pushToast({
    type: 'info',
    message: `已清除日期筛选（${prevDate}）`,
    actionLabel: '撤销',
    onAction: async () => {
      notesStore.$patch({ selectedDate: prevDate, page: 1 });
      await notesStore.fetchNotes();
    },
  });
}

function clearAllFiltersWithUndo() {
  const prevDate = notesStore.selectedDate;
  const prevTag = notesStore.selectedTag;
  const prevKeyword = notesStore.searchKeyword;
  if (!prevDate && !prevTag && !prevKeyword) return;

  notesStore.clearFilters();
  const isDateOnly = Boolean(prevDate && !prevTag && !prevKeyword);
  uiStore.pushToast({
    type: 'info',
    message: isDateOnly ? `已清除日期筛选（${prevDate}）` : '已清除筛选条件',
    actionLabel: '撤销',
    onAction: async () => {
      notesStore.$patch({
        selectedDate: prevDate,
        selectedTag: prevTag,
        searchKeyword: prevKeyword,
        page: 1,
      });
      await notesStore.fetchNotes();
    },
  });
}

function handleEmptyAction() {
  if (hasActiveFilters.value) {
    clearAllFiltersWithUndo();
  } else {
    void router.push('/');
  }
}

onMounted(() => {
  void notesStore.fetchNotes();
  void calendarStore.fetchHeatmap();
});
</script>
