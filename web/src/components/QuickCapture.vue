<template>
  <div ref="cardRef" class="cl-card rounded-2xl p-4 sm:p-5 transition-all">
    <!-- 顶部栏：魔法灵感模板胶囊 -->
    <div class="flex items-center flex-wrap gap-1.5 mb-3">
      <span class="text-[11px] font-medium cl-text-muted flex items-center space-x-1 mr-1">
        <Wand2 class="w-3.5 h-3.5 cl-accent-text" />
        <span>魔法模板:</span>
      </span>
      <button
        v-for="tpl in MAGIC_TEMPLATES"
        :key="tpl.id"
        type="button"
        @click="applyTemplate(tpl.content)"
        class="px-2.5 py-1 rounded-full text-[11px] font-medium cl-subtle cl-text-secondary border cl-border-soft hover:border-brand-400 hover:cl-accent-text transition-all"
      >
        {{ tpl.icon }} {{ tpl.label }}
      </button>
    </div>

    <!-- 主输入区 -->
    <div class="relative">
      <textarea
        ref="textareaRef"
        v-model="content"
        @focus="uiStore.setQuickCaptureFocused(true)"
        @blur="uiStore.setQuickCaptureFocused(false)"
        @keydown.ctrl.enter.prevent="handleSubmit"
        @keydown.meta.enter.prevent="handleSubmit"
        rows="3"
        class="w-full cl-input text-sm rounded-xl p-3.5 outline-none transition-all resize-y min-h-[88px] leading-relaxed"
        placeholder="随手记下当下的工作进展、生活灵感或待办备忘... (按 Ctrl + Enter 秒发)"
      ></textarea>
    </div>

    <!-- 心情气象 + 时光胶囊控制行 -->
    <div class="mt-3 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2.5">
      <!-- 心情气象选择器 -->
      <div class="flex items-center flex-wrap gap-1.5">
        <span class="text-[11px] cl-text-muted mr-0.5">心情气象:</span>
        <button
          v-for="m in MOOD_OPTIONS"
          :key="m.id"
          type="button"
          @click="toggleMood(m.id)"
          class="px-2.5 py-1 rounded-full text-[11px] font-medium border transition-all"
          :class="
            selectedMood === m.id
              ? `${m.badgeClass} shadow-sm scale-[1.03]`
              : 'cl-subtle cl-text-secondary border-transparent hover:border-brand-300/60 opacity-85 hover:opacity-100'
          "
        >
          {{ m.emoji }} {{ m.label }}
        </button>
      </div>

      <!-- 🌱 封存时光胶囊开关 -->
      <button
        type="button"
        @click="toggleCapsule"
        class="self-start sm:self-auto shrink-0 px-3 py-1 rounded-full text-xs font-medium border transition-all flex items-center space-x-1.5"
        :class="
          isCapsule
            ? 'bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-500/40 shadow-sm'
            : 'cl-subtle cl-text-secondary cl-border-soft hover:border-amber-400/60'
        "
      >
        <span>🌱</span>
        <span>{{ isCapsule ? '已开启时光胶囊' : '封存时光胶囊' }}</span>
      </button>
    </div>

    <!-- 时光胶囊解锁预设抽屉 -->
    <div
      v-if="isCapsule"
      class="mt-3 p-3 rounded-xl bg-amber-500/10 border border-amber-500/25 space-y-2.5"
    >
      <div class="flex items-center justify-between flex-wrap gap-2">
        <span class="text-xs font-medium text-amber-800 dark:text-amber-200 flex items-center space-x-1.5">
          <Hourglass class="w-3.5 h-3.5" />
          <span>选择解锁寄达时间：</span>
        </span>
        <div class="flex items-center flex-wrap gap-1.5">
          <button
            v-for="preset in CAPSULE_PRESETS"
            :key="preset.days"
            type="button"
            @click="selectPreset(preset.days)"
            class="px-2.5 py-1 rounded-lg text-[11px] font-medium transition-all border"
            :class="
              capsulePreset === preset.days
                ? 'bg-amber-600 text-white border-amber-600 shadow-sm'
                : 'cl-card-solid cl-text-secondary cl-border hover:border-amber-400'
            "
          >
            {{ preset.label }}
          </button>
          <button
            type="button"
            @click="capsulePreset = 'custom'"
            class="px-2.5 py-1 rounded-lg text-[11px] font-medium transition-all border"
            :class="
              capsulePreset === 'custom'
                ? 'bg-amber-600 text-white border-amber-600 shadow-sm'
                : 'cl-card-solid cl-text-secondary cl-border hover:border-amber-400'
            "
          >
            自定义日期
          </button>
        </div>
      </div>

      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2 text-[11px]">
        <div v-if="capsulePreset === 'custom'" class="flex items-center space-x-2">
          <input
            v-model="customUnlockInput"
            type="datetime-local"
            :min="minDatetimeLocal"
            class="px-2.5 py-1 rounded-lg cl-input text-xs outline-none"
          />
        </div>
        <div class="text-amber-700 dark:text-amber-300">
          将在 <span class="font-semibold">{{ formattedUnlockPreview }}</span> 解封呈现
        </div>
      </div>
    </div>

    <!-- 提交失败与网络断连转存草稿箱提示 -->
    <div
      v-if="submitError"
      class="mt-3 px-3.5 py-2.5 rounded-xl bg-red-500/10 border border-red-500/30 text-xs text-red-600 dark:text-red-300 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2"
    >
      <div class="flex items-center space-x-2">
        <AlertCircle class="w-4 h-4 shrink-0" />
        <span>{{ submitError }}</span>
      </div>
      <button
        v-if="lastSubmitNetworkError && content.trim()"
        type="button"
        @click="saveCurrentToOutbox"
        class="self-start sm:self-auto shrink-0 px-3 py-1 rounded-lg bg-amber-600 hover:bg-amber-700 text-white text-[11px] font-semibold transition-colors shadow-sm"
      >
        📥 一键转入离线草稿箱
      </button>
    </div>

    <!-- 存入离线草稿箱成功反馈 -->
    <div
      v-if="draftFeedback"
      class="mt-3 px-3.5 py-2 rounded-xl bg-emerald-500/10 border border-emerald-500/30 text-xs text-emerald-700 dark:text-emerald-300"
    >
      {{ draftFeedback }}
    </div>

    <div class="mt-3 pt-2.5 border-t cl-border-soft flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2.5">
      <span class="text-[11px] cl-text-muted">
        <template v-if="hasLocalDraft">
          🛡️ 内容已本地防丢暂存 · 切页或刷新不丢失
        </template>
        <template v-else>
          💡 提交后毫秒级落盘原稿，AI 异步抽取结构化标签与待办
        </template>
      </span>

      <div class="flex items-center justify-end gap-2 shrink-0">
        <button
          type="button"
          @click="saveCurrentToOutbox"
          :disabled="submitting || !content.trim()"
          class="whitespace-nowrap px-3 py-2 rounded-xl text-xs font-medium cl-subtle cl-text-secondary border cl-border-soft hover:border-amber-400 disabled:opacity-40 transition-all"
          title="将当前内容暂存至离线待发草稿箱"
        >
          📥 存入离线草稿箱
        </button>

        <button
          @click="handleSubmit"
          :disabled="submitting || !content.trim()"
          class="whitespace-nowrap px-4 py-2 rounded-xl text-sm font-medium bg-brand-600 hover:bg-brand-700 disabled:opacity-40 disabled:hover:bg-brand-600 text-white flex items-center space-x-1.5 shadow-sm transition-all"
        >
          <Send class="w-3.5 h-3.5" :class="{ 'animate-pulse': submitting }" />
          <span>{{ submitting ? '保存中...' : isCapsule ? '封存寄出' : '快速记下' }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { Send, AlertCircle, Wand2, Hourglass } from 'lucide-vue-next';
import { getApiErrorMessage, isNetworkError } from '../api/client';
import { useAuthStore } from '../stores/auth';
import { useNotesStore } from '../stores/notes';
import { useUiStore } from '../stores/ui';
import { MAGIC_TEMPLATES, MOOD_OPTIONS } from '../utils/moods';
import {
  clearComposerDraft,
  loadComposerDraft,
  saveComposerDraft,
} from '../utils/offlineCache';

const CAPSULE_PRESETS = [
  { days: 3, label: '3 天后' },
  { days: 7, label: '7 天后' },
  { days: 30, label: '30 天后' },
] as const;

const cardRef = ref<HTMLElement | null>(null);
const textareaRef = ref<HTMLTextAreaElement | null>(null);
const content = ref('');
const selectedMood = ref('');
const isCapsule = ref(false);
const capsulePreset = ref<3 | 7 | 30 | 'custom'>(7);
const customUnlockInput = ref('');
const submitting = ref(false);
const submitError = ref('');
const lastSubmitNetworkError = ref(false);
const draftFeedback = ref('');

const authStore = useAuthStore();
const notesStore = useNotesStore();
const uiStore = useUiStore();

let draftSaveTimer: number | undefined;
let feedbackTimer: number | undefined;
let hydratingDraft = false;

const hasLocalDraft = computed(() => {
  return Boolean(content.value.trim() || selectedMood.value || isCapsule.value);
});

function toLocalDatetimeValue(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

const minDatetimeLocal = computed(() => {
  return toLocalDatetimeValue(new Date(Date.now() + 60_000));
});

function toggleMood(id: string) {
  selectedMood.value = selectedMood.value === id ? '' : id;
}

function toggleCapsule() {
  isCapsule.value = !isCapsule.value;
  if (isCapsule.value && !customUnlockInput.value) {
    customUnlockInput.value = toLocalDatetimeValue(new Date(Date.now() + 7 * 86400_000));
  }
}

function selectPreset(days: 3 | 7 | 30) {
  capsulePreset.value = days;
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
  submitError.value = '';
  lastSubmitNetworkError.value = false;
  nextTick(() => {
    hydratingDraft = false;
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
  }, 4000);
}

function handleVisibilityOrPageHide() {
  flushDraftToStorage();
}

onMounted(() => {
  restoreDraftForCurrentAccount();
  window.addEventListener('pagehide', handleVisibilityOrPageHide);
  window.addEventListener('beforeunload', handleVisibilityOrPageHide);
  if (uiStore.consumePendingFocusCapture()) {
    nextTick(() => {
      cardRef.value?.scrollIntoView({ behavior: 'smooth', block: 'center' });
      textareaRef.value?.focus();
    });
  }
});

onBeforeUnmount(() => {
  flushDraftToStorage();
  uiStore.setQuickCaptureFocused(false);
  window.removeEventListener('pagehide', handleVisibilityOrPageHide);
  window.removeEventListener('beforeunload', handleVisibilityOrPageHide);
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

function applyTemplate(tplText: string) {
  if (!content.value.trim()) {
    content.value = tplText;
  } else {
    content.value = `${content.value.trimEnd()}\n\n${tplText}`;
  }
  nextTick(() => {
    textareaRef.value?.focus();
  });
}

watch(
  () => uiStore.captureDraftNonce,
  () => {
    if (uiStore.captureDraft) {
      content.value = content.value.trim()
        ? `${content.value.trimEnd()}\n\n${uiStore.captureDraft}`
        : uiStore.captureDraft;
      nextTick(() => {
        cardRef.value?.scrollIntoView({ behavior: 'smooth', block: 'center' });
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
      cardRef.value?.scrollIntoView({ behavior: 'smooth', block: 'center' });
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
    showDraftNotice('📥 已存入离线草稿箱，恢复联网后可一键同步上云');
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
