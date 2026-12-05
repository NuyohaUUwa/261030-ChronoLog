<template>
  <article
    :id="'note-' + note.id"
    class="group cl-note-item cl-card-interactive rounded-outer overflow-hidden"
  >
    <!-- 极简一体卡片内边距（彻底消除三段式分割线噪声） -->
    <div class="px-4 sm:px-5 pt-3.5 pb-4">
      <!-- 顶部静谧元信息行：时间 + 心情 + 胶囊状态 + 右侧悬停操作 -->
      <div class="flex items-center justify-between gap-2 mb-2.5">
        <div class="flex items-center flex-wrap gap-2 text-xs cl-text-muted min-w-0">
          <time
            :datetime="note.created_at"
            class="font-medium cl-tabular shrink-0"
          >
            {{ formatTime(note.created_at) }}
          </time>

          <MoodBadge v-if="moodMeta" :mood="moodMeta" size="xs" />

          <span
            v-if="isCapsule && isLocked"
            class="cl-alert-warning inline-flex items-center gap-1 px-2 py-0.5 rounded-pill text-[11px] font-medium border"
            :title="`将于 ${formatRemindTime(note.unlock_at || '')} 解锁`"
          >
            <Lock class="w-3 h-3" aria-hidden="true" />
            <span>胶囊封印中</span>
          </span>
          <span
            v-else-if="isCapsule && !isLocked"
            class="cl-alert-warning inline-flex items-center gap-1 px-2 py-0.5 rounded-pill text-[11px] font-medium border"
            :title="`已于 ${formatRemindTime(note.unlock_at || '')} 解锁`"
          >
            <LockOpen class="w-3 h-3" aria-hidden="true" />
            <span>已解封</span>
          </span>
        </div>

        <!-- 桌面端静息隐退，悬停/聚焦/已复制时清晰浮现；移动端保持触控可达 -->
        <div
          class="flex items-center gap-0.5 shrink-0 transition-opacity duration-150"
          :class="
            copied || isEditing
              ? 'opacity-100'
              : 'opacity-100 md:opacity-0 md:group-hover:opacity-100 md:group-focus-within:opacity-100'
          "
        >
          <button
            v-if="!isLocked"
            type="button"
            @click.stop="copyMarkdown"
            :aria-label="copied ? '已复制 Markdown 正文' : '复制 Markdown 正文'"
            :title="copied ? '已复制到剪贴板' : '复制 Markdown'"
            class="cl-btn-ghost cl-touch-target md:h-7 px-2 md:px-1.5 rounded-control text-xs cl-text-muted hover:cl-text inline-flex items-center justify-center gap-1"
          >
            <Check v-if="copied" class="w-3.5 h-3.5 cl-accent-text" aria-hidden="true" />
            <Copy v-else class="w-3.5 h-3.5" aria-hidden="true" />
            <span v-if="copied" class="text-[11px] cl-accent-text font-medium">已复制</span>
          </button>

          <button
            v-if="!isEditing && !isLocked"
            type="button"
            @click.stop="startEdit"
            :disabled="isReadOnly || actionBusy"
            aria-label="编辑笔记正文、标签与提醒"
            :title="isReadOnly ? '离线只读模式下暂不可编辑' : '编辑'"
            class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 cl-text-muted hover:cl-text rounded-control inline-flex items-center justify-center"
          >
            <Pencil class="w-3.5 h-3.5" aria-hidden="true" />
          </button>

          <button
            type="button"
            @click.stop="startDeleteConfirm"
            :disabled="isReadOnly || actionBusy"
            aria-label="删除笔记"
            :title="isReadOnly ? '离线只读模式下暂不可删除' : '删除笔记'"
            class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 cl-text-muted hover:text-[var(--cl-danger-text)] rounded-control inline-flex items-center justify-center"
          >
            <Trash2 class="w-3.5 h-3.5" aria-hidden="true" />
          </button>
        </div>
      </div>

      <!-- 行内操作异常提示条 -->
      <div
        v-if="actionError"
        role="alert"
        class="cl-alert-danger mb-3 px-3 py-2 rounded-control border text-xs flex items-center justify-between gap-2"
      >
        <div class="flex items-center gap-1.5 min-w-0">
          <AlertCircle class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
          <span class="break-words">{{ actionError }}</span>
        </div>
        <button
          type="button"
          @click.stop="actionError = ''"
          aria-label="关闭错误提示"
          class="cl-btn-ghost cl-touch-target md:w-6 md:h-6 shrink-0 rounded-control inline-flex items-center justify-center"
        >
          <X class="w-3.5 h-3.5" aria-hidden="true" />
        </button>
      </div>

      <!-- 主体：二次编辑表单 -->
      <div v-if="isEditing" class="mt-2 p-3.5 sm:p-4 rounded-inner cl-subtle space-y-3.5">
        <div
          v-if="editError"
          role="alert"
          class="cl-alert-danger px-3 py-2 rounded-control border text-xs break-words"
        >
          {{ editError }}
        </div>

        <div>
          <label :for="`edit-content-${note.id}`" class="block text-xs font-medium cl-text-secondary mb-1.5">
            正文内容（支持 Markdown）
          </label>
          <textarea
            :id="`edit-content-${note.id}`"
            v-model="editContent"
            rows="5"
            class="w-full px-3.5 py-2.5 cl-input rounded-control text-sm outline-none resize-y leading-relaxed"
            placeholder="输入笔记正文..."
          ></textarea>
        </div>

        <div>
          <label :for="`edit-tags-${note.id}`" class="block text-xs font-medium cl-text-secondary mb-1.5">
            标签分类（逗号或空格分隔，如：工作/方案, 会议）
          </label>
          <input
            :id="`edit-tags-${note.id}`"
            v-model="editTagsStr"
            type="text"
            class="w-full min-h-[44px] md:min-h-0 md:h-9 px-3 cl-input rounded-control text-xs outline-none"
            placeholder="标签分类..."
          />
        </div>

        <div class="flex items-center flex-wrap gap-1.5" role="group" aria-label="选择心情">
          <span class="text-xs font-medium cl-text-secondary mr-1">心情：</span>
          <button
            v-for="m in MOOD_OPTIONS"
            :key="m.id"
            type="button"
            @click="editMood = editMood === m.id ? '' : m.id"
            :aria-pressed="editMood === m.id"
            class="cl-touch-target md:min-h-0 px-2.5 py-1 rounded-pill text-xs font-medium transition-colors inline-flex items-center gap-1"
            :class="
              editMood === m.id
                ? m.badgeClass
                : 'cl-card-solid cl-text-secondary hover:cl-text'
            "
          >
            <component :is="moodIconFor(m.iconName)" class="w-3 h-3 shrink-0" aria-hidden="true" />
            <span>{{ m.label }}</span>
          </button>
        </div>

        <!-- 提醒待办编辑区 -->
        <div class="pt-3 border-t cl-border-soft space-y-2.5">
          <div class="flex items-center justify-between gap-2 flex-wrap">
            <span class="text-xs font-medium cl-text-secondary inline-flex items-center gap-1.5">
              <Bell class="w-3.5 h-3.5 cl-accent-text" aria-hidden="true" />
              <span class="cl-tabular">提醒待办（{{ editReminders.length }}）</span>
            </span>
            <button
              type="button"
              @click="addDraftReminder"
              :disabled="saving || editReminders.length >= 20"
              class="cl-btn-secondary cl-touch-target md:min-h-0 px-2.5 py-1 rounded-control text-xs font-medium cl-accent-text"
            >
              + 添加提醒
            </button>
          </div>

          <div v-if="editReminders.length === 0" class="text-xs cl-text-muted">
            暂无提醒待办，点击「+ 添加提醒」可手动设定定时提醒。
          </div>

          <div v-else class="space-y-2">
            <div
              v-for="(rem, idx) in editReminders"
              :key="rem.localKey"
              class="p-2.5 rounded-control cl-card-solid space-y-2"
            >
              <div class="flex items-center gap-2">
                <input
                  v-model="rem.title"
                  type="text"
                  maxlength="120"
                  :aria-label="`第 ${idx + 1} 条提醒标题`"
                  placeholder="提醒标题（必填）"
                  class="flex-1 min-w-0 min-h-[44px] md:min-h-0 md:h-9 px-2.5 cl-input rounded-control text-xs outline-none"
                />
                <button
                  type="button"
                  @click="removeDraftReminder(rem.localKey)"
                  :disabled="saving"
                  :aria-label="`移除提醒 ${rem.title || idx + 1}`"
                  title="移除这条提醒"
                  class="cl-btn-ghost cl-touch-target md:w-8 md:h-8 shrink-0 rounded-control cl-text-muted hover:text-[var(--cl-danger-text)] inline-flex items-center justify-center"
                >
                  <Trash2 class="w-3.5 h-3.5" aria-hidden="true" />
                </button>
              </div>
              <div class="grid grid-cols-1 sm:grid-cols-[1fr_1fr_auto] gap-2 items-end">
                <div class="space-y-0.5 min-w-0">
                  <span class="block text-[10px] cl-text-muted">开始 / 提醒时间</span>
                  <input
                    v-model="rem.remindAtLocal"
                    type="datetime-local"
                    :aria-label="`第 ${idx + 1} 条开始或提醒时间`"
                    class="w-full min-w-0 min-h-[44px] md:min-h-0 md:h-9 px-2.5 cl-input rounded-control text-xs outline-none font-mono"
                  />
                </div>
                <div class="space-y-0.5 min-w-0">
                  <div class="flex items-center justify-between gap-1">
                    <span class="block text-[10px] cl-text-muted">结束时间（可选）</span>
                    <button
                      v-if="rem.endAtLocal"
                      type="button"
                      @click="rem.endAtLocal = ''"
                      class="text-[10px] cl-text-muted hover:cl-text"
                    >
                      清除
                    </button>
                  </div>
                  <input
                    v-model="rem.endAtLocal"
                    type="datetime-local"
                    :aria-label="`第 ${idx + 1} 条结束时间`"
                    class="w-full min-w-0 min-h-[44px] md:min-h-0 md:h-9 px-2.5 cl-input rounded-control text-xs outline-none font-mono"
                  />
                </div>
                <SelectMenu
                  v-model="rem.status"
                  :options="REMINDER_STATUS_OPTIONS"
                  :aria-label="`第 ${idx + 1} 条提醒状态`"
                  size="sm"
                />
              </div>
            </div>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-1">
          <button
            type="button"
            @click="cancelEdit"
            :disabled="saving"
            class="cl-btn-secondary cl-touch-target md:min-h-0 px-3.5 py-1.5 rounded-control text-xs font-medium"
          >
            取消编辑
          </button>
          <button
            type="button"
            @click="saveEdit"
            :disabled="saving"
            class="cl-btn-primary cl-touch-target md:min-h-0 px-4 py-1.5 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
          >
            <Loader2 v-if="saving" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
            <span>{{ saving ? '正在保存...' : '保存修改' }}</span>
          </button>
        </div>
      </div>

      <!-- 主体：时光胶囊封印态 -->
      <div v-else-if="isLocked" class="py-3">
        <div class="cl-alert-warning rounded-inner border p-5 text-center space-y-3">
          <div
            class="w-9 h-9 mx-auto rounded-inner cl-card-solid flex items-center justify-center"
            aria-hidden="true"
          >
            <Lock class="w-4 h-4" />
          </div>
          <div class="space-y-1">
            <h3 class="text-sm font-semibold">时光胶囊封存中</h3>
            <p class="text-xs opacity-90 cl-tabular">
              距离解封还有 <span class="font-semibold">{{ unlockCountdownText }}</span>（{{ formatFullDateTime(note.unlock_at || '') }}）
            </p>
          </div>

          <div
            v-if="note.processing_status === 'processing'"
            class="inline-flex items-center gap-1.5 px-3 py-1 rounded-control text-xs cl-card-solid"
          >
            <Loader2 class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
            <span>正在同步云端版本与润色...</span>
          </div>

          <div
            v-if="unsealError"
            role="alert"
            class="cl-alert-danger px-3 py-2 rounded-control border text-xs break-words"
          >
            {{ unsealError }}
          </div>

          <div class="pt-0.5 flex justify-center">
            <button
              type="button"
              @click="startUnsealConfirm"
              :disabled="isReadOnly || note.processing_status === 'processing' || unsealing"
              class="cl-btn-secondary cl-touch-target md:min-h-0 px-4 py-1.5 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
            >
              <Loader2 v-if="unsealing" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
              <span>
                {{
                  isReadOnly
                    ? '离线只读模式暂不可拆封'
                    : note.processing_status === 'processing'
                      ? '初始化同步中...'
                      : unsealing
                        ? '正在拆封...'
                        : '提前拆封胶囊'
                }}
              </span>
            </button>
          </div>
        </div>
      </div>

      <!-- 主体：常规阅读模式 -->
      <div v-else>
        <div
          v-if="note.processing_status === 'processing'"
          class="cl-alert-info mb-3 inline-flex items-center gap-2 text-xs px-3 py-1.5 rounded-control border"
        >
          <Loader2 class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
          <span>AI 正在润色并整理标签与待办...</span>
        </div>

        <div
          v-else-if="note.processing_status === 'failed'"
          class="cl-alert-danger mb-3 flex items-center justify-between flex-wrap gap-2 text-xs px-3 py-2 rounded-control border"
        >
          <div class="flex items-center gap-1.5 min-w-0">
            <AlertCircle class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
            <span class="break-words">{{ note.failure_reason || 'AI 处理失败，原稿已安全留存' }}</span>
          </div>
          <button
            type="button"
            @click.stop="handleRetry"
            :disabled="isReadOnly || retrying || actionBusy"
            class="cl-btn-secondary cl-touch-target md:min-h-0 text-xs font-medium px-2.5 py-1 rounded-control inline-flex items-center gap-1 shrink-0"
          >
            <Loader2 v-if="retrying" class="w-3 h-3 animate-spin" aria-hidden="true" />
            <RotateCcw v-else class="w-3 h-3" aria-hidden="true" />
            <span>{{ retrying ? '重试中...' : '重试润色' }}</span>
          </button>
        </div>

        <!-- 正文内容 -->
        <div
          :class="[
            'relative',
            isLongContent && !isContentExpanded ? 'max-h-[22rem] overflow-hidden' : '',
          ]"
        >
          <div
            v-if="note.polished_content"
            class="prose prose-sm cl-prose break-words"
            v-html="renderedPolishedContent"
          ></div>
          <div
            v-else
            class="cl-text-secondary text-[14.5px] max-w-[var(--cl-measure-prose)] leading-[var(--cl-line-height-body)] whitespace-pre-line break-words [overflow-wrap:anywhere]"
          >{{ note.raw_content }}</div>

          <div
            v-if="isLongContent && !isContentExpanded"
            aria-hidden="true"
            class="pointer-events-none absolute inset-x-0 bottom-0 h-16"
            style="background: linear-gradient(to bottom, transparent, var(--cl-surface))"
          />
        </div>

        <div v-if="isLongContent" class="mt-2">
          <button
            type="button"
            @click="isContentExpanded = !isContentExpanded"
            :aria-expanded="isContentExpanded"
            class="cl-btn-ghost cl-touch-target md:min-h-0 inline-flex items-center gap-1 px-2 py-1 -ml-2 rounded-control text-xs font-medium cl-accent-text"
          >
            <span>{{ isContentExpanded ? '收起正文' : '展开全文' }}</span>
            <ChevronDown
              class="w-3.5 h-3.5 transition-transform"
              :class="{ 'rotate-180': isContentExpanded }"
              aria-hidden="true"
            />
          </button>
        </div>

        <!-- 内联待办提醒清单（克制的 Things 风格行内清单） -->
        <div
          v-if="note.reminders && note.reminders.length > 0"
          class="mt-3.5 space-y-1.5"
        >
          <template v-for="rem in note.reminders" :key="rem.id">
            <div
              v-if="rem.status === 'pending'"
              class="rounded-inner cl-subtle px-3 py-2 flex items-center justify-between gap-2 text-xs"
              :title="rem.reason || '到期提醒'"
            >
              <div class="flex items-center gap-2 min-w-0 flex-1">
                <button
                  type="button"
                  @click.stop="handleCompleteReminder(rem.id)"
                  :disabled="isReadOnly || isReminderBusy(rem.id)"
                  :aria-label="`标记待办「${rem.title}」已完成`"
                  :title="isReadOnly ? '离线只读模式下暂不可修改' : '标记完成'"
                  class="cl-touch-target md:w-5 md:h-5 rounded-full shrink-0 inline-flex items-center justify-center cl-text-muted hover:cl-accent-text transition-colors"
                >
                  <Loader2
                    v-if="isReminderActionBusy(rem.id, 'complete')"
                    class="w-3.5 h-3.5 animate-spin cl-accent-text"
                    aria-hidden="true"
                  />
                  <Circle v-else class="w-4 h-4" aria-hidden="true" />
                </button>
                <span class="font-medium cl-text break-words [overflow-wrap:anywhere] min-w-0">
                  {{ rem.title }}
                </span>
              </div>

              <div class="flex items-center gap-1.5 shrink-0">
                <span
                  class="text-[11px] cl-tabular inline-flex items-center gap-1 font-medium"
                  :style="{ color: isReminderExpired(rem) ? 'var(--cl-danger-text)' : rem.end_at ? 'var(--cl-accent-text)' : 'var(--cl-warning-text)' }"
                >
                  <Bell class="w-3 h-3 shrink-0" aria-hidden="true" />
                  <span>{{ formatReminderSpan(rem) }}</span>
                </span>
                <button
                  type="button"
                  @click.stop="handleCancelReminder(rem.id)"
                  :disabled="isReadOnly || isReminderBusy(rem.id)"
                  :aria-label="`取消待办「${rem.title}」`"
                  :title="isReadOnly ? '离线只读模式下暂不可修改' : '取消待办'"
                  class="cl-btn-ghost cl-touch-target md:w-6 md:h-6 rounded-control inline-flex items-center justify-center cl-text-muted hover:text-[var(--cl-danger-text)]"
                >
                  <Loader2
                    v-if="isReminderActionBusy(rem.id, 'cancel')"
                    class="w-3.5 h-3.5 animate-spin"
                    aria-hidden="true"
                  />
                  <X v-else class="w-3.5 h-3.5" aria-hidden="true" />
                </button>
              </div>
            </div>

            <div
              v-else-if="rem.status === 'completed' || rem.status === 'cancelled'"
              class="rounded-inner px-3 py-1.5 flex items-center justify-between gap-2 text-xs cl-text-muted"
              :title="rem.status === 'completed' ? '已完成待办，可点击恢复' : '已取消待办，可点击恢复'"
            >
              <div class="flex items-center gap-2 min-w-0 flex-1">
                <Check
                  v-if="rem.status === 'completed'"
                  class="w-3.5 h-3.5 cl-accent-text shrink-0"
                  aria-hidden="true"
                />
                <span v-else class="w-3.5 h-3.5 inline-flex items-center justify-center shrink-0">—</span>
                <span class="line-through break-words [overflow-wrap:anywhere]">
                  {{ rem.title }}<template v-if="rem.status === 'cancelled'">（已取消）</template>
                </span>
              </div>
              <button
                type="button"
                @click.stop="handleReopenReminder(rem.id)"
                :disabled="isReadOnly || isReminderBusy(rem.id)"
                :aria-label="`恢复待办「${rem.title}」为未完成`"
                :title="isReadOnly ? '离线只读模式下暂不可修改' : '恢复为未完成'"
                class="cl-btn-ghost cl-touch-target md:w-6 md:h-6 rounded-control shrink-0 inline-flex items-center justify-center hover:cl-text"
              >
                <Loader2
                  v-if="isReminderActionBusy(rem.id, 'reopen')"
                  class="w-3 h-3 animate-spin"
                  aria-hidden="true"
                />
                <RotateCcw v-else class="w-3 h-3" aria-hidden="true" />
              </button>
            </div>
          </template>
        </div>

        <!-- 静谧底栏：标签 + 按需原稿切换（仅在有标签或需要查看原稿时克制呈现） -->
        <div
          v-if="hasFooterRow"
          class="mt-3.5 pt-2.5 border-t cl-border-soft flex items-center justify-between flex-wrap gap-2"
        >
          <div class="flex items-center flex-wrap gap-1.5 min-w-0">
            <button
              v-for="tag in visibleTags"
              :key="tag"
              type="button"
              @click.stop="handleTagClick(tag)"
              :title="`#${tag}`"
              class="cl-touch-target md:min-h-0 inline-flex items-center px-2 py-0.5 rounded-pill text-[11px] font-medium cl-subtle cl-text-secondary hover:cl-accent-soft transition-colors max-w-full"
            >
              <span class="truncate max-w-[160px]">#{{ tag }}</span>
            </button>

            <button
              v-if="hiddenTagsCount > 0"
              type="button"
              @click.stop="showAllTags = !showAllTags"
              :aria-expanded="showAllTags"
              class="cl-btn-ghost cl-touch-target md:min-h-0 inline-flex items-center px-2 py-0.5 rounded-pill text-[11px] font-medium cl-accent-text cl-tabular"
            >
              {{ showAllTags ? '收起标签' : `+${hiddenTagsCount}` }}
            </button>
          </div>

          <button
            v-if="showRawToggle"
            type="button"
            @click="showRaw = !showRaw"
            :aria-expanded="showRaw"
            class="cl-btn-ghost cl-touch-target md:min-h-0 text-[11px] cl-text-muted hover:cl-text inline-flex items-center gap-1 px-2 py-0.5 rounded-control shrink-0 ml-auto"
          >
            <FileText class="w-3 h-3" aria-hidden="true" />
            <span>{{ showRaw ? '收起原稿' : '原稿' }}</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 原稿抽屉 -->
    <div
      v-if="showRaw && !isLocked && !isEditing"
      class="px-4 sm:px-5 py-3 cl-subtle border-t cl-border-soft text-xs cl-text-secondary"
    >
      <div class="text-[11px] font-medium cl-text-muted mb-1">原始记录</div>
      <pre class="whitespace-pre-wrap font-mono text-xs cl-text-secondary leading-relaxed break-words [overflow-wrap:anywhere]">{{ note.raw_content }}</pre>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue';
import {
  AlertCircle,
  Bell,
  Check,
  ChevronDown,
  Circle,
  CircleDot,
  CloudRain,
  Copy,
  FileText,
  Loader2,
  Lock,
  LockOpen,
  Moon,
  Pencil,
  RotateCcw,
  Sparkles,
  Sun,
  Trash2,
  X,
  Zap,
} from 'lucide-vue-next';
import { getApiErrorMessage, Note, Reminder } from '../api/client';
import { useNotesStore } from '../stores/notes';
import { useUiStore } from '../stores/ui';
import { getMoodMeta, MOOD_OPTIONS, MoodIconName } from '../utils/moods';
import { copyTextToClipboard } from '../utils/clipboard';
import { formatReminderRange, isReminderExpired } from '../utils/calendarLayout';
import { renderSafeMarkdown } from '../utils/markdown';
import MoodBadge from './ui/MoodBadge.vue';
import SelectMenu from './ui/SelectMenu.vue';

const REMINDER_STATUS_OPTIONS = [
  { value: 'pending', label: '待完成' },
  { value: 'completed', label: '已完成' },
  { value: 'cancelled', label: '已取消' },
];

const MOOD_ICON_MAP: Record<MoodIconName, typeof Sun> = {
  sun: Sun,
  zap: Zap,
  'cloud-rain': CloudRain,
  sparkles: Sparkles,
  moon: Moon,
  'circle-dot': CircleDot,
};

function moodIconFor(name: MoodIconName) {
  return MOOD_ICON_MAP[name] || CircleDot;
}

const MAX_VISIBLE_TAGS = 5;
const LONG_CONTENT_CHAR_LIMIT = 600;
const LONG_CONTENT_LINE_LIMIT = 12;

const props = defineProps<{
  note: Note;
}>();

const notesStore = useNotesStore();
const uiStore = useUiStore();
const isReadOnly = computed(() => notesStore.offlineMode);

const showRaw = ref(false);
const showAllTags = ref(false);
const isContentExpanded = ref(false);
const copied = ref(false);
const nowMs = ref(Date.now());
let tickTimer: number | undefined;
let copyResetTimer: number | undefined;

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
  if (copyResetTimer) {
    clearTimeout(copyResetTimer);
  }
});

const moodMeta = computed(() => getMoodMeta(props.note.mood));

const visibleTags = computed(() => {
  const tags = props.note.tags || [];
  if (showAllTags.value || tags.length <= MAX_VISIBLE_TAGS) {
    return tags;
  }
  return tags.slice(0, MAX_VISIBLE_TAGS);
});

const hiddenTagsCount = computed(() => {
  const total = (props.note.tags || []).length;
  return total > MAX_VISIBLE_TAGS ? total - MAX_VISIBLE_TAGS : 0;
});

const showRawToggle = computed(() => {
  if (isLocked.value) return false;
  const polished = (props.note.polished_content || '').trim();
  const raw = (props.note.raw_content || '').trim();
  if (!raw) return false;
  // 正文与原稿一致且无 AI 润色差异时，无需在每条短记事下多占一行「原稿」按钮
  return Boolean(polished && polished !== raw);
});

const hasFooterRow = computed(() => {
  return visibleTags.value.length > 0 || showRawToggle.value;
});

const isLongContent = computed(() => {
  const text = (props.note.polished_content || props.note.raw_content || '').trim();
  if (text.length > LONG_CONTENT_CHAR_LIMIT) return true;
  let lineBreaks = 0;
  for (let i = 0; i < text.length; i++) {
    if (text.charCodeAt(i) === 10) {
      lineBreaks++;
      if (lineBreaks >= LONG_CONTENT_LINE_LIMIT) {
        return true;
      }
    }
  }
  return false;
});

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

const unsealing = ref(false);
const unsealError = ref('');

function startUnsealConfirm() {
  if (isReadOnly.value || props.note.processing_status === 'processing' || unsealing.value) return;
  unsealError.value = '';
  void uiStore.openConfirm({
    title: '确认提前拆封时光胶囊',
    message: '提前拆封后将立即显示胶囊内容，且无法重新封印。',
    confirmLabel: '确认提前拆封',
    cancelLabel: '再等等',
    variant: 'warning',
    onConfirm: async () => {
      if (props.note.processing_status === 'processing') {
        throw new Error('胶囊正在同步云端初始化，请稍候片刻再拆封');
      }
      unsealing.value = true;
      try {
        await notesStore.updateNote(props.note.id, {
          unlock_at: new Date().toISOString(),
          updated_at: props.note.updated_at,
        });
        nowMs.value = Date.now();
        uiStore.pushToast({
          type: 'success',
          message: '时光胶囊已提前拆封',
        });
      } catch (err: unknown) {
        const status = (err as { response?: { status?: number } })?.response?.status;
        if (status === 409) {
          try {
            await notesStore.refreshNote(props.note.id);
          } catch {
            // ignore refresh error
          }
          throw new Error('胶囊状态刚刚由后台更新，已为您刷新最新版本，请再次确认拆封');
        }
        throw new Error(getApiErrorMessage(err, '提前拆封失败，请稍后重试'));
      } finally {
        unsealing.value = false;
      }
    },
  });
}

const actionBusy = ref(false);
const retrying = ref(false);
const actionError = ref('');
const busyReminderActionMap = reactive<Record<string, 'complete' | 'cancel' | 'reopen'>>({});

function isReminderBusy(remId: string): boolean {
  return Boolean(busyReminderActionMap[remId]);
}

function isReminderActionBusy(remId: string, action: 'complete' | 'cancel' | 'reopen'): boolean {
  return busyReminderActionMap[remId] === action;
}

function formatReminderSpan(rem: Reminder): string {
  return formatReminderRange(rem, { showDate: true });
}

function startDeleteConfirm() {
  if (isReadOnly.value || actionBusy.value) return;
  actionError.value = '';
  void uiStore.openConfirm({
    title: '确认删除笔记',
    message: '删除后这条笔记及其关联待办提醒将无法恢复。',
    confirmLabel: '确认删除笔记',
    cancelLabel: '保留笔记',
    variant: 'danger',
    onConfirm: async () => {
      actionBusy.value = true;
      try {
        await notesStore.deleteNote(props.note.id);
        uiStore.pushToast({
          type: 'success',
          message: '已删除笔记',
        });
      } finally {
        actionBusy.value = false;
      }
    },
  });
}

interface DraftReminder {
  localKey: string;
  id: string;
  title: string;
  remindAtLocal: string;
  initialRemindAtLocal: string;
  originalRemindAt: string;
  originalStartAt: string;
  endAtLocal: string;
  initialEndAtLocal: string;
  originalEndAt: string;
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
  actionError.value = '';
  editContent.value = props.note.polished_content || props.note.raw_content;
  editTagsStr.value = (props.note.tags || []).join(', ');
  editMood.value = props.note.mood || '';
  editReminders.value = (props.note.reminders || []).map((r, idx) => {
    const startSource = r.start_at || r.remind_at;
    const localVal = toDatetimeLocalValue(startSource);
    const endLocalVal = r.end_at ? toDatetimeLocalValue(r.end_at) : '';
    return {
      localKey: r.id || `existing_${idx}_${Date.now()}`,
      id: r.id || '',
      title: r.title || '',
      remindAtLocal: localVal,
      initialRemindAtLocal: localVal,
      originalRemindAt: r.remind_at || startSource || '',
      originalStartAt: r.start_at || '',
      endAtLocal: endLocalVal,
      initialEndAtLocal: endLocalVal,
      originalEndAt: r.end_at || '',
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
    originalStartAt: '',
    endAtLocal: '',
    initialEndAtLocal: '',
    originalEndAt: '',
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
    const startUnchanged = Boolean(draft.id && draft.remindAtLocal === draft.initialRemindAtLocal);
    const remindAtIso =
      startUnchanged && draft.originalRemindAt
        ? draft.originalRemindAt
        : parsedDate.toISOString();
    const preservedStartAt =
      startUnchanged && draft.originalStartAt
        ? draft.originalStartAt
        : parsedDate.toISOString();
    const effectiveStartMs = Date.parse(preservedStartAt);

    let endAtIso = '';
    if (draft.endAtLocal) {
      const parsedEnd = new Date(draft.endAtLocal);
      if (Number.isNaN(parsedEnd.getTime())) {
        editError.value = `第 ${i + 1} 条提醒「${title}」结束时间格式无效`;
        return;
      }
      const refStartMs = Number.isNaN(effectiveStartMs) ? parsedDate.getTime() : effectiveStartMs;
      if (parsedEnd.getTime() < refStartMs) {
        editError.value = `第 ${i + 1} 条提醒「${title}」结束时间不能早于开始时间`;
        return;
      }
      if (parsedEnd.getTime() > refStartMs) {
        endAtIso =
          draft.id && draft.endAtLocal === draft.initialEndAtLocal && draft.originalEndAt
            ? draft.originalEndAt
            : parsedEnd.toISOString();
      }
    }

    const startAtOut = endAtIso
      ? preservedStartAt
      : startUnchanged && draft.originalStartAt
        ? draft.originalStartAt
        : undefined;

    remindersPayload.push({
      id: draft.id,
      title,
      remind_at: remindAtIso,
      ...(startAtOut ? { start_at: startAtOut } : {}),
      ...(endAtIso ? { end_at: endAtIso } : {}),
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
    uiStore.pushToast({
      type: 'success',
      message: '已保存笔记修改',
    });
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
    if (copyResetTimer) {
      clearTimeout(copyResetTimer);
    }
    copyResetTimer = window.setTimeout(() => {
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
  if (isReadOnly.value || isReminderBusy(remId)) return;
  busyReminderActionMap[remId] = 'complete';
  actionError.value = '';
  try {
    await notesStore.completeReminder(props.note.id, remId);
    uiStore.pushToast({
      type: 'success',
      message: '已标记待办完成',
      actionLabel: '撤销',
      onAction: async () => {
        await notesStore.reopenReminder(props.note.id, remId);
      },
    });
  } catch (err: unknown) {
    actionError.value = getApiErrorMessage(err, '标记待办完成失败，请稍后重试');
  } finally {
    delete busyReminderActionMap[remId];
  }
}

async function handleCancelReminder(remId: string) {
  if (isReadOnly.value || isReminderBusy(remId)) return;
  busyReminderActionMap[remId] = 'cancel';
  actionError.value = '';
  try {
    await notesStore.cancelReminder(props.note.id, remId);
    uiStore.pushToast({
      type: 'info',
      message: '已取消待办',
      actionLabel: '撤销',
      onAction: async () => {
        await notesStore.reopenReminder(props.note.id, remId);
      },
    });
  } catch (err: unknown) {
    actionError.value = getApiErrorMessage(err, '取消待办失败，请稍后重试');
  } finally {
    delete busyReminderActionMap[remId];
  }
}

async function handleReopenReminder(remId: string) {
  if (isReadOnly.value || isReminderBusy(remId)) return;
  busyReminderActionMap[remId] = 'reopen';
  actionError.value = '';
  try {
    await notesStore.reopenReminder(props.note.id, remId);
    uiStore.pushToast({
      type: 'success',
      message: '已恢复待办为未完成',
    });
  } catch (err: unknown) {
    actionError.value = getApiErrorMessage(err, '恢复待办失败，请稍后重试');
  } finally {
    delete busyReminderActionMap[remId];
  }
}

async function handleRetry() {
  if (isReadOnly.value || retrying.value || actionBusy.value) return;
  retrying.value = true;
  actionError.value = '';
  try {
    await notesStore.retryNote(props.note.id);
  } catch (err: unknown) {
    actionError.value = getApiErrorMessage(err, '重试 AI 润色失败，请稍后重试');
  } finally {
    retrying.value = false;
  }
}
</script>
