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

  <div v-else class="cl-card rounded-outer p-4 sm:p-5 transition-colors">
    <!-- 头部：标题、年份切换与折叠控制 -->
    <div class="flex items-center justify-between gap-2 flex-wrap">
      <div class="flex items-center gap-2 min-w-0">
        <Flame class="w-4 h-4 cl-accent-text shrink-0" aria-hidden="true" />
        <h3 class="text-sm font-semibold cl-text">记录热力图</h3>
        <span
          v-if="heatmap && heatmap.current_streak > 0"
          class="cl-alert-warning inline-flex items-center gap-1 px-2 py-0.5 rounded-control text-[11px] font-medium border cl-tabular"
        >
          连续 {{ heatmap.current_streak }} 天
        </span>
      </div>

      <div class="flex items-center gap-1.5">
        <div class="flex items-center rounded-inner cl-subtle border cl-border-soft px-1 py-0.5 text-xs">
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

    <div v-show="!collapsed" class="mt-3 space-y-3">
      <!-- 核心统计指标 -->
      <div v-if="heatmap" class="grid grid-cols-2 sm:grid-cols-4 gap-2 text-center">
        <div class="rounded-inner cl-subtle px-2.5 py-2">
          <div class="text-[11px] cl-text-muted">年度记事</div>
          <div class="text-sm font-bold cl-text cl-tabular mt-0.5">{{ heatmap.total_notes }}</div>
        </div>
        <div class="rounded-inner cl-subtle px-2.5 py-2">
          <div class="text-[11px] cl-text-muted">活跃天数</div>
          <div class="text-sm font-bold cl-text cl-tabular mt-0.5">{{ heatmap.active_days }} 天</div>
        </div>
        <div class="rounded-inner cl-subtle px-2.5 py-2">
          <div class="text-[11px] cl-text-muted">当前连击</div>
          <div class="text-sm font-bold cl-accent-text cl-tabular mt-0.5">{{ heatmap.current_streak }} 天</div>
        </div>
        <div class="rounded-inner cl-subtle px-2.5 py-2">
          <div class="text-[11px] cl-text-muted">最长连击</div>
          <div class="text-sm font-bold cl-text cl-tabular mt-0.5">{{ heatmap.longest_streak }} 天</div>
        </div>
      </div>

      <StatePanel
        v-if="weeks.length === 0"
        variant="empty"
        title="该年份暂无热力图记录"
        description="切换年份或回到记事首页开始记录"
      />

      <!-- 矩阵区域（支持横向平滑滚动） -->
      <div v-else class="overflow-x-auto pb-1">
        <div class="inline-block min-w-full">
          <!-- 月份标签行 -->
          <div class="flex items-center mb-1 pl-6 text-[10px] cl-text-muted select-none cl-tabular">
            <div
              v-for="(_col, colIdx) in weeks"
              :key="'m-' + colIdx"
              class="shrink-0 relative"
              :class="compact ? 'w-3.5 mr-[3px]' : 'w-3.5 mr-1'"
            >
              <span v-if="monthLabels[colIdx]" class="whitespace-nowrap absolute -top-0.5 left-0">
                {{ monthLabels[colIdx] }}
              </span>
            </div>
          </div>

          <div class="flex items-start pt-3">
            <!-- 星期纵轴标签 -->
            <div
              class="flex flex-col justify-between pr-1.5 text-[10px] cl-text-muted select-none shrink-0"
              :class="compact ? 'h-[98px]' : 'h-[104px]'"
            >
              <span class="leading-none">日</span>
              <span class="leading-none">三</span>
              <span class="leading-none">六</span>
            </div>

            <!-- 周列格子 -->
            <div class="flex">
              <div
                v-for="(week, wIdx) in weeks"
                :key="'w-' + wIdx"
                class="flex flex-col shrink-0"
                :class="compact ? 'gap-[3px] mr-[3px]' : 'gap-1 mr-1'"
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
                  class="rounded-[3px] transition-transform duration-150"
                  :class="[
                    compact ? 'w-3 h-3' : 'w-3.5 h-3.5',
                    !cell ? 'opacity-0 pointer-events-none' : 'cursor-pointer hover:scale-125',
                    cell && (notesStore.selectedDate === cell.date || selectedDayDetail?.date === cell.date)
                      ? 'ring-2 ring-[color:var(--cl-accent)] ring-offset-1 scale-110'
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
                  :aria-pressed="cell ? selectedDayDetail?.date === cell.date || notesStore.selectedDate === cell.date : undefined"
                ></button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 触控/非悬停点击详情摘要条 -->
      <div
        v-if="selectedDayDetail"
        class="rounded-inner cl-subtle border cl-border-soft px-3 py-2 flex items-center justify-between flex-wrap gap-2 text-xs"
      >
        <div class="min-w-0 flex items-center flex-wrap gap-x-2 gap-y-0.5 cl-tabular">
          <span class="font-semibold cl-accent-text">{{ selectedDayDetail.date }}</span>
          <span class="cl-text-secondary">
            {{ selectedDayDetail.notes_count }} 篇笔记 · {{ selectedDayDetail.reminders_count }} 项待办
            <span v-if="selectedDayDetail.completed_count > 0" class="cl-text-muted">
              (已完成 {{ selectedDayDetail.completed_count }})
            </span>
          </span>
        </div>
        <div class="flex items-center gap-1.5 shrink-0">
          <button
            v-if="!navigateToCalendar && notesStore.selectedDate === selectedDayDetail.date"
            type="button"
            @click="clearDateFilter"
            class="cl-btn-secondary cl-touch-target px-3 py-1.5 rounded-control text-xs font-medium"
          >
            取消筛选
          </button>
          <button
            v-else
            type="button"
            @click="applySelectedDayFilter"
            class="cl-btn-primary cl-touch-target px-3 py-1.5 rounded-control text-xs font-medium"
          >
            筛选当天记事
          </button>
        </div>
      </div>

      <!-- 底部图例与实时提示摘要 -->
      <div class="flex items-center justify-between flex-wrap gap-2 pt-1 text-[11px] cl-text-muted">
        <div class="truncate cl-tabular">
          <span v-if="hoveredDay" class="cl-text font-medium">
            {{ hoveredDay.date }} · {{ hoveredDay.notes_count }} 篇笔记 · {{ hoveredDay.reminders_count }} 项待办
            <span v-if="hoveredDay.completed_count > 0">(已完成 {{ hoveredDay.completed_count }})</span>
          </span>
          <span v-else-if="compact">近 {{ compactWeekCount }} 周足迹 · 点选格子查看当日统计与筛选</span>
          <span v-else>点选任意日期格子查看当日详情并筛选记事</span>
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
        class="fixed z-50 pointer-events-none px-3 py-2 rounded-inner cl-popover cl-text text-xs border whitespace-nowrap"
        :style="{ left: `${tooltipPos.x}px`, top: `${tooltipPos.y}px` }"
      >
        <div class="font-semibold cl-accent-text cl-tabular">{{ hoveredDay.date }}</div>
        <div class="text-[11px] cl-text-secondary mt-0.5 cl-tabular">
          笔记 {{ hoveredDay.notes_count }} 篇 · 待办 {{ hoveredDay.reminders_count }} 项
          <span v-if="hoveredDay.completed_count > 0" class="cl-accent-text">
            (已完成 {{ hoveredDay.completed_count }})
          </span>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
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
  }>(),
  { compact: false, navigateToCalendar: false }
);

const router = useRouter();
const calendarStore = useCalendarStore();
const notesStore = useNotesStore();
const uiStore = useUiStore();

const collapsed = ref(false);
const hoveredDay = ref<HeatmapDay | null>(null);
const selectedDayDetail = ref<HeatmapDay | null>(null);
const tooltipPos = ref({ x: 0, y: 0, visible: false });
const maxYear = new Date().getFullYear() + 1;
const compactWeekCount = 16;

onMounted(() => {
  if (!calendarStore.heatmap) {
    void calendarStore.fetchHeatmap();
  }
});

const heatmap = computed(() => calendarStore.heatmap);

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
      if (colIdx === 0 || !labels[colIdx - 1]) {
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

  // 在移动端、触屏或跨页跳转模式下先展示非悬停摘要条，由用户点击「筛选当天记事」触发筛选/跳转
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
