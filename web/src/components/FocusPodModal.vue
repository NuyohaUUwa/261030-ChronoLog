<template>
  <Teleport to="body">
    <div
      v-if="uiStore.showFocusPod"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/70 backdrop-blur-md"
      @click.self="closeModal"
    >
      <div
        class="cl-card-solid rounded-3xl w-full max-w-xl overflow-hidden shadow-2xl border cl-border"
        role="dialog"
        aria-modal="true"
        aria-labelledby="focus-pod-modal-title"
      >
        <!-- 顶部头部 -->
        <div class="px-5 py-4 cl-card-header flex items-center justify-between">
          <div class="flex items-center space-x-2">
            <Headphones class="w-4 h-4 cl-accent-text" />
            <h3 id="focus-pod-modal-title" class="text-sm font-semibold cl-text">沉浸式心流专注舱</h3>
          </div>
          <button
            type="button"
            @click="closeModal"
            class="p-1.5 rounded-lg cl-text-muted hover:cl-text cl-subtle transition-colors"
            title="退出专注舱并释放音频资源"
            aria-label="关闭"
          >
            <X class="w-4 h-4" />
          </button>
        </div>

        <div class="p-5 sm:p-6 space-y-5 max-h-[85vh] overflow-y-auto">
          <!-- 关联待办选择器 -->
          <div class="space-y-1.5">
            <label class="block text-xs font-medium cl-text-secondary">本次专注目标（可选关联待办）</label>
            <select
              v-model="selectedTodoKey"
              :disabled="phase === 'completed'"
              class="w-full px-3.5 py-2 rounded-xl cl-input text-xs outline-none transition-all"
            >
              <option value="">🌊 自由心流专注（不绑定特定待办）</option>
              <option v-for="item in availablePendingTodos" :key="item.key" :value="item.key">
                🍅 {{ item.title }}
              </option>
            </select>
          </div>

          <!-- 呼吸光环倒计时核心区 (运行/准备态) -->
          <div v-if="phase !== 'completed'" class="py-2 flex flex-col items-center space-y-4">
            <!-- 时长预设 -->
            <div class="flex items-center space-x-2">
              <button
                v-for="mins in [15, 25, 45]"
                :key="mins"
                type="button"
                @click="selectDuration(mins)"
                :disabled="isRunning"
                class="px-3 py-1 rounded-full text-xs font-medium transition-all border disabled:opacity-50"
                :class="
                  durationMinutes === mins
                    ? 'bg-brand-600 text-white border-brand-600 shadow-sm'
                    : 'cl-subtle cl-text-secondary cl-border-soft hover:border-brand-400'
                "
              >
                {{ mins }} 分钟
              </button>
            </div>

            <!-- 呼吸光环进度环 -->
            <div class="relative w-48 h-48 flex items-center justify-center">
              <div
                class="absolute inset-3 rounded-full bg-brand-500/15 blur-xl transition-all duration-1000"
                :class="isRunning ? 'animate-pulse scale-105 opacity-90' : 'opacity-40'"
              ></div>
              <svg class="w-48 h-48 -rotate-90" viewBox="0 0 180 180">
                <circle
                  cx="90"
                  cy="90"
                  r="78"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="8"
                  class="text-slate-200/70 dark:text-slate-700/60"
                />
                <circle
                  cx="90"
                  cy="90"
                  r="78"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="8"
                  stroke-linecap="round"
                  class="cl-accent-text transition-all duration-500"
                  :stroke-dasharray="ringCircumference"
                  :stroke-dashoffset="ringDashOffset"
                />
              </svg>
              <div class="absolute inset-0 flex flex-col items-center justify-center text-center">
                <div class="text-4xl font-bold tracking-tight cl-text tabular-nums">
                  {{ formattedRemaining }}
                </div>
                <div class="text-[11px] cl-text-muted mt-1">
                  {{ isRunning ? '心流进行中…' : elapsedSeconds > 0 ? '已暂停' : '准备就绪' }}
                </div>
              </div>
            </div>

            <!-- 计时控制按钮 -->
            <div class="flex items-center flex-wrap justify-center gap-2.5">
              <button
                type="button"
                @click="toggleRun"
                class="px-5 py-2 rounded-xl text-xs font-semibold bg-brand-600 hover:bg-brand-700 text-white shadow-md transition-all flex items-center space-x-1.5"
              >
                <Pause v-if="isRunning" class="w-4 h-4" />
                <Play v-else class="w-4 h-4" />
                <span>{{ isRunning ? '暂停专注' : elapsedSeconds > 0 ? '继续专注' : '开始专注' }}</span>
              </button>

              <button
                type="button"
                @click="resetTimer"
                class="px-3.5 py-2 rounded-xl text-xs font-medium cl-subtle cl-text-secondary border cl-border hover:opacity-85 transition-opacity flex items-center space-x-1"
              >
                <RotateCcw class="w-3.5 h-3.5" />
                <span>重置</span>
              </button>

              <button
                type="button"
                @click="finishSession"
                class="px-3.5 py-2 rounded-xl text-xs font-medium cl-accent-soft cl-accent-text border border-brand-500/30 hover:opacity-90 transition-opacity flex items-center space-x-1"
              >
                <CheckCircle2 class="w-3.5 h-3.5" />
                <span>完成本次心流</span>
              </button>
            </div>
          </div>

          <!-- 专注结算视图 -->
          <div v-else class="rounded-2xl p-4 sm:p-5 cl-subtle border cl-border space-y-4">
            <div class="flex items-center justify-between flex-wrap gap-2">
              <div class="flex items-center space-x-2">
                <span class="text-xl">🎉</span>
                <div>
                  <h4 class="text-sm font-semibold cl-text">本次心流已完成！</h4>
                  <p class="text-[11px] cl-text-muted">
                    专注时长：{{ focusedDurationLabel }}
                    <span v-if="selectedTodo"> · 目标：{{ selectedTodo.title }}</span>
                  </p>
                </div>
              </div>
              <button
                type="button"
                @click="restartNewSession"
                class="text-xs cl-accent-text hover:underline font-medium"
              >
                再来一轮
              </button>
            </div>

            <!-- 关联待办一键标记完成 -->
            <div
              v-if="selectedTodo"
              class="p-3 rounded-xl cl-card-solid border cl-border-soft flex items-center justify-between gap-2"
            >
              <div class="text-xs cl-text-secondary truncate">
                待办：<span class="font-semibold cl-text">{{ selectedTodo.title }}</span>
              </div>
              <button
                type="button"
                @click="completeLinkedTodo"
                :disabled="todoCompleted || completingTodo"
                class="shrink-0 px-3 py-1.5 rounded-lg text-xs font-medium transition-all"
                :class="
                  todoCompleted
                    ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border border-emerald-500/30'
                    : 'bg-brand-600 hover:bg-brand-700 text-white shadow-sm'
                "
              >
                {{ todoCompleted ? '✅ 已标记完成' : completingTodo ? '更新中...' : '标记待办完成' }}
              </button>
            </div>

            <!-- 一键记录为 #专注心流 笔记 -->
            <div class="space-y-2">
              <label class="block text-xs font-medium cl-text-secondary">
                记录本次心流收获（自动附带 #专注心流 标签与 ⚡ 专注心情）
              </label>
              <textarea
                v-model="reflectionText"
                rows="3"
                class="w-full px-3.5 py-2.5 rounded-xl cl-input text-xs outline-none resize-y leading-relaxed"
                placeholder="写下刚刚的突破、灵感或收获..."
              ></textarea>
              <div class="flex items-center justify-between gap-2">
                <span v-if="noteError" class="text-[11px] text-red-500">{{ noteError }}</span>
                <span v-else-if="noteSaved" class="text-[11px] text-emerald-600 dark:text-emerald-300 font-medium">
                  ✨ 已保存为 #专注心流 笔记！
                </span>
                <span v-else class="text-[11px] cl-text-muted">将同步触发 AI 结构化润色</span>

                <button
                  type="button"
                  @click="saveReflectionNote"
                  :disabled="savingNote || noteSaved || !reflectionText.trim()"
                  class="px-4 py-1.5 rounded-xl text-xs font-medium bg-brand-600 hover:bg-brand-700 disabled:opacity-45 text-white shadow-sm transition-colors"
                >
                  {{ savingNote ? '保存中...' : noteSaved ? '已保存' : '保存心流笔记' }}
                </button>
              </div>
            </div>
          </div>

          <!-- Web Audio 环境白噪音混音台 -->
          <div class="pt-3 border-t cl-border-soft space-y-3">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-1.5">
                <Volume2 class="w-4 h-4 cl-accent-text" />
                <span class="text-xs font-semibold cl-text">Web Audio 实时环境白噪音</span>
              </div>
              <button
                v-if="activeSoundCount > 0"
                type="button"
                @click="muteAllSounds"
                class="text-[11px] cl-text-muted hover:text-red-500 transition-colors"
              >
                全部静音 ({{ activeSoundCount }})
              </button>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
              <div
                v-for="preset in SOUNDSCAPE_PRESETS"
                :key="preset.id"
                class="rounded-2xl p-3 border transition-all"
                :class="
                  soundState[preset.id].active
                    ? 'cl-accent-soft border-brand-500/40 shadow-sm'
                    : 'cl-subtle cl-border-soft'
                "
              >
                <div class="flex items-center justify-between gap-2">
                  <button
                    type="button"
                    @click="toggleSound(preset.id)"
                    class="flex items-center space-x-2 text-left flex-1 min-w-0"
                  >
                    <span class="text-lg shrink-0">{{ preset.icon }}</span>
                    <div class="min-w-0">
                      <div class="text-xs font-semibold cl-text truncate">{{ preset.label }}</div>
                      <div class="text-[10px] cl-text-muted truncate">{{ preset.desc }}</div>
                    </div>
                  </button>

                  <button
                    type="button"
                    @click="toggleSound(preset.id)"
                    class="px-2.5 py-1 rounded-full text-[10px] font-semibold shrink-0 transition-colors"
                    :class="
                      soundState[preset.id].active
                        ? 'bg-brand-600 text-white'
                        : 'cl-card-solid cl-text-muted border cl-border-soft'
                    "
                  >
                    {{ soundState[preset.id].active ? '播放中' : '开启' }}
                  </button>
                </div>

                <div class="mt-2.5 flex items-center space-x-2">
                  <input
                    type="range"
                    min="5"
                    max="100"
                    :value="soundState[preset.id].volume"
                    @input="onVolumeInput(preset.id, $event)"
                    class="w-full accent-emerald-600 h-1.5 rounded-lg cursor-pointer"
                    :aria-label="`${preset.label} 音量`"
                  />
                  <span class="text-[10px] cl-text-muted w-7 text-right tabular-nums">
                    {{ soundState[preset.id].volume }}%
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import {
  Headphones,
  X,
  Play,
  Pause,
  RotateCcw,
  CheckCircle2,
  Volume2,
} from 'lucide-vue-next';
import { getApiErrorMessage } from '../api/client';
import { useUiStore } from '../stores/ui';
import { useNotesStore } from '../stores/notes';
import {
  AmbientAudioEngine,
  SOUNDSCAPE_PRESETS,
  SoundscapeId,
} from '../utils/ambientAudio';

interface PendingTodoItem {
  key: string;
  noteId: string;
  reminderId: string;
  title: string;
}

const uiStore = useUiStore();
const notesStore = useNotesStore();
const audioEngine = new AmbientAudioEngine();

const durationMinutes = ref(25);
const remainingSeconds = ref(25 * 60);
const elapsedSeconds = ref(0);
const isRunning = ref(false);
const phase = ref<'idle' | 'completed'>('idle');
let timerId: number | undefined;

const selectedTodoKey = ref('');
const todoCompleted = ref(false);
const completingTodo = ref(false);
const reflectionText = ref('');
const savingNote = ref(false);
const noteSaved = ref(false);
const noteError = ref('');

const soundState = reactive<Record<SoundscapeId, { active: boolean; volume: number }>>({
  rain: { active: false, volume: 65 },
  fire: { active: false, volume: 60 },
  ocean: { active: false, volume: 65 },
  cafe: { active: false, volume: 55 },
});
let previousBodyOverflow: string | null = null;

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    closeModal();
  }
}

function lockModalInteractions() {
  if (typeof window !== 'undefined') {
    window.addEventListener('keydown', handleKeydown);
  }
  if (typeof document !== 'undefined' && previousBodyOverflow === null) {
    previousBodyOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
  }
}

function releaseModalInteractions() {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleKeydown);
  }
  if (typeof document !== 'undefined' && previousBodyOverflow !== null) {
    document.body.style.overflow = previousBodyOverflow;
    previousBodyOverflow = null;
  }
}

const ringCircumference = 2 * Math.PI * 78;

const ringDashOffset = computed(() => {
  const total = Math.max(1, durationMinutes.value * 60);
  const progress = remainingSeconds.value / total;
  return ringCircumference * (1 - progress);
});

const formattedRemaining = computed(() => {
  const m = Math.floor(remainingSeconds.value / 60);
  const s = remainingSeconds.value % 60;
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
});

const focusedDurationLabel = computed(() => {
  const secs = Math.max(1, elapsedSeconds.value);
  const mins = Math.floor(secs / 60);
  const remSecs = secs % 60;
  if (mins === 0) return `${remSecs} 秒`;
  if (remSecs === 0) return `${mins} 分钟`;
  return `${mins} 分 ${remSecs} 秒`;
});

const availablePendingTodos = computed<PendingTodoItem[]>(() => {
  const list: PendingTodoItem[] = [];
  const seen = new Set<string>();

  if (uiStore.focusTarget) {
    const key = `${uiStore.focusTarget.noteId}::${uiStore.focusTarget.reminderId}`;
    seen.add(key);
    list.push({
      key,
      noteId: uiStore.focusTarget.noteId,
      reminderId: uiStore.focusTarget.reminderId,
      title: uiStore.focusTarget.title,
    });
  }

  for (const note of notesStore.notes) {
    for (const rem of note.reminders || []) {
      if (rem.status !== 'pending') continue;
      const key = `${note.id}::${rem.id}`;
      if (seen.has(key)) continue;
      seen.add(key);
      list.push({
        key,
        noteId: note.id,
        reminderId: rem.id,
        title: rem.title,
      });
    }
  }
  return list;
});

const selectedTodo = computed(() => {
  return availablePendingTodos.value.find((item) => item.key === selectedTodoKey.value) || null;
});

const activeSoundCount = computed(() => {
  return Object.values(soundState).filter((s) => s.active).length;
});

function clearTimerInterval() {
  if (timerId !== undefined) {
    clearInterval(timerId);
    timerId = undefined;
  }
  isRunning.value = false;
}

function resetSoundState() {
  for (const key of Object.keys(soundState) as SoundscapeId[]) {
    soundState[key].active = false;
  }
}

watch(
  () => uiStore.showFocusPod,
  async (isOpen) => {
    if (isOpen) {
      lockModalInteractions();
      phase.value = 'idle';
      todoCompleted.value = false;
      noteSaved.value = false;
      noteError.value = '';
      durationMinutes.value = 25;
      remainingSeconds.value = 25 * 60;
      elapsedSeconds.value = 0;
      if (uiStore.focusTarget) {
        selectedTodoKey.value = `${uiStore.focusTarget.noteId}::${uiStore.focusTarget.reminderId}`;
      } else {
        selectedTodoKey.value = '';
      }
    } else {
      releaseModalInteractions();
      clearTimerInterval();
      resetSoundState();
      await audioEngine.dispose();
    }
  }
);

onMounted(() => {
  if (uiStore.showFocusPod) {
    lockModalInteractions();
  }
});

onBeforeUnmount(() => {
  releaseModalInteractions();
  clearTimerInterval();
  resetSoundState();
  void audioEngine.dispose();
});

function closeModal() {
  uiStore.closeFocusPod();
}

function selectDuration(mins: number) {
  if (isRunning.value) return;
  durationMinutes.value = mins;
  remainingSeconds.value = mins * 60;
  elapsedSeconds.value = 0;
}

function toggleRun() {
  if (isRunning.value) {
    clearTimerInterval();
    return;
  }
  isRunning.value = true;
  timerId = window.setInterval(() => {
    if (remainingSeconds.value > 0) {
      remainingSeconds.value--;
      elapsedSeconds.value++;
    }
    if (remainingSeconds.value <= 0) {
      finishSession();
    }
  }, 1000);
}

function resetTimer() {
  clearTimerInterval();
  remainingSeconds.value = durationMinutes.value * 60;
  elapsedSeconds.value = 0;
}

function finishSession() {
  clearTimerInterval();
  audioEngine.playCompletionChime();
  phase.value = 'completed';
  const targetNote = selectedTodo.value ? `完成目标「${selectedTodo.value.title}」，` : '';
  reflectionText.value = `【心流专注记录】${targetNote}本次沉浸专注 ${focusedDurationLabel.value}。\n\n收获与下一步：\n#专注心流`;
}

function restartNewSession() {
  phase.value = 'idle';
  todoCompleted.value = false;
  noteSaved.value = false;
  noteError.value = '';
  remainingSeconds.value = durationMinutes.value * 60;
  elapsedSeconds.value = 0;
}

function toggleSound(id: SoundscapeId) {
  const next = !soundState[id].active;
  soundState[id].active = next;
  audioEngine.setChannelActive(id, next, soundState[id].volume);
}

function onVolumeInput(id: SoundscapeId, event: Event) {
  const val = Number((event.target as HTMLInputElement).value);
  soundState[id].volume = val;
  if (soundState[id].active) {
    audioEngine.setChannelVolume(id, val);
  }
}

function muteAllSounds() {
  resetSoundState();
  audioEngine.stopAllChannels();
}

async function completeLinkedTodo() {
  if (!selectedTodo.value || todoCompleted.value || completingTodo.value) return;
  completingTodo.value = true;
  try {
    await notesStore.completeReminder(selectedTodo.value.noteId, selectedTodo.value.reminderId);
    todoCompleted.value = true;
  } catch (err) {
    noteError.value = getApiErrorMessage(err, '标记待办完成失败');
  } finally {
    completingTodo.value = false;
  }
}

async function saveReflectionNote() {
  const raw = reflectionText.value.trim();
  if (!raw || savingNote.value || noteSaved.value) return;
  const finalContent = raw.includes('#专注心流') ? raw : `${raw}\n\n#专注心流`;
  savingNote.value = true;
  noteError.value = '';
  try {
    await notesStore.createNote(finalContent, { mood: 'focus' });
    noteSaved.value = true;
  } catch (err) {
    noteError.value = getApiErrorMessage(err, '保存心流笔记失败');
  } finally {
    savingNote.value = false;
  }
}
</script>
