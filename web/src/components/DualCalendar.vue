<template>
  <StatePanel
    v-if="calendarStore.loading && !hasLoadedOnce"
    variant="loading"
    skeleton-kind="calendar"
    title="正在加载双模月历..."
  />

  <div v-else class="cl-card rounded-outer p-4 transition-colors">
    <!-- 日历头部 -->
    <div class="flex items-center justify-between gap-2 mb-3.5">
      <div class="flex items-center gap-2 min-w-0">
        <CalendarIcon class="w-4 h-4 cl-accent-text shrink-0" aria-hidden="true" />
        <h3 class="text-sm font-semibold cl-text cl-tabular truncate">
          {{ calendarStore.year }} 年 {{ calendarStore.month }} 月
        </h3>
        <Loader2
          v-if="calendarStore.loading"
          class="w-3.5 h-3.5 animate-spin cl-text-muted shrink-0"
          aria-label="正在刷新月历数据"
        />
      </div>

      <div class="flex items-center gap-1 shrink-0">
        <button
          type="button"
          @click="prevMonth"
          :disabled="calendarStore.loading"
          class="cl-btn-ghost cl-touch-target md:w-8 md:h-8 rounded-control flex items-center justify-center cl-text-muted hover:cl-text transition-colors"
          title="上个月"
          aria-label="上个月"
        >
          <ChevronLeft class="w-4 h-4" aria-hidden="true" />
        </button>
        <button
          type="button"
          @click="resetToday"
          :disabled="calendarStore.loading"
          class="cl-btn-secondary cl-touch-target md:h-8 px-2.5 rounded-control text-xs font-medium transition-colors"
          title="回到今天"
          aria-label="回到今天"
        >
          今天
        </button>
        <button
          type="button"
          @click="nextMonth"
          :disabled="calendarStore.loading"
          class="cl-btn-ghost cl-touch-target md:w-8 md:h-8 rounded-control flex items-center justify-center cl-text-muted hover:cl-text transition-colors"
          title="下个月"
          aria-label="下个月"
        >
          <ChevronRight class="w-4 h-4" aria-hidden="true" />
        </button>
      </div>
    </div>

    <!-- 星期表头 -->
    <div class="grid grid-cols-7 gap-1 text-center text-[11px] font-medium cl-text-muted mb-1.5">
      <span>日</span>
      <span>一</span>
      <span>二</span>
      <span>三</span>
      <span>四</span>
      <span>五</span>
      <span>六</span>
    </div>

    <!-- 日期网格（移动端 >=44px 行高，360px 零溢出） -->
    <div class="grid grid-cols-7 gap-1">
      <button
        v-for="(day, idx) in daysInMonth"
        :key="idx"
        type="button"
        :disabled="!day.dateStr"
        :tabindex="day.dateStr ? 0 : -1"
        :aria-hidden="!day.dateStr ? 'true' : undefined"
        :aria-label="day.dateStr ? `${day.dateStr}${day.hasNote ? ' 有记录' : ''}${day.hasReminder ? ' 有待办' : ''}` : undefined"
        :aria-pressed="day.dateStr ? notesStore.selectedDate === day.dateStr : undefined"
        @click="day.dateStr && selectDate(day.dateStr)"
        class="relative w-full min-h-[44px] sm:aspect-square flex flex-col items-center justify-center rounded-inner text-xs cl-tabular transition-colors select-none"
        :class="[
          !day.dateStr ? 'opacity-0 cursor-default pointer-events-none' : 'cursor-pointer',
          day.dateStr && notesStore.selectedDate === day.dateStr
            ? 'cl-btn-primary font-semibold shadow-sm'
            : day.isToday
              ? 'font-bold cl-accent-soft cl-accent-text ring-1 ring-[color:var(--cl-accent)]'
              : 'cl-text-secondary hover:cl-subtle',
        ]"
      >
        <span>{{ day.dayNum }}</span>

        <!-- 标记指示器 -->
        <div class="flex items-center gap-0.5 mt-0.5 h-1.5">
          <span
            v-if="day.hasNote"
            class="w-1.5 h-1.5 rounded-full"
            :style="{
              backgroundColor:
                notesStore.selectedDate === day.dateStr
                  ? 'var(--cl-accent-on-solid)'
                  : 'var(--cl-accent)',
            }"
            title="当日有记录"
          ></span>
          <span
            v-if="day.hasReminder"
            class="w-1.5 h-1.5 rounded-full"
            :style="{
              backgroundColor:
                notesStore.selectedDate === day.dateStr
                  ? '#fde68a'
                  : 'var(--cl-warning-text)',
            }"
            title="当日有待办提醒"
          ></span>
        </div>
      </button>
    </div>

    <!-- 图例与清除 -->
    <div class="mt-4 pt-3 border-t cl-border-soft flex items-center justify-between flex-wrap gap-2 text-[11px] cl-text-muted">
      <div class="flex items-center gap-3">
        <div class="flex items-center gap-1.5">
          <span class="w-2 h-2 rounded-full" :style="{ backgroundColor: 'var(--cl-accent)' }"></span>
          <span>打卡足迹</span>
        </div>
        <div class="flex items-center gap-1.5">
          <span class="w-2 h-2 rounded-full" :style="{ backgroundColor: 'var(--cl-warning-text)' }"></span>
          <span>备忘提醒</span>
        </div>
      </div>
      <button
        v-if="notesStore.selectedDate"
        type="button"
        @click="clearDateWithUndo"
        class="cl-btn-ghost cl-touch-target px-2 py-1 rounded-control cl-accent-text hover:underline font-medium"
      >
        清除过滤
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { Calendar as CalendarIcon, ChevronLeft, ChevronRight, Loader2 } from 'lucide-vue-next';
import { useCalendarStore } from '../stores/calendar';
import { useNotesStore } from '../stores/notes';
import { useUiStore } from '../stores/ui';
import StatePanel from './ui/StatePanel.vue';

const calendarStore = useCalendarStore();
const notesStore = useNotesStore();
const uiStore = useUiStore();
const hasLoadedOnce = ref(
  calendarStore.activeDates.length > 0 || calendarStore.reminderDates.length > 0
);

watch(
  () => calendarStore.loading,
  (loading) => {
    if (!loading) {
      hasLoadedOnce.value = true;
    }
  }
);

onMounted(async () => {
  await calendarStore.fetchSummary();
  hasLoadedOnce.value = true;
});

function prevMonth() {
  let y = calendarStore.year;
  let m = calendarStore.month - 1;
  if (m < 1) {
    m = 12;
    y--;
  }
  void calendarStore.fetchSummary(y, m);
}

function nextMonth() {
  let y = calendarStore.year;
  let m = calendarStore.month + 1;
  if (m > 12) {
    m = 1;
    y++;
  }
  void calendarStore.fetchSummary(y, m);
}

function resetToday() {
  const now = new Date();
  void calendarStore.fetchSummary(now.getFullYear(), now.getMonth() + 1);
  const todayStr = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
  notesStore.setSelectedDate(todayStr);
}

function selectDate(dateStr: string) {
  if (notesStore.selectedDate === dateStr) {
    clearDateWithUndo();
  } else {
    notesStore.setSelectedDate(dateStr);
  }
}

function clearDateWithUndo() {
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

const daysInMonth = computed(() => {
  const y = calendarStore.year;
  const m = calendarStore.month;
  const firstDay = new Date(y, m - 1, 1).getDay();
  const lastDate = new Date(y, m, 0).getDate();
  const today = new Date();
  const todayStr = `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, '0')}-${String(today.getDate()).padStart(2, '0')}`;

  const days = [];
  for (let i = 0; i < firstDay; i++) {
    days.push({ dayNum: '', dateStr: '', hasNote: false, hasReminder: false, isToday: false });
  }

  for (let d = 1; d <= lastDate; d++) {
    const dStr = `${y}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}`;
    const hasNote = calendarStore.activeDates.includes(dStr);
    const remItem = calendarStore.reminderDates.find((r) => r.date === dStr);
    const hasReminder = !!remItem && remItem.has_pending;
    const isToday = dStr === todayStr;

    days.push({
      dayNum: d,
      dateStr: dStr,
      hasNote,
      hasReminder,
      isToday,
    });
  }

  return days;
});
</script>
