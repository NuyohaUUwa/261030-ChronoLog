<template>
  <StatePanel
    v-if="calendarStore.overviewLoading && !overview"
    variant="loading"
    skeleton-kind="list"
    :skeleton-count="4"
    title="正在加载近期待办与足迹..."
  />

  <StatePanel
    v-else-if="calendarStore.overviewError && !overview"
    variant="error"
    title="近期概览加载失败"
    :description="calendarStore.overviewError"
    action-label="重新加载"
    @action="calendarStore.fetchOverview()"
  />

  <section
    v-else-if="overview"
    aria-label="近期记录与未来待办总览"
    class="cl-card rounded-outer overflow-hidden min-w-0"
  >
    <!-- 顶部静谧脉冲指标行（无多层嵌盒） -->
    <div class="px-4 pt-3.5 pb-3 border-b cl-border-soft space-y-3">
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-[13px] font-semibold cl-text tracking-[-0.01em] truncate">
          待办与近期足迹
        </h2>
        <button
          type="button"
          @click="calendarStore.fetchOverview()"
          :disabled="calendarStore.overviewLoading"
          title="刷新概览"
          aria-label="刷新近期与待办总览"
          class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control inline-flex items-center justify-center cl-text-muted hover:cl-text shrink-0"
        >
          <RefreshCw
            class="w-3.5 h-3.5"
            :class="{ 'animate-spin': calendarStore.overviewLoading }"
            aria-hidden="true"
          />
        </button>
      </div>

      <!-- 统一三栏细线摘要 -->
      <div class="grid grid-cols-3 divide-x cl-border-soft text-left">
        <div class="pr-2.5 min-w-0">
          <div class="text-[11px] cl-text-muted truncate">近{{ overview.recent_days }}天</div>
          <div class="mt-0.5 text-base font-semibold cl-text cl-tabular leading-tight">
            {{ overview.past_stats.notes_last_7d }}<span class="text-[11px] font-normal cl-text-muted ml-0.5">篇</span>
          </div>
        </div>
        <div class="px-2.5 min-w-0">
          <div class="text-[11px] cl-text-muted truncate">已完成</div>
          <div class="mt-0.5 text-base font-semibold cl-accent-text cl-tabular leading-tight">
            {{ overview.past_stats.completed_todos_last_7d }}<span class="text-[11px] font-normal cl-text-muted ml-0.5">项</span>
          </div>
        </div>
        <div class="pl-2.5 min-w-0">
          <div class="text-[11px] cl-text-muted truncate">待办</div>
          <div class="mt-0.5 flex items-baseline gap-1.5 leading-tight">
            <span class="text-base font-semibold cl-text cl-tabular">{{ overview.pending_total }}</span>
            <span
              v-if="overview.overdue_count > 0"
              class="text-[11px] font-medium cl-tabular truncate"
              :style="{ color: 'var(--cl-danger-text)' }"
            >
              逾期 {{ overview.overdue_count }}
            </span>
          </div>
        </div>
      </div>

      <!-- 轻量分段切换：待办提醒 / 近期足迹 -->
      <div class="grid grid-cols-2 rounded-inner cl-subtle p-0.5 gap-0.5" role="tablist" aria-label="概览视图切换">
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'todos'"
          @click="activeTab = 'todos'"
          class="cl-touch-target md:min-h-0 py-1.5 rounded-control text-xs font-medium inline-flex items-center justify-center gap-1.5 transition-all"
          :class="activeTab === 'todos' ? 'cl-card-solid cl-text' : 'cl-text-muted hover:cl-text'"
        >
          <span>待办提醒</span>
          <span
            class="text-[10px] cl-tabular px-1.5 py-[1px] rounded-pill leading-tight"
            :class="
              overview.overdue_count > 0
                ? 'cl-alert-danger'
                : activeTab === 'todos'
                  ? 'cl-accent-soft cl-accent-text'
                  : 'cl-text-muted'
            "
          >
            {{ overview.pending_total }}
          </span>
        </button>

        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'recent'"
          @click="activeTab = 'recent'"
          class="cl-touch-target md:min-h-0 py-1.5 rounded-control text-xs font-medium inline-flex items-center justify-center gap-1.5 transition-all"
          :class="activeTab === 'recent' ? 'cl-card-solid cl-text' : 'cl-text-muted hover:cl-text'"
        >
          <span>近期足迹</span>
          <span class="text-[10px] cl-tabular cl-text-muted">
            {{ allRecentNotes.length }}
          </span>
        </button>
      </div>
    </div>

    <!-- 非阻塞错误条 -->
    <div
      v-if="calendarStore.overviewError"
      role="alert"
      class="cl-alert-warning mx-3.5 mt-3 px-3 py-2 rounded-control border text-xs flex items-center justify-between gap-2"
    >
      <span class="min-w-0 break-words">{{ calendarStore.overviewError }}</span>
      <button
        type="button"
        @click="calendarStore.fetchOverview()"
        class="cl-btn-secondary cl-touch-target md:min-h-0 shrink-0 px-2 py-0.5 rounded-control text-[11px] font-medium"
      >
        重试
      </button>
    </div>

    <!-- Tab 1: 未来待办（无内嵌盒子，细线列表 + 明确逾期日期与天数 + 完整展开） -->
    <div v-if="activeTab === 'todos'" role="tabpanel">
      <ul v-if="visibleReminders.length > 0" class="divide-y cl-border-soft">
        <li
          v-for="item in visibleReminders"
          :key="`${item.note_id}:${item.rem_id}`"
          class="group px-4 py-2.5 flex items-start gap-2.5 transition-colors cl-hover-surface"
        >
          <button
            type="button"
            @click="handleCompleteReminder(item)"
            :disabled="notesStore.offlineMode || isReminderBusy(item)"
            :aria-label="`标记待办「${item.title}」已完成`"
            :title="notesStore.offlineMode ? '离线只读模式下暂不可修改' : '点击标记完成'"
            class="cl-touch-target md:w-5 md:h-5 mt-0.5 rounded-full shrink-0 inline-flex items-center justify-center cl-text-muted hover:cl-accent-text transition-colors"
          >
            <Loader2
              v-if="isReminderBusy(item)"
              class="w-4 h-4 animate-spin cl-accent-text"
              aria-hidden="true"
            />
            <Circle v-else class="w-[17px] h-[17px] group-hover:hidden" aria-hidden="true" />
            <CheckCircle2
              v-if="!isReminderBusy(item)"
              class="w-[17px] h-[17px] hidden group-hover:block cl-accent-text"
              aria-hidden="true"
            />
          </button>

          <button
            type="button"
            @click="locateOrFilterNote(item.note_id, item.date)"
            class="flex-1 min-w-0 text-left space-y-1 focus-visible:outline-none"
            :title="`查看关联笔记（${item.date}）`"
          >
            <div class="text-[13px] font-medium cl-text leading-snug break-words [overflow-wrap:anywhere]">
              {{ item.title }}
            </div>

            <div class="flex items-center flex-wrap gap-x-2 gap-y-0.5 text-[11px] cl-tabular">
              <span
                v-if="item.is_overdue"
                class="font-medium"
                :style="{ color: 'var(--cl-danger-text)' }"
              >
                {{ formatOverviewReminderTime(item) }} · {{ formatOverdueSpan(item.end_at || item.date) }}
              </span>
              <span
                v-else-if="item.date === overview.today"
                class="font-medium"
                :style="{ color: 'var(--cl-warning-text)' }"
              >
                {{ formatOverviewReminderTime(item) }}
              </span>
              <span v-else class="cl-text-muted">
                {{ formatOverviewReminderTime(item) }}
              </span>
            </div>

            <div
              v-if="cleanPreview(item.note_preview)"
              class="text-[11px] cl-text-muted truncate"
            >
              {{ cleanPreview(item.note_preview) }}
            </div>
          </button>
        </li>
      </ul>

      <div v-else class="px-4 py-7 text-center space-y-1">
        <p class="text-xs font-medium cl-text-secondary">近期暂无待办</p>
        <p class="text-[11px] cl-text-muted leading-relaxed">
          记事时提到具体时间，系统会自动为你生成提醒
        </p>
      </div>

      <!-- 显式展开其余待办（绝不静默截断） -->
      <div
        v-if="allReminders.length > INITIAL_VISIBLE_REMINDERS"
        class="px-4 py-2 border-t cl-border-soft text-center"
      >
        <button
          type="button"
          @click="showAllReminders = !showAllReminders"
          class="cl-btn-ghost cl-touch-target md:min-h-0 w-full py-1 rounded-control text-xs font-medium cl-accent-text hover:underline cl-tabular"
        >
          {{
            showAllReminders
              ? '收起部分待办'
              : `展开其余 ${allReminders.length - INITIAL_VISIBLE_REMINDERS} 项（共 ${overview.pending_total} 项）`
          }}
        </button>
      </div>
    </div>

    <!-- Tab 2: 近期足迹（纯文本摘要，细线分隔） -->
    <div v-else role="tabpanel">
      <ul v-if="allRecentNotes.length > 0" class="divide-y cl-border-soft max-h-[420px] overflow-y-auto">
        <li v-for="item in allRecentNotes" :key="item.id">
          <button
            type="button"
            @click="locateOrFilterNote(item.id, item.date)"
            class="w-full text-left px-4 py-2.5 space-y-1 transition-colors cl-hover-surface min-w-0"
            :title="`定位或按 ${item.date} 筛选`"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-1.5 min-w-0 flex-wrap">
                <span class="text-[11px] font-medium cl-text-muted cl-tabular shrink-0">
                  {{ item.date === overview.today ? '今天' : formatShortDate(item.date) }} {{ formatTimeOfDay(item.created_at) }}
                </span>
                <MoodBadge
                  v-if="!item.is_locked_capsule && item.mood"
                  :mood="item.mood"
                  size="xs"
                />
                <span
                  v-if="item.is_locked_capsule"
                  class="cl-alert-warning inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-pill text-[10px] font-medium"
                >
                  <Lock class="w-2.5 h-2.5" aria-hidden="true" />
                  <span>封印中</span>
                </span>
              </div>

              <span
                v-if="!item.is_locked_capsule && (item.completed_reminders_count > 0 || item.pending_reminders_count > 0)"
                class="text-[10px] cl-text-muted cl-tabular shrink-0"
              >
                待办 {{ item.completed_reminders_count }}/{{ item.completed_reminders_count + item.pending_reminders_count }}
              </span>
            </div>

            <div
              class="text-xs leading-relaxed break-words [overflow-wrap:anywhere] line-clamp-2"
              :class="item.is_locked_capsule ? 'cl-text-muted italic' : 'cl-text-secondary'"
            >
              {{ item.is_locked_capsule ? item.preview : (cleanPreview(item.preview) || '（暂无正文内容）') }}
            </div>

            <div
              v-if="!item.is_locked_capsule && item.tags && item.tags.length > 0"
              class="flex items-center flex-wrap gap-1.5 pt-0.5"
            >
              <span
                v-for="tag in item.tags.slice(0, 3)"
                :key="tag"
                class="text-[10px] cl-text-muted truncate max-w-[120px]"
              >
                #{{ tag }}
              </span>
            </div>
          </button>
        </li>
      </ul>

      <div v-else class="px-4 py-7 text-center space-y-1">
        <p class="text-xs font-medium cl-text-secondary">近 {{ overview.recent_days }} 天暂无记录</p>
        <p class="text-[11px] cl-text-muted">在记事框写下今天的第一条想法吧</p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue';
import {
  CheckCircle2,
  Circle,
  Loader2,
  Lock,
  RefreshCw,
} from 'lucide-vue-next';
import { getApiErrorMessage, OverviewReminderItem } from '../api/client';
import { useCalendarStore } from '../stores/calendar';
import { useNotesStore } from '../stores/notes';
import { useUiStore } from '../stores/ui';
import { stripMarkdownToPlainText } from '../utils/markdown';
import { formatReminderRange } from '../utils/calendarLayout';
import MoodBadge from './ui/MoodBadge.vue';
import StatePanel from './ui/StatePanel.vue';

const emit = defineEmits<{
  (e: 'locate-note'): void;
}>();

const INITIAL_VISIBLE_REMINDERS = 6;

const calendarStore = useCalendarStore();
const notesStore = useNotesStore();
const uiStore = useUiStore();

const activeTab = ref<'todos' | 'recent'>('todos');
const showAllReminders = ref(false);
const busyReminders = reactive<Record<string, boolean>>({});

onMounted(() => {
  void calendarStore.fetchOverview();
});

const overview = computed(() => calendarStore.overview);

const allReminders = computed(() => overview.value?.upcoming_reminders || []);

const visibleReminders = computed(() => {
  if (showAllReminders.value) return allReminders.value;
  return allReminders.value.slice(0, INITIAL_VISIBLE_REMINDERS);
});

const allRecentNotes = computed(() => overview.value?.recent_notes || []);

function cleanPreview(raw?: string): string {
  return stripMarkdownToPlainText(raw || '');
}

function reminderKey(item: OverviewReminderItem): string {
  return `${item.note_id}:${item.rem_id}`;
}

function isReminderBusy(item: OverviewReminderItem): boolean {
  return Boolean(busyReminders[reminderKey(item)]);
}

function formatOverviewReminderTime(item: OverviewReminderItem): string {
  return formatReminderRange(item, {
    showDate: true,
    todayYmd: overview.value?.today,
  });
}

function formatShortDate(dateStr: string): string {
  if (!dateStr) return '';
  const parts = dateStr.split('-');
  if (parts.length === 3) {
    return `${parts[1]}-${parts[2]}`;
  }
  return dateStr;
}

function formatOverdueSpan(dateOrIso: string): string {
  const todayStr = overview.value?.today;
  if (!dateOrIso || !todayStr) return '已逾期';
  let refDateStr = dateOrIso;
  if (dateOrIso.includes('T')) {
    const parsed = new Date(dateOrIso);
    if (!Number.isNaN(parsed.getTime())) {
      const pad = (n: number) => String(n).padStart(2, '0');
      refDateStr = `${parsed.getFullYear()}-${pad(parsed.getMonth() + 1)}-${pad(parsed.getDate())}`;
    }
  }
  const d1 = Date.parse(`${refDateStr}T00:00:00Z`);
  const d2 = Date.parse(`${todayStr}T00:00:00Z`);
  if (Number.isNaN(d1) || Number.isNaN(d2)) return '已逾期';
  const diffDays = Math.floor((d2 - d1) / 86400_000);
  if (diffDays <= 0) return '今日已过时';
  return `已逾期 ${diffDays} 天`;
}

function formatTimeOfDay(isoStr: string): string {
  if (!isoStr) return '';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return '';
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`;
}

async function locateOrFilterNote(noteId: string, dateStr: string) {
  emit('locate-note');
  const existsInCurrentList = notesStore.notes.some((n) => n.id === noteId);
  if (existsInCurrentList) {
    uiStore.triggerHighlightNote(noteId);
    await nextTick();
    document.getElementById(`note-${noteId}`)?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    return;
  }
  if (dateStr) {
    notesStore.setSelectedDate(dateStr);
    uiStore.triggerHighlightNote(noteId);
  }
}

async function handleCompleteReminder(item: OverviewReminderItem) {
  const key = reminderKey(item);
  if (notesStore.offlineMode || busyReminders[key]) return;
  busyReminders[key] = true;
  try {
    await notesStore.completeReminder(item.note_id, item.rem_id);
    uiStore.pushToast({
      type: 'success',
      message: `已完成待办「${item.title}」`,
      actionLabel: '撤销',
      onAction: async () => {
        await notesStore.reopenReminder(item.note_id, item.rem_id);
      },
    });
  } catch (err: unknown) {
    uiStore.pushToast({
      type: 'error',
      message: getApiErrorMessage(err, '标记待办完成失败，请稍后重试'),
    });
  } finally {
    delete busyReminders[key];
  }
}
</script>
