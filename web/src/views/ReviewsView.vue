<template>
  <div class="max-w-5xl mx-auto px-4 py-5 md:py-6 space-y-5">
    <PageHeader
      title="AI 复盘"
      subtitle="按时间范围汇总笔记与待办，归档阅读与微调导出"
    >
      <template #meta>
        <span class="px-2.5 py-0.5 rounded-pill text-xs cl-subtle cl-text-secondary border cl-border-soft cl-tabular">
          当前范围：{{ resolvedRangeText }}
        </span>
      </template>
    </PageHeader>

    <!-- 顶部复盘生成面板 -->
    <section aria-label="生成新复盘" class="cl-card rounded-outer p-4 sm:p-5 space-y-4">
      <div class="flex items-center justify-between flex-wrap gap-2">
        <h2 class="text-sm font-semibold cl-text">生成新复盘</h2>
        <span class="text-xs cl-text-muted cl-tabular">
          范围：{{ resolvedRangeText }}
        </span>
      </div>

      <!-- 第一行：时间范围预设 + 自定义日期 + 标签筛选 -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5">
        <div class="flex items-center flex-wrap gap-2 min-w-0">
          <div
            class="inline-flex items-center flex-wrap rounded-inner cl-subtle p-1 border cl-border-soft gap-1"
            role="group"
            aria-label="复盘时间范围"
          >
            <button
              v-for="preset in RANGE_PRESETS"
              :key="preset.id"
              type="button"
              @click="selectRangePreset(preset.id)"
              :aria-pressed="rangePreset === preset.id"
              class="cl-touch-target sm:min-h-[32px] px-3 py-1.5 rounded-control text-xs font-medium transition-colors"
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
          <div v-if="rangePreset === 'custom'" class="flex items-center gap-1.5 flex-wrap w-full sm:w-auto">
            <input
              v-model="customStartDate"
              type="date"
              aria-label="开始日期"
              class="min-w-0 flex-1 sm:flex-initial h-11 sm:h-9 px-2.5 cl-input rounded-control text-xs font-mono cl-tabular outline-none"
            />
            <span class="text-xs cl-text-muted">至</span>
            <input
              v-model="customEndDate"
              type="date"
              aria-label="结束日期"
              class="min-w-0 flex-1 sm:flex-initial h-11 sm:h-9 px-2.5 cl-input rounded-control text-xs font-mono cl-tabular outline-none"
            />
          </div>
        </div>

        <!-- 可选标签筛选 -->
        <div class="flex items-center gap-2 min-w-0 w-full sm:w-auto shrink-0">
          <label for="review-tag-select" class="text-xs cl-text-muted shrink-0">标签</label>
          <select
            id="review-tag-select"
            v-model="selectedTag"
            class="min-w-0 w-full sm:w-auto sm:min-w-[140px] h-11 sm:h-9 px-2.5 cl-input rounded-control text-xs outline-none"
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
          class="cl-touch-target text-left rounded-inner px-3.5 py-2.5 border transition-colors flex items-start gap-2.5"
          :class="
            selectedTemplate === tpl.id
              ? 'cl-accent-soft border-[color:var(--cl-accent)]'
              : 'cl-subtle cl-border-soft hover:cl-border-strong'
          "
        >
          <component
            :is="tpl.icon"
            class="w-4 h-4 mt-0.5 shrink-0"
            :class="selectedTemplate === tpl.id ? 'cl-accent-text' : 'cl-text-muted'"
            aria-hidden="true"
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
          class="w-full sm:flex-1 min-w-0 h-11 sm:h-9 px-3.5 cl-input rounded-control text-xs outline-none transition-colors"
        />
        <button
          type="button"
          @click="handleGenerate"
          :disabled="reviewsStore.generating"
          class="cl-btn-primary cl-touch-target sm:h-9 px-4 rounded-control text-xs font-medium inline-flex items-center justify-center gap-1.5 shrink-0"
        >
          <Loader2 v-if="reviewsStore.generating" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
          <Sparkles v-else class="w-3.5 h-3.5" aria-hidden="true" />
          <span>{{ reviewsStore.generating ? '正在生成复盘...' : '生成复盘' }}</span>
        </button>
      </div>

      <!-- 生成错误或空范围提示 -->
      <div
        v-if="generateError"
        role="alert"
        class="cl-alert-danger px-3.5 py-2.5 rounded-inner border text-xs flex items-center justify-between gap-2"
      >
        <div class="flex items-center gap-1.5 min-w-0">
          <AlertCircle class="w-4 h-4 shrink-0" aria-hidden="true" />
          <span class="break-words">{{ generateError }}</span>
        </div>
        <button
          type="button"
          @click="generateError = ''"
          aria-label="关闭错误提示"
          class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control flex items-center justify-center shrink-0"
        >
          <X class="w-3.5 h-3.5" aria-hidden="true" />
        </button>
      </div>
    </section>

    <!-- 归档列表 + 阅读/微调编辑区 -->
    <section aria-label="复盘归档与阅读" class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
      <!-- 左侧：历史复盘归档 -->
      <aside
        class="lg:col-span-4 cl-card rounded-outer overflow-hidden min-w-0"
        :class="mobilePane === 'reader' ? 'hidden lg:block' : 'block'"
      >
        <div class="px-4 py-3 cl-card-header space-y-2.5">
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-1.5">
              <h2 class="text-xs font-semibold cl-text">历史归档</h2>
              <span class="text-[11px] cl-text-muted cl-tabular">{{ reviewsStore.total }}</span>
            </div>
            <button
              type="button"
              @click="reviewsStore.fetchReviews()"
              :disabled="reviewsStore.loading"
              class="cl-btn-ghost cl-touch-target md:w-8 md:h-8 rounded-control flex items-center justify-center cl-text-muted hover:cl-text transition-colors"
              title="刷新归档列表"
              aria-label="刷新归档列表"
            >
              <RefreshCw
                class="w-3.5 h-3.5"
                :class="{ 'animate-spin': reviewsStore.loading }"
                aria-hidden="true"
              />
            </button>
          </div>

          <!-- 归档关键词筛选 -->
          <div v-if="reviewsStore.reviews.length > 0" class="relative">
            <label for="review-archive-search" class="sr-only">搜索复盘归档</label>
            <Search
              class="w-3.5 h-3.5 cl-text-muted absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none"
              aria-hidden="true"
            />
            <input
              id="review-archive-search"
              v-model="archiveSearch"
              type="search"
              placeholder="搜索归档标题、标签或日期..."
              class="w-full min-h-[44px] md:min-h-0 md:h-9 pl-8 pr-11 md:pr-8 cl-input rounded-control text-xs outline-none"
            />
            <button
              v-if="archiveSearch"
              type="button"
              @click="archiveSearch = ''"
              aria-label="清除归档搜索"
              class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 absolute right-0.5 md:right-1 top-1/2 -translate-y-1/2 rounded-control flex items-center justify-center cl-text-muted hover:cl-text"
            >
              <X class="w-3.5 h-3.5" aria-hidden="true" />
            </button>
          </div>
        </div>

        <!-- 骨架屏 -->
        <div v-if="reviewsStore.loading && reviewsStore.reviews.length === 0" class="p-3">
          <StatePanel
            variant="loading"
            skeleton-kind="list"
            :skeleton-count="4"
            title="正在加载复盘归档..."
          />
        </div>

        <!-- 列表加载异常 -->
        <div v-else-if="reviewsStore.errorMessage && reviewsStore.reviews.length === 0" class="p-3">
          <StatePanel
            variant="error"
            title="复盘归档加载失败"
            :description="reviewsStore.errorMessage"
            action-label="重试加载"
            @action="reviewsStore.fetchReviews()"
          />
        </div>

        <!-- 空归档引导 -->
        <div v-else-if="reviewsStore.reviews.length === 0" class="p-3">
          <StatePanel
            variant="empty"
            title="暂无复盘归档"
            description="选择时间范围与模板，点击「生成复盘」即可保存第一份整理"
          />
        </div>

        <!-- 搜索无匹配 -->
        <div v-else-if="filteredArchives.length === 0" class="p-3">
          <StatePanel
            variant="empty"
            title="未找到匹配的复盘"
            description="请更换关键词或清除搜索条件"
            action-label="清除搜索"
            @action="archiveSearch = ''"
          />
        </div>

        <!-- 归档列表 -->
        <div v-else class="divide-y cl-border-soft max-h-[540px] overflow-y-auto">
          <button
            v-for="item in visibleArchives"
            :key="item.id"
            type="button"
            @click="selectArchiveItem(item.id)"
            :aria-current="activeReview?.id === item.id ? 'true' : undefined"
            class="cl-touch-target w-full text-left px-4 py-3 transition-colors space-y-1.5"
            :class="
              activeReview?.id === item.id
                ? 'cl-accent-soft'
                : 'hover:cl-subtle'
            "
          >
            <div class="flex items-start justify-between gap-2">
              <span
                class="text-xs font-semibold leading-snug line-clamp-1"
                :class="activeReview?.id === item.id ? 'cl-accent-text' : 'cl-text'"
              >
                {{ item.title || templateLabel(item.template) }}
              </span>
              <span class="shrink-0 text-[10px] px-1.5 py-0.5 rounded-control cl-subtle cl-text-secondary font-medium">
                {{ templateLabel(item.template) }}
              </span>
            </div>

            <div class="flex items-center flex-wrap gap-1.5 text-[11px] cl-text-muted cl-tabular">
              <span>{{ formatDateRange(item.start_date, item.end_date) }}</span>
              <span
                v-if="item.tag"
                class="px-1.5 py-0.5 rounded-control cl-subtle cl-text-secondary truncate max-w-[120px]"
              >
                #{{ item.tag }}
              </span>
            </div>

            <div class="flex items-center justify-between text-[11px] cl-text-muted cl-tabular">
              <span>{{ item.note_count }} 笔记 · 完成 {{ item.todo_completed_count }} / 待办 {{ item.todo_pending_count }}</span>
              <span>{{ formatShortDateTime(item.updated_at || item.created_at) }}</span>
            </div>
          </button>

          <div v-if="visibleArchives.length < filteredArchives.length" class="p-3 text-center">
            <button
              type="button"
              @click="showMoreArchives"
              class="cl-btn-secondary cl-touch-target w-full px-3.5 py-2 rounded-control text-xs font-medium cl-tabular"
            >
              显示更多归档（{{ visibleArchives.length }} / {{ filteredArchives.length }}）
            </button>
          </div>
        </div>
      </aside>

      <!-- 右侧：当前复盘阅读与编辑面板 -->
      <article
        ref="readerPanelRef"
        class="lg:col-span-8 cl-card rounded-outer overflow-hidden min-w-0"
        :class="mobilePane === 'list' ? 'hidden lg:block' : 'block'"
      >
        <!-- 移动端返回归档列表栏 (<1024px) -->
        <div class="lg:hidden border-b cl-border-soft cl-card-header px-3 py-1.5">
          <button
            type="button"
            @click="backToArchiveList"
            class="cl-btn-ghost cl-touch-target w-full justify-start px-2.5 py-2 rounded-control text-xs sm:text-sm font-medium cl-accent-text inline-flex items-center gap-1.5"
          >
            <ArrowLeft class="w-4 h-4 shrink-0" aria-hidden="true" />
            <span>返回归档列表</span>
          </button>
        </div>

        <div v-if="!activeReview" class="p-4">
          <StatePanel
            variant="empty"
            title="选择或生成一份复盘"
            description="支持按日、周、月或自定义区间汇总笔记与待办，并一键复制 Markdown"
          />
        </div>

        <template v-else>
          <!-- 阅读器头部与操作按钮 -->
          <header class="px-4 sm:px-5 py-4 cl-card-header space-y-2.5">
            <div class="flex items-start justify-between gap-3 flex-wrap">
              <h2 class="text-base font-semibold cl-text leading-snug break-words min-w-0 flex-1">
                {{ activeReview.title || templateLabel(activeReview.template) }}
              </h2>

              <div class="flex items-center gap-1.5 shrink-0 flex-wrap">
                <button
                  type="button"
                  @click="copyActiveMarkdown"
                  :aria-label="copied ? '已复制复盘 Markdown' : '复制复盘 Markdown'"
                  class="cl-btn-secondary cl-touch-target sm:h-8 px-2.5 rounded-control text-xs font-medium inline-flex items-center gap-1"
                >
                  <Check v-if="copied" class="w-3.5 h-3.5 cl-accent-text" aria-hidden="true" />
                  <Copy v-else class="w-3.5 h-3.5" aria-hidden="true" />
                  <span>{{ copied ? '已复制' : '复制 Markdown' }}</span>
                </button>

                <button
                  v-if="!isEditing"
                  type="button"
                  @click="startEdit"
                  :disabled="isActiveBusy"
                  title="微调编辑标题与正文"
                  aria-label="微调编辑"
                  class="cl-btn-ghost cl-touch-target sm:h-8 px-2.5 rounded-control text-xs font-medium cl-text-muted hover:cl-text inline-flex items-center gap-1"
                >
                  <Pencil class="w-3.5 h-3.5" aria-hidden="true" />
                  <span>编辑</span>
                </button>

                <button
                  type="button"
                  @click="handleRegenerate"
                  :disabled="isActiveBusy || isEditing"
                  title="使用相同时间范围、模板与补充要求重新生成"
                  aria-label="同条件重新生成"
                  class="cl-btn-ghost cl-touch-target sm:h-8 px-2.5 rounded-control text-xs font-medium cl-text-muted hover:cl-text inline-flex items-center gap-1"
                >
                  <RefreshCw
                    class="w-3.5 h-3.5"
                    :class="{ 'animate-spin': isRegeneratingActive }"
                    aria-hidden="true"
                  />
                  <span>{{ isRegeneratingActive ? '重新生成中' : '重新生成' }}</span>
                </button>

                <button
                  type="button"
                  @click="startDeleteConfirm"
                  :disabled="isActiveBusy"
                  title="删除这份复盘归档"
                  aria-label="删除复盘"
                  class="cl-btn-ghost cl-touch-target sm:h-8 sm:w-8 rounded-control flex items-center justify-center hover:cl-alert-danger"
                  :style="{ color: 'var(--cl-danger-text)' }"
                >
                  <Trash2 class="w-3.5 h-3.5" aria-hidden="true" />
                </button>
              </div>
            </div>

            <!-- 元数据行 -->
            <div class="flex items-center flex-wrap gap-x-2.5 gap-y-1 text-xs cl-text-muted cl-tabular">
              <span class="px-2 py-0.5 rounded-control cl-accent-soft font-medium">
                {{ templateLabel(activeReview.template) }}
              </span>
              <span>{{ formatDateRange(activeReview.start_date, activeReview.end_date) }}</span>
              <span
                v-if="activeReview.tag"
                class="px-2 py-0.5 rounded-control cl-subtle cl-text-secondary truncate max-w-[160px]"
              >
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
            class="cl-alert-danger mx-4 sm:mx-5 mt-4 px-3.5 py-2.5 rounded-inner border text-xs flex items-center justify-between gap-2"
          >
            <div class="flex items-center gap-1.5 min-w-0">
              <AlertCircle class="w-4 h-4 shrink-0" aria-hidden="true" />
              <span class="break-words">{{ readerError }}</span>
            </div>
            <button
              type="button"
              @click="readerError = ''"
              aria-label="关闭错误提示"
              class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control flex items-center justify-center shrink-0"
            >
              <X class="w-3.5 h-3.5" aria-hidden="true" />
            </button>
          </div>

          <!-- 行内微调编辑表单 -->
          <div v-if="isEditing" class="p-4 sm:p-5 space-y-3 cl-subtle">
            <div>
              <label for="review-edit-title" class="block text-xs font-medium cl-text-secondary mb-1">
                复盘标题
              </label>
              <input
                id="review-edit-title"
                v-model="editTitle"
                type="text"
                maxlength="160"
                class="w-full px-3.5 py-2 cl-input rounded-control text-sm outline-none"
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
                class="w-full px-3.5 py-2.5 cl-input rounded-control text-sm font-mono leading-relaxed outline-none resize-y"
                placeholder="编辑复盘 Markdown 内容..."
              ></textarea>
            </div>

            <div class="flex items-center justify-end gap-2 pt-1">
              <button
                type="button"
                @click="cancelEdit"
                :disabled="isSavingActive"
                class="cl-btn-secondary cl-touch-target px-3.5 py-2 rounded-control text-xs font-medium"
              >
                取消
              </button>
              <button
                type="button"
                @click="handleSaveEdit"
                :disabled="isSavingActive"
                class="cl-btn-primary cl-touch-target px-4 py-2 rounded-control text-xs font-medium inline-flex items-center justify-center gap-1.5"
              >
                <Loader2 v-if="isSavingActive" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
                <span>{{ isSavingActive ? '正在保存...' : '保存更改' }}</span>
              </button>
            </div>
          </div>

          <!-- 安全 Markdown 阅读视图 -->
          <div v-else class="px-4 sm:px-6 py-5 space-y-4">
            <div
              v-if="isRegeneratingActive"
              class="cl-alert-info inline-flex items-center gap-2 px-3 py-1.5 rounded-control border text-xs"
            >
              <Loader2 class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
              <span>正在基于原条件重新生成复盘内容...</span>
            </div>

            <div
              v-if="activeReview.content"
              class="prose prose-sm cl-prose break-words"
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
import { computed, nextTick, onMounted, ref, watch } from 'vue';
import {
  AlertCircle,
  ArrowLeft,
  Briefcase,
  CalendarCheck,
  Check,
  Compass,
  Copy,
  Loader2,
  Pencil,
  RefreshCw,
  Search,
  Sparkles,
  Trash2,
  X,
} from 'lucide-vue-next';
import { getApiErrorMessage, ReviewTemplateId } from '../api/client';
import { useCalendarStore } from '../stores/calendar';
import { useReviewsStore } from '../stores/reviews';
import { useUiStore } from '../stores/ui';
import { copyTextToClipboard } from '../utils/clipboard';
import { renderSafeMarkdown } from '../utils/markdown';
import PageHeader from '../components/ui/PageHeader.vue';
import StatePanel from '../components/ui/StatePanel.vue';
import ActivityHeatmap from '../components/ActivityHeatmap.vue';

type RangePresetId = 'today' | 'week' | 'month' | 'custom';

const ARCHIVE_PAGE_SIZE = 20;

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
const uiStore = useUiStore();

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

const archiveSearch = ref('');
const visibleArchiveCount = ref(ARCHIVE_PAGE_SIZE);
const mobilePane = ref<'list' | 'reader'>('list');
const readerPanelRef = ref<HTMLElement | null>(null);

const isEditing = ref(false);
const editTitle = ref('');
const editContent = ref('');
const readerError = ref('');
const copied = ref(false);

const activeReview = computed(() => reviewsStore.activeReview);

const filteredArchives = computed(() => {
  const q = archiveSearch.value.trim().toLowerCase();
  if (!q) return reviewsStore.reviews;
  return reviewsStore.reviews.filter((item) => {
    const tpl = templateLabel(item.template).toLowerCase();
    return (
      (item.title || '').toLowerCase().includes(q) ||
      (item.tag || '').toLowerCase().includes(q) ||
      (item.start_date || '').toLowerCase().includes(q) ||
      (item.end_date || '').toLowerCase().includes(q) ||
      tpl.includes(q)
    );
  });
});

const visibleArchives = computed(() => {
  return filteredArchives.value.slice(0, visibleArchiveCount.value);
});

watch(archiveSearch, () => {
  visibleArchiveCount.value = ARCHIVE_PAGE_SIZE;
});

function showMoreArchives() {
  visibleArchiveCount.value += ARCHIVE_PAGE_SIZE;
}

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

function scrollReaderIntoFocus() {
  if (typeof window === 'undefined' || window.innerWidth >= 1024) return;
  void nextTick(() => {
    const prefersReduced =
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    readerPanelRef.value?.scrollIntoView({
      block: 'start',
      behavior: prefersReduced ? 'auto' : 'smooth',
    });
  });
}

function selectArchiveItem(id: string) {
  reviewsStore.selectReview(id);
  isEditing.value = false;
  readerError.value = '';
  mobilePane.value = 'reader';
  scrollReaderIntoFocus();
}

function backToArchiveList() {
  mobilePane.value = 'list';
}

watch(
  () => activeReview.value?.id,
  () => {
    isEditing.value = false;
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
    readerError.value = '';
    mobilePane.value = 'reader';
    uiStore.pushToast({ type: 'success', message: '已生成新复盘归档' });
    scrollReaderIntoFocus();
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
    uiStore.pushToast({ type: 'success', message: '已复制复盘 Markdown 到剪贴板' });
    setTimeout(() => {
      copied.value = false;
    }, 2000);
  } else {
    uiStore.pushToast({ type: 'error', message: '复制失败，请检查浏览器剪贴板权限' });
  }
}

function startEdit() {
  if (!activeReview.value || isActiveBusy.value) return;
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
    uiStore.pushToast({ type: 'success', message: '已保存复盘修改' });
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
  readerError.value = '';
  try {
    await reviewsStore.regenerateReview(targetId, {
      template: targetTemplate,
      ...(targetCustomPrompt ? { custom_prompt: targetCustomPrompt } : {}),
    });
    uiStore.pushToast({ type: 'success', message: '已按原条件重新生成复盘' });
  } catch (err: unknown) {
    if (activeReview.value?.id === targetId) {
      readerError.value = getApiErrorMessage(err, '重新生成复盘失败，请稍后重试');
    }
  }
}

async function startDeleteConfirm() {
  if (!activeReview.value || isActiveBusy.value) return;
  const target = activeReview.value;
  const label = target.title || templateLabel(target.template);
  readerError.value = '';

  const confirmed = await uiStore.openConfirm({
    title: '删除复盘归档',
    message: `确认删除「${label}」吗？删除后将无法恢复。`,
    confirmLabel: '确认删除复盘',
    cancelLabel: '取消',
    variant: 'danger',
    onConfirm: async () => {
      await reviewsStore.deleteReview(target.id);
    },
  });

  if (confirmed) {
    isEditing.value = false;
    readerError.value = '';
    uiStore.pushToast({ type: 'success', message: '已删除复盘归档' });
    if (!reviewsStore.activeReview) {
      mobilePane.value = 'list';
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
