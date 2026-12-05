<template>
  <StatePanel
    v-if="calendarStore.heatmapLoading && !heatmap"
    variant="loading"
    skeleton-kind="heatmap"
    title="正在加载年度记录热力图..."
  />

  <StatePanel
    v-else-if="!calendarStore.heatmapLoading && !heatmap"
    variant="error"
    title="记录热力图加载失败"
    description="暂时无法获取年度统计数据，请检查网络后重试"
    action-label="重试加载"
    @action="calendarStore.fetchHeatmap()"
  />

  <section v-else aria-label="年度足迹热力图" class="cl-card rounded-outer p-4 sm:p-5 transition-colors">
    <!-- 顶部一行：标题 + 内联核心指标 + 年份切换（告别臃肿大色块） -->
    <div class="flex items-center justify-between gap-3 flex-wrap">
      <div class="flex items-center flex-wrap gap-x-3 gap-y-1 min-w-0">
        <div class="flex items-center gap-1.5">
          <Flame class="w-4 h-4 cl-accent-text shrink-0" aria-hidden="true" />
          <h2 class="text-sm font-semibold cl-text">年度足迹</h2>
        </div>

        <div
          v-if="heatmap"
          class="hidden md:flex items-center gap-3 text-xs cl-text-muted cl-tabular"
        >
          <span>年度 <strong class="cl-text font-semibold">{{ heatmap.total_notes }}</strong> 篇</span>
          <span class="opacity-40">·</span>
          <span>活跃 <strong class="cl-text font-semibold">{{ heatmap.active_days }}</strong> 天</span>
          <span class="opacity-40">·</span>
          <span>当前连击 <strong class="cl-accent-text font-semibold">{{ heatmap.current_streak }}</strong> 天</span>
          <span class="opacity-40">·</span>
          <span>最长 <strong class="cl-text font-semibold">{{ heatmap.longest_streak }}</strong> 天</span>
        </div>
      </div>

      <div class="flex items-center gap-1.5 shrink-0">
        <div class="flex items-center rounded-control cl-subtle px-0.5 py-0.5 text-xs">
          <button
            type="button"
            @click="changeYear(-1)"
            :disabled="calendarStore.heatmapLoading"
            class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control flex items-center justify-center cl-text-muted hover:cl-text disabled:opacity-40 transition-colors"
            title="上一年"
            aria-label="查看上一年热力图"
          >
            <ChevronLeft class="w-3.5 h-3.5" aria-hidden="true" />
          </button>
          <span class="px-2 font-semibold cl-text cl-tabular">{{ calendarStore.heatmapYear }}</span>
          <button
            type="button"
            @click="changeYear(1)"
            :disabled="calendarStore.heatmapLoading || calendarStore.heatmapYear >= maxYear"
            class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control flex items-center justify-center cl-text-muted hover:cl-text disabled:opacity-40 transition-colors"
            title="下一年"
            aria-label="查看下一年热力图"
          >
            <ChevronRight class="w-3.5 h-3.5" aria-hidden="true" />
          </button>
        </div>

        <button
          v-if="compact"
          type="button"
          @click="collapsed = !collapsed"
          class="cl-btn-secondary cl-touch-target md:w-8 md:h-8 rounded-control flex items-center justify-center cl-text-muted hover:cl-text transition-colors"
          :title="collapsed ? '展开热力图' : '收起热力图'"
          :aria-label="collapsed ? '展开热力图' : '收起热力图'"
          :aria-expanded="!collapsed"
        >
          <ChevronDown
            class="w-3.5 h-3.5 transition-transform duration-200"
            :class="{ '-rotate-90': collapsed }"
            aria-hidden="true"
          />
        </button>
      </div>
    </div>

    <div v-show="!collapsed" class="mt-3.5 space-y-3">
      <!-- 移动端紧凑细线指标条 -->
      <div
        v-if="heatmap"
        class="md:hidden grid grid-cols-4 divide-x cl-border-soft py-1.5 rounded-inner cl-subtle text-center cl-tabular"
      >
        <div class="px-1">
          <div class="text-[10px] cl-text-muted">记事</div>
          <div class="text-xs font-semibold cl-text">{{ heatmap.total_notes }}</div>
        </div>
        <div class="px-1">
          <div class="text-[10px] cl-text-muted">活跃</div>
          <div class="text-xs font-semibold cl-text">{{ heatmap.active_days }}天</div>
        </div>
        <div class="px-1">
          <div class="text-[10px] cl-text-muted">连击</div>
          <div class="text-xs font-semibold cl-accent-text">{{ heatmap.current_streak }}天</div>
        </div>
        <div class="px-1">
          <div class="text-[10px] cl-text-muted">最长</div>
          <div class="text-xs font-semibold cl-text">{{ heatmap.longest_streak }}天</div>
        </div>
      </div>

      <StatePanel
        v-if="weeks.length === 0"
        variant="empty"
        title="该年份暂无热力图记录"
        description="切换年份或回到记事首页开始记录"
      />

      <!-- 矩阵区域：桌面端 CSS Grid 自适应 100% 宽度零横向滚动条；移动端横向可滑动并自动定位最新月份 -->
      <div
        v-else
        ref="scrollContainerRef"
        class="overflow-x-auto lg:overflow-x-visible pb-1"
      >
        <div class="min-w-[740px] lg:min-w-0 w-full">
          <div class="flex items-stretch gap-2">
            <!-- 星期纵轴标签（与 7 行热力格像素级精确对齐） -->
            <div class="pt-5 grid grid-rows-7 gap-[3px] text-[10px] cl-text-muted select-none shrink-0 items-center leading-none">
              <span>日</span>
              <span aria-hidden="true"></span>
              <span aria-hidden="true"></span>
              <span>三</span>
              <span aria-hidden="true"></span>
              <span aria-hidden="true"></span>
              <span>六</span>
            </div>

            <!-- 月份 + 53 周自适配栅格 -->
            <div class="flex-1 min-w-0">
              <!-- 月份标签行 -->
              <div
                class="grid gap-[3px] mb-1.5 text-[10px] cl-text-muted select-none cl-tabular h-3.5"
                :style="{ gridTemplateColumns: `repeat(${weeks.length}, minmax(0, 1fr))` }"
              >
                <div
                  v-for="(_col, colIdx) in weeks"
                  :key="'m-' + colIdx"
                  class="relative overflow-visible"
                >
                  <span v-if="monthLabels[colIdx]" class="whitespace-nowrap absolute top-0 left-0">
                    {{ monthLabels[colIdx] }}
                  </span>
                </div>
              </div>

              <!-- 周列网格 -->
              <div
                class="grid gap-[3px]"
                :style="{ gridTemplateColumns: `repeat(${weeks.length}, minmax(0, 1fr))` }"
              >
                <div
                  v-for="(week, wIdx) in weeks"
                  :key="'w-' + wIdx"
                  class="grid grid-rows-7 gap-[3px]"
                >
                  <button
                    v-for="(cell, dIdx) in week"
                    :key="'c-' + wIdx + '-' + dIdx"
                    type="button"
                    :disabled="!cell"
                    :tabindex="cell ? 0 : -1"
                    :aria-hidden="!cell ? 'true' : undefined"
                    @click="cell && onCellTap(cell, $event)"
                    @mouseenter="cell && onHoverDay(cell, $event)"
                    @mousemove="cell && onMoveDay($event)"
                    @mouseleave="hoveredDay = null; tooltipPos.visible = false"
                    @focus="cell && onFocusDay(cell)"
                    @blur="hoveredDay = null; tooltipPos.visible = false"
                    class="w-full aspect-square max-h-[15px] rounded-[3px] transition-transform duration-150"
                    :class="[
                      !cell ? 'opacity-0 pointer-events-none' : 'cursor-pointer hover:scale-125',
                      cell && isCellSelected(cell.date)
                        ? 'ring-2 ring-[color:var(--cl-accent)] ring-offset-1 scale-110 z-10'
                        : '',
                    ]"
                    :style="
                      cell
                        ? {
                            backgroundColor: levelColor(cell.level),
                            '--tw-ring-offset-color': 'var(--cl-surface)',
                          }
                        : undefined
                    "
                    :aria-label="cell ? `${cell.date}: ${cell.notes_count} 篇笔记，${cell.reminders_count} 项待办` : undefined"
                    :aria-pressed="cell ? isCellSelected(cell.date) : undefined"
                  ></button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 触控/非悬停点击详情摘要条 -->
      <div
        v-if="selectedDayDetail"
        class="rounded-inner cl-subtle px-3 py-2 flex items-center justify-between flex-wrap gap-2 text-xs"
      >
        <div class="min-w-0 flex items-center flex-wrap gap-x-2 gap-y-0.5 cl-tabular">
          <span class="font-semibold cl-accent-text">{{ selectedDayDetail.date }}</span>
          <span class="cl-text-secondary">
            {{ selectedDayDetail.notes_count }} 篇笔记 · {{ selectedDayDetail.reminders_count }} 项待办
            <span v-if="selectedDayDetail.completed_count > 0" class="cl-text-muted">
              （已完成 {{ selectedDayDetail.completed_count }}）
            </span>
          </span>
        </div>
        <div class="flex items-center gap-1.5 shrink-0">
          <button
            v-if="emitOnly"
            type="button"
            @click="applySelectedDayFilter"
            class="cl-btn-primary cl-touch-target md:min-h-0 px-3 py-1 rounded-control text-xs font-medium"
          >
            定位当日剖析
          </button>
          <button
            v-else-if="!navigateToCalendar && notesStore.selectedDate === selectedDayDetail.date"
            type="button"
            @click="clearDateFilter"
            class="cl-btn-secondary cl-touch-target md:min-h-0 px-3 py-1 rounded-control text-xs font-medium"
          >
            取消筛选
          </button>
          <button
            v-else
            type="button"
            @click="applySelectedDayFilter"
            class="cl-btn-primary cl-touch-target md:min-h-0 px-3 py-1 rounded-control text-xs font-medium"
          >
            筛选当天记事
          </button>
        </div>
      </div>

      <!-- 底部静谧提示与图例 -->
      <div class="flex items-center justify-between flex-wrap gap-2 text-[11px] cl-text-muted">
        <div class="truncate cl-tabular">
          <span v-if="hoveredDay" class="cl-text font-medium">
            {{ hoveredDay.date }} · {{ hoveredDay.notes_count }} 篇笔记 · {{ hoveredDay.reminders_count }} 项待办
            <span v-if="hoveredDay.completed_count > 0">（已完成 {{ hoveredDay.completed_count }}）</span>
          </span>
          <span v-else>点选任意日期格子可与下方统计剖析联动</span>
        </div>

        <div class="flex items-center gap-1 shrink-0">
          <span>少</span>
          <span
            v-for="lv in [0, 1, 2, 3, 4]"
            :key="lv"
            class="w-2.5 h-2.5 rounded-[2px] inline-block"
            :style="{ backgroundColor: levelColor(lv) }"
          ></span>
          <span>多</span>
        </div>
      </div>
    </div>

    <!-- 桌面端悬浮 Tooltip -->
    <Teleport to="body">
      <div
        v-if="hoveredDay && tooltipPos.visible"
        class="fixed z-50 pointer-events-none px-3 py-2 rounded-inner cl-popover cl-text text-xs whitespace-nowrap"
        :style="{ left: `${tooltipPos.x}px`, top: `${tooltipPos.y}px` }"
      >
        <div class="font-semibold cl-accent-text cl-tabular">{{ hoveredDay.date }}</div>
        <div class="text-[11px] cl-text-secondary mt-0.5 cl-tabular">
          笔记 {{ hoveredDay.notes_count }} 篇 · 待办 {{ hoveredDay.reminders_count }} 项
          <span v-if="hoveredDay.completed_count > 0" class="cl-accent-text">
            （已完成 {{ hoveredDay.completed_count }}）
          </span>
        </div>
      </div>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { Flame, ChevronLeft, ChevronRight, ChevronDown } from 'lucide-vue-next';
import { HeatmapDay } from '../api/client';
import { useCalendarStore } from '../stores/calendar';
import { useNotesStore } from '../stores/notes';
import { useUiStore } from '../stores/ui';
import StatePanel from './ui/StatePanel.vue';

const props = withDefaults(
  defineProps<{
    compact?: boolean;
    navigateToCalendar?: boolean;
    emitOnly?: boolean;
    selectedDate?: string;
  }>(),
  {
    compact: false,
    navigateToCalendar: false,
    emitOnly: false,
    selectedDate: undefined,
  }
);

const emit = defineEmits<{
  (e: 'select-date', date: string): void;
}>();

const router = useRouter();
const calendarStore = useCalendarStore();
const notesStore = useNotesStore();
const uiStore = useUiStore();

const scrollContainerRef = ref<HTMLElement | null>(null);
const collapsed = ref(false);
const hoveredDay = ref<HeatmapDay | null>(null);
const selectedDayDetail = ref<HeatmapDay | null>(null);
const tooltipPos = ref({ x: 0, y: 0, visible: false });
const maxYear = new Date().getFullYear() + 1;
const compactWeekCount = 16;

function scrollHeatmapToLatestOnNarrow() {
  void nextTick(() => {
    const el = scrollContainerRef.value;
    if (!el || typeof window === 'undefined' || window.innerWidth >= 1024) return;
    el.scrollLeft = el.scrollWidth;
  });
}

onMounted(() => {
  if (!calendarStore.heatmap) {
    void calendarStore.fetchHeatmap();
  } else {
    scrollHeatmapToLatestOnNarrow();
  }
});

const heatmap = computed(() => calendarStore.heatmap);

watch(
  () => heatmap.value?.year,
  () => {
    scrollHeatmapToLatestOnNarrow();
  }
);

function isCellSelected(date: string): boolean {
  if (props.selectedDate !== undefined) {
    return props.selectedDate === date;
  }
  return notesStore.selectedDate === date || selectedDayDetail.value?.date === date;
}

function changeYear(delta: number) {
  const target = calendarStore.heatmapYear + delta;
  if (target < 1970 || target > maxYear) return;
  selectedDayDetail.value = null;
  void calendarStore.fetchHeatmap(target);
}

function levelColor(level: number): string {
  const clamped = Math.max(0, Math.min(4, level));
  return `var(--cl-heatmap-${clamped})`;
}

const weeks = computed<Array<Array<HeatmapDay | null>>>(() => {
  const days = heatmap.value?.days || [];
  if (days.length === 0) return [];

  let targetDays = days;
  if (props.compact) {
    const now = new Date();
    const isCurrentYear = heatmap.value?.year === now.getFullYear();
    const todayStr = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
    const endIdx = isCurrentYear
      ? Math.max(0, days.findIndex((d) => d.date === todayStr))
      : days.length - 1;
    const windowDays = compactWeekCount * 7;
    const sliceEnd = (endIdx >= 0 ? endIdx : days.length - 1) + 1;
    const sliceStart = Math.max(0, sliceEnd - windowDays);
    targetDays = days.slice(sliceStart, sliceEnd);
  }

  if (targetDays.length === 0) return [];

  const firstParts = targetDays[0].date.split('-').map(Number);
  const firstWeekday = new Date(firstParts[0], firstParts[1] - 1, firstParts[2]).getDay();

  const cols: Array<Array<HeatmapDay | null>> = [];
  let currentCol: Array<HeatmapDay | null> = Array.from({ length: firstWeekday }, () => null);

  for (const day of targetDays) {
    currentCol.push(day);
    if (currentCol.length === 7) {
      cols.push(currentCol);
      currentCol = [];
    }
  }
  if (currentCol.length > 0) {
    while (currentCol.length < 7) {
      currentCol.push(null);
    }
    cols.push(currentCol);
  }
  return cols;
});

const monthLabels = computed<Record<number, string>>(() => {
  const labels: Record<number, string> = {};
  let lastMonth = '';
  weeks.value.forEach((col, colIdx) => {
    const firstValid = col.find((c): c is HeatmapDay => c !== null);
    if (!firstValid) return;
    const monthPart = firstValid.date.slice(5, 7);
    if (monthPart !== lastMonth) {
      if (colIdx === 0 || (!labels[colIdx - 1] && !labels[colIdx - 2])) {
        labels[colIdx] = `${Number(monthPart)}月`;
      }
      lastMonth = monthPart;
    }
  });
  return labels;
});

function isTouchOrNarrowInteraction(event?: MouseEvent): boolean {
  if (typeof window === 'undefined') return false;
  if (window.innerWidth < 768) return true;
  if (typeof window.matchMedia === 'function' && window.matchMedia('(hover: none)').matches) {
    return true;
  }
  const pointerEvent = event as (MouseEvent & { pointerType?: string }) | undefined;
  return pointerEvent?.pointerType === 'touch';
}

function onCellTap(day: HeatmapDay, event: MouseEvent) {
  selectedDayDetail.value = day;

  if (props.emitOnly) {
    emit('select-date', day.date);
    return;
  }

  if (props.navigateToCalendar || isTouchOrNarrowInteraction(event)) {
    return;
  }

  if (notesStore.selectedDate === day.date) {
    clearDateFilter();
  } else {
    notesStore.setSelectedDate(day.date);
  }
}

function applySelectedDayFilter() {
  if (!selectedDayDetail.value) return;
  const targetDate = selectedDayDetail.value.date;
  if (props.emitOnly) {
    emit('select-date', targetDate);
    const el = document.getElementById('date-deep-dive');
    el?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    return;
  }
  notesStore.setSelectedDate(targetDate);
  if (props.navigateToCalendar) {
    void router.push('/calendar');
  }
}

function clearDateFilter() {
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

function updateTooltipPosition(event: MouseEvent) {
  const pad = 14;
  const x = Math.min(window.innerWidth - 240, event.clientX + pad);
  const y = Math.max(12, event.clientY - 52);
  tooltipPos.value = { x, y, visible: true };
}

function onHoverDay(day: HeatmapDay, event: MouseEvent) {
  if (isTouchOrNarrowInteraction(event)) return;
  hoveredDay.value = day;
  updateTooltipPosition(event);
}

function onMoveDay(event: MouseEvent) {
  if (hoveredDay.value && !isTouchOrNarrowInteraction(event)) {
    updateTooltipPosition(event);
  }
}

function onFocusDay(day: HeatmapDay) {
  hoveredDay.value = day;
  tooltipPos.value.visible = false;
}
</script>
