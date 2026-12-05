<template>
  <!-- 桌面端极简快录卡片 -->
  <div
    v-if="mode === 'desktop'"
    ref="rootRef"
    data-quick-capture
    class="cl-card rounded-[var(--cl-radius-outer)] p-3.5 sm:p-4 relative transition-colors"
  >
    <textarea
      ref="textareaRef"
      v-model="content"
      @focus="uiStore.setQuickCaptureFocused(true)"
      @blur="uiStore.setQuickCaptureFocused(false)"
      @input="autoResizeTextarea"
      @keydown.ctrl.enter.prevent="handleSubmit"
      @keydown.meta.enter.prevent="handleSubmit"
      rows="3"
      aria-label="快速记事输入框"
      class="w-full bg-transparent text-sm cl-text placeholder:text-[var(--cl-text-placeholder)] placeholder:opacity-100 outline-none resize-none min-h-[76px] max-h-[240px] leading-relaxed"
      placeholder="记下此刻的想法、代码或待办，输入法语音直接说... (Ctrl+Enter 发送)"
    ></textarea>

    <!-- 提交错误提示 -->
    <div
      v-if="submitError"
      role="alert"
      class="cl-alert-danger mt-2 px-3 py-2 rounded-[var(--cl-radius-inner)] border text-xs flex items-center justify-between gap-2 flex-wrap"
    >
      <div class="flex items-center gap-1.5 min-w-0">
        <AlertCircle class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
        <span class="break-words">{{ submitError }}</span>
      </div>
      <button
        v-if="lastSubmitNetworkError && content.trim()"
        type="button"
        @click="saveCurrentToOutbox"
        class="cl-btn-secondary cl-touch-target shrink-0 px-2.5 py-1 rounded-[var(--cl-radius-control)] text-xs font-medium"
      >
        存入离线草稿箱
      </button>
    </div>

    <!-- 草稿箱操作反馈 -->
    <div
      v-if="draftFeedback"
      role="status"
      class="cl-alert-success mt-2 px-3 py-1.5 rounded-[var(--cl-radius-inner)] border text-xs"
    >
      {{ draftFeedback }}
    </div>

    <!-- 底部紧凑工具栏 -->
    <div class="mt-2.5 pt-2.5 border-t cl-border-soft flex items-center justify-between gap-2 relative flex-wrap">
      <div class="flex items-center gap-1.5 flex-wrap">
        <!-- 心情触发器 + 弹出条 -->
        <div class="relative">
          <button
            type="button"
            @mousedown.prevent
            @click="togglePopover('mood')"
            :aria-expanded="activePopover === 'mood'"
            :aria-label="selectedMoodMeta ? `当前心情：${selectedMoodMeta.label}` : '添加心情'"
            :title="selectedMoodMeta ? `当前心情：${selectedMoodMeta.label}` : '心情'"
            class="cl-touch-target min-h-[44px] md:min-h-0 md:h-8 px-2.5 md:px-2 rounded-[var(--cl-radius-control)] text-xs inline-flex items-center gap-1 transition-colors border"
            :class="
              selectedMoodMeta
                ? selectedMoodMeta.badgeClass
                : activePopover === 'mood'
                  ? 'cl-subtle cl-text cl-border'
                  : 'border-transparent cl-text-muted hover:cl-text hover:cl-subtle'
            "
          >
            <span v-if="selectedMoodMeta" class="text-sm leading-none" aria-hidden="true">{{ selectedMoodMeta.emoji }}</span>
            <Smile v-else class="w-4 h-4" aria-hidden="true" />
            <span v-if="selectedMoodMeta" class="text-xs font-medium">{{ selectedMoodMeta.label }}</span>
          </button>

          <div
            v-if="activePopover === 'mood'"
            class="absolute left-0 top-full mt-1.5 z-30 cl-popover rounded-[var(--cl-radius-inner)] p-1.5 flex items-center flex-wrap gap-1 max-w-[calc(100vw-2rem)]"
            role="group"
            aria-label="选择心情"
          >
            <button
              v-for="m in MOOD_OPTIONS"
              :key="m.id"
              type="button"
              @mousedown.prevent
              @click="selectMood(m.id)"
              :aria-pressed="selectedMood === m.id"
              class="cl-touch-target px-2.5 py-1.5 md:py-1 rounded-[var(--cl-radius-control)] text-xs inline-flex items-center gap-1 transition-colors border whitespace-nowrap"
              :class="
                selectedMood === m.id
                  ? m.badgeClass
                  : 'border-transparent cl-text-secondary hover:cl-subtle'
              "
            >
              <span aria-hidden="true">{{ m.emoji }}</span>
              <span>{{ m.label }}</span>
            </button>
            <button
              v-if="selectedMood"
              type="button"
              @mousedown.prevent
              @click="selectMood('')"
              class="cl-btn-ghost cl-touch-target p-1.5 rounded-[var(--cl-radius-control)] cl-text-muted hover:cl-text inline-flex items-center justify-center"
              title="清除心情"
              aria-label="清除心情"
            >
              <X class="w-3.5 h-3.5" aria-hidden="true" />
            </button>
          </div>
        </div>

        <!-- 时光胶囊触发器 + 弹出设置 -->
        <div class="relative">
          <div class="inline-flex items-center gap-1">
            <button
              type="button"
              @mousedown.prevent
              @click="togglePopover('capsule')"
              :aria-expanded="activePopover === 'capsule'"
              :aria-label="isCapsule ? `时光胶囊已设定：${shortUnlockLabel}` : '设定时光胶囊'"
              :title="isCapsule ? `时光胶囊：${formattedUnlockPreview} 解封` : '时光胶囊'"
              class="cl-touch-target min-h-[44px] md:min-h-0 md:h-8 px-2.5 md:px-2 rounded-[var(--cl-radius-control)] text-xs inline-flex items-center gap-1.5 transition-colors border"
              :class="
                isCapsule
                  ? 'cl-alert-warning'
                  : activePopover === 'capsule'
                    ? 'cl-subtle cl-text cl-border'
                    : 'border-transparent cl-text-muted hover:cl-text hover:cl-subtle'
              "
            >
              <Hourglass class="w-4 h-4" aria-hidden="true" />
              <span v-if="isCapsule" class="text-xs font-medium cl-tabular">{{ shortUnlockLabel }} 解封</span>
            </button>

            <button
              v-if="isCapsule"
              type="button"
              @mousedown.prevent
              @click="clearCapsule"
              class="cl-btn-ghost cl-touch-target p-1.5 md:p-1 rounded-[var(--cl-radius-control)] cl-text-muted hover:cl-text inline-flex items-center justify-center"
              title="取消时光胶囊"
              aria-label="取消时光胶囊"
            >
              <X class="w-3.5 h-3.5 md:w-3 md:h-3" aria-hidden="true" />
            </button>
          </div>

          <div
            v-if="activePopover === 'capsule'"
            class="absolute left-0 top-full mt-1.5 z-30 w-[min(18rem,calc(100vw-2rem))] cl-popover rounded-[var(--cl-radius-inner)] p-3 space-y-2.5"
            role="dialog"
            aria-label="时光胶囊解锁设置"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium cl-text">时光胶囊解锁时间</span>
              <button
                v-if="isCapsule"
                type="button"
                @mousedown.prevent
                @click="clearCapsule"
                class="cl-btn-ghost cl-touch-target px-2 py-0.5 rounded-[var(--cl-radius-control)] text-xs cl-text-muted hover:cl-text"
              >
                关闭胶囊
              </button>
            </div>

            <div class="grid grid-cols-4 gap-1.5">
              <button
                v-for="preset in CAPSULE_PRESETS"
                :key="preset.days"
                type="button"
                @mousedown.prevent
                @click="choosePreset(preset.days)"
                class="cl-touch-target py-1.5 rounded-[var(--cl-radius-control)] text-xs font-medium transition-colors"
                :class="
                  isCapsule && capsulePreset === preset.days
                    ? 'cl-btn-primary'
                    : 'cl-btn-secondary'
                "
              >
                {{ preset.label }}
              </button>
              <button
                type="button"
                @mousedown.prevent
                @click="chooseCustomPreset"
                class="cl-touch-target py-1.5 rounded-[var(--cl-radius-control)] text-xs font-medium transition-colors"
                :class="
                  isCapsule && capsulePreset === 'custom'
                    ? 'cl-btn-primary'
                    : 'cl-btn-secondary'
                "
              >
                自定义
              </button>
            </div>

            <div v-if="isCapsule && capsulePreset === 'custom'">
              <label for="desktop-capsule-unlock-time" class="sr-only">自定义胶囊解锁时间</label>
              <input
                id="desktop-capsule-unlock-time"
                v-model="customUnlockInput"
                type="datetime-local"
                :min="minDatetimeLocal"
                class="w-full min-h-[44px] md:min-h-0 px-2.5 py-1.5 rounded-[var(--cl-radius-control)] cl-input text-xs outline-none font-mono"
              />
            </div>

            <div
              v-if="isCapsule"
              class="cl-alert-warning px-2.5 py-1.5 rounded-[var(--cl-radius-control)] border text-xs cl-tabular"
            >
              将于 {{ formattedUnlockPreview }} 自动解封
            </div>
          </div>
        </div>

        <!-- 仅激活态展示的轻提示 -->
        <span
          v-if="!isOnline || notesStore.offlineMode"
          class="cl-alert-warning text-xs px-2 py-0.5 rounded-[var(--cl-radius-control)] border font-medium"
        >
          离线
        </span>
        <span
          v-else-if="hasLocalDraft"
          class="text-xs cl-text-muted"
        >
          草稿已暂存
        </span>
      </div>

      <div class="flex items-center gap-1.5 shrink-0">
        <button
          v-if="showOutboxButton"
          type="button"
          @click="saveCurrentToOutbox"
          :disabled="submitting"
          class="cl-btn-secondary cl-touch-target min-h-[44px] md:min-h-0 md:h-8 px-3 rounded-[var(--cl-radius-control)] text-xs font-medium inline-flex items-center gap-1"
          title="存入离线草稿箱"
          aria-label="存入离线草稿箱"
        >
          <Inbox class="w-3.5 h-3.5" aria-hidden="true" />
          <span>存草稿箱</span>
        </button>

        <button
          type="button"
          @click="handleSubmit"
          :disabled="submitting || !content.trim()"
          class="cl-btn-primary cl-touch-target min-h-[44px] md:min-h-0 md:h-8 px-3.5 rounded-[var(--cl-radius-control)] text-xs font-medium inline-flex items-center gap-1.5"
        >
          <Loader2 v-if="submitting" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
          <Send v-else class="w-3.5 h-3.5" aria-hidden="true" />
          <span>{{ submitting ? '发送中...' : isCapsule ? '封存胶囊' : '发送记事' }}</span>
        </button>
      </div>
    </div>
  </div>

  <!-- 移动端底部固定聊天式快录栏 -->
  <div
    v-else
    ref="rootRef"
    data-quick-capture
    class="fixed left-0 right-0 z-30 cl-nav border-t"
    :style="mobileBarStyle"
  >
    <div class="max-w-5xl mx-auto px-2.5 py-2 space-y-1.5 relative">
      <!-- 向上展开的心情弹出条 -->
      <div
        v-if="activePopover === 'mood'"
        class="absolute left-2.5 right-2.5 bottom-full mb-2 z-40 cl-popover rounded-[var(--cl-radius-inner)] p-2 flex items-center justify-between gap-1 overflow-x-auto scrollbar-none"
        role="group"
        aria-label="选择心情"
      >
        <div class="flex items-center gap-1">
          <button
            v-for="m in MOOD_OPTIONS"
            :key="m.id"
            type="button"
            @mousedown.prevent
            @click="selectMood(m.id)"
            :aria-pressed="selectedMood === m.id"
            class="cl-touch-target px-2.5 py-1.5 rounded-[var(--cl-radius-control)] text-xs inline-flex items-center gap-1 shrink-0 border transition-colors"
            :class="
              selectedMood === m.id
                ? m.badgeClass
                : 'border-transparent cl-text-secondary hover:cl-subtle'
            "
          >
            <span aria-hidden="true">{{ m.emoji }}</span>
            <span>{{ m.label }}</span>
          </button>
        </div>
        <button
          v-if="selectedMood"
          type="button"
          @mousedown.prevent
          @click="selectMood('')"
          class="cl-btn-ghost cl-touch-target p-2 rounded-[var(--cl-radius-control)] cl-text-muted hover:cl-text shrink-0 flex items-center justify-center"
          aria-label="清除心情"
        >
          <X class="w-4 h-4" aria-hidden="true" />
        </button>
      </div>

      <!-- 向上展开的时光胶囊弹出层 -->
      <div
        v-if="activePopover === 'capsule'"
        class="absolute left-2.5 right-2.5 bottom-full mb-2 z-40 cl-popover rounded-[var(--cl-radius-inner)] p-3 space-y-2.5"
        role="dialog"
        aria-label="时光胶囊解锁设置"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-medium cl-text">时光胶囊解锁时间</span>
          <button
            v-if="isCapsule"
            type="button"
            @mousedown.prevent
            @click="clearCapsule"
            class="cl-btn-ghost cl-touch-target px-2 py-1 rounded-[var(--cl-radius-control)] text-xs cl-text-muted hover:cl-text"
          >
            关闭胶囊
          </button>
        </div>

        <div class="grid grid-cols-4 gap-1.5">
          <button
            v-for="preset in CAPSULE_PRESETS"
            :key="preset.days"
            type="button"
            @mousedown.prevent
            @click="choosePreset(preset.days)"
            class="cl-touch-target py-2 rounded-[var(--cl-radius-control)] text-xs font-medium transition-colors"
            :class="
              isCapsule && capsulePreset === preset.days
                ? 'cl-btn-primary'
                : 'cl-btn-secondary'
            "
          >
            {{ preset.label }}
          </button>
          <button
            type="button"
            @mousedown.prevent
            @click="chooseCustomPreset"
            class="cl-touch-target py-2 rounded-[var(--cl-radius-control)] text-xs font-medium transition-colors"
            :class="
              isCapsule && capsulePreset === 'custom'
                ? 'cl-btn-primary'
                : 'cl-btn-secondary'
            "
          >
            自定义
          </button>
        </div>

        <div v-if="isCapsule && capsulePreset === 'custom'">
          <label for="mobile-capsule-unlock-time" class="sr-only">自定义胶囊解锁时间</label>
          <input
            id="mobile-capsule-unlock-time"
            v-model="customUnlockInput"
            type="datetime-local"
            :min="minDatetimeLocal"
            class="w-full min-h-[44px] px-2.5 py-2 rounded-[var(--cl-radius-control)] cl-input text-xs outline-none font-mono"
          />
        </div>

        <div
          v-if="isCapsule"
          class="cl-alert-warning px-2.5 py-1.5 rounded-[var(--cl-radius-control)] border text-xs cl-tabular"
        >
          将于 {{ formattedUnlockPreview }} 自动解封
        </div>
      </div>

      <!-- 轻量状态反馈行（仅激活时展示） -->
      <div
        v-if="submitError"
        role="alert"
        class="cl-alert-danger px-2.5 py-1.5 rounded-[var(--cl-radius-control)] border text-xs flex items-center justify-between gap-2"
      >
        <span class="truncate">{{ submitError }}</span>
        <button
          v-if="lastSubmitNetworkError && content.trim()"
          type="button"
          @click="saveCurrentToOutbox"
          class="cl-btn-secondary cl-touch-target shrink-0 px-2.5 py-1 rounded-[var(--cl-radius-control)] text-xs font-medium"
        >
          存草稿箱
        </button>
      </div>

      <div
        v-else-if="draftFeedback"
        role="status"
        class="cl-alert-success px-2.5 py-1 rounded-[var(--cl-radius-control)] border text-xs"
      >
        {{ draftFeedback }}
      </div>

      <div
        v-else-if="isCapsule"
        class="cl-alert-warning flex items-center justify-between px-2.5 py-1 rounded-[var(--cl-radius-control)] border text-xs"
      >
        <span class="inline-flex items-center gap-1 cl-tabular min-w-0 truncate">
          <Hourglass class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
          <span class="truncate">胶囊 · {{ formattedUnlockPreview }} 解封</span>
        </span>
        <button
          type="button"
          @click="clearCapsule"
          class="cl-btn-ghost cl-touch-target p-1 rounded-[var(--cl-radius-control)] shrink-0 flex items-center justify-center"
          aria-label="取消时光胶囊"
        >
          <X class="w-3.5 h-3.5" aria-hidden="true" />
        </button>
      </div>

      <!-- 主输入行：心情 + 胶囊 + 自适应输入框 + 发送 -->
      <div class="flex items-end gap-1.5">
        <button
          type="button"
          @mousedown.prevent
          @click="togglePopover('mood')"
          :aria-expanded="activePopover === 'mood'"
          :aria-label="selectedMoodMeta ? `心情：${selectedMoodMeta.label}` : '选择心情'"
          class="cl-touch-target w-11 h-11 md:w-9 md:h-9 rounded-[var(--cl-radius-pill)] shrink-0 flex items-center justify-center transition-colors border"
          :class="
            selectedMoodMeta
              ? selectedMoodMeta.badgeClass
              : activePopover === 'mood'
                ? 'cl-subtle cl-text cl-border'
                : 'border-transparent cl-text-muted hover:cl-text'
          "
        >
          <span v-if="selectedMoodMeta" class="text-base leading-none" aria-hidden="true">{{ selectedMoodMeta.emoji }}</span>
          <Smile v-else class="w-[18px] h-[18px]" aria-hidden="true" />
        </button>

        <button
          type="button"
          @mousedown.prevent
          @click="togglePopover('capsule')"
          :aria-expanded="activePopover === 'capsule'"
          :aria-label="isCapsule ? '已开启时光胶囊' : '设定时光胶囊'"
          class="cl-touch-target w-11 h-11 md:w-9 md:h-9 rounded-[var(--cl-radius-pill)] shrink-0 flex items-center justify-center transition-colors border"
          :class="
            isCapsule
              ? 'cl-alert-warning'
              : activePopover === 'capsule'
                ? 'cl-subtle cl-text cl-border'
                : 'border-transparent cl-text-muted hover:cl-text'
          "
        >
          <Hourglass class="w-[18px] h-[18px]" aria-hidden="true" />
        </button>

        <textarea
          ref="textareaRef"
          v-model="content"
          @focus="uiStore.setQuickCaptureFocused(true)"
          @blur="uiStore.setQuickCaptureFocused(false)"
          @input="autoResizeTextarea"
          @keydown.ctrl.enter.prevent="handleSubmit"
          @keydown.meta.enter.prevent="handleSubmit"
          rows="1"
          aria-label="快速记事输入框"
          class="flex-1 min-w-0 cl-input rounded-[var(--cl-radius-outer)] px-3.5 py-2.5 text-sm leading-5 outline-none resize-none min-h-[44px] max-h-[104px] overflow-y-auto"
          placeholder="随手记一句，或语音说..."
        ></textarea>

        <button
          v-if="showOutboxButton"
          type="button"
          @click="saveCurrentToOutbox"
          :disabled="submitting"
          class="cl-btn-secondary cl-touch-target w-11 h-11 md:w-9 md:h-9 rounded-[var(--cl-radius-pill)] shrink-0 flex items-center justify-center"
          title="存入离线草稿箱"
          aria-label="存入离线草稿箱"
        >
          <Inbox class="w-4 h-4" aria-hidden="true" />
        </button>

        <button
          type="button"
          @click="handleSubmit"
          :disabled="submitting || !content.trim()"
          :aria-label="submitting ? '正在发送笔记' : isCapsule ? '封存时光胶囊' : '发送笔记'"
          class="cl-btn-primary cl-touch-target w-11 h-11 md:w-9 md:h-9 rounded-[var(--cl-radius-pill)] shrink-0 flex items-center justify-center"
        >
          <Loader2 v-if="submitting" class="w-4 h-4 animate-spin" aria-hidden="true" />
          <Send v-else class="w-4 h-4" aria-hidden="true" />
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import {
  AlertCircle,
  Hourglass,
  Inbox,
  Loader2,
  Send,
  Smile,
  X,
} from 'lucide-vue-next';
import { getApiErrorMessage, isNetworkError } from '../api/client';
import { useAuthStore } from '../stores/auth';
import { useNotesStore } from '../stores/notes';
import { useUiStore } from '../stores/ui';
import { getMoodMeta, MOOD_OPTIONS } from '../utils/moods';
import {
  clearComposerDraft,
  loadComposerDraft,
  saveComposerDraft,
} from '../utils/offlineCache';

const props = withDefaults(
  defineProps<{
    mode?: 'desktop' | 'mobile';
    autoFocus?: boolean;
  }>(),
  {
    mode: 'desktop',
    autoFocus: true,
  }
);

const CAPSULE_PRESETS = [
  { days: 7 as const, label: '7天' },
  { days: 30 as const, label: '30天' },
  { days: 365 as const, label: '1年' },
];

const rootRef = ref<HTMLElement | null>(null);
const textareaRef = ref<HTMLTextAreaElement | null>(null);
const content = ref('');
const selectedMood = ref('');
const isCapsule = ref(false);
const capsulePreset = ref<3 | 7 | 30 | 365 | 'custom'>(7);
const customUnlockInput = ref('');
const activePopover = ref<'mood' | 'capsule' | null>(null);
const submitting = ref(false);
const submitError = ref('');
const lastSubmitNetworkError = ref(false);
const draftFeedback = ref('');
const isOnline = ref(typeof navigator === 'undefined' ? true : navigator.onLine);

const authStore = useAuthStore();
const notesStore = useNotesStore();
const uiStore = useUiStore();

let draftSaveTimer: number | undefined;
let feedbackTimer: number | undefined;
let hydratingDraft = false;

const selectedMoodMeta = computed(() => getMoodMeta(selectedMood.value));

const hasLocalDraft = computed(() => {
  return Boolean(content.value.trim() || selectedMood.value || isCapsule.value);
});

const showOutboxButton = computed(() => {
  return (
    Boolean(content.value.trim()) &&
    (!isOnline.value || notesStore.offlineMode || lastSubmitNetworkError.value)
  );
});

const mobileBarStyle = computed(() => {
  if (uiStore.isInputFocused) {
    return {
      bottom: 'var(--cl-keyboard-inset, 0px)',
      paddingBottom: 'env(safe-area-inset-bottom, 0px)',
    };
  }
  return {
    bottom: 'calc(3.5rem + env(safe-area-inset-bottom, 0px) + var(--cl-keyboard-inset, 0px))',
  };
});

function toLocalDatetimeValue(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

const minDatetimeLocal = computed(() => {
  return toLocalDatetimeValue(new Date(Date.now() + 60_000));
});

function togglePopover(kind: 'mood' | 'capsule') {
  activePopover.value = activePopover.value === kind ? null : kind;
}

function selectMood(id: string) {
  selectedMood.value = selectedMood.value === id ? '' : id;
  activePopover.value = null;
}

function choosePreset(days: 7 | 30 | 365) {
  isCapsule.value = true;
  capsulePreset.value = days;
  activePopover.value = null;
}

function chooseCustomPreset() {
  isCapsule.value = true;
  capsulePreset.value = 'custom';
  if (!customUnlockInput.value) {
    customUnlockInput.value = toLocalDatetimeValue(new Date(Date.now() + 7 * 86400_000));
  }
}

function clearCapsule() {
  isCapsule.value = false;
  activePopover.value = null;
}

const resolvedUnlockAtIso = computed(() => {
  if (!isCapsule.value) return '';
  if (capsulePreset.value === 'custom') {
    if (!customUnlockInput.value) return '';
    const parsed = new Date(customUnlockInput.value);
    return isNaN(parsed.getTime()) ? '' : parsed.toISOString();
  }
  const target = new Date(Date.now() + capsulePreset.value * 86400_000);
  return target.toISOString();
});

const formattedUnlockPreview = computed(() => {
  if (!resolvedUnlockAtIso.value) return '请选择有效解锁时间';
  const d = new Date(resolvedUnlockAtIso.value);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
});

const shortUnlockLabel = computed(() => {
  if (!resolvedUnlockAtIso.value) return '待设置';
  const d = new Date(resolvedUnlockAtIso.value);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
});

function autoResizeTextarea() {
  const el = textareaRef.value;
  if (!el) return;
  el.style.height = 'auto';
  const maxHeight = props.mode === 'mobile' ? 104 : 240;
  el.style.height = `${Math.min(el.scrollHeight, maxHeight)}px`;
}

function flushDraftToStorage() {
  if (hydratingDraft || !authStore.email) return;
  if (draftSaveTimer) {
    clearTimeout(draftSaveTimer);
    draftSaveTimer = undefined;
  }
  if (!content.value.trim() && !selectedMood.value && !isCapsule.value) {
    clearComposerDraft(authStore.email);
    return;
  }
  saveComposerDraft(authStore.email, {
    rawContent: content.value,
    mood: selectedMood.value,
    isCapsule: isCapsule.value,
    capsulePreset: capsulePreset.value,
    customUnlockInput: customUnlockInput.value,
    unlockAt: resolvedUnlockAtIso.value,
    updatedAt: new Date().toISOString(),
  });
}

function scheduleDraftSave() {
  if (hydratingDraft || !authStore.email) return;
  if (draftSaveTimer) {
    clearTimeout(draftSaveTimer);
  }
  draftSaveTimer = window.setTimeout(() => {
    draftSaveTimer = undefined;
    flushDraftToStorage();
  }, 300);
}

function resetComposerLocalOnly() {
  if (draftSaveTimer) {
    clearTimeout(draftSaveTimer);
    draftSaveTimer = undefined;
  }
  hydratingDraft = true;
  content.value = '';
  selectedMood.value = '';
  isCapsule.value = false;
  customUnlockInput.value = '';
  activePopover.value = null;
  submitError.value = '';
  lastSubmitNetworkError.value = false;
  nextTick(() => {
    hydratingDraft = false;
    autoResizeTextarea();
  });
}

function restoreDraftForCurrentAccount() {
  if (!authStore.email) return;
  const saved = loadComposerDraft(authStore.email);
  if (!saved) {
    resetComposerLocalOnly();
    return;
  }
  hydratingDraft = true;
  content.value = saved.rawContent;
  selectedMood.value = saved.mood;
  isCapsule.value = saved.isCapsule;
  capsulePreset.value = saved.capsulePreset;
  customUnlockInput.value = saved.customUnlockInput;
  nextTick(() => {
    hydratingDraft = false;
    autoResizeTextarea();
  });
}

function resetComposerFields() {
  resetComposerLocalOnly();
  clearComposerDraft(authStore.email);
}

function showDraftNotice(msg: string) {
  draftFeedback.value = msg;
  if (feedbackTimer) {
    clearTimeout(feedbackTimer);
  }
  feedbackTimer = window.setTimeout(() => {
    draftFeedback.value = '';
  }, 3500);
}

function handleVisibilityOrPageHide() {
  flushDraftToStorage();
}

function handleDocumentClick(event: MouseEvent) {
  if (!activePopover.value) return;
  const target = event.target as Node | null;
  if (target && rootRef.value && !rootRef.value.contains(target)) {
    activePopover.value = null;
  }
}

function handleDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && activePopover.value) {
    activePopover.value = null;
  }
}

function handleOnlineChange() {
  isOnline.value = typeof navigator === 'undefined' ? true : navigator.onLine;
}

onMounted(() => {
  restoreDraftForCurrentAccount();
  window.addEventListener('pagehide', handleVisibilityOrPageHide);
  window.addEventListener('beforeunload', handleVisibilityOrPageHide);
  window.addEventListener('online', handleOnlineChange);
  window.addEventListener('offline', handleOnlineChange);
  document.addEventListener('click', handleDocumentClick);
  document.addEventListener('keydown', handleDocumentKeydown);

  const pendingFocus = uiStore.consumePendingFocusCapture();
  if (pendingFocus || (props.mode === 'desktop' && props.autoFocus)) {
    nextTick(() => {
      textareaRef.value?.focus();
    });
  }
});

onBeforeUnmount(() => {
  flushDraftToStorage();
  uiStore.setQuickCaptureFocused(false);
  window.removeEventListener('pagehide', handleVisibilityOrPageHide);
  window.removeEventListener('beforeunload', handleVisibilityOrPageHide);
  window.removeEventListener('online', handleOnlineChange);
  window.removeEventListener('offline', handleOnlineChange);
  document.removeEventListener('click', handleDocumentClick);
  document.removeEventListener('keydown', handleDocumentKeydown);
  if (feedbackTimer) {
    clearTimeout(feedbackTimer);
  }
});

watch(
  () => props.mode,
  () => {
    activePopover.value = null;
    uiStore.setQuickCaptureFocused(false);
    nextTick(() => {
      autoResizeTextarea();
    });
  }
);

watch(
  () => uiStore.composerDraftReloadNonce,
  () => {
    if (!content.value.trim() && !selectedMood.value && !isCapsule.value) {
      restoreDraftForCurrentAccount();
    }
  }
);

watch(
  () => authStore.email,
  (nextEmail, prevEmail) => {
    if (nextEmail && nextEmail !== prevEmail) {
      restoreDraftForCurrentAccount();
    }
  }
);

watch([content, selectedMood, isCapsule, capsulePreset, customUnlockInput], () => {
  scheduleDraftSave();
});

watch(
  () => uiStore.captureDraftNonce,
  () => {
    if (uiStore.captureDraft) {
      content.value = content.value.trim()
        ? `${content.value.trimEnd()}\n\n${uiStore.captureDraft}`
        : uiStore.captureDraft;
      nextTick(() => {
        autoResizeTextarea();
        textareaRef.value?.focus();
      });
    }
  }
);

watch(
  () => uiStore.focusCaptureNonce,
  () => {
    uiStore.consumePendingFocusCapture();
    nextTick(() => {
      if (props.mode === 'desktop') {
        const prefersReduced =
          typeof window !== 'undefined' &&
          typeof window.matchMedia === 'function' &&
          window.matchMedia('(prefers-reduced-motion: reduce)').matches;
        rootRef.value?.scrollIntoView({
          behavior: prefersReduced ? 'auto' : 'smooth',
          block: 'center',
        });
      }
      textareaRef.value?.focus();
    });
  }
);

function saveCurrentToOutbox() {
  if (!content.value.trim() || submitting.value) return;
  if (isCapsule.value && !resolvedUnlockAtIso.value) {
    submitError.value = '请选择有效的时光胶囊解锁时间';
    lastSubmitNetworkError.value = false;
    return;
  }

  const saved = notesStore.saveToOutbox({
    rawContent: content.value,
    mood: selectedMood.value || undefined,
    unlockAt: isCapsule.value ? resolvedUnlockAtIso.value : undefined,
  });

  if (saved) {
    resetComposerFields();
    showDraftNotice('已存入离线草稿箱，恢复联网后可一键同步');
  } else {
    draftFeedback.value = '';
    if (feedbackTimer) {
      clearTimeout(feedbackTimer);
      feedbackTimer = undefined;
    }
    submitError.value =
      notesStore.outboxSyncError || '本地存储空间不足或不可用，离线草稿保存失败';
    lastSubmitNetworkError.value = false;
  }
}

async function handleSubmit() {
  if (!content.value.trim() || submitting.value) return;

  if (isCapsule.value && !resolvedUnlockAtIso.value) {
    submitError.value = '请选择有效的时光胶囊解锁时间';
    lastSubmitNetworkError.value = false;
    return;
  }

  const textToSave = content.value;
  const options = {
    mood: selectedMood.value || undefined,
    unlock_at: isCapsule.value ? resolvedUnlockAtIso.value : undefined,
  };

  const submitSessionNonce = notesStore.sessionNonce;
  submitting.value = true;
  submitError.value = '';
  lastSubmitNetworkError.value = false;
  draftFeedback.value = '';
  activePopover.value = null;
  try {
    await notesStore.createNote(textToSave, options);
    if (notesStore.sessionNonce === submitSessionNonce) {
      resetComposerFields();
    }
  } catch (err) {
    if (notesStore.sessionNonce === submitSessionNonce) {
      submitError.value = getApiErrorMessage(err, '保存笔记失败，请检查网络或后端服务');
      lastSubmitNetworkError.value = isNetworkError(err);
    }
    console.error(err);
  } finally {
    submitting.value = false;
  }
}
</script>
