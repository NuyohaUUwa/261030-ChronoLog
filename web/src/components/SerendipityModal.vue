<template>
  <Teleport to="body">
    <div
      v-if="uiStore.showSerendipity"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/65 backdrop-blur-sm"
      @click.self="uiStore.closeSerendipity"
    >
      <div
        class="cl-card-solid rounded-3xl w-full max-w-lg overflow-hidden shadow-2xl border cl-border"
        role="dialog"
        aria-modal="true"
        aria-labelledby="serendipity-modal-title"
      >
        <!-- 顶部标题 -->
        <div class="px-5 py-4 cl-card-header flex items-center justify-between">
          <div class="flex items-center space-x-2">
            <span class="text-lg">🎲</span>
            <h3 id="serendipity-modal-title" class="text-sm font-semibold cl-text">时光记忆盲盒</h3>
          </div>
          <button
            type="button"
            @click="uiStore.closeSerendipity"
            class="p-1.5 rounded-lg cl-text-muted hover:cl-text cl-subtle transition-colors"
            aria-label="关闭"
          >
            <X class="w-4 h-4" />
          </button>
        </div>

        <div class="p-6 max-h-[82vh] overflow-y-auto">
          <!-- 开盒动画态 -->
          <div v-if="opening" class="py-12 text-center space-y-4">
            <div class="w-16 h-16 mx-auto rounded-2xl bg-gradient-to-tr from-brand-500 to-teal-400 flex items-center justify-center text-3xl text-white shadow-lg animate-pulse">
              🎁
            </div>
            <div class="space-y-1">
              <div class="text-sm font-semibold cl-text">正在时光长河中打捞记忆...</div>
              <div class="text-xs cl-text-muted">随机抽取一枚已解锁的历史足迹</div>
            </div>
          </div>

          <!-- 错误提示 -->
          <div v-else-if="errorMsg" class="py-8 text-center space-y-3">
            <AlertCircle class="w-8 h-8 text-red-500 mx-auto" />
            <div class="text-sm text-red-600 dark:text-red-300">{{ errorMsg }}</div>
            <button
              @click="drawBlindBox"
              class="px-4 py-2 rounded-xl text-xs font-medium bg-brand-600 hover:bg-brand-700 text-white transition-colors"
            >
              重新抽取
            </button>
          </div>

          <!-- 无可用笔记空态 -->
          <div v-else-if="!result || !result.note" class="py-10 text-center space-y-3">
            <div class="w-14 h-14 mx-auto rounded-2xl cl-subtle flex items-center justify-center text-2xl">
              🌱
            </div>
            <h4 class="text-sm font-semibold cl-text">盲盒里暂时还没有记忆卡片</h4>
            <p class="text-xs cl-text-muted">
              先去记录几条随笔，或者等待封存的时光胶囊解锁后再来开启吧！
            </p>
          </div>

          <!-- 抽取结果展示 -->
          <div v-else class="space-y-4">
            <!-- 引导语与天数标识 -->
            <div class="rounded-2xl p-4 bg-gradient-to-br from-brand-500/15 via-teal-500/10 to-sky-500/15 border border-brand-500/25 space-y-2">
              <div class="flex items-center justify-between flex-wrap gap-2">
                <span class="px-2.5 py-0.5 rounded-full text-xs font-semibold bg-brand-600 text-white shadow-sm">
                  {{ daysAgoBadge }}
                </span>
                <span v-if="moodMeta" class="px-2 py-0.5 rounded-full text-[11px] font-medium border" :class="moodMeta.badgeClass">
                  {{ moodMeta.emoji }} {{ moodMeta.label }}
                </span>
              </div>
              <p class="text-xs font-medium cl-text leading-relaxed">
                ✨ {{ result.prompt_hint }}
              </p>
            </div>

            <!-- 抽中的笔记卡片 -->
            <div class="cl-subtle rounded-2xl p-4 border cl-border-soft space-y-3">
              <div class="flex items-center justify-between text-[11px] cl-text-muted">
                <span>记录时间：{{ formatDateTime(result.note.created_at) }}</span>
                <span v-if="result.note.unlock_at" class="text-amber-600 dark:text-amber-300 font-medium">
                  🔓 时光胶囊
                </span>
              </div>

              <div
                v-if="result.note.polished_content"
                class="prose prose-sm max-w-none cl-prose leading-relaxed break-words max-h-60 overflow-y-auto pr-1"
                v-html="renderedNoteBody"
              ></div>
              <div
                v-else
                class="text-sm cl-text-secondary whitespace-pre-line leading-relaxed max-h-60 overflow-y-auto pr-1"
              >
                {{ result.note.raw_content }}
              </div>

              <div v-if="result.note.tags && result.note.tags.length > 0" class="flex flex-wrap gap-1.5 pt-1">
                <span
                  v-for="tag in result.note.tags"
                  :key="tag"
                  class="px-2 py-0.5 rounded-full text-[11px] cl-card-solid cl-text-secondary border cl-border-soft"
                >
                  #{{ tag }}
                </span>
              </div>
            </div>

            <!-- 操作按钮组 -->
            <div class="flex items-center justify-between flex-wrap gap-2 pt-1">
              <button
                type="button"
                @click="drawBlindBox"
                class="px-3.5 py-2 rounded-xl text-xs font-medium cl-subtle cl-text-secondary border cl-border hover:opacity-85 transition-opacity flex items-center space-x-1.5"
              >
                <Dices class="w-3.5 h-3.5" />
                <span>再抽一次</span>
              </button>

              <div class="flex items-center flex-wrap gap-2">
                <button
                  type="button"
                  @click="locateNote"
                  class="px-3.5 py-2 rounded-xl text-xs font-medium cl-accent-soft cl-accent-text border border-brand-500/30 hover:opacity-90 transition-opacity flex items-center space-x-1.5"
                >
                  <MapPin class="w-3.5 h-3.5" />
                  <span>定位到笔记</span>
                </button>

                <button
                  type="button"
                  @click="quoteAndContinue"
                  class="px-4 py-2 rounded-xl text-xs font-medium bg-brand-600 hover:bg-brand-700 text-white shadow-sm transition-colors flex items-center space-x-1.5"
                >
                  <PenLine class="w-3.5 h-3.5" />
                  <span>引用并续写感悟</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { marked } from 'marked';
import DOMPurify from 'dompurify';
import { X, AlertCircle, Dices, MapPin, PenLine } from 'lucide-vue-next';
import api, { getApiErrorMessage, SerendipityResponse } from '../api/client';
import { useUiStore } from '../stores/ui';
import { useNotesStore } from '../stores/notes';
import { getMoodMeta } from '../utils/moods';

const router = useRouter();
const route = useRoute();
const uiStore = useUiStore();
const notesStore = useNotesStore();

const opening = ref(false);
const errorMsg = ref('');
const result = ref<SerendipityResponse | null>(null);
let previousBodyOverflow: string | null = null;

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    uiStore.closeSerendipity();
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

watch(
  () => uiStore.showSerendipity,
  (isOpen) => {
    if (isOpen) {
      lockModalInteractions();
      drawBlindBox();
    } else {
      releaseModalInteractions();
    }
  }
);

onMounted(() => {
  if (uiStore.showSerendipity) {
    lockModalInteractions();
    drawBlindBox();
  }
});

onBeforeUnmount(() => {
  releaseModalInteractions();
});

async function drawBlindBox() {
  opening.value = true;
  errorMsg.value = '';
  const minDelay = new Promise((resolve) => setTimeout(resolve, 420));
  try {
    const [res] = await Promise.all([api.getSerendipity(), minDelay]);
    result.value = res.data;
  } catch (err) {
    await minDelay;
    errorMsg.value = getApiErrorMessage(err, '抽取记忆盲盒失败，请稍后重试');
  } finally {
    opening.value = false;
  }
}

const daysAgoBadge = computed(() => {
  const days = result.value?.days_ago ?? 0;
  if (days === 0) return '今天';
  if (days === 1) return '昨天';
  return `${days} 天前`;
});

const moodMeta = computed(() => getMoodMeta(result.value?.note?.mood));

const renderedNoteBody = computed(() => {
  const content = result.value?.note?.polished_content;
  if (!content) return '';
  const rawHtml = marked.parse(content, { breaks: true, gfm: true }) as string;
  const safeDOM = DOMPurify.sanitize(rawHtml, {
    RETURN_DOM: true,
    ALLOWED_TAGS: [
      'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'p', 'b', 'i', 'strong', 'em', 'strike', 's', 'code', 'pre',
      'ul', 'ol', 'li', 'blockquote', 'hr', 'br', 'a', 'span', 'input'
    ],
    ALLOWED_ATTR: ['href', 'title', 'rel', 'class', 'type', 'checked', 'disabled'],
  }) as HTMLElement;
  safeDOM.querySelectorAll('input').forEach((input) => {
    input.type = 'checkbox';
    input.disabled = true;
  });
  return safeDOM.innerHTML;
});

function formatDateTime(isoStr: string): string {
  try {
    const d = new Date(isoStr);
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
  } catch {
    return isoStr;
  }
}

async function locateNote() {
  const note = result.value?.note;
  if (!note) return;
  uiStore.closeSerendipity();

  const exists = notesStore.notes.some((n) => n.id === note.id);
  if (!exists) {
    notesStore.notes.unshift(note);
  }
  uiStore.triggerHighlightNote(note.id);
  if (route.path !== '/') {
    await router.push('/');
  }
}

async function quoteAndContinue() {
  const note = result.value?.note;
  if (!note) return;
  const rawText = (note.polished_content || note.raw_content || '').replace(/\s+/g, ' ').trim();
  const excerpt = rawText.length > 90 ? `${rawText.slice(0, 90)}…` : rawText;
  const dateLabel = formatDateTime(note.created_at).slice(0, 10);
  const draft = `> 回顾 ${dateLabel} 的记忆：${excerpt}\n\n新的思考与进展：`;

  uiStore.closeSerendipity();
  if (route.path !== '/') {
    await router.push('/');
  }
  uiStore.insertCaptureDraft(draft);
}
</script>
