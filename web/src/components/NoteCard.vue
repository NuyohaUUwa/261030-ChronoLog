<template>
  <article
    :id="'note-' + note.id"
    class="cl-card rounded-2xl transition-shadow duration-200 overflow-hidden"
  >
    <!-- 卡片头部：时间、心情、胶囊状态与右侧轻量操作 -->
    <div class="px-4 sm:px-5 py-3 cl-card-header flex items-center justify-between gap-2">
      <div class="flex items-center flex-wrap gap-2 text-xs cl-text-muted min-w-0">
        <time class="inline-flex items-center gap-1.5 font-medium tabular-nums shrink-0">
          <Clock class="w-3.5 h-3.5 opacity-75" />
          <span>{{ formatTime(note.created_at) }}</span>
        </time>

        <span
          v-if="moodMeta"
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-[11px] font-medium border"
          :class="moodMeta.badgeClass"
        >
          <span>{{ moodMeta.emoji }}</span>
          <span>{{ moodMeta.label }}</span>
        </span>

        <span
          v-if="isCapsule && isLocked"
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-[11px] font-medium bg-amber-500/12 text-amber-700 dark:text-amber-300 border border-amber-500/30"
          :title="`将于 ${formatRemindTime(note.unlock_at || '')} 解锁`"
        >
          <Lock class="w-3 h-3" />
          <span>胶囊封印中</span>
        </span>
        <span
          v-else-if="isCapsule && !isLocked"
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-[11px] font-medium bg-amber-500/12 text-amber-700 dark:text-amber-200 border border-amber-500/30"
          :title="`已于 ${formatRemindTime(note.unlock_at || '')} 解锁`"
        >
          <LockOpen class="w-3 h-3" />
          <span>胶囊已解封</span>
        </span>
      </div>

      <div class="flex items-center gap-0.5 shrink-0">
        <button
          v-if="!isLocked"
          type="button"
          @click.stop="copyMarkdown"
          :aria-label="copied ? '已复制 Markdown 正文' : '复制 Markdown 正文'"
          :title="copied ? '已复制到剪贴板' : '复制 Markdown'"
          class="px-2 py-1 rounded-lg text-xs cl-text-muted hover:cl-text hover:bg-black/[0.04] dark:hover:bg-white/[0.06] transition-colors inline-flex items-center gap-1"
        >
          <Check v-if="copied" class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
          <Copy v-else class="w-3.5 h-3.5" />
          <span v-if="copied" class="text-[11px] text-emerald-600 dark:text-emerald-400 font-medium">已复制</span>
        </button>

        <button
          v-if="!isEditing && !isLocked"
          type="button"
          @click.stop="startEdit"
          :disabled="isReadOnly || actionBusy"
          aria-label="编辑笔记正文、标签与提醒"
          :title="isReadOnly ? '离线只读模式下暂不可编辑' : '编辑'"
          class="p-1.5 cl-text-muted hover:cl-text rounded-lg hover:bg-black/[0.04] dark:hover:bg-white/[0.06] disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
        >
          <Pencil class="w-3.5 h-3.5" />
        </button>

        <button
          type="button"
          @click.stop="startDeleteConfirm"
          :disabled="isReadOnly || actionBusy"
          aria-label="删除笔记"
          :title="isReadOnly ? '离线只读模式下暂不可删除' : '删除'"
          class="p-1.5 cl-text-muted hover:text-red-600 dark:hover:text-red-400 rounded-lg hover:bg-red-500/10 disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
        >
          <Trash2 class="w-3.5 h-3.5" />
        </button>
      </div>
    </div>

    <!-- 行内操作异常提示条 -->
    <div
      v-if="actionError"
      role="alert"
      class="mx-4 sm:mx-5 mt-3 px-3 py-2 rounded-xl bg-red-500/10 border border-red-500/25 text-xs text-red-600 dark:text-red-300 flex items-center justify-between gap-2"
    >
      <div class="flex items-center gap-1.5 min-w-0">
        <AlertCircle class="w-3.5 h-3.5 shrink-0" />
        <span class="break-words">{{ actionError }}</span>
      </div>
      <button
        type="button"
        @click.stop="actionError = ''"
        aria-label="关闭错误提示"
        class="shrink-0 opacity-75 hover:opacity-100 p-0.5 rounded"
      >
        <X class="w-3.5 h-3.5" />
      </button>
    </div>

    <!-- 行内两步删除确认条 -->
    <div
      v-if="confirmDelete"
      class="px-4 sm:px-5 py-2.5 bg-red-500/10 border-b border-red-500/20 flex items-center justify-between flex-wrap gap-2 text-xs"
    >
      <span class="text-red-700 dark:text-red-300 font-medium">确认删除这条笔记吗？删除后将无法恢复。</span>
      <div class="flex items-center gap-2">
        <button
          type="button"
          @click.stop="handleDelete"
          :disabled="actionBusy"
          class="px-3 py-1 rounded-lg bg-red-600 hover:bg-red-700 text-white font-medium disabled:opacity-50 transition-colors"
        >
          {{ actionBusy ? '删除中...' : '确认删除' }}
        </button>
        <button
          type="button"
          @click.stop="cancelDeleteConfirm"
          :disabled="actionBusy"
          class="px-3 py-1 rounded-lg cl-card-solid cl-text-secondary border cl-border hover:opacity-85 disabled:opacity-50 transition-opacity"
        >
          取消
        </button>
      </div>
    </div>

    <!-- 待办提醒条（独立于头部操作栏，避免拥挤） -->
    <div
      v-if="!isEditing && !isLocked && note.reminders && note.reminders.length > 0"
      class="px-4 sm:px-5 pt-3 flex items-center flex-wrap gap-1.5"
    >
      <template v-for="rem in note.reminders" :key="rem.id">
        <div
          v-if="rem.status === 'pending'"
          class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs font-medium bg-amber-500/12 text-amber-800 dark:text-amber-200 border border-amber-500/25"
          :title="rem.reason || '到期提醒'"
        >
          <Bell class="w-3 h-3 text-amber-600 dark:text-amber-400 shrink-0" />
          <span class="break-words">{{ rem.title }}</span>
          <span class="text-[11px] opacity-75 tabular-nums">{{ formatRemindTime(rem.remind_at) }}</span>
          <button
            type="button"
            @click.stop="handleCompleteReminder(rem.id)"
            :disabled="isReadOnly || actionBusy"
            :aria-label="`标记待办「${rem.title}」已完成`"
            :title="isReadOnly ? '离线只读模式下暂不可修改' : '标记完成'"
            class="ml-0.5 opacity-75 hover:opacity-100 hover:text-emerald-600 dark:hover:text-emerald-300 disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
          >
            <CheckCircle class="w-3.5 h-3.5" />
          </button>
          <button
            type="button"
            @click.stop="handleCancelReminder(rem.id)"
            :disabled="isReadOnly || actionBusy"
            :aria-label="`取消待办「${rem.title}」`"
            :title="isReadOnly ? '离线只读模式下暂不可修改' : '取消待办'"
            class="opacity-75 hover:opacity-100 hover:text-red-500 disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
          >
            <XCircle class="w-3.5 h-3.5" />
          </button>
        </div>

        <div
          v-else-if="rem.status === 'completed'"
          class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs cl-subtle cl-text-muted"
          title="已完成待办，点击恢复"
        >
          <Check class="w-3 h-3 text-emerald-600 dark:text-emerald-400 shrink-0" />
          <span class="line-through">{{ rem.title }}</span>
          <button
            type="button"
            @click.stop="handleReopenReminder(rem.id)"
            :disabled="isReadOnly || actionBusy"
            :aria-label="`恢复待办「${rem.title}」为未完成`"
            :title="isReadOnly ? '离线只读模式下暂不可修改' : '恢复为未完成'"
            class="opacity-70 hover:opacity-100 hover:cl-accent-text disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
          >
            <RotateCcw class="w-3 h-3" />
          </button>
        </div>

        <div
          v-else-if="rem.status === 'cancelled'"
          class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs cl-subtle cl-text-muted opacity-75"
          title="已取消待办，点击恢复"
        >
          <span class="line-through">{{ rem.title }}（已取消）</span>
          <button
            type="button"
            @click.stop="handleReopenReminder(rem.id)"
            :disabled="isReadOnly || actionBusy"
            :aria-label="`恢复待办「${rem.title}」为未完成`"
            :title="isReadOnly ? '离线只读模式下暂不可修改' : '恢复为未完成'"
            class="opacity-70 hover:opacity-100 hover:cl-accent-text disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
          >
            <RotateCcw class="w-3 h-3" />
          </button>
        </div>
      </template>
    </div>

    <!-- 卡片主体：二次编辑表单 -->
    <div v-if="isEditing" class="p-4 sm:p-5 space-y-3 cl-subtle">
      <div
        v-if="editError"
        role="alert"
        class="px-3 py-1.5 rounded-lg bg-red-500/10 border border-red-500/25 text-xs text-red-600 dark:text-red-300"
      >
        {{ editError }}
      </div>

      <div>
        <label :for="`edit-content-${note.id}`" class="block text-xs font-medium cl-text-secondary mb-1">
          正文内容（支持 Markdown）
        </label>
        <textarea
          :id="`edit-content-${note.id}`"
          v-model="editContent"
          rows="5"
          class="w-full px-3.5 py-2.5 cl-input rounded-xl text-sm outline-none transition-colors resize-y leading-relaxed"
          placeholder="输入笔记正文..."
        ></textarea>
      </div>

      <div>
        <label :for="`edit-tags-${note.id}`" class="block text-xs font-medium cl-text-secondary mb-1">
          标签分类（逗号或空格分隔，如：工作/方案, 会议）
        </label>
        <input
          :id="`edit-tags-${note.id}`"
          v-model="editTagsStr"
          type="text"
          class="w-full px-3.5 py-2 cl-input rounded-xl text-xs outline-none transition-colors"
          placeholder="标签分类..."
        />
      </div>

      <div class="flex items-center flex-wrap gap-1.5">
        <span class="text-xs font-medium cl-text-secondary mr-1">心情:</span>
        <button
          v-for="m in MOOD_OPTIONS"
          :key="m.id"
          type="button"
          @click="editMood = editMood === m.id ? '' : m.id"
          class="px-2.5 py-1 rounded-lg text-[11px] font-medium border transition-colors"
          :class="
            editMood === m.id
              ? m.badgeClass
              : 'cl-card-solid cl-text-muted cl-border-soft hover:cl-text'
          "
        >
          {{ m.emoji }} {{ m.label }}
        </button>
      </div>

      <!-- 提醒待办编辑区 -->
      <div class="pt-2 border-t cl-border-soft space-y-2">
        <div class="flex items-center justify-between">
          <span class="text-xs font-medium cl-text-secondary inline-flex items-center gap-1">
            <Bell class="w-3.5 h-3.5 cl-accent-text" />
            <span>提醒待办（{{ editReminders.length }}）</span>
          </span>
          <button
            type="button"
            @click="addDraftReminder"
            :disabled="saving || editReminders.length >= 20"
            class="px-2.5 py-1 rounded-lg text-[11px] font-medium cl-accent-soft border border-brand-500/25 hover:opacity-85 disabled:opacity-45 transition-opacity"
          >
            + 添加提醒
          </button>
        </div>

        <div v-if="editReminders.length === 0" class="text-[11px] cl-text-muted py-1">
          暂无提醒待办，点击「+ 添加提醒」可手动设定定时提醒。
        </div>

        <div v-else class="space-y-2">
          <div
            v-for="(rem, idx) in editReminders"
            :key="rem.localKey"
            class="p-2.5 rounded-xl cl-card-solid border cl-border-soft space-y-2"
          >
            <div class="flex items-center gap-2">
              <input
                v-model="rem.title"
                type="text"
                maxlength="120"
                :aria-label="`第 ${idx + 1} 条提醒标题`"
                placeholder="提醒标题（必填）"
                class="flex-1 min-w-0 px-2.5 py-1.5 cl-input rounded-lg text-xs outline-none"
              />
              <button
                type="button"
                @click="removeDraftReminder(rem.localKey)"
                :disabled="saving"
                :aria-label="`移除提醒 ${rem.title || idx + 1}`"
                title="移除这条提醒"
                class="shrink-0 p-1.5 rounded-lg cl-text-muted hover:text-red-500 hover:bg-red-500/10 disabled:opacity-40 transition-colors"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
            <div class="flex items-center flex-wrap gap-2">
              <input
                v-model="rem.remindAtLocal"
                type="datetime-local"
                :aria-label="`第 ${idx + 1} 条提醒时间`"
                class="flex-1 min-w-[180px] px-2.5 py-1 cl-input rounded-lg text-xs outline-none font-mono"
              />
              <select
                v-model="rem.status"
                :aria-label="`第 ${idx + 1} 条提醒状态`"
                class="px-2 py-1 cl-input rounded-lg text-xs outline-none"
              >
                <option value="pending">待完成</option>
                <option value="completed">已完成</option>
                <option value="cancelled">已取消</option>
              </select>
            </div>
          </div>
        </div>
      </div>

      <div class="flex items-center justify-end gap-2 pt-2">
        <button
          type="button"
          @click="cancelEdit"
          :disabled="saving"
          class="px-3 py-1.5 rounded-lg border cl-border text-xs cl-text-secondary hover:opacity-80 transition-opacity"
        >
          取消
        </button>
        <button
          type="button"
          @click="saveEdit"
          :disabled="saving"
          class="px-4 py-1.5 rounded-lg bg-brand-600 hover:bg-brand-700 text-white text-xs font-medium disabled:opacity-50 transition-colors"
        >
          {{ saving ? '保存中...' : '保存修改' }}
        </button>
      </div>
    </div>

    <!-- 卡片主体：时光胶囊封印态 -->
    <div v-else-if="isLocked" class="p-5">
      <div class="rounded-xl bg-amber-500/[0.07] border border-amber-500/25 p-5 text-center space-y-3">
        <div class="w-10 h-10 mx-auto rounded-xl bg-amber-500/15 border border-amber-500/30 flex items-center justify-center text-amber-600 dark:text-amber-300">
          <Lock class="w-4 h-4" />
        </div>
        <div class="space-y-1">
          <h4 class="text-sm font-semibold text-amber-900 dark:text-amber-200">
            时光胶囊封存中
          </h4>
          <p class="text-xs text-amber-800/85 dark:text-amber-300/85 tabular-nums">
            距离解封还有 <span class="font-semibold">{{ unlockCountdownText }}</span>（{{ formatFullDateTime(note.unlock_at || '') }}）
          </p>
        </div>

        <div
          v-if="note.processing_status === 'processing'"
          class="inline-flex items-center gap-1.5 px-3 py-1 rounded-lg text-[11px] bg-amber-500/15 text-amber-800 dark:text-amber-200 border border-amber-500/25"
        >
          <Loader2 class="w-3 h-3 animate-spin" />
          <span>正在同步云端版本与润色...</span>
        </div>

        <div
          v-if="unsealError"
          role="alert"
          class="px-3 py-1.5 rounded-lg bg-red-500/10 border border-red-500/25 text-xs text-red-600 dark:text-red-300"
        >
          {{ unsealError }}
        </div>

        <div v-if="!confirmUnseal" class="pt-1">
          <button
            type="button"
            @click="startUnsealConfirm"
            :disabled="isReadOnly || note.processing_status === 'processing'"
            class="px-3.5 py-1.5 rounded-lg text-xs font-medium bg-amber-500/15 hover:bg-amber-500/25 disabled:opacity-50 disabled:cursor-not-allowed text-amber-800 dark:text-amber-200 border border-amber-500/35 transition-colors"
          >
            {{
              isReadOnly
                ? '离线只读模式暂不可拆封'
                : note.processing_status === 'processing'
                  ? '初始化同步中...'
                  : '提前拆封胶囊'
            }}
          </button>
        </div>

        <div v-else class="pt-1 flex items-center justify-center flex-wrap gap-2 text-xs">
          <span class="text-amber-800 dark:text-amber-200 font-medium">确认提前拆封这条时光胶囊吗？</span>
          <button
            type="button"
            @click="handleUnsealNow"
            :disabled="unsealing || note.processing_status === 'processing'"
            class="px-3 py-1 rounded-lg bg-amber-600 hover:bg-amber-700 text-white font-medium disabled:opacity-50 transition-colors"
          >
            {{ unsealing ? '拆封中...' : '确认拆封' }}
          </button>
          <button
            type="button"
            @click="cancelUnsealConfirm"
            :disabled="unsealing"
            class="px-3 py-1 rounded-lg cl-card-solid cl-text-secondary border cl-border hover:opacity-85 transition-opacity"
          >
            再等等
          </button>
        </div>
      </div>
    </div>

    <!-- 卡片主体：常规阅读模式 -->
    <div v-else class="px-4 sm:px-5 py-4">
      <div
        v-if="note.processing_status === 'processing'"
        class="mb-3 inline-flex items-center gap-2 text-xs cl-accent-soft px-3 py-1.5 rounded-lg border border-brand-500/20"
      >
        <Loader2 class="w-3.5 h-3.5 animate-spin" />
        <span>AI 正在润色与抽取标签、待办...</span>
      </div>

      <div
        v-else-if="note.processing_status === 'failed'"
        class="mb-3 flex items-center justify-between gap-2 text-xs text-red-600 dark:text-red-300 bg-red-500/10 px-3 py-2 rounded-lg border border-red-500/25"
      >
        <div class="flex items-center gap-1.5 min-w-0">
          <AlertCircle class="w-3.5 h-3.5 shrink-0" />
          <span class="break-words">{{ note.failure_reason || 'AI 处理失败，原稿已安全留存' }}</span>
        </div>
        <button
          type="button"
          @click.stop="handleRetry"
          :disabled="isReadOnly || actionBusy"
          class="text-xs font-medium underline hover:opacity-80 disabled:opacity-40 disabled:cursor-not-allowed inline-flex items-center gap-1 shrink-0"
        >
          <RotateCcw class="w-3 h-3" />
          <span>重试</span>
        </button>
      </div>

      <div
        v-if="note.polished_content"
        class="prose prose-sm max-w-[72ch] cl-prose leading-relaxed break-words"
        v-html="renderedPolishedContent"
      ></div>
      <div
        v-else
        class="cl-text-secondary text-sm max-w-[72ch] leading-relaxed whitespace-pre-line break-words"
      >{{ note.raw_content }}</div>
    </div>

    <!-- 卡片底部：标签与原稿抽屉触发器 -->
    <div
      v-if="!isLocked || (note.tags && note.tags.length > 0)"
      class="px-4 sm:px-5 py-2.5 cl-card-footer flex items-center justify-between flex-wrap gap-2"
    >
      <div class="flex items-center flex-wrap gap-1.5 min-w-0">
        <button
          v-for="tag in note.tags"
          :key="tag"
          type="button"
          @click.stop="handleTagClick(tag)"
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-xs font-medium cl-subtle cl-text-secondary hover:cl-accent-soft hover:cl-accent-text transition-colors"
        >
          <span>#{{ tag }}</span>
        </button>
      </div>

      <button
        v-if="!isLocked"
        type="button"
        @click="showRaw = !showRaw"
        :aria-expanded="showRaw"
        class="text-xs cl-text-muted hover:cl-text inline-flex items-center gap-1 px-2 py-1 rounded-lg hover:bg-black/[0.04] dark:hover:bg-white/[0.06] transition-colors shrink-0"
      >
        <FileText class="w-3.5 h-3.5" />
        <span>{{ showRaw ? '收起原稿' : '原稿' }}</span>
        <ChevronDown class="w-3 h-3 transition-transform" :class="{ 'rotate-180': showRaw }" />
      </button>
    </div>

    <!-- 原稿抽屉 -->
    <div v-if="showRaw && !isLocked" class="px-4 sm:px-5 py-3 cl-subtle border-t cl-border-soft text-xs cl-text-secondary">
      <div class="font-medium cl-text-muted mb-1.5">原始记录</div>
      <pre class="whitespace-pre-wrap font-mono text-xs cl-text-secondary leading-relaxed break-words">{{ note.raw_content }}</pre>
    </div>
  </article>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue';
import {
  Clock,
  Bell,
  CheckCircle,
  Trash2,
  Loader2,
  AlertCircle,
  RotateCcw,
  ChevronDown,
  FileText,
  Pencil,
  XCircle,
  Lock,
  LockOpen,
  Copy,
  Check,
  X,
} from 'lucide-vue-next';
import { getApiErrorMessage, Note, Reminder } from '../api/client';
import { useNotesStore } from '../stores/notes';
import { getMoodMeta, MOOD_OPTIONS } from '../utils/moods';
import { copyTextToClipboard } from '../utils/clipboard';
import { renderSafeMarkdown } from '../utils/markdown';

const props = defineProps<{
  note: Note;
}>();

const notesStore = useNotesStore();
const isReadOnly = computed(() => notesStore.offlineMode);

const showRaw = ref(false);
const copied = ref(false);
const nowMs = ref(Date.now());
let tickTimer: number | undefined;

onMounted(() => {
  if (isLocked.value) {
    tickTimer = window.setInterval(() => {
      nowMs.value = Date.now();
    }, 30_000);
  }
});

onBeforeUnmount(() => {
  if (tickTimer) {
    clearInterval(tickTimer);
  }
});

const moodMeta = computed(() => getMoodMeta(props.note.mood));

const unlockMs = computed(() => {
  if (!props.note.unlock_at) return NaN;
  return Date.parse(props.note.unlock_at);
});

const isCapsule = computed(() => {
  return !!props.note.unlock_at && !Number.isNaN(unlockMs.value);
});

const isLocked = computed(() => {
  return isCapsule.value && unlockMs.value > nowMs.value;
});

const unlockCountdownText = computed(() => {
  const diff = Math.max(0, unlockMs.value - nowMs.value);
  const mins = Math.floor(diff / 60_000);
  const days = Math.floor(mins / 1440);
  const hours = Math.floor((mins % 1440) / 60);
  const remMins = mins % 60;
  if (days > 0) return `${days} 天 ${hours} 小时`;
  if (hours > 0) return `${hours} 小时 ${remMins} 分钟`;
  return `${Math.max(1, remMins)} 分钟`;
});

const confirmUnseal = ref(false);
const unsealing = ref(false);
const unsealError = ref('');

function startUnsealConfirm() {
  if (isReadOnly.value || props.note.processing_status === 'processing') return;
  unsealError.value = '';
  confirmUnseal.value = true;
}

function cancelUnsealConfirm() {
  unsealError.value = '';
  confirmUnseal.value = false;
}

async function handleUnsealNow() {
  if (unsealing.value) return;
  if (props.note.processing_status === 'processing') {
    unsealError.value = '胶囊正在同步云端初始化，请稍候片刻再拆封';
    return;
  }
  unsealing.value = true;
  unsealError.value = '';
  try {
    await notesStore.updateNote(props.note.id, {
      unlock_at: new Date().toISOString(),
      updated_at: props.note.updated_at,
    });
    confirmUnseal.value = false;
    nowMs.value = Date.now();
  } catch (err: unknown) {
    const status = (err as { response?: { status?: number } })?.response?.status;
    if (status === 409) {
      try {
        await notesStore.refreshNote(props.note.id);
      } catch {
        // ignore refresh error
      }
      unsealError.value = '胶囊状态刚刚由后台更新，已为您刷新最新版本，请再次确认拆封';
    } else {
      unsealError.value = getApiErrorMessage(err, '提前拆封失败，请稍后重试');
    }
  } finally {
    unsealing.value = false;
  }
}

const confirmDelete = ref(false);
const actionBusy = ref(false);
const actionError = ref('');

function startDeleteConfirm() {
  if (isReadOnly.value || actionBusy.value) return;
  actionError.value = '';
  confirmDelete.value = true;
}

function cancelDeleteConfirm() {
  if (actionBusy.value) return;
  confirmDelete.value = false;
}

interface DraftReminder {
  localKey: string;
  id: string;
  title: string;
  remindAtLocal: string;
  initialRemindAtLocal: string;
  originalRemindAt: string;
  status: Reminder['status'];
  notification_status: Reminder['notification_status'];
  reason?: string;
}

function toDatetimeLocalValue(isoStr: string): string {
  if (!isoStr) return '';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return '';
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function defaultReminderLocalValue(): string {
  const d = new Date(Date.now() + 60 * 60 * 1000);
  d.setSeconds(0, 0);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

const isEditing = ref(false);
const editContent = ref('');
const editTagsStr = ref('');
const editMood = ref('');
const editReminders = ref<DraftReminder[]>([]);
const draftBaseUpdatedAt = ref('');
const saving = ref(false);
const editError = ref('');

function startEdit() {
  if (isReadOnly.value || actionBusy.value) return;
  confirmDelete.value = false;
  actionError.value = '';
  editContent.value = props.note.polished_content || props.note.raw_content;
  editTagsStr.value = (props.note.tags || []).join(', ');
  editMood.value = props.note.mood || '';
  editReminders.value = (props.note.reminders || []).map((r, idx) => {
    const localVal = toDatetimeLocalValue(r.remind_at);
    return {
      localKey: r.id || `existing_${idx}_${Date.now()}`,
      id: r.id || '',
      title: r.title || '',
      remindAtLocal: localVal,
      initialRemindAtLocal: localVal,
      originalRemindAt: r.remind_at || '',
      status: r.status || 'pending',
      notification_status: r.notification_status || 'pending',
      reason: r.reason,
    };
  });
  draftBaseUpdatedAt.value = props.note.updated_at;
  editError.value = '';
  isEditing.value = true;
}

function addDraftReminder() {
  if (editReminders.value.length >= 20) {
    editError.value = '单条笔记最多支持 20 条提醒待办';
    return;
  }
  editError.value = '';
  editReminders.value.push({
    localKey: `new_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    id: '',
    title: '',
    remindAtLocal: defaultReminderLocalValue(),
    initialRemindAtLocal: '',
    originalRemindAt: '',
    status: 'pending',
    notification_status: 'pending',
  });
}

function removeDraftReminder(localKey: string) {
  editReminders.value = editReminders.value.filter((item) => item.localKey !== localKey);
}

function cancelEdit() {
  isEditing.value = false;
  editError.value = '';
}

async function saveEdit() {
  if (saving.value) return;
  editError.value = '';
  if (editReminders.value.length > 20) {
    editError.value = '单条笔记最多支持 20 条提醒待办';
    return;
  }

  const remindersPayload: Reminder[] = [];
  for (let i = 0; i < editReminders.value.length; i++) {
    const draft = editReminders.value[i];
    const title = draft.title.trim();
    if (!title) {
      editError.value = `第 ${i + 1} 条提醒标题不能为空`;
      return;
    }
    if (!draft.remindAtLocal) {
      editError.value = `第 ${i + 1} 条提醒「${title}」请选择提醒时间`;
      return;
    }
    const parsedDate = new Date(draft.remindAtLocal);
    if (Number.isNaN(parsedDate.getTime())) {
      editError.value = `第 ${i + 1} 条提醒「${title}」时间格式无效`;
      return;
    }
    const remindAtIso =
      draft.id && draft.remindAtLocal === draft.initialRemindAtLocal && draft.originalRemindAt
        ? draft.originalRemindAt
        : parsedDate.toISOString();

    remindersPayload.push({
      id: draft.id,
      title,
      remind_at: remindAtIso,
      status: draft.status,
      notification_status: draft.notification_status,
      ...(draft.reason ? { reason: draft.reason } : {}),
    });
  }

  saving.value = true;
  try {
    const rawTags = editTagsStr.value
      .split(/[,，\s]+/)
      .map((t) => t.trim().replace(/^#/, ''))
      .filter((t) => t.length > 0);
    const uniqueTags = Array.from(new Set(rawTags));
    await notesStore.updateNote(props.note.id, {
      polished_content: editContent.value,
      tags: uniqueTags,
      reminders: remindersPayload,
      mood: editMood.value,
      updated_at: draftBaseUpdatedAt.value,
    });
    isEditing.value = false;
  } catch (err: unknown) {
    const status = (err as { response?: { status?: number } })?.response?.status;
    if (status === 409) {
      editError.value = '笔记已被后台或其他修改，草稿已妥善留存，请确认后重试';
    } else {
      editError.value = getApiErrorMessage(err, '保存修改失败，请重试');
    }
  } finally {
    saving.value = false;
  }
}

async function copyMarkdown() {
  const text = props.note.polished_content || props.note.raw_content || '';
  const ok = await copyTextToClipboard(text);
  if (ok) {
    copied.value = true;
    setTimeout(() => {
      copied.value = false;
    }, 2000);
  }
}

const renderedPolishedContent = computed(() => renderSafeMarkdown(props.note.polished_content));

function formatTime(isoStr: string): string {
  try {
    const d = new Date(isoStr);
    const now = new Date();
    const isToday = d.toDateString() === now.toDateString();
    const hours = String(d.getHours()).padStart(2, '0');
    const mins = String(d.getMinutes()).padStart(2, '0');
    if (isToday) {
      return `今天 ${hours}:${mins}`;
    }
    const month = String(d.getMonth() + 1).padStart(2, '0');
    const date = String(d.getDate()).padStart(2, '0');
    return `${month}-${date} ${hours}:${mins}`;
  } catch {
    return isoStr;
  }
}

function formatRemindTime(isoStr: string): string {
  try {
    const d = new Date(isoStr);
    const month = String(d.getMonth() + 1).padStart(2, '0');
    const date = String(d.getDate()).padStart(2, '0');
    const hours = String(d.getHours()).padStart(2, '0');
    const mins = String(d.getMinutes()).padStart(2, '0');
    return `${month}-${date} ${hours}:${mins}`;
  } catch {
    return isoStr;
  }
}

function formatFullDateTime(isoStr: string): string {
  try {
    const d = new Date(isoStr);
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
  } catch {
    return isoStr;
  }
}

function handleTagClick(tag: string) {
  notesStore.setSelectedTag(tag);
}

async function handleCompleteReminder(remId: string) {
  if (isReadOnly.value || actionBusy.value) return;
  actionBusy.value = true;
  actionError.value = '';
  try {
    await notesStore.completeReminder(props.note.id, remId);
  } catch (err: unknown) {
    actionError.value = getApiErrorMessage(err, '标记待办完成失败，请稍后重试');
  } finally {
    actionBusy.value = false;
  }
}

async function handleCancelReminder(remId: string) {
  if (isReadOnly.value || actionBusy.value) return;
  actionBusy.value = true;
  actionError.value = '';
  try {
    await notesStore.cancelReminder(props.note.id, remId);
  } catch (err: unknown) {
    actionError.value = getApiErrorMessage(err, '取消待办失败，请稍后重试');
  } finally {
    actionBusy.value = false;
  }
}

async function handleReopenReminder(remId: string) {
  if (isReadOnly.value || actionBusy.value) return;
  actionBusy.value = true;
  actionError.value = '';
  try {
    await notesStore.reopenReminder(props.note.id, remId);
  } catch (err: unknown) {
    actionError.value = getApiErrorMessage(err, '恢复待办失败，请稍后重试');
  } finally {
    actionBusy.value = false;
  }
}

async function handleDelete() {
  if (isReadOnly.value || actionBusy.value) return;
  actionBusy.value = true;
  actionError.value = '';
  try {
    await notesStore.deleteNote(props.note.id);
    confirmDelete.value = false;
  } catch (err: unknown) {
    actionError.value = getApiErrorMessage(err, '删除笔记失败，请稍后重试');
  } finally {
    actionBusy.value = false;
  }
}

async function handleRetry() {
  if (isReadOnly.value || actionBusy.value) return;
  actionBusy.value = true;
  actionError.value = '';
  try {
    await notesStore.retryNote(props.note.id);
  } catch (err: unknown) {
    actionError.value = getApiErrorMessage(err, '重试 AI 润色失败，请稍后重试');
  } finally {
    actionBusy.value = false;
  }
}
</script>
