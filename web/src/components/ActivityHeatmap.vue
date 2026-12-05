<template>
  <div class="cl-card rounded-2xl p-4 sm:p-5 transition-colors">
    <!-- 头部：标题、年份切换与折叠控制 -->
    <div class="flex items-center justify-between gap-2 flex-wrap">
      <div class="flex items-center space-x-2">
        <Flame class="w-4 h-4 cl-accent-text shrink-0" />
        <h3 class="text-sm font-semibold cl-text">记录热力图</h3>
        <span
          v-if="heatmap && heatmap.current_streak > 0"
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-[11px] font-medium bg-amber-500/12 text-amber-700 dark:text-amber-300 border border-amber-500/25 tabular-nums"
        >
          连续 {{ heatmap.current_streak }} 天
        </span>
      </div>

      <div class="flex items-center space-x-1.5">
        <div class="flex items-center rounded-xl cl-subtle border cl-border-soft px-1 py-0.5 text-xs">
          <button
            type="button"
            @click="changeYear(-1)"
            :disabled="calendarStore.heatmapLoading"
            class="p-1 rounded-lg cl-text-muted hover:cl-text disabled:opacity-40 transition-colors"
            title="上一年"
          >
            <ChevronLeft class="w-3.5 h-3.5" />
          </button>
          <span class="px-1.5 font-semibold cl-text tabular-nums">{{ calendarStore.heatmapYear }}</span>
          <button
            type="button"
            @click="changeYear(1)"
            :disabled="calendarStore.heatmapLoading || calendarStore.heatmapYear >= maxYear"
            class="p-1 rounded-lg cl-text-muted hover:cl-text disabled:opacity-40 transition-colors"
            title="下一年"
          >
            <ChevronRight class="w-3.5 h-3.5" />
          </button>
        </div>

        <button
          v-if="compact"
          type="button"
          @click="collapsed = !collapsed"
          class="p-1.5 rounded-lg cl-subtle cl-text-muted hover:cl-text transition-colors"
          :title="collapsed ? '展开热力图' : '收起热力图'"
        >
          <ChevronDown class="w-3.5 h-3.5 transition-transform" :class="{ '-rotate-90': collapsed }" />
        </button>
      </div>
    </div>

    <div v-show="!collapsed" class="mt-3 space-y-3">
      <!-- 核心统计指标 -->
      <div v-if="heatmap" class="grid grid-cols-2 sm:grid-cols-4 gap-2 text-center">
        <div class="rounded-xl cl-subtle px-2.5 py-1.5">
          <div class="text-[10px] cl-text-muted">年度记事</div>
          <div class="text-sm font-bold cl-text tabular-nums">{{ heatmap.total_notes }}</div>
        </div>
        <div class="rounded-xl cl-subtle px-2.5 py-1.5">
          <div class="text-[10px] cl-text-muted">活跃天数</div>
          <div class="text-sm font-bold cl-text tabular-nums">{{ heatmap.active_days }} 天</div>
        </div>
        <div class="rounded-xl cl-subtle px-2.5 py-1.5">
          <div class="text-[10px] cl-text-muted">当前连击</div>
          <div class="text-sm font-bold cl-accent-text tabular-nums">{{ heatmap.current_streak }} 天</div>
        </div>
        <div class="rounded-xl cl-subtle px-2.5 py-1.5">
          <div class="text-[10px] cl-text-muted">最长连击</div>
          <div class="text-sm font-bold cl-text tabular-nums">{{ heatmap.longest_streak }} 天</div>
        </div>
      </div>

      <div v-if="calendarStore.heatmapLoading && !heatmap" class="py-6 text-center text-xs cl-text-muted">
        正在加载年度热力图...
      </div>

      <!-- 矩阵区域（支持横向平滑滚动） -->
      <div v-else-if="weeks.length > 0" class="overflow-x-auto pb-1">
        <div class="inline-block min-w-full">
          <!-- 月份标签行 -->
          <div class="flex items-center mb-1 pl-6 text-[10px] cl-text-muted select-none">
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
                  @click="cell && selectDay(cell.date)"
                  @mouseenter="cell && onHoverDay(cell, $event)"
                  @mousemove="cell && onMoveDay($event)"
                  @mouseleave="hoveredDay = null"
                  @focus="cell && onFocusDay(cell)"
                  @blur="hoveredDay = null"
                  class="rounded-[3px] transition-all duration-150 focus:outline-none"
                  :class="[
                    compact ? 'w-3 h-3' : 'w-3.5 h-3.5',
                    !cell ? 'opacity-0 pointer-events-none' : 'cursor-pointer hover:scale-125',
                    cell && notesStore.selectedDate === cell.date
                      ? 'ring-2 ring-brand-500 ring-offset-1 dark:ring-offset-slate-900 scale-110'
                      : '',
                  ]"
                  :style="cell ? { backgroundColor: levelColor(cell.level) } : undefined"
                  :aria-label="cell ? `${cell.date}: ${cell.notes_count} 篇笔记` : undefined"
                ></button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部图例与实时悬浮提示摘要 -->
      <div class="flex items-center justify-between flex-wrap gap-2 pt-1 text-[11px] cl-text-muted">
        <div class="truncate">
          <span v-if="hoveredDay" class="cl-text font-medium">
            {{ hoveredDay.date }} · {{ hoveredDay.notes_count }} 篇笔记 · {{ hoveredDay.reminders_count }} 项待办
            <span v-if="hoveredDay.completed_count > 0">(已完成 {{ hoveredDay.completed_count }})</span>
          </span>
          <span v-else-if="compact">近 {{ compactWeekCount }} 周足迹 · 点击格子筛选日期</span>
          <span v-else>点击任意日期格子即可联动筛选当日笔记</span>
        </div>

        <div class="flex items-center space-x-1 shrink-0">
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
        class="fixed z-50 pointer-events-none px-3 py-2 rounded-xl bg-slate-900/95 text-slate-100 text-xs shadow-xl border border-slate-700/80 whitespace-nowrap"
        :style="{ left: `${tooltipPos.x}px`, top: `${tooltipPos.y}px` }"
      >
        <div class="font-semibold text-emerald-300">{{ hoveredDay.date }}</div>
        <div class="text-[11px] text-slate-200 mt-0.5">
          笔记 {{ hoveredDay.notes_count }} 篇 · 待办 {{ hoveredDay.reminders_count }} 项
          <span v-if="hoveredDay.completed_count > 0" class="text-emerald-400">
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

const collapsed = ref(false);
const hoveredDay = ref<HeatmapDay | null>(null);
const tooltipPos = ref({ x: 0, y: 0, visible: false });
const maxYear = new Date().getFullYear() + 1;
const compactWeekCount = 16;

onMounted(() => {
  if (!calendarStore.heatmap) {
    calendarStore.fetchHeatmap();
  }
});

const heatmap = computed(() => calendarStore.heatmap);

function changeYear(delta: number) {
  const target = calendarStore.heatmapYear + delta;
  if (target < 1970 || target > maxYear) return;
  calendarStore.fetchHeatmap(target);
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
      // Avoid crowding adjacent month labels in compact mode
      if (colIdx === 0 || !labels[colIdx - 1]) {
        labels[colIdx] = `${Number(monthPart)}月`;
      }
      lastMonth = monthPart;
    }
  });
  return labels;
});

function selectDay(dateStr: string) {
  if (props.navigateToCalendar) {
    notesStore.setSelectedDate(dateStr);
    void router.push('/calendar');
    return;
  }
  if (notesStore.selectedDate === dateStr) {
    notesStore.setSelectedDate('');
  } else {
    notesStore.setSelectedDate(dateStr);
  }
}

function updateTooltipPosition(event: MouseEvent) {
  const pad = 14;
  const x = Math.min(window.innerWidth - 240, event.clientX + pad);
  const y = Math.max(12, event.clientY - 52);
  tooltipPos.value = { x, y, visible: true };
}

function onHoverDay(day: HeatmapDay, event: MouseEvent) {
  hoveredDay.value = day;
  updateTooltipPosition(event);
}

function onMoveDay(event: MouseEvent) {
  if (hoveredDay.value) {
    updateTooltipPosition(event);
  }
}

function onFocusDay(day: HeatmapDay) {
  hoveredDay.value = day;
  tooltipPos.value.visible = false;
}
</script>
