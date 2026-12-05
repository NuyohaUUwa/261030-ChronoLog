<template>
  <div
    ref="rootRef"
    data-quick-capture
    class="cl-card rounded-outer p-3 sm:p-3.5 relative transition-all focus-within:border-[color:var(--cl-accent)] focus-within:shadow-[0_0_0_3px_var(--cl-accent-ring)]"
  >
    <textarea
      ref="textareaRef"
      v-model="content"
      @focus="uiStore.setQuickCaptureFocused(true)"
      @blur="uiStore.setQuickCaptureFocused(false)"
      @input="autoResizeTextarea"
      @keydown.ctrl.enter.prevent="handleSubmit"
      @keydown.meta.enter.prevent="handleSubmit"
      rows="2"
      aria-label="快速记事输入框"
      class="w-full bg-transparent text-[14.5px] cl-text placeholder:text-[var(--cl-text-placeholder)] placeholder:opacity-100 outline-none resize-none min-h-[58px] max-h-[168px] leading-[1.65]"
      placeholder="随手记下此刻的想法、摘录或待办提醒..."
    ></textarea>

    <!-- 提交错误提示 -->
    <div
      v-if="submitError"
      role="alert"
      class="cl-alert-danger mt-2 px-3 py-2 rounded-control border text-xs flex items-center justify-between gap-2 flex-wrap"
    >
      <div class="flex items-center gap-1.5 min-w-0">
        <AlertCircle class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
        <span class="break-words">{{ submitError }}</span>
      </div>
      <button
        v-if="lastSubmitNetworkError && content.trim()"
        type="button"
        @click="saveCurrentToOutbox"
        class="cl-btn-secondary cl-touch-target md:min-h-0 shrink-0 px-2.5 py-1 rounded-control text-xs font-medium"
      >
        存入离线草稿箱
      </button>
    </div>

    <!-- 草稿箱操作反馈 -->
    <div
      v-if="draftFeedback"
      role="status"
      class="cl-alert-success mt-2 px-3 py-1.5 rounded-control border text-xs"
    >
      {{ draftFeedback }}
    </div>

    <!-- 底部紧凑工具栏 -->
    <div class="mt-2.5 pt-2.5 border-t cl-border-soft flex items-center justify-between gap-2 relative flex-wrap">
      <div class="flex items-center gap-1 flex-wrap">
        <!-- 心情触发器 + 弹出条 -->
        <div class="relative">
          <button
            type="button"
            @mousedown.prevent
            @click="togglePopover('mood')"
            :aria-expanded="activePopover === 'mood'"
            :aria-label="selectedMoodMeta ? `当前心情：${selectedMoodMeta.label}` : '添加心情'"
            :title="selectedMoodMeta ? `当前心情：${selectedMoodMeta.label}` : '添加心情'"
            class="cl-touch-target min-h-[44px] md:min-h-0 md:h-8 px-2.5 md:px-2 rounded-control text-xs inline-flex items-center gap-1.5 transition-colors"
            :class="
              selectedMoodMeta
                ? selectedMoodMeta.badgeClass
                : activePopover === 'mood'
                  ? 'cl-subtle cl-text'
                  : 'cl-text-muted hover:cl-text hover:cl-subtle'
            "
          >
            <component
              :is="selectedMoodMeta ? moodIconFor(selectedMoodMeta.iconName) : Smile"
              class="w-3.5 h-3.5 shrink-0"
              aria-hidden="true"
            />
            <span class="text-xs font-medium">{{ selectedMoodMeta ? selectedMoodMeta.label : '心情' }}</span>
          </button>

          <div
            v-if="activePopover === 'mood'"
            class="absolute left-0 top-full mt-1.5 z-30 cl-popover rounded-inner p-1.5 flex items-center flex-wrap gap-1 max-w-[calc(100vw-2rem)]"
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
              class="cl-touch-target md:min-h-0 px-2.5 py-1.5 md:py-1 rounded-control text-xs inline-flex items-center gap-1.5 transition-colors whitespace-nowrap"
              :class="
                selectedMood === m.id
                  ? m.badgeClass + ' font-medium'
                  : 'cl-text-secondary hover:cl-subtle hover:cl-text'
              "
            >
              <component :is="moodIconFor(m.iconName)" class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
              <span>{{ m.label }}</span>
            </button>
            <button
              v-if="selectedMood"
              type="button"
              @mousedown.prevent
              @click="selectMood('')"
              class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control cl-text-muted hover:cl-text inline-flex items-center justify-center"
              title="清除心情"
              aria-label="清除心情"
            >
              <X class="w-3.5 h-3.5" aria-hidden="true" />
            </button>
          </div>
        </div>

        <!-- 时光胶囊触发器 + 弹出设置 -->
        <div class="relative">
          <div class="inline-flex items-center gap-0.5">
            <button
              type="button"
              @mousedown.prevent
              @click="togglePopover('capsule')"
              :aria-expanded="activePopover === 'capsule'"
              :aria-label="isCapsule ? `时光胶囊已设定：${shortUnlockLabel}` : '设定时光胶囊'"
              :title="isCapsule ? `时光胶囊：${formattedUnlockPreview} 解封` : '时光胶囊'"
              class="cl-touch-target min-h-[44px] md:min-h-0 md:h-8 px-2.5 md:px-2 rounded-control text-xs inline-flex items-center gap-1.5 transition-colors"
              :class="
                isCapsule
                  ? 'cl-alert-warning border'
                  : activePopover === 'capsule'
                    ? 'cl-subtle cl-text'
                    : 'cl-text-muted hover:cl-text hover:cl-subtle'
              "
            >
              <Hourglass class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
              <span class="text-xs font-medium cl-tabular">
                {{ isCapsule ? `${shortUnlockLabel} 解封` : '胶囊' }}
              </span>
            </button>

            <button
              v-if="isCapsule"
              type="button"
              @mousedown.prevent
              @click="clearCapsule"
              class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control cl-text-muted hover:cl-text inline-flex items-center justify-center"
              title="取消时光胶囊"
              aria-label="取消时光胶囊"
            >
              <X class="w-3 h-3" aria-hidden="true" />
            </button>
          </div>

          <div
            v-if="activePopover === 'capsule'"
            class="absolute left-0 top-full mt-1.5 z-30 w-[min(18rem,calc(100vw-2rem))] cl-popover rounded-inner p-3 space-y-2.5"
            role="dialog"
            aria-label="时光胶囊解锁设置"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-semibold cl-text">时光胶囊解锁时间</span>
              <button
                v-if="isCapsule"
                type="button"
                @mousedown.prevent
                @click="clearCapsule"
                class="cl-btn-ghost cl-touch-target md:min-h-0 px-2 py-0.5 rounded-control text-xs cl-text-muted hover:cl-text"
              >
                关闭
              </button>
            </div>

            <div class="grid grid-cols-4 gap-1.5">
              <button
                v-for="preset in CAPSULE_PRESETS"
                :key="preset.days"
                type="button"
                @mousedown.prevent
                @click="choosePreset(preset.days)"
                class="cl-touch-target md:min-h-0 py-1.5 rounded-control text-xs font-medium transition-colors"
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
                class="cl-touch-target md:min-h-0 py-1.5 rounded-control text-xs font-medium transition-colors"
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
                class="w-full min-h-[44px] md:min-h-0 md:h-9 px-2.5 rounded-control cl-input text-xs outline-none font-mono"
              />
            </div>

            <div
              v-if="isCapsule"
              class="cl-alert-warning px-2.5 py-1.5 rounded-control border text-xs cl-tabular"
            >
              将于 {{ formattedUnlockPreview }} 自动解封
            </div>
          </div>
        </div>

        <span
          v-if="!isOnline || notesStore.offlineMode"
          class="cl-alert-warning text-[11px] px-2 py-0.5 rounded-pill border font-medium"
        >
          离线
        </span>
        <span v-else-if="hasLocalDraft" class="text-[11px] cl-text-muted ml-1">
          草稿已暂存
        </span>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <span class="hidden sm:inline text-[11px] cl-text-muted select-none">
          Ctrl+Enter
        </span>

        <button
          v-if="showOutboxButton"
          type="button"
          @click="saveCurrentToOutbox"
          :disabled="submitting"
          class="cl-btn-secondary cl-touch-target min-h-[44px] md:min-h-0 md:h-8 px-3 rounded-control text-xs font-medium inline-flex items-center gap-1"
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
          class="cl-btn-primary cl-touch-target min-h-[44px] md:min-h-0 md:h-8 px-3.5 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
        >
          <Loader2 v-if="submitting" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
          <Send v-else class="w-3.5 h-3.5" aria-hidden="true" />
          <span>{{ submitting ? '发送中...' : isCapsule ? '封存胶囊' : '记录' }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import {
  AlertCircle,
  CircleDot,
  CloudRain,
  Hourglass,
  Inbox,
  Loader2,
  Moon,
  Send,
  Smile,
  Sparkles,
  Sun,
  X,
  Zap,
} from 'lucide-vue-next';
import { getApiErrorMessage, isNetworkError } from '../api/client';
import { useAuthStore } from '../stores/auth';
import { useNotesStore } from '../stores/notes';
import { useUiStore } from '../stores/ui';
import { getMoodMeta, MOOD_OPTIONS, MoodIconName } from '../utils/moods';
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
    autoFocus: false,
  }
);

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
  el.style.height = `${Math.min(el.scrollHeight, 240)}px`;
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
  if (pendingFocus || props.autoFocus) {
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
      const prefersReduced =
        typeof window !== 'undefined' &&
        typeof window.matchMedia === 'function' &&
        window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      rootRef.value?.scrollIntoView({
        behavior: prefersReduced ? 'auto' : 'smooth',
        block: 'center',
      });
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
