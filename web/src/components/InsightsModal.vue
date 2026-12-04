<template>
  <Teleport to="body">
    <div
      v-if="uiStore.showInsights"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/65 backdrop-blur-sm"
      @click.self="uiStore.closeInsights"
    >
      <div
        class="cl-card-solid rounded-3xl w-full max-w-2xl overflow-hidden shadow-2xl border cl-border"
        role="dialog"
        aria-modal="true"
        aria-labelledby="insights-modal-title"
      >
        <!-- 弹窗头部 -->
        <div class="px-5 py-4 cl-card-header flex items-center justify-between">
          <div class="flex items-center space-x-2">
            <Sparkles class="w-4 h-4 cl-accent-text" />
            <h3 id="insights-modal-title" class="text-sm font-semibold cl-text">足迹能量站 & 成就徽章馆</h3>
          </div>
          <div class="flex items-center space-x-1.5">
            <button
              type="button"
              @click="calendarStore.fetchInsights()"
              :disabled="calendarStore.insightsLoading"
              class="p-1.5 rounded-lg cl-text-muted hover:cl-text cl-subtle transition-colors"
              title="刷新统计"
              aria-label="刷新统计"
            >
              <RotateCcw class="w-3.5 h-3.5" :class="{ 'animate-spin': calendarStore.insightsLoading }" />
            </button>
            <button
              type="button"
              @click="uiStore.closeInsights"
              class="p-1.5 rounded-lg cl-text-muted hover:cl-text cl-subtle transition-colors"
              aria-label="关闭"
            >
              <X class="w-4 h-4" />
            </button>
          </div>
        </div>

        <div class="p-5 sm:p-6 space-y-5 max-h-[84vh] overflow-y-auto">
          <div v-if="calendarStore.insightsLoading && !insights" class="py-14 text-center space-y-2">
            <div class="w-7 h-7 border-2 border-brand-500 border-t-transparent rounded-full animate-spin mx-auto"></div>
            <div class="text-xs cl-text-muted">正在凝练你的时光洞察...</div>
          </div>

          <template v-else-if="insights">
            <!-- 个人画像横幅 -->
            <div class="rounded-2xl p-5 bg-gradient-to-br from-brand-600 via-emerald-600 to-teal-700 text-white shadow-lg relative overflow-hidden">
              <div class="absolute -right-8 -top-8 w-36 h-36 rounded-full bg-white/10 blur-xl pointer-events-none"></div>
              <div class="relative flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
                <div class="space-y-1.5">
                  <div class="text-[11px] uppercase tracking-wider text-emerald-100/90 font-medium">
                    个人记录画像称号
                  </div>
                  <div class="text-2xl font-bold tracking-tight flex items-center space-x-2">
                    <span>{{ insights.persona_title }}</span>
                    <span class="text-xl">✨</span>
                  </div>
                  <div class="text-xs text-emerald-50/90 flex items-center flex-wrap gap-x-3 gap-y-1">
                    <span>⏰ 黄金记录时段：{{ peakHourText }}</span>
                    <span>🔥 当前连击：{{ insights.current_streak }} 天</span>
                  </div>
                </div>

                <div class="flex items-center space-x-3 shrink-0 bg-white/15 backdrop-blur-sm rounded-2xl px-4 py-2.5 border border-white/20">
                  <div class="text-center">
                    <div class="text-lg font-bold tabular-nums">{{ unlockedCount }} / {{ insights.badges.length }}</div>
                    <div class="text-[10px] text-emerald-100">已点亮徽章</div>
                  </div>
                </div>
              </div>
            </div>

            <!-- 核心指标网格 -->
            <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
              <div class="cl-subtle rounded-2xl p-3.5 border cl-border-soft">
                <div class="text-[11px] cl-text-muted">总笔记数</div>
                <div class="text-xl font-bold cl-text mt-1 tabular-nums">{{ insights.total_notes }}</div>
                <div class="text-[10px] cl-text-muted mt-0.5">活跃 {{ insights.active_days }} 天</div>
              </div>

              <div class="cl-subtle rounded-2xl p-3.5 border cl-border-soft">
                <div class="text-[11px] cl-text-muted">累计沉淀字数</div>
                <div class="text-xl font-bold cl-text mt-1 tabular-nums">{{ insights.total_words }}</div>
                <div class="text-[10px] cl-text-muted mt-0.5">最长连击 {{ insights.longest_streak }} 天</div>
              </div>

              <div class="cl-subtle rounded-2xl p-3.5 border cl-border-soft">
                <div class="text-[11px] cl-text-muted">待办完成率</div>
                <div class="text-xl font-bold cl-accent-text mt-1 tabular-nums">{{ insights.completion_rate }}%</div>
                <div class="text-[10px] cl-text-muted mt-0.5">
                  {{ insights.reminders_completed }} / {{ insights.reminders_total }} 项
                </div>
              </div>

              <div class="cl-subtle rounded-2xl p-3.5 border cl-border-soft">
                <div class="text-[11px] cl-text-muted">时光胶囊</div>
                <div class="text-xl font-bold text-amber-600 dark:text-amber-300 mt-1 tabular-nums">
                  {{ insights.time_capsule_total }}
                </div>
                <div class="text-[10px] cl-text-muted mt-0.5">
                  封印 {{ insights.time_capsule_locked }} · 已开 {{ insights.time_capsule_unlocked }}
                </div>
              </div>
            </div>

            <!-- 心情气象分布条形图 -->
            <div class="cl-subtle rounded-2xl p-4 border cl-border-soft space-y-3">
              <div class="flex items-center justify-between">
                <h4 class="text-xs font-semibold cl-text flex items-center space-x-1.5">
                  <span>🌦️</span>
                  <span>心情气象分布</span>
                </h4>
                <span class="text-[11px] cl-text-muted">共 {{ totalMoodCount }} 条带心情记录</span>
              </div>

              <div v-if="moodBars.length === 0" class="py-3 text-center text-xs cl-text-muted">
                发布笔记时选择心情气象，即可在此点亮情绪光谱
              </div>

              <div v-else class="space-y-2.5">
                <div v-for="bar in moodBars" :key="bar.id" class="space-y-1">
                  <div class="flex items-center justify-between text-xs">
                    <span class="cl-text-secondary font-medium">{{ bar.emoji }} {{ bar.label }}</span>
                    <span class="cl-text-muted tabular-nums">{{ bar.count }} 次 ({{ bar.percent }}%)</span>
                  </div>
                  <div class="w-full h-2 rounded-full bg-slate-200/70 dark:bg-slate-700/60 overflow-hidden">
                    <div
                      class="h-full rounded-full transition-all duration-500"
                      :style="{ width: `${bar.percent}%`, backgroundColor: bar.color }"
                    ></div>
                  </div>
                </div>
              </div>
            </div>

            <!-- 6 枚互动成就徽章墙 -->
            <div class="space-y-3">
              <div class="flex items-center justify-between">
                <h4 class="text-xs font-semibold cl-text flex items-center space-x-1.5">
                  <Award class="w-4 h-4 text-amber-500" />
                  <span>成就徽章墙 (点击徽章查看详情)</span>
                </h4>
                <span class="text-[11px] cl-text-muted">{{ unlockedCount }} / {{ insights.badges.length }} 已达成</span>
              </div>

              <div class="grid grid-cols-2 sm:grid-cols-3 gap-3">
                <button
                  v-for="badge in insights.badges"
                  :key="badge.id"
                  type="button"
                  @click="selectedBadge = badge"
                  class="text-left rounded-2xl p-3.5 border transition-all relative overflow-hidden group"
                  :class="
                    badge.unlocked
                      ? 'bg-gradient-to-br from-amber-500/12 via-emerald-500/10 to-teal-500/10 border-amber-400/50 shadow-sm hover:shadow-md'
                      : 'cl-subtle cl-border-soft opacity-75 hover:opacity-100'
                  "
                >
                  <div class="flex items-start justify-between gap-2">
                    <div
                      class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0 transition-transform group-hover:scale-105"
                      :class="
                        badge.unlocked
                          ? 'bg-gradient-to-tr from-amber-500 to-emerald-500 text-white shadow-md shadow-amber-500/20'
                          : 'bg-slate-200/80 dark:bg-slate-700/70 cl-text-muted'
                      "
                    >
                      <component :is="resolveBadgeIcon(badge.icon)" class="w-4 h-4" />
                    </div>
                    <span
                      class="px-1.5 py-0.5 rounded-full text-[10px] font-semibold"
                      :class="
                        badge.unlocked
                          ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                          : 'cl-card-solid cl-text-muted'
                      "
                    >
                      {{ badge.unlocked ? '已解锁' : `${badge.progress}/${badge.target}` }}
                    </span>
                  </div>

                  <div class="mt-2.5">
                    <div class="text-xs font-semibold cl-text">{{ badge.name }}</div>
                    <div class="text-[11px] cl-text-muted mt-0.5 line-clamp-2">{{ badge.description }}</div>
                  </div>

                  <!-- 进度条 -->
                  <div class="mt-2.5 w-full h-1.5 rounded-full bg-slate-200/80 dark:bg-slate-700/70 overflow-hidden">
                    <div
                      class="h-full rounded-full transition-all duration-500"
                      :class="badge.unlocked ? 'bg-gradient-to-r from-amber-500 to-emerald-500' : 'bg-brand-500/60'"
                      :style="{ width: `${badgePercent(badge)}%` }"
                    ></div>
                  </div>
                </button>
              </div>

              <!-- 选中徽章互动详情提示条 -->
              <div
                v-if="selectedBadge"
                class="rounded-xl px-4 py-2.5 cl-accent-soft border border-brand-500/30 text-xs flex items-center justify-between gap-2"
              >
                <div>
                  <span class="font-semibold">{{ selectedBadge.name }}：</span>
                  <span>{{ selectedBadge.description }}</span>
                </div>
                <span class="font-semibold shrink-0">
                  {{ selectedBadge.unlocked ? '🎉 成就已达成' : `进度 ${selectedBadge.progress}/${selectedBadge.target}` }}
                </span>
              </div>
            </div>
          </template>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import {
  Sparkles,
  X,
  RotateCcw,
  Award,
  Flame,
  Tags,
  CheckCircle,
  Hourglass,
  PenTool,
} from 'lucide-vue-next';
import { InsightBadge } from '../api/client';
import { useUiStore } from '../stores/ui';
import { useCalendarStore } from '../stores/calendar';
import { getMoodMeta } from '../utils/moods';

const uiStore = useUiStore();
const calendarStore = useCalendarStore();
const selectedBadge = ref<InsightBadge | null>(null);
let previousBodyOverflow: string | null = null;

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    uiStore.closeInsights();
  }
}

function lockModalInteractions() {
  if (typeof window !== 'undefined') {
    window.addEventListener('keydown', handleKeydown);
  }
  if (typeof document !== 'undefined' && previousBodyOverflow === null) {
    previousBodyOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
  }
}

function releaseModalInteractions() {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleKeydown);
  }
  if (typeof document !== 'undefined' && previousBodyOverflow !== null) {
    document.body.style.overflow = previousBodyOverflow;
    previousBodyOverflow = null;
  }
}

watch(
  () => uiStore.showInsights,
  (isOpen) => {
    if (isOpen) {
      lockModalInteractions();
      selectedBadge.value = null;
      calendarStore.fetchInsights();
    } else {
      releaseModalInteractions();
    }
  }
);

onMounted(() => {
  if (uiStore.showInsights) {
    lockModalInteractions();
    selectedBadge.value = null;
    calendarStore.fetchInsights();
  }
});

onBeforeUnmount(() => {
  releaseModalInteractions();
});

const insights = computed(() => calendarStore.insights);

const unlockedCount = computed(() => {
  return (insights.value?.badges || []).filter((b) => b.unlocked).length;
});

const peakHourText = computed(() => {
  const h = insights.value?.peak_hour ?? -1;
  if (h < 0) return '等待点亮';
  const start = String(h).padStart(2, '0');
  const end = String((h + 1) % 24).padStart(2, '0');
  return `${start}:00 - ${end}:00`;
});

const totalMoodCount = computed(() => {
  const dist = insights.value?.mood_distribution || {};
  return Object.values(dist).reduce((sum, v) => sum + v, 0);
});

const moodBars = computed(() => {
  const dist = insights.value?.mood_distribution || {};
  const total = totalMoodCount.value;
  if (total === 0) return [];
  return Object.entries(dist)
    .map(([key, count]) => {
      const meta = getMoodMeta(key);
      return {
        id: key,
        emoji: meta?.emoji || '✨',
        label: meta?.label || key,
        color: meta?.barColor || '#10b981',
        count,
        percent: Math.round((count / total) * 100),
      };
    })
    .sort((a, b) => b.count - a.count);
});

function badgePercent(badge: InsightBadge): number {
  if (!badge.target || badge.target <= 0) return badge.unlocked ? 100 : 0;
  return Math.min(100, Math.round((badge.progress / badge.target) * 100));
}

function resolveBadgeIcon(icon: string) {
  switch (icon) {
    case 'flame':
      return Flame;
    case 'tags':
      return Tags;
    case 'check-circle':
      return CheckCircle;
    case 'hourglass':
      return Hourglass;
    case 'pen-tool':
      return PenTool;
    default:
      return Sparkles;
  }
}
</script>
