<template>
  <div
    :id="'note-' + note.id"
    class="cl-card rounded-2xl hover:shadow-lg transition-all duration-300 overflow-hidden"
  >
    <!-- 卡片头部元数据 -->
    <div class="px-5 py-3.5 cl-card-header flex items-center justify-between flex-wrap gap-2">
      <div class="flex items-center flex-wrap gap-2 text-xs cl-text-muted font-medium">
        <div class="flex items-center space-x-1.5">
          <Clock class="w-3.5 h-3.5" />
          <span>{{ formatTime(note.created_at) }}</span>
        </div>

        <!-- 心情气象徽标 -->
        <span
          v-if="moodMeta"
          class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium border"
          :class="moodMeta.badgeClass"
        >
          {{ moodMeta.emoji }} {{ moodMeta.label }}
        </span>

        <!-- 时光胶囊徽章 -->
        <span
          v-if="isCapsule && isLocked"
          class="inline-flex items-center space-x-1 px-2 py-0.5 rounded-full text-[11px] font-medium bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-500/35"
          :title="`将于 ${formatRemindTime(note.unlock_at || '')} 解锁`"
        >
          <Lock class="w-3 h-3" />
          <span>琥珀封印</span>
        </span>
        <span
          v-else-if="isCapsule && !isLocked"
          class="inline-flex items-center space-x-1 px-2 py-0.5 rounded-full text-[11px] font-semibold bg-gradient-to-r from-amber-500/20 via-yellow-400/20 to-amber-500/20 text-amber-700 dark:text-amber-200 border border-amber-400/50 shadow-sm"
          :title="`已于 ${formatRemindTime(note.unlock_at || '')} 解锁`"
        >
          <span>🔓</span>
          <span>时光胶囊已开启</span>
        </span>
      </div>

      <div class="flex items-center flex-wrap gap-1.5">
        <!-- 提醒徽标与一键完成/取消/番茄专注 -->
        <template v-for="rem in note.reminders" :key="rem.id">
          <div
            v-if="rem.status === 'pending'"
            class="flex items-center space-x-1.5 px-2.5 py-1 rounded-full text-xs font-medium bg-amber-500/15 text-amber-800 dark:text-amber-200 border border-amber-500/30"
            :title="rem.reason || '到期提醒'"
          >
            <Bell class="w-3 h-3 text-amber-500 animate-pulse" />
            <span>{{ rem.title }} · {{ formatRemindTime(rem.remind_at) }}</span>
            <button
              type="button"
              @click.stop="handleCompleteReminder(rem.id)"
              :disabled="isReadOnly || actionBusy"
              :aria-label="`标记待办「${rem.title}」已完成`"
              :title="isReadOnly ? '离线只读模式下暂不可修改' : '点击标记完成'"
              class="ml-0.5 opacity-70 hover:opacity-100 hover:text-emerald-600 dark:hover:text-emerald-300 disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
            >
              <CheckCircle class="w-3.5 h-3.5" />
            </button>
            <button
              type="button"
              @click.stop="handleCancelReminder(rem.id)"
              :disabled="isReadOnly || actionBusy"
              :aria-label="`取消待办「${rem.title}」`"
              :title="isReadOnly ? '离线只读模式下暂不可修改' : '点击取消待办'"
              class="opacity-70 hover:opacity-100 hover:text-red-500 disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
            >
              <XCircle class="w-3.5 h-3.5" />
            </button>
            <button
              type="button"
              @click.stop="openFocusForReminder(rem.id, rem.title)"
              title="开启心流专注舱攻克此待办"
              class="ml-0.5 px-1.5 py-0.5 rounded-full text-[10px] font-semibold bg-rose-500/15 text-rose-600 dark:text-rose-300 hover:bg-rose-500/25 transition-colors"
            >
              🍅 专注
            </button>
          </div>
          <div
            v-else-if="rem.status === 'completed'"
            class="flex items-center space-x-1 px-2.5 py-1 rounded-full text-xs font-medium cl-subtle cl-text-muted"
            title="已完成待办，点击可恢复为未完成"
          >
            <span class="line-through">{{ rem.title }}</span>
            <button
              type="button"
              @click.stop="handleReopenReminder(rem.id)"
              :disabled="isReadOnly || actionBusy"
              :aria-label="`恢复待办「${rem.title}」为未完成`"
              :title="isReadOnly ? '离线只读模式下暂不可修改' : '点击恢复为未完成'"
              class="ml-1 opacity-75 hover:opacity-100 hover:cl-accent-text disabled:opacity-35 disabled:cursor-not-allowed transition-colors flex items-center"
            >
              <RotateCcw class="w-3 h-3" />
            </button>
          </div>
          <div
            v-else-if="rem.status === 'cancelled'"
            class="flex items-center space-x-1 px-2.5 py-1 rounded-full text-xs font-medium cl-subtle cl-text-muted opacity-75"
            title="已取消待办，点击可恢复为未完成"
          >
            <span class="line-through">{{ rem.title }} (已取消)</span>
            <button
              type="button"
              @click.stop="handleReopenReminder(rem.id)"
              :disabled="isReadOnly || actionBusy"
              :aria-label="`恢复待办「${rem.title}」为未完成`"
              :title="isReadOnly ? '离线只读模式下暂不可修改' : '点击恢复为未完成'"
              class="ml-1 opacity-75 hover:opacity-100 hover:cl-accent-text disabled:opacity-35 disabled:cursor-not-allowed transition-colors flex items-center"
            >
              <RotateCcw class="w-3 h-3" />
            </button>
          </div>
        </template>

        <!-- 一键复制 Markdown 正文 -->
        <button
          v-if="!isLocked"
          type="button"
          @click.stop="copyMarkdown"
          :aria-label="copied ? '已复制 Markdown 正文' : '复制 Markdown 正文'"
          :title="copied ? '已复制到剪贴板' : '复制 Markdown 正文'"
          class="px-2 py-1 rounded-lg text-xs cl-text-muted hover:cl-accent-text hover:bg-slate-200/50 dark:hover:bg-slate-700/50 transition-colors flex items-center space-x-1"
        >
          <Check v-if="copied" class="w-3.5 h-3.5 text-emerald-500" />
          <Copy v-else class="w-3.5 h-3.5" />
          <span v-if="copied" class="text-[11px] text-emerald-600 dark:text-emerald-300 font-medium">已复制</span>
        </button>

        <!-- 生成手账分享卡 -->
        <button
          v-if="!isLocked"
          type="button"
          @click.stop="uiStore.openShareCard(note)"
          aria-label="生成手账分享卡"
          title="生成手账分享卡"
          class="px-2 py-1 rounded-lg text-xs cl-text-muted hover:cl-accent-text hover:bg-slate-200/50 dark:hover:bg-slate-700/50 transition-colors flex items-center space-x-1"
        >
          <Share2 class="w-3.5 h-3.5" />
          <span class="hidden sm:inline text-[11px]">手账卡</span>
        </button>

        <!-- 编辑正文与标签操作 -->
        <button
          v-if="!isEditing && !isLocked"
          type="button"
          @click.stop="startEdit"
          :disabled="isReadOnly || actionBusy"
          aria-label="编辑笔记正文、标签与提醒"
          :title="isReadOnly ? '离线只读模式下暂不可编辑' : '二次编辑正文与标签'"
          class="p-1.5 cl-text-muted hover:cl-accent-text rounded-lg hover:bg-slate-200/50 dark:hover:bg-slate-700/50 disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
        >
          <Pencil class="w-3.5 h-3.5" />
        </button>

        <!-- 删除操作 -->
        <button
          type="button"
          @click.stop="startDeleteConfirm"
          :disabled="isReadOnly || actionBusy"
          aria-label="删除笔记"
          :title="isReadOnly ? '离线只读模式下暂不可删除' : '删除笔记'"
          class="p-1.5 cl-text-muted hover:text-red-500 rounded-lg hover:bg-red-500/10 disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
        >
          <Trash2 class="w-3.5 h-3.5" />
        </button>
      </div>
    </div>

    <!-- 行内操作异常提示条 -->
    <div
      v-if="actionError"
      role="alert"
      class="mx-5 mt-3 px-3 py-2 rounded-xl bg-red-500/10 border border-red-500/30 text-xs text-red-600 dark:text-red-300 flex items-center justify-between gap-2"
    >
      <div class="flex items-center space-x-1.5 min-w-0">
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
      class="px-5 py-3 bg-red-500/10 border-b border-red-500/25 flex items-center justify-between flex-wrap gap-2 text-xs"
    >
      <span class="text-red-700 dark:text-red-300 font-medium">确认删除这条笔记吗？删除后将无法恢复。</span>
      <div class="flex items-center space-x-2">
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

    <!-- 卡片主体：二次编辑表单 -->
    <div v-if="isEditing" class="p-5 space-y-3 cl-subtle">
      <div v-if="editError" class="px-3 py-1.5 rounded-lg bg-red-500/10 border border-red-500/30 text-xs text-red-600 dark:text-red-300">
        {{ editError }}
      </div>
      <div>
        <label :for="`edit-content-${note.id}`" class="block text-xs font-medium cl-text-secondary mb-1">正文内容 (支持 Markdown)</label>
        <textarea
          :id="`edit-content-${note.id}`"
          v-model="editContent"
          rows="5"
          class="w-full px-3.5 py-2.5 cl-input rounded-xl text-sm outline-none transition-all resize-y leading-relaxed"
          placeholder="输入笔记正文..."
        ></textarea>
      </div>
      <div>
        <label :for="`edit-tags-${note.id}`" class="block text-xs font-medium cl-text-secondary mb-1">标签分类 (逗号或空格分隔，如：工作/方案, 会议)</label>
        <input
          :id="`edit-tags-${note.id}`"
          v-model="editTagsStr"
          type="text"
          class="w-full px-3.5 py-2 cl-input rounded-xl text-xs outline-none transition-all"
          placeholder="标签分类..."
        />
      </div>
      <div class="flex items-center flex-wrap gap-1.5">
        <span class="text-xs font-medium cl-text-secondary mr-1">心情气象:</span>
        <button
          v-for="m in MOOD_OPTIONS"
          :key="m.id"
          type="button"
          @click="editMood = editMood === m.id ? '' : m.id"
          class="px-2.5 py-1 rounded-full text-[11px] font-medium border transition-all"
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
          <span class="text-xs font-medium cl-text-secondary flex items-center space-x-1">
            <Bell class="w-3.5 h-3.5 cl-accent-text" />
            <span>提醒待办 ({{ editReminders.length }})</span>
          </span>
          <button
            type="button"
            @click="addDraftReminder"
            :disabled="saving || editReminders.length >= 20"
            class="px-2.5 py-1 rounded-lg text-[11px] font-medium cl-accent-soft border border-brand-500/30 hover:opacity-85 disabled:opacity-45 transition-opacity"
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

      <div class="flex items-center justify-end space-x-2 pt-2">
        <button
          type="button"
          @click="cancelEdit"
          :disabled="saving"
          class="px-3 py-1.5 rounded-xl border cl-border text-xs cl-text-secondary hover:opacity-80 transition-opacity"
        >
          取消
        </button>
        <button
          type="button"
          @click="saveEdit"
          :disabled="saving"
          class="px-4 py-1.5 rounded-xl bg-brand-600 hover:bg-brand-700 text-white text-xs font-medium disabled:opacity-50 transition-colors shadow-sm"
        >
          {{ saving ? '保存中...' : '保存修改' }}
        </button>
      </div>
    </div>

    <!-- 卡片主体：🔒 琥珀封印卡（未到解锁时间的时光胶囊） -->
    <div v-else-if="isLocked" class="relative p-6 overflow-hidden">
      <!-- 磨砂封印背景纹理（不暴露未解锁正文） -->
      <div class="select-none pointer-events-none blur-sm opacity-35 space-y-2.5 py-2" aria-hidden="true">
        <div class="h-3 rounded-full bg-amber-500/30 w-4/5"></div>
        <div class="h-3 rounded-full bg-amber-500/20 w-full"></div>
        <div class="h-3 rounded-full bg-amber-500/25 w-2/3"></div>
      </div>

      <!-- 琥珀磨砂封印层 -->
      <div class="relative z-10 -mt-12 rounded-2xl bg-gradient-to-br from-amber-500/15 via-amber-400/10 to-orange-500/15 backdrop-blur-md border border-amber-500/35 p-5 text-center space-y-3 shadow-inner">
        <div class="w-11 h-11 mx-auto rounded-2xl bg-amber-500/20 border border-amber-500/40 flex items-center justify-center text-amber-600 dark:text-amber-300">
          <Lock class="w-5 h-5" />
        </div>
        <div class="space-y-1">
          <h4 class="text-sm font-semibold text-amber-800 dark:text-amber-200">
            🔒 琥珀封印卡 · 时光胶囊封存中
          </h4>
          <p class="text-xs text-amber-700/90 dark:text-amber-300/90">
            距离约定开启还有 <span class="font-bold">{{ unlockCountdownText }}</span>（解锁时间：{{ formatFullDateTime(note.unlock_at || '') }}）
          </p>
        </div>

        <div
          v-if="note.processing_status === 'processing'"
          class="inline-flex items-center space-x-1.5 px-3 py-1 rounded-full text-[11px] bg-amber-500/15 text-amber-800 dark:text-amber-200 border border-amber-500/30"
        >
          <Sparkles class="w-3 h-3 animate-spin" />
          <span>胶囊正在同步云端版本与润色，请稍候...</span>
        </div>

        <div
          v-if="unsealError"
          class="px-3 py-1.5 rounded-xl bg-red-500/10 border border-red-500/30 text-xs text-red-600 dark:text-red-300"
        >
          {{ unsealError }}
        </div>

        <div v-if="!confirmUnseal" class="pt-1">
          <button
            type="button"
            @click="startUnsealConfirm"
            :disabled="isReadOnly || note.processing_status === 'processing'"
            class="px-3.5 py-1.5 rounded-xl text-xs font-medium bg-amber-500/20 hover:bg-amber-500/30 disabled:opacity-50 disabled:cursor-not-allowed text-amber-800 dark:text-amber-200 border border-amber-500/40 transition-all"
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

        <div
          v-else
          class="pt-1 flex items-center justify-center flex-wrap gap-2 text-xs"
        >
          <span class="text-amber-800 dark:text-amber-200 font-medium">确认要提前拆封这枚记忆胶囊吗？</span>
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

    <!-- 卡片主体：常规展示模式 -->
    <div v-else class="p-5">
      <!-- AI 状态展示 -->
      <div v-if="note.processing_status === 'processing'" class="mb-3 flex items-center space-x-2 text-xs cl-accent-soft px-3 py-1.5 rounded-lg border border-brand-400/30">
        <Sparkles class="w-3.5 h-3.5 animate-spin" />
        <span>AI 正在结构化润色与抽取备忘中...</span>
      </div>

      <div v-else-if="note.processing_status === 'failed'" class="mb-3 flex items-center justify-between text-xs text-red-600 dark:text-red-300 bg-red-500/10 px-3 py-1.5 rounded-lg border border-red-500/30">
        <div class="flex items-center space-x-1.5">
          <AlertCircle class="w-3.5 h-3.5" />
          <span>{{ note.failure_reason || 'AI 处理失败，原稿已妥善留存' }}</span>
        </div>
        <button
          type="button"
          @click.stop="handleRetry"
          :disabled="isReadOnly || actionBusy"
          class="text-xs font-medium underline hover:opacity-80 disabled:opacity-40 disabled:cursor-not-allowed flex items-center space-x-1 shrink-0 ml-2"
        >
          <RotateCcw class="w-3 h-3" />
          <span>重试</span>
        </button>
      </div>

      <!-- 润色正文 -->
      <div
        v-if="note.polished_content"
        class="prose prose-sm max-w-none cl-prose leading-relaxed break-words"
        v-html="renderedPolishedContent"
      ></div>
      <div
        v-else
        class="cl-text-secondary text-sm leading-relaxed whitespace-pre-line"
      >{{ note.raw_content }}</div>
    </div>

    <!-- 卡片底部：标签与原稿折叠抽屉 -->
    <div class="px-5 py-3 cl-card-footer flex items-center justify-between flex-wrap gap-2">
      <div class="flex items-center flex-wrap gap-1.5">
        <span
          v-for="tag in note.tags"
          :key="tag"
          @click.stop="handleTagClick(tag)"
          class="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-full text-xs font-medium cl-subtle cl-text-secondary hover:cl-accent-soft hover:cl-accent-text cursor-pointer transition-colors"
        >
          <Tag class="w-3 h-3 opacity-60" />
          <span>#{{ tag }}</span>
        </span>
        <span v-if="!note.tags || note.tags.length === 0" class="text-xs cl-text-muted opacity-60">无标签</span>
      </div>

      <button
        v-if="!isLocked"
        @click="showRaw = !showRaw"
        class="text-xs cl-text-muted hover:cl-text flex items-center space-x-1 px-2 py-1 rounded-lg hover:bg-slate-200/50 dark:hover:bg-slate-700/50 transition-colors"
      >
        <Eye class="w-3.5 h-3.5" />
        <span>{{ showRaw ? '收起原稿' : '查看原稿' }}</span>
        <ChevronDown class="w-3 h-3 transition-transform" :class="{ 'rotate-180': showRaw }" />
      </button>
    </div>

    <!-- 原稿抽屉 -->
    <div v-if="showRaw && !isLocked" class="px-5 py-3.5 cl-subtle border-t cl-border-soft text-xs cl-text-secondary">
      <div class="font-medium cl-text-muted mb-1 flex items-center space-x-1">
        <FileText class="w-3.5 h-3.5" />
        <span>随手记原始输入 (未润色)</span>
      </div>
      <blockquote class="pl-3 border-l-2 cl-border cl-text-secondary whitespace-pre-wrap font-mono">
        {{ note.raw_content }}
      </blockquote>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue';
import { marked } from 'marked';
import DOMPurify from 'dompurify';
import {
  Clock,
  Bell,
  CheckCircle,
  Trash2,
  Sparkles,
  AlertCircle,
  RotateCcw,
  Tag,
  Eye,
  ChevronDown,
  FileText,
  Pencil,
  XCircle,
  Lock,
  Copy,
  Check,
  Share2,
  X,
} from 'lucide-vue-next';
import { getApiErrorMessage, Note, Reminder } from '../api/client';
import { useNotesStore } from '../stores/notes';
import { useUiStore } from '../stores/ui';
import { getMoodMeta, MOOD_OPTIONS } from '../utils/moods';
import { copyTextToClipboard } from '../utils/clipboard';

const props = defineProps<{
  note: Note;
}>();

const notesStore = useNotesStore();
const uiStore = useUiStore();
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

// 操作状态与内联删除确认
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

// 二次编辑状态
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

const renderedPolishedContent = computed(() => {
  if (!props.note.polished_content) return '';
  const rawHtml = marked.parse(props.note.polished_content, { breaks: true, gfm: true }) as string;
  const safeDOM = DOMPurify.sanitize(rawHtml, {
    RETURN_DOM: true,
    ALLOWED_TAGS: [
      'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'p', 'b', 'i', 'strong', 'em', 'strike', 's', 'code', 'pre',
      'ul', 'ol', 'li', 'blockquote', 'hr', 'br', 'table', 'thead', 'tbody', 'tr', 'th', 'td', 'a', 'span', 'input'
    ],
    ALLOWED_ATTR: ['href', 'title', 'rel', 'class', 'type', 'checked', 'disabled'],
  }) as HTMLElement;
  safeDOM.querySelectorAll('input').forEach((input) => {
    input.type = 'checkbox';
    input.disabled = true;
  });
  return safeDOM.innerHTML;
});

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

function openFocusForReminder(remId: string, title: string) {
  uiStore.openFocusPod({
    noteId: props.note.id,
    reminderId: remId,
    title,
  });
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
