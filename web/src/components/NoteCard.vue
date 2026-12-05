<template>
  <article
    :id="'note-' + note.id"
    class="cl-note-item cl-card rounded-[var(--cl-radius-outer)] transition-shadow duration-200 overflow-hidden"
  >
    <!-- 卡片头部：时间、心情、胶囊状态与右侧轻量操作 -->
    <div class="px-4 sm:px-5 py-2.5 sm:py-3 cl-card-header flex items-center justify-between gap-2">
      <div class="flex items-center flex-wrap gap-2 text-xs cl-text-muted min-w-0">
        <time
          :datetime="note.created_at"
          class="inline-flex items-center gap-1.5 font-medium cl-tabular shrink-0"
        >
          <Clock class="w-3.5 h-3.5 opacity-80" aria-hidden="true" />
          <span>{{ formatTime(note.created_at) }}</span>
        </time>

        <span
          v-if="moodMeta"
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded-[var(--cl-radius-control)] text-xs font-medium border"
          :class="moodMeta.badgeClass"
        >
          <span aria-hidden="true">{{ moodMeta.emoji }}</span>
          <span>{{ moodMeta.label }}</span>
        </span>

        <span
          v-if="isCapsule && isLocked"
          class="cl-alert-warning inline-flex items-center gap-1 px-2 py-0.5 rounded-[var(--cl-radius-control)] text-xs font-medium border"
          :title="`将于 ${formatRemindTime(note.unlock_at || '')} 解锁`"
        >
          <Lock class="w-3 h-3" aria-hidden="true" />
          <span>胶囊封印中</span>
        </span>
        <span
          v-else-if="isCapsule && !isLocked"
          class="cl-alert-warning inline-flex items-center gap-1 px-2 py-0.5 rounded-[var(--cl-radius-control)] text-xs font-medium border"
          :title="`已于 ${formatRemindTime(note.unlock_at || '')} 解锁`"
        >
          <LockOpen class="w-3 h-3" aria-hidden="true" />
          <span>胶囊已解封</span>
        </span>
      </div>

      <div class="flex items-center gap-1 shrink-0">
        <button
          v-if="!isLocked"
          type="button"
          @click.stop="copyMarkdown"
          :aria-label="copied ? '已复制 Markdown 正文' : '复制 Markdown 正文'"
          :title="copied ? '已复制到剪贴板' : '复制 Markdown'"
          class="cl-btn-ghost cl-touch-target px-2.5 md:px-2 py-1 rounded-[var(--cl-radius-control)] text-xs cl-text-muted hover:cl-text inline-flex items-center justify-center gap-1"
        >
          <Check v-if="copied" class="w-4 h-4 md:w-3.5 md:h-3.5 cl-accent-text" aria-hidden="true" />
          <Copy v-else class="w-4 h-4 md:w-3.5 md:h-3.5" aria-hidden="true" />
          <span v-if="copied" class="text-xs cl-accent-text font-medium">已复制</span>
        </button>

        <button
          v-if="!isEditing && !isLocked"
          type="button"
          @click.stop="startEdit"
          :disabled="isReadOnly || actionBusy"
          aria-label="编辑笔记正文、标签与提醒"
          :title="isReadOnly ? '离线只读模式下暂不可编辑' : '编辑'"
          class="cl-btn-ghost cl-touch-target p-2 md:p-1.5 cl-text-muted hover:cl-text rounded-[var(--cl-radius-control)] inline-flex items-center justify-center"
        >
          <Pencil class="w-4 h-4 md:w-3.5 md:h-3.5" aria-hidden="true" />
        </button>

        <button
          type="button"
          @click.stop="startDeleteConfirm"
          :disabled="isReadOnly || actionBusy"
          aria-label="删除笔记"
          :title="isReadOnly ? '离线只读模式下暂不可删除' : '删除笔记'"
          class="cl-btn-ghost cl-touch-target p-2 md:p-1.5 cl-text-muted hover:text-[var(--cl-danger-text)] rounded-[var(--cl-radius-control)] inline-flex items-center justify-center"
        >
          <Trash2 class="w-4 h-4 md:w-3.5 md:h-3.5" aria-hidden="true" />
        </button>
      </div>
    </div>

    <!-- 行内操作异常提示条 -->
    <div
      v-if="actionError"
      role="alert"
      class="cl-alert-danger mx-4 sm:mx-5 mt-3 px-3 py-2 rounded-[var(--cl-radius-inner)] border text-xs flex items-center justify-between gap-2"
    >
      <div class="flex items-center gap-1.5 min-w-0">
        <AlertCircle class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
        <span class="break-words">{{ actionError }}</span>
      </div>
      <button
        type="button"
        @click.stop="actionError = ''"
        aria-label="关闭错误提示"
        class="cl-btn-ghost cl-touch-target shrink-0 p-1 rounded-[var(--cl-radius-control)] inline-flex items-center justify-center"
      >
        <X class="w-3.5 h-3.5" aria-hidden="true" />
      </button>
    </div>

    <!-- 待办提醒条（独立于头部操作栏，移动端自动占满行宽以避免 360px 溢出） -->
    <div
      v-if="!isEditing && !isLocked && note.reminders && note.reminders.length > 0"
      class="px-4 sm:px-5 pt-3 flex items-center flex-wrap gap-2"
    >
      <template v-for="rem in note.reminders" :key="rem.id">
        <div
          v-if="rem.status === 'pending'"
          class="cl-alert-warning w-full sm:w-auto max-w-full flex items-center justify-between gap-2 px-3 py-1.5 rounded-[var(--cl-radius-control)] border text-xs font-medium"
          :title="rem.reason || '到期提醒'"
        >
          <div class="flex items-center flex-wrap gap-1.5 min-w-0 flex-1">
            <Bell class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
            <span class="break-words [overflow-wrap:anywhere]">{{ rem.title }}</span>
            <span class="text-xs opacity-85 cl-tabular shrink-0">{{ formatRemindTime(rem.remind_at) }}</span>
          </div>
          <div class="flex items-center gap-1 shrink-0">
            <button
              type="button"
              @click.stop="handleCompleteReminder(rem.id)"
              :disabled="isReadOnly || isReminderBusy(rem.id)"
              :aria-label="`标记待办「${rem.title}」已完成`"
              :title="isReadOnly ? '离线只读模式下暂不可修改' : '标记完成'"
              class="cl-btn-ghost cl-touch-target p-1.5 md:p-1 rounded-[var(--cl-radius-control)] inline-flex items-center justify-center"
            >
              <Loader2
                v-if="isReminderActionBusy(rem.id, 'complete')"
                class="w-4 h-4 md:w-3.5 md:h-3.5 animate-spin"
                aria-hidden="true"
              />
              <CheckCircle v-else class="w-4 h-4 md:w-3.5 md:h-3.5" aria-hidden="true" />
            </button>
            <button
              type="button"
              @click.stop="handleCancelReminder(rem.id)"
              :disabled="isReadOnly || isReminderBusy(rem.id)"
              :aria-label="`取消待办「${rem.title}」`"
              :title="isReadOnly ? '离线只读模式下暂不可修改' : '取消待办'"
              class="cl-btn-ghost cl-touch-target p-1.5 md:p-1 rounded-[var(--cl-radius-control)] inline-flex items-center justify-center"
            >
              <Loader2
                v-if="isReminderActionBusy(rem.id, 'cancel')"
                class="w-4 h-4 md:w-3.5 md:h-3.5 animate-spin"
                aria-hidden="true"
              />
              <XCircle v-else class="w-4 h-4 md:w-3.5 md:h-3.5" aria-hidden="true" />
            </button>
          </div>
        </div>

        <div
          v-else-if="rem.status === 'completed'"
          class="w-full sm:w-auto max-w-full flex items-center justify-between gap-2 px-3 py-1.5 rounded-[var(--cl-radius-control)] text-xs cl-subtle cl-text-muted border cl-border-soft"
          title="已完成待办，可点击恢复"
        >
          <div class="flex items-center gap-1.5 min-w-0 flex-1">
            <Check class="w-3.5 h-3.5 cl-accent-text shrink-0" aria-hidden="true" />
            <span class="line-through break-words [overflow-wrap:anywhere]">{{ rem.title }}</span>
          </div>
          <button
            type="button"
            @click.stop="handleReopenReminder(rem.id)"
            :disabled="isReadOnly || isReminderBusy(rem.id)"
            :aria-label="`恢复待办「${rem.title}」为未完成`"
            :title="isReadOnly ? '离线只读模式下暂不可修改' : '恢复为未完成'"
            class="cl-btn-ghost cl-touch-target p-1.5 md:p-1 rounded-[var(--cl-radius-control)] shrink-0 inline-flex items-center justify-center hover:cl-text"
          >
            <Loader2
              v-if="isReminderActionBusy(rem.id, 'reopen')"
              class="w-3.5 h-3.5 animate-spin"
              aria-hidden="true"
            />
            <RotateCcw v-else class="w-3.5 h-3.5" aria-hidden="true" />
          </button>
        </div>

        <div
          v-else-if="rem.status === 'cancelled'"
          class="w-full sm:w-auto max-w-full flex items-center justify-between gap-2 px-3 py-1.5 rounded-[var(--cl-radius-control)] text-xs cl-subtle cl-text-muted border cl-border-soft"
          title="已取消待办，可点击恢复"
        >
          <span class="line-through break-words [overflow-wrap:anywhere] min-w-0 flex-1">
            {{ rem.title }}（已取消）
          </span>
          <button
            type="button"
            @click.stop="handleReopenReminder(rem.id)"
            :disabled="isReadOnly || isReminderBusy(rem.id)"
            :aria-label="`恢复待办「${rem.title}」为未完成`"
            :title="isReadOnly ? '离线只读模式下暂不可修改' : '恢复为未完成'"
            class="cl-btn-ghost cl-touch-target p-1.5 md:p-1 rounded-[var(--cl-radius-control)] shrink-0 inline-flex items-center justify-center hover:cl-text"
          >
            <Loader2
              v-if="isReminderActionBusy(rem.id, 'reopen')"
              class="w-3.5 h-3.5 animate-spin"
              aria-hidden="true"
            />
            <RotateCcw v-else class="w-3.5 h-3.5" aria-hidden="true" />
          </button>
        </div>
      </template>
    </div>

    <!-- 卡片主体：二次编辑表单 -->
    <div v-if="isEditing" class="p-4 sm:p-5 space-y-3.5 cl-subtle">
      <div
        v-if="editError"
        role="alert"
        class="cl-alert-danger px-3 py-2 rounded-[var(--cl-radius-control)] border text-xs break-words"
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
          class="w-full px-3.5 py-2.5 cl-input rounded-[var(--cl-radius-inner)] text-sm outline-none resize-y leading-relaxed"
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
          class="w-full min-h-[44px] md:min-h-0 px-3.5 py-2 cl-input rounded-[var(--cl-radius-control)] text-xs outline-none"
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
          class="cl-touch-target px-2.5 py-1 rounded-[var(--cl-radius-control)] text-xs font-medium border transition-colors"
          :class="
            editMood === m.id
              ? m.badgeClass
              : 'cl-card-solid cl-text-secondary cl-border-soft hover:cl-text'
          "
        >
          <span aria-hidden="true">{{ m.emoji }}</span> {{ m.label }}
        </button>
      </div>

      <!-- 提醒待办编辑区 -->
      <div class="pt-2.5 border-t cl-border-soft space-y-2.5">
        <div class="flex items-center justify-between gap-2 flex-wrap">
          <span class="text-xs font-medium cl-text-secondary inline-flex items-center gap-1">
            <Bell class="w-3.5 h-3.5 cl-accent-text" aria-hidden="true" />
            <span class="cl-tabular">提醒待办（{{ editReminders.length }}）</span>
          </span>
          <button
            type="button"
            @click="addDraftReminder"
            :disabled="saving || editReminders.length >= 20"
            class="cl-btn-secondary cl-touch-target px-3 py-1 rounded-[var(--cl-radius-control)] text-xs font-medium cl-accent-text"
          >
            + 添加提醒
          </button>
        </div>

        <div v-if="editReminders.length === 0" class="text-xs cl-text-muted py-1">
          暂无提醒待办，点击「+ 添加提醒」可手动设定定时提醒。
        </div>

        <div v-else class="space-y-2.5">
          <div
            v-for="(rem, idx) in editReminders"
            :key="rem.localKey"
            class="p-3 rounded-[var(--cl-radius-inner)] cl-card-solid border cl-border-soft space-y-2"
          >
            <div class="flex items-center gap-2">
              <input
                v-model="rem.title"
                type="text"
                maxlength="120"
                :aria-label="`第 ${idx + 1} 条提醒标题`"
                placeholder="提醒标题（必填）"
                class="flex-1 min-w-0 min-h-[44px] md:min-h-0 px-2.5 py-1.5 cl-input rounded-[var(--cl-radius-control)] text-xs outline-none"
              />
              <button
                type="button"
                @click="removeDraftReminder(rem.localKey)"
                :disabled="saving"
                :aria-label="`移除提醒 ${rem.title || idx + 1}`"
                title="移除这条提醒"
                class="cl-btn-ghost cl-touch-target shrink-0 p-2 md:p-1.5 rounded-[var(--cl-radius-control)] cl-text-muted hover:text-[var(--cl-danger-text)] inline-flex items-center justify-center"
              >
                <Trash2 class="w-4 h-4 md:w-3.5 md:h-3.5" aria-hidden="true" />
              </button>
            </div>
            <div class="flex flex-col sm:flex-row sm:items-center gap-2">
              <input
                v-model="rem.remindAtLocal"
                type="datetime-local"
                :aria-label="`第 ${idx + 1} 条提醒时间`"
                class="w-full sm:w-auto sm:flex-1 sm:min-w-[180px] min-w-0 min-h-[44px] md:min-h-0 px-2.5 py-1.5 cl-input rounded-[var(--cl-radius-control)] text-xs outline-none font-mono"
              />
              <select
                v-model="rem.status"
                :aria-label="`第 ${idx + 1} 条提醒状态`"
                class="w-full sm:w-auto min-h-[44px] md:min-h-0 px-2.5 py-1.5 cl-input rounded-[var(--cl-radius-control)] text-xs outline-none"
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
          class="cl-btn-secondary cl-touch-target px-3.5 py-1.5 rounded-[var(--cl-radius-control)] text-xs font-medium"
        >
          取消编辑
        </button>
        <button
          type="button"
          @click="saveEdit"
          :disabled="saving"
          class="cl-btn-primary cl-touch-target px-4 py-1.5 rounded-[var(--cl-radius-control)] text-xs font-medium inline-flex items-center gap-1.5"
        >
          <Loader2 v-if="saving" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
          <span>{{ saving ? '正在保存...' : '保存修改' }}</span>
        </button>
      </div>
    </div>

    <!-- 卡片主体：时光胶囊封印态 -->
    <div v-else-if="isLocked" class="p-4 sm:p-5">
      <div class="cl-alert-warning rounded-[var(--cl-radius-inner)] border p-5 text-center space-y-3">
        <div
          class="w-10 h-10 mx-auto rounded-[var(--cl-radius-inner)] cl-card-solid border cl-border flex items-center justify-center"
          aria-hidden="true"
        >
          <Lock class="w-4 h-4" />
        </div>
        <div class="space-y-1">
          <h3 class="text-sm font-semibold">
            时光胶囊封存中
          </h3>
          <p class="text-xs opacity-90 cl-tabular">
            距离解封还有 <span class="font-semibold">{{ unlockCountdownText }}</span>（{{ formatFullDateTime(note.unlock_at || '') }}）
          </p>
        </div>

        <div
          v-if="note.processing_status === 'processing'"
          class="inline-flex items-center gap-1.5 px-3 py-1 rounded-[var(--cl-radius-control)] text-xs cl-card-solid border cl-border"
        >
          <Loader2 class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
          <span>正在同步云端版本与润色...</span>
        </div>

        <div
          v-if="unsealError"
          role="alert"
          class="cl-alert-danger px-3 py-2 rounded-[var(--cl-radius-control)] border text-xs break-words"
        >
          {{ unsealError }}
        </div>

        <div class="pt-1 flex justify-center">
          <button
            type="button"
            @click="startUnsealConfirm"
            :disabled="isReadOnly || note.processing_status === 'processing' || unsealing"
            class="cl-btn-secondary cl-touch-target px-4 py-2 md:py-1.5 rounded-[var(--cl-radius-control)] text-xs font-medium inline-flex items-center gap-1.5"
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

    <!-- 卡片主体：常规阅读模式 -->
    <div v-else class="px-4 sm:px-5 py-4">
      <div
        v-if="note.processing_status === 'processing'"
        class="cl-alert-info mb-3 inline-flex items-center gap-2 text-xs px-3 py-1.5 rounded-[var(--cl-radius-control)] border"
      >
        <Loader2 class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
        <span>AI 正在润色与抽取标签、待办...</span>
      </div>

      <div
        v-else-if="note.processing_status === 'failed'"
        class="cl-alert-danger mb-3 flex items-center justify-between flex-wrap gap-2 text-xs px-3 py-2 rounded-[var(--cl-radius-inner)] border"
      >
        <div class="flex items-center gap-1.5 min-w-0">
          <AlertCircle class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
          <span class="break-words">{{ note.failure_reason || 'AI 处理失败，原稿已安全留存' }}</span>
        </div>
        <button
          type="button"
          @click.stop="handleRetry"
          :disabled="isReadOnly || retrying || actionBusy"
          class="cl-btn-secondary cl-touch-target text-xs font-medium px-2.5 py-1 rounded-[var(--cl-radius-control)] inline-flex items-center gap-1 shrink-0"
        >
          <Loader2 v-if="retrying" class="w-3 h-3 animate-spin" aria-hidden="true" />
          <RotateCcw v-else class="w-3 h-3" aria-hidden="true" />
          <span>{{ retrying ? '重试中...' : '重试润色' }}</span>
        </button>
      </div>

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
          class="cl-text-secondary text-sm max-w-[var(--cl-measure-prose)] leading-[var(--cl-line-height-body)] whitespace-pre-line break-words [overflow-wrap:anywhere]"
        >{{ note.raw_content }}</div>

        <div
          v-if="isLongContent && !isContentExpanded"
          aria-hidden="true"
          class="pointer-events-none absolute inset-x-0 bottom-0 h-14"
          style="background: linear-gradient(to bottom, transparent, var(--cl-surface))"
        />
      </div>

      <div v-if="isLongContent" class="mt-2">
        <button
          type="button"
          @click="isContentExpanded = !isContentExpanded"
          :aria-expanded="isContentExpanded"
          class="cl-btn-ghost cl-touch-target inline-flex items-center gap-1 px-2.5 py-1 rounded-[var(--cl-radius-control)] text-xs font-medium cl-accent-text"
        >
          <span>{{ isContentExpanded ? '收起正文' : '展开全文' }}</span>
          <ChevronDown
            class="w-3.5 h-3.5 transition-transform"
            :class="{ 'rotate-180': isContentExpanded }"
            aria-hidden="true"
          />
        </button>
      </div>
    </div>

    <!-- 卡片底部：标签与原稿抽屉触发器 -->
    <div
      v-if="!isLocked || (note.tags && note.tags.length > 0)"
      class="px-4 sm:px-5 py-2.5 cl-card-footer flex items-center justify-between flex-wrap gap-2"
    >
      <div class="flex items-center flex-wrap gap-1.5 min-w-0">
        <button
          v-for="tag in visibleTags"
          :key="tag"
          type="button"
          @click.stop="handleTagClick(tag)"
          :title="`#${tag}`"
          class="cl-touch-target inline-flex items-center gap-1 px-2.5 py-1 md:py-0.5 rounded-[var(--cl-radius-control)] text-xs font-medium cl-subtle cl-text-secondary hover:cl-accent-soft transition-colors max-w-full"
        >
          <span class="truncate max-w-[160px]">#{{ tag }}</span>
        </button>

        <button
          v-if="hiddenTagsCount > 0"
          type="button"
          @click.stop="showAllTags = !showAllTags"
          :aria-expanded="showAllTags"
          class="cl-btn-ghost cl-touch-target inline-flex items-center px-2.5 py-1 md:py-0.5 rounded-[var(--cl-radius-control)] text-xs font-medium cl-accent-text cl-tabular"
        >
          {{ showAllTags ? '收起标签' : `+${hiddenTagsCount} 更多标签` }}
        </button>
      </div>

      <button
        v-if="!isLocked"
        type="button"
        @click="showRaw = !showRaw"
        :aria-expanded="showRaw"
        class="cl-btn-ghost cl-touch-target text-xs cl-text-muted hover:cl-text inline-flex items-center gap-1 px-2.5 py-1 rounded-[var(--cl-radius-control)] shrink-0"
      >
        <FileText class="w-3.5 h-3.5" aria-hidden="true" />
        <span>{{ showRaw ? '收起原稿' : '查看原稿' }}</span>
        <ChevronDown class="w-3 h-3 transition-transform" :class="{ 'rotate-180': showRaw }" aria-hidden="true" />
      </button>
    </div>

    <!-- 原稿抽屉 -->
    <div
      v-if="showRaw && !isLocked"
      class="px-4 sm:px-5 py-3 cl-subtle border-t cl-border-soft text-xs cl-text-secondary"
    >
      <div class="font-medium cl-text-muted mb-1.5">原始记录</div>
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
  CheckCircle,
  ChevronDown,
  Clock,
  Copy,
  FileText,
  Loader2,
  Lock,
  LockOpen,
  Pencil,
  RotateCcw,
  Trash2,
  X,
  XCircle,
} from 'lucide-vue-next';
import { getApiErrorMessage, Note, Reminder } from '../api/client';
import { useNotesStore } from '../stores/notes';
import { useUiStore } from '../stores/ui';
import { getMoodMeta, MOOD_OPTIONS } from '../utils/moods';
import { copyTextToClipboard } from '../utils/clipboard';
import { renderSafeMarkdown } from '../utils/markdown';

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

function startDeleteConfirm() {
  if (isReadOnly.value || actionBusy.value) return;
  actionError.value = '';
  void uiStore.openConfirm({
    title: '确认删除笔记',
    message: '删除后这条笔记及其关联待办提醒将无法恢复。',
    confirmLabel: '确认删除笔记',
    cancelLabel: '取消',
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
