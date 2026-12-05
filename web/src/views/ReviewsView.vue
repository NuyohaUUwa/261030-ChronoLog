<template>
  <div class="max-w-5xl mx-auto px-4 py-5 md:py-6 space-y-5">
    <!-- 顶部复盘生成面板 -->
    <section class="cl-card rounded-2xl p-4 sm:p-5 space-y-4">
      <div class="flex items-center justify-between flex-wrap gap-2">
        <h1 class="text-base font-semibold cl-text">AI 复盘</h1>
        <span class="text-xs cl-text-muted tabular-nums">
          范围：{{ resolvedRangeText }}
        </span>
      </div>

      <!-- 第一行：时间范围预设 + 自定义日期 + 标签筛选 -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5">
        <div class="flex items-center flex-wrap gap-2">
          <div
            class="inline-flex items-center rounded-xl cl-subtle p-0.5 border cl-border-soft"
            role="group"
            aria-label="复盘时间范围"
          >
            <button
              v-for="preset in RANGE_PRESETS"
              :key="preset.id"
              type="button"
              @click="selectRangePreset(preset.id)"
              :aria-pressed="rangePreset === preset.id"
              class="px-3 py-1.5 rounded-lg text-xs font-medium transition-colors"
              :class="
                rangePreset === preset.id
                  ? 'cl-card-solid cl-text shadow-sm'
                  : 'cl-text-muted hover:cl-text'
              "
            >
              {{ preset.label }}
            </button>
          </div>

          <!-- 自定义起止日期 -->
          <div v-if="rangePreset === 'custom'" class="flex items-center gap-1.5 flex-wrap">
            <input
              v-model="customStartDate"
              type="date"
              aria-label="开始日期"
              class="h-8 px-2.5 cl-input rounded-lg text-xs font-mono outline-none"
            />
            <span class="text-xs cl-text-muted">至</span>
            <input
              v-model="customEndDate"
              type="date"
              aria-label="结束日期"
              class="h-8 px-2.5 cl-input rounded-lg text-xs font-mono outline-none"
            />
          </div>
        </div>

        <!-- 可选标签筛选 -->
        <div class="flex items-center gap-2 shrink-0">
          <label for="review-tag-select" class="text-xs cl-text-muted shrink-0">标签</label>
          <select
            id="review-tag-select"
            v-model="selectedTag"
            class="h-8 px-2.5 cl-input rounded-lg text-xs outline-none min-w-[140px]"
          >
            <option value="">全部标签</option>
            <option v-for="t in calendarStore.tags" :key="t.tag" :value="t.tag">
              #{{ t.tag }} ({{ t.count }})
            </option>
          </select>
        </div>
      </div>

      <!-- 第二行：3 套复盘模板选择 -->
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5" role="radiogroup" aria-label="复盘模板">
        <button
          v-for="tpl in TEMPLATE_OPTIONS"
          :key="tpl.id"
          type="button"
          role="radio"
          :aria-checked="selectedTemplate === tpl.id"
          @click="selectedTemplate = tpl.id"
          class="text-left rounded-xl px-3.5 py-2.5 border transition-colors flex items-start gap-2.5"
          :class="
            selectedTemplate === tpl.id
              ? 'cl-accent-soft border-brand-500/45'
              : 'cl-subtle cl-border-soft hover:border-brand-400/45'
          "
        >
          <component
            :is="tpl.icon"
            class="w-4 h-4 mt-0.5 shrink-0"
            :class="selectedTemplate === tpl.id ? 'cl-accent-text' : 'cl-text-muted'"
          />
          <div class="min-w-0">
            <div class="text-xs font-semibold cl-text">{{ tpl.label }}</div>
            <div class="text-[11px] cl-text-muted mt-0.5 leading-snug">{{ tpl.desc }}</div>
          </div>
        </button>
      </div>

      <!-- 第三行：单行补充要求 + 主生成按钮 -->
      <div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2.5">
        <input
          v-model="customPrompt"
          type="text"
          maxlength="300"
          aria-label="补充要求"
          @keydown.enter.prevent="handleGenerate"
          placeholder="补充要求（可选，如：控制在 300 字以内、重点列出下周计划）"
          class="w-full sm:flex-1 min-w-0 h-9 px-3.5 cl-input rounded-xl text-xs outline-none transition-colors"
        />
        <button
          type="button"
          @click="handleGenerate"
          :disabled="reviewsStore.generating"
          class="h-9 px-4 rounded-xl text-xs font-medium bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white inline-flex items-center justify-center gap-1.5 shrink-0 transition-colors"
        >
          <Loader2 v-if="reviewsStore.generating" class="w-3.5 h-3.5 animate-spin" />
          <Sparkles v-else class="w-3.5 h-3.5" />
          <span>{{ reviewsStore.generating ? '正在生成复盘...' : '生成复盘' }}</span>
        </button>
      </div>

      <!-- 生成错误或空范围提示 -->
      <div
        v-if="generateError"
        role="alert"
        class="px-3.5 py-2.5 rounded-xl bg-red-500/10 border border-red-500/25 text-xs text-red-600 dark:text-red-300 flex items-center justify-between gap-2"
      >
        <div class="flex items-center gap-1.5 min-w-0">
          <AlertCircle class="w-4 h-4 shrink-0" />
          <span class="break-words">{{ generateError }}</span>
        </div>
        <button
          type="button"
          @click="generateError = ''"
          aria-label="关闭提示"
          class="p-0.5 rounded hover:bg-red-500/15 shrink-0"
        >
          <X class="w-3.5 h-3.5" />
        </button>
      </div>
    </section>

    <!-- 归档列表 + 阅读/微调编辑区 -->
    <section class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
      <!-- 左侧：历史复盘归档 -->
      <aside class="lg:col-span-4 cl-card rounded-2xl overflow-hidden">
        <div class="px-4 py-3 cl-card-header flex items-center justify-between gap-2">
          <div class="flex items-center gap-1.5">
            <h2 class="text-xs font-semibold cl-text">历史归档</h2>
            <span class="text-[11px] cl-text-muted tabular-nums">{{ reviewsStore.total }}</span>
          </div>
          <button
            type="button"
            @click="reviewsStore.fetchReviews()"
            :disabled="reviewsStore.loading"
            class="p-1 rounded-lg cl-text-muted hover:cl-text hover:bg-black/[0.04] dark:hover:bg-white/[0.06] disabled:opacity-45 transition-colors"
            title="刷新归档列表"
            aria-label="刷新归档列表"
          >
            <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': reviewsStore.loading }" />
          </button>
        </div>

        <!-- 骨架屏 -->
        <div v-if="reviewsStore.loading && reviewsStore.reviews.length === 0" class="p-4 space-y-3 animate-pulse">
          <div v-for="idx in 3" :key="idx" class="space-y-2">
            <div class="h-3.5 w-3/4 rounded cl-subtle"></div>
            <div class="h-3 w-1/2 rounded cl-subtle"></div>
          </div>
        </div>

        <!-- 列表加载异常 -->
        <div
          v-else-if="reviewsStore.errorMessage && reviewsStore.reviews.length === 0"
          role="alert"
          class="p-5 text-center space-y-2.5"
        >
          <p class="text-xs text-red-600 dark:text-red-300">{{ reviewsStore.errorMessage }}</p>
          <button
            type="button"
            @click="reviewsStore.fetchReviews()"
            class="px-3 py-1.5 rounded-lg text-xs font-medium cl-subtle cl-text-secondary hover:cl-text"
          >
            重试
          </button>
        </div>

        <!-- 空归档引导 -->
        <div v-else-if="reviewsStore.reviews.length === 0" class="p-6 text-center space-y-1.5">
          <FileText class="w-5 h-5 cl-text-muted opacity-50 mx-auto" />
          <p class="text-xs font-medium cl-text">暂无复盘归档</p>
          <p class="text-[11px] cl-text-muted">选择时间范围与模板，点击「生成复盘」即可保存第一份整理</p>
        </div>

        <!-- 归档列表 -->
        <div v-else class="divide-y cl-border-soft max-h-[540px] overflow-y-auto">
          <button
            v-for="item in reviewsStore.reviews"
            :key="item.id"
            type="button"
            @click="selectArchiveItem(item.id)"
            :aria-current="activeReview?.id === item.id ? 'true' : undefined"
            class="w-full text-left px-4 py-3 transition-colors space-y-1.5"
            :class="
              activeReview?.id === item.id
                ? 'cl-accent-soft'
                : 'hover:bg-black/[0.025] dark:hover:bg-white/[0.03]'
            "
          >
            <div class="flex items-start justify-between gap-2">
              <span
                class="text-xs font-semibold leading-snug line-clamp-1"
                :class="activeReview?.id === item.id ? 'cl-accent-text' : 'cl-text'"
              >
                {{ item.title || templateLabel(item.template) }}
              </span>
              <span class="shrink-0 text-[10px] px-1.5 py-0.5 rounded-md cl-subtle cl-text-secondary font-medium">
                {{ templateLabel(item.template) }}
              </span>
            </div>

            <div class="flex items-center flex-wrap gap-1.5 text-[11px] cl-text-muted tabular-nums">
              <span>{{ formatDateRange(item.start_date, item.end_date) }}</span>
              <span
                v-if="item.tag"
                class="px-1.5 py-0.2 rounded cl-subtle cl-text-secondary"
              >
                #{{ item.tag }}
              </span>
            </div>

            <div class="flex items-center justify-between text-[11px] cl-text-muted tabular-nums">
              <span>{{ item.note_count }} 笔记 · 完成 {{ item.todo_completed_count }} / 待办 {{ item.todo_pending_count }}</span>
              <span>{{ formatShortDateTime(item.updated_at || item.created_at) }}</span>
            </div>
          </button>
        </div>
      </aside>

      <!-- 右侧：当前复盘阅读与编辑面板 -->
      <article class="lg:col-span-8 cl-card rounded-2xl overflow-hidden min-w-0">
        <div v-if="!activeReview" class="p-12 text-center space-y-2">
          <FileText class="w-6 h-6 cl-text-muted opacity-45 mx-auto" />
          <h3 class="text-sm font-medium cl-text">选择或生成一份复盘</h3>
          <p class="text-xs cl-text-muted">支持按日、周、月或自定义区间汇总笔记与待办，并一键复制 Markdown</p>
        </div>

        <template v-else>
          <!-- 阅读器头部与操作按钮 -->
          <header class="px-5 py-4 cl-card-header space-y-2.5">
            <div class="flex items-start justify-between gap-3 flex-wrap">
              <h2 class="text-base font-semibold cl-text leading-snug break-words min-w-0 flex-1">
                {{ activeReview.title || templateLabel(activeReview.template) }}
              </h2>

              <div class="flex items-center gap-1 shrink-0 flex-wrap">
                <button
                  type="button"
                  @click="copyActiveMarkdown"
                  :aria-label="copied ? '已复制复盘 Markdown' : '复制复盘 Markdown'"
                  class="h-8 px-2.5 rounded-lg text-xs font-medium cl-subtle cl-text-secondary hover:cl-text border cl-border-soft transition-colors inline-flex items-center gap-1"
                >
                  <Check v-if="copied" class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
                  <Copy v-else class="w-3.5 h-3.5" />
                  <span>{{ copied ? '已复制' : '复制 Markdown' }}</span>
                </button>

                <button
                  v-if="!isEditing"
                  type="button"
                  @click="startEdit"
                  :disabled="isActiveBusy"
                  title="微调编辑标题与正文"
                  aria-label="微调编辑"
                  class="h-8 px-2.5 rounded-lg text-xs font-medium cl-text-muted hover:cl-text hover:bg-black/[0.04] dark:hover:bg-white/[0.06] disabled:opacity-40 transition-colors inline-flex items-center gap-1"
                >
                  <Pencil class="w-3.5 h-3.5" />
                  <span>编辑</span>
                </button>

                <button
                  type="button"
                  @click="handleRegenerate"
                  :disabled="isActiveBusy || isEditing"
                  title="使用相同时间范围、模板与补充要求重新生成"
                  aria-label="同条件重新生成"
                  class="h-8 px-2.5 rounded-lg text-xs font-medium cl-text-muted hover:cl-text hover:bg-black/[0.04] dark:hover:bg-white/[0.06] disabled:opacity-40 transition-colors inline-flex items-center gap-1"
                >
                  <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': isRegeneratingActive }" />
                  <span>{{ isRegeneratingActive ? '重新生成中' : '重新生成' }}</span>
                </button>

                <button
                  type="button"
                  @click="startDeleteConfirm"
                  :disabled="isActiveBusy"
                  title="删除这份复盘归档"
                  aria-label="删除复盘"
                  class="h-8 w-8 rounded-lg flex items-center justify-center cl-text-muted hover:text-red-600 dark:hover:text-red-400 hover:bg-red-500/10 disabled:opacity-40 transition-colors"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <!-- 元数据行 -->
            <div class="flex items-center flex-wrap gap-x-2.5 gap-y-1 text-xs cl-text-muted tabular-nums">
              <span class="px-2 py-0.5 rounded-md cl-accent-soft font-medium">
                {{ templateLabel(activeReview.template) }}
              </span>
              <span>{{ formatDateRange(activeReview.start_date, activeReview.end_date) }}</span>
              <span v-if="activeReview.tag" class="px-2 py-0.5 rounded-md cl-subtle cl-text-secondary">
                #{{ activeReview.tag }}
              </span>
              <span>
                {{ activeReview.note_count }} 条笔记 · 完成 {{ activeReview.todo_completed_count }} / 待办 {{ activeReview.todo_pending_count }}
              </span>
              <span>更新于 {{ formatFullDateTime(activeReview.updated_at || activeReview.created_at) }}</span>
            </div>

            <div v-if="activeReview.custom_prompt" class="text-[11px] cl-text-muted break-words">
              补充要求：{{ activeReview.custom_prompt }}
            </div>
          </header>

          <!-- 操作错误提示 -->
          <div
            v-if="readerError"
            role="alert"
            class="mx-5 mt-4 px-3.5 py-2.5 rounded-xl bg-red-500/10 border border-red-500/25 text-xs text-red-600 dark:text-red-300 flex items-center justify-between gap-2"
          >
            <div class="flex items-center gap-1.5 min-w-0">
              <AlertCircle class="w-4 h-4 shrink-0" />
              <span class="break-words">{{ readerError }}</span>
            </div>
            <button
              type="button"
              @click="readerError = ''"
              aria-label="关闭提示"
              class="p-0.5 rounded hover:bg-red-500/15 shrink-0"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          </div>

          <!-- 两步内联删除确认条 -->
          <div
            v-if="confirmDeleteId === activeReview.id"
            class="px-5 py-3 bg-red-500/10 border-b border-red-500/20 flex items-center justify-between flex-wrap gap-2 text-xs"
          >
            <span class="text-red-700 dark:text-red-300 font-medium">
              确认删除「{{ activeReview.title || templateLabel(activeReview.template) }}」吗？删除后无法恢复。
            </span>
            <div class="flex items-center gap-2">
              <button
                type="button"
                @click="handleConfirmDelete"
                :disabled="isDeletingActive"
                class="px-3 py-1 rounded-lg bg-red-600 hover:bg-red-700 text-white font-medium disabled:opacity-50 transition-colors"
              >
                {{ isDeletingActive ? '删除中...' : '确认删除' }}
              </button>
              <button
                type="button"
                @click="confirmDeleteId = ''"
                :disabled="isDeletingActive"
                class="px-3 py-1 rounded-lg cl-card-solid cl-text-secondary border cl-border hover:opacity-85 disabled:opacity-50"
              >
                取消
              </button>
            </div>
          </div>

          <!-- 行内微调编辑表单 -->
          <div v-if="isEditing" class="p-5 space-y-3 cl-subtle">
            <div>
              <label for="review-edit-title" class="block text-xs font-medium cl-text-secondary mb-1">
                复盘标题
              </label>
              <input
                id="review-edit-title"
                v-model="editTitle"
                type="text"
                maxlength="160"
                class="w-full px-3.5 py-2 cl-input rounded-xl text-sm outline-none"
                placeholder="输入复盘标题..."
              />
            </div>

            <div>
              <label for="review-edit-content" class="block text-xs font-medium cl-text-secondary mb-1">
                Markdown 正文
              </label>
              <textarea
                id="review-edit-content"
                v-model="editContent"
                rows="14"
                class="w-full px-3.5 py-2.5 cl-input rounded-xl text-sm font-mono leading-relaxed outline-none resize-y"
                placeholder="编辑复盘 Markdown 内容..."
              ></textarea>
            </div>

            <div class="flex items-center justify-end gap-2 pt-1">
              <button
                type="button"
                @click="cancelEdit"
                :disabled="isSavingActive"
                class="px-3.5 py-1.5 rounded-lg border cl-border text-xs cl-text-secondary hover:opacity-80 disabled:opacity-50"
              >
                取消
              </button>
              <button
                type="button"
                @click="handleSaveEdit"
                :disabled="isSavingActive"
                class="px-4 py-1.5 rounded-lg bg-brand-600 hover:bg-brand-700 text-white text-xs font-medium disabled:opacity-50 transition-colors"
              >
                {{ isSavingActive ? '保存中...' : '保存修改' }}
              </button>
            </div>
          </div>

          <!-- 安全 Markdown 阅读视图 -->
          <div v-else class="px-5 sm:px-6 py-5 space-y-4">
            <div
              v-if="isRegeneratingActive"
              class="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg cl-accent-soft border border-brand-500/20 text-xs"
            >
              <Loader2 class="w-3.5 h-3.5 animate-spin" />
              <span>正在基于原条件重新生成复盘内容...</span>
            </div>

            <div
              v-if="activeReview.content"
              class="prose prose-sm max-w-[70ch] cl-prose leading-relaxed break-words"
              v-html="renderedActiveContent"
            ></div>
            <p v-else class="text-xs cl-text-muted">暂无正文内容</p>
          </div>
        </template>
      </article>
    </section>

    <!-- 底部安静挂载紧凑型记录热力图 -->
    <ActivityHeatmap :compact="true" :navigate-to-calendar="true" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import {
  AlertCircle,
  Briefcase,
  CalendarCheck,
  Check,
  Compass,
  Copy,
  FileText,
  Loader2,
  Pencil,
  RefreshCw,
  Sparkles,
  Trash2,
  X,
} from 'lucide-vue-next';
import { getApiErrorMessage, ReviewTemplateId } from '../api/client';
import { useCalendarStore } from '../stores/calendar';
import { useReviewsStore } from '../stores/reviews';
import { copyTextToClipboard } from '../utils/clipboard';
import { renderSafeMarkdown } from '../utils/markdown';
import ActivityHeatmap from '../components/ActivityHeatmap.vue';

type RangePresetId = 'today' | 'week' | 'month' | 'custom';

const RANGE_PRESETS: Array<{ id: RangePresetId; label: string }> = [
  { id: 'today', label: '今日' },
  { id: 'week', label: '本周' },
  { id: 'month', label: '本月' },
  { id: 'custom', label: '自定义' },
];

const TEMPLATE_OPTIONS: Array<{
  id: ReviewTemplateId;
  label: string;
  desc: string;
  icon: typeof Briefcase;
}> = [
  {
    id: 'weekly_report',
    label: '工作周报',
    desc: '梳理周期产出、关键进展与下阶段计划',
    icon: Briefcase,
  },
  {
    id: 'daily_summary',
    label: '每日总结',
    desc: '汇总当日记录、已完成事项与待办跟进',
    icon: CalendarCheck,
  },
  {
    id: 'personal_review',
    label: '个人复盘',
    desc: '沉淀思考洞察、状态变化与自我改进',
    icon: Compass,
  },
];

const calendarStore = useCalendarStore();
const reviewsStore = useReviewsStore();

function formatYmd(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

function getMondayOfCurrentWeek(now: Date): Date {
  const copy = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  const day = copy.getDay();
  const diffToMonday = day === 0 ? -6 : 1 - day;
  copy.setDate(copy.getDate() + diffToMonday);
  return copy;
}

const now = new Date();
const rangePreset = ref<RangePresetId>('week');
const customStartDate = ref(formatYmd(getMondayOfCurrentWeek(now)));
const customEndDate = ref(formatYmd(now));
const selectedTag = ref('');
const selectedTemplate = ref<ReviewTemplateId>('weekly_report');
const customPrompt = ref('');
const generateError = ref('');

const isEditing = ref(false);
const editTitle = ref('');
const editContent = ref('');
const confirmDeleteId = ref('');
const readerError = ref('');
const copied = ref(false);

const activeReview = computed(() => reviewsStore.activeReview);

const resolvedRange = computed(() => {
  const today = new Date();
  const todayStr = formatYmd(today);
  if (rangePreset.value === 'today') {
    return { start: todayStr, end: todayStr };
  }
  if (rangePreset.value === 'week') {
    return { start: formatYmd(getMondayOfCurrentWeek(today)), end: todayStr };
  }
  if (rangePreset.value === 'month') {
    const firstOfMonth = new Date(today.getFullYear(), today.getMonth(), 1);
    return { start: formatYmd(firstOfMonth), end: todayStr };
  }
  return {
    start: customStartDate.value.trim(),
    end: customEndDate.value.trim(),
  };
});

const resolvedRangeText = computed(() => {
  const { start, end } = resolvedRange.value;
  if (!start || !end) return '请选择起止日期';
  return start === end ? start : `${start} ~ ${end}`;
});

const isRegeneratingActive = computed(() => {
  return Boolean(activeReview.value && reviewsStore.regeneratingId === activeReview.value.id);
});

const isSavingActive = computed(() => {
  return Boolean(activeReview.value && reviewsStore.savingId === activeReview.value.id);
});

const isDeletingActive = computed(() => {
  return Boolean(activeReview.value && reviewsStore.deletingId === activeReview.value.id);
});

const isActiveBusy = computed(() => {
  return isRegeneratingActive.value || isSavingActive.value || isDeletingActive.value;
});

const renderedActiveContent = computed(() => {
  return renderSafeMarkdown(activeReview.value?.content || '');
});

function selectRangePreset(preset: RangePresetId) {
  rangePreset.value = preset;
  generateError.value = '';
  if (preset === 'today' && selectedTemplate.value === 'weekly_report') {
    selectedTemplate.value = 'daily_summary';
  }
}

function templateLabel(id: ReviewTemplateId): string {
  if (id === 'weekly_report') return '工作周报';
  if (id === 'daily_summary') return '每日总结';
  return '个人复盘';
}

function formatDateRange(start: string, end: string): string {
  if (!start && !end) return '-';
  if (start === end) return start;
  return `${start} ~ ${end}`;
}

function formatShortDateTime(isoStr: string): string {
  if (!isoStr) return '';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return isoStr;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function formatFullDateTime(isoStr: string): string {
  if (!isoStr) return '';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return isoStr;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function selectArchiveItem(id: string) {
  reviewsStore.selectReview(id);
  isEditing.value = false;
  confirmDeleteId.value = '';
  readerError.value = '';
}

watch(
  () => activeReview.value?.id,
  () => {
    isEditing.value = false;
    confirmDeleteId.value = '';
    readerError.value = '';
    copied.value = false;
  }
);

async function handleGenerate() {
  if (reviewsStore.generating) return;
  generateError.value = '';
  const { start, end } = resolvedRange.value;
  if (!start || !end) {
    generateError.value = '请选择完整的开始与结束日期';
    return;
  }
  if (start > end) {
    generateError.value = '开始日期不能晚于结束日期';
    return;
  }

  try {
    await reviewsStore.generateReview({
      template: selectedTemplate.value,
      start_date: start,
      end_date: end,
      ...(selectedTag.value ? { tag: selectedTag.value } : {}),
      ...(customPrompt.value.trim() ? { custom_prompt: customPrompt.value.trim() } : {}),
    });
    isEditing.value = false;
    confirmDeleteId.value = '';
    readerError.value = '';
  } catch (err: unknown) {
    generateError.value = getApiErrorMessage(err, '生成复盘失败，请检查该时间范围内是否有笔记或稍后重试');
  }
}

async function copyActiveMarkdown() {
  const text = activeReview.value?.content || '';
  if (!text) return;
  const ok = await copyTextToClipboard(text);
  if (ok) {
    copied.value = true;
    setTimeout(() => {
      copied.value = false;
    }, 2000);
  }
}

function startEdit() {
  if (!activeReview.value || isActiveBusy.value) return;
  confirmDeleteId.value = '';
  readerError.value = '';
  editTitle.value = activeReview.value.title || '';
  editContent.value = activeReview.value.content || '';
  isEditing.value = true;
}

function cancelEdit() {
  isEditing.value = false;
  readerError.value = '';
}

async function handleSaveEdit() {
  if (!activeReview.value || isSavingActive.value) return;
  const targetId = activeReview.value.id;
  const fallbackTitle = activeReview.value.title;
  readerError.value = '';
  const title = editTitle.value.trim();
  const content = editContent.value.trim();
  if (!content) {
    readerError.value = '复盘正文不能为空';
    return;
  }
  try {
    await reviewsStore.updateReview(targetId, {
      title: title || fallbackTitle,
      content: editContent.value,
    });
    if (activeReview.value?.id === targetId) {
      isEditing.value = false;
    }
  } catch (err: unknown) {
    if (activeReview.value?.id === targetId) {
      readerError.value = getApiErrorMessage(err, '保存复盘修改失败，请稍后重试');
    }
  }
}

async function handleRegenerate() {
  if (!activeReview.value || isActiveBusy.value) return;
  const targetId = activeReview.value.id;
  const targetTemplate = activeReview.value.template;
  const targetCustomPrompt = activeReview.value.custom_prompt;
  confirmDeleteId.value = '';
  readerError.value = '';
  try {
    await reviewsStore.regenerateReview(targetId, {
      template: targetTemplate,
      ...(targetCustomPrompt ? { custom_prompt: targetCustomPrompt } : {}),
    });
  } catch (err: unknown) {
    if (activeReview.value?.id === targetId) {
      readerError.value = getApiErrorMessage(err, '重新生成复盘失败，请稍后重试');
    }
  }
}

function startDeleteConfirm() {
  if (!activeReview.value || isActiveBusy.value) return;
  readerError.value = '';
  confirmDeleteId.value = activeReview.value.id;
}

async function handleConfirmDelete() {
  if (!activeReview.value || isDeletingActive.value) return;
  const targetId = activeReview.value.id;
  readerError.value = '';
  try {
    await reviewsStore.deleteReview(targetId);
    if (confirmDeleteId.value === targetId) {
      confirmDeleteId.value = '';
    }
    if (activeReview.value?.id === targetId) {
      isEditing.value = false;
    }
  } catch (err: unknown) {
    if (activeReview.value?.id === targetId) {
      readerError.value = getApiErrorMessage(err, '删除复盘失败，请稍后重试');
    }
  }
}

onMounted(() => {
  void reviewsStore.fetchReviews();
  if (calendarStore.tags.length === 0) {
    void calendarStore.fetchTags();
  }
});
</script>
