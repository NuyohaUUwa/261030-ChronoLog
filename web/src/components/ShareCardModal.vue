<template>
  <Teleport to="body">
    <div
      v-if="uiStore.shareCardNote"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-sm"
      @click.self="uiStore.closeShareCard"
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label="生成手账分享卡"
        class="cl-card-solid rounded-3xl w-full max-w-lg overflow-hidden shadow-2xl border cl-border animate-in fade-in zoom-in-95 duration-200"
      >
        <!-- 弹窗头部 -->
        <div class="px-5 py-4 cl-card-header flex items-center justify-between">
          <div class="flex items-center space-x-2">
            <Sparkles class="w-4 h-4 cl-accent-text" />
            <h3 class="text-sm font-semibold cl-text">生成手账分享卡</h3>
          </div>
          <button
            type="button"
            @click="uiStore.closeShareCard"
            aria-label="关闭"
            class="p-1.5 rounded-lg cl-text-muted hover:cl-text cl-subtle transition-colors"
          >
            <X class="w-4 h-4" />
          </button>
        </div>

        <div class="p-5 space-y-4 max-h-[82vh] overflow-y-auto">
          <!-- 卡片样式切换器 -->
          <div class="flex items-center justify-between flex-wrap gap-2">
            <span class="text-xs cl-text-muted">选择手账配色：</span>
            <div class="flex items-center flex-wrap gap-1.5">
              <button
                v-for="st in CARD_STYLES"
                :key="st.id"
                type="button"
                @click="selectedStyle = st.id"
                class="px-2.5 py-1 rounded-full text-xs font-medium border transition-all flex items-center space-x-1"
                :class="
                  selectedStyle === st.id
                    ? 'border-brand-500 ring-2 ring-brand-500/20 cl-text font-semibold'
                    : 'cl-border-soft cl-text-muted hover:cl-text'
                "
              >
                <span class="w-2.5 h-2.5 rounded-full inline-block" :style="{ background: st.swatch }"></span>
                <span>{{ st.label }}</span>
              </button>
            </div>
          </div>

          <!-- 精美手账卡片预览区 -->
          <div
            class="rounded-2xl p-6 transition-all duration-300 shadow-lg border relative overflow-hidden"
            :style="activeStyle.previewContainer"
          >
            <!-- 装饰光斑 -->
            <div
              class="absolute -top-12 -right-12 w-36 h-36 rounded-full blur-2xl opacity-40 pointer-events-none"
              :style="{ background: activeStyle.accent }"
            ></div>

            <div class="relative space-y-4">
              <!-- 日期 + 心情徽标 -->
              <div class="flex items-center justify-between flex-wrap gap-2">
                <div class="text-xs font-semibold tracking-wide" :style="{ color: activeStyle.mutedText }">
                  {{ formattedDate }}
                </div>
                <span
                  v-if="moodMeta"
                  class="px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :style="{
                    backgroundColor: activeStyle.badgeBg,
                    color: activeStyle.badgeText,
                  }"
                >
                  {{ moodMeta.emoji }} {{ moodMeta.label }}
                </span>
              </div>

              <!-- 装饰分割线 -->
              <div class="h-px w-12 rounded-full" :style="{ backgroundColor: activeStyle.accent }"></div>

              <!-- 正文 -->
              <div
                class="text-sm leading-relaxed whitespace-pre-wrap break-words font-normal"
                :style="{ color: activeStyle.bodyText }"
              >
                {{ cardBody }}
              </div>

              <!-- 标签 -->
              <div v-if="noteTags.length > 0" class="flex flex-wrap gap-1.5 pt-1">
                <span
                  v-for="tag in noteTags"
                  :key="tag"
                  class="px-2.5 py-0.5 rounded-full text-[11px] font-medium"
                  :style="{
                    backgroundColor: activeStyle.badgeBg,
                    color: activeStyle.badgeText,
                  }"
                >
                  #{{ tag }}
                </span>
              </div>

              <!-- 底部水印 -->
              <div
                class="pt-4 mt-2 border-t flex items-center justify-between text-[11px]"
                :style="{ borderColor: activeStyle.divider, color: activeStyle.mutedText }"
              >
                <span class="font-semibold tracking-wider">ChronoLog · 时光足迹</span>
                <span>珍藏每一刻思绪</span>
              </div>
            </div>
          </div>

          <!-- 操作反馈提示 -->
          <div
            v-if="shareFeedback"
            role="status"
            aria-live="polite"
            class="px-3 py-2 rounded-xl text-xs border flex items-center justify-between gap-2"
            :class="
              shareFeedback.type === 'success'
                ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-700 dark:text-emerald-300'
                : 'bg-red-500/10 border-red-500/30 text-red-600 dark:text-red-300'
            "
          >
            <span>{{ shareFeedback.message }}</span>
            <button
              type="button"
              @click="shareFeedback = null"
              aria-label="关闭提示"
              class="shrink-0 opacity-70 hover:opacity-100"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          </div>

          <!-- 操作按钮 -->
          <div class="flex items-center justify-end gap-2.5 pt-1">
            <button
              type="button"
              @click="copySummary"
              class="px-4 py-2 rounded-xl text-xs font-medium cl-subtle cl-text border cl-border hover:opacity-85 transition-all flex items-center space-x-1.5"
            >
              <Check v-if="copied" class="w-3.5 h-3.5 text-emerald-500" />
              <Copy v-else class="w-3.5 h-3.5" />
              <span>{{ copied ? '已复制摘要' : '复制文本摘要' }}</span>
            </button>

            <button
              type="button"
              @click="exportPng"
              :disabled="exporting"
              class="px-4 py-2 rounded-xl text-xs font-medium bg-brand-600 hover:bg-brand-700 text-white shadow-sm disabled:opacity-50 transition-all flex items-center space-x-1.5"
            >
              <Download class="w-3.5 h-3.5" />
              <span>{{ exporting ? '正在渲染...' : nativeShareSupported ? '分享 / 保存 PNG' : '导出 PNG 图片' }}</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { Sparkles, X, Copy, Check, Download } from 'lucide-vue-next';
import { useUiStore } from '../stores/ui';
import { useThemeStore } from '../stores/theme';
import { getMoodMeta } from '../utils/moods';
import { copyTextToClipboard } from '../utils/clipboard';
import { hasNativeBridge, shareNativePng } from '../utils/nativeBridge';

type CardStyleId = 'aurora' | 'midnight' | 'parchment' | 'sunset';

interface CardStyleConfig {
  id: CardStyleId;
  label: string;
  swatch: string;
  bgStart: string;
  bgEnd: string;
  cardBg: string;
  border: string;
  bodyText: string;
  mutedText: string;
  accent: string;
  badgeBg: string;
  badgeText: string;
  divider: string;
  previewContainer: Record<string, string>;
}

const CARD_STYLES: CardStyleConfig[] = [
  {
    id: 'aurora',
    label: '晨曦极光',
    swatch: '#10b981',
    bgStart: '#ecfdf5',
    bgEnd: '#e0f2fe',
    cardBg: '#ffffff',
    border: '#a7f3d0',
    bodyText: '#1e293b',
    mutedText: '#64748b',
    accent: '#059669',
    badgeBg: 'rgba(16, 185, 129, 0.14)',
    badgeText: '#047857',
    divider: 'rgba(148, 163, 184, 0.25)',
    previewContainer: {
      background: 'linear-gradient(145deg, #f0fdf8 0%, #e6f4fe 100%)',
      borderColor: 'rgba(16, 185, 129, 0.3)',
    },
  },
  {
    id: 'midnight',
    label: '星夜深邃',
    swatch: '#38bdf8',
    bgStart: '#0b1222',
    bgEnd: '#172554',
    cardBg: '#0f172a',
    border: '#334155',
    bodyText: '#f1f5f9',
    mutedText: '#94a3b8',
    accent: '#34d399',
    badgeBg: 'rgba(52, 211, 153, 0.18)',
    badgeText: '#6ee7b7',
    divider: 'rgba(148, 163, 184, 0.22)',
    previewContainer: {
      background: 'linear-gradient(145deg, #0b1222 0%, #16223d 100%)',
      borderColor: 'rgba(148, 163, 184, 0.28)',
    },
  },
  {
    id: 'parchment',
    label: '暖阳手账',
    swatch: '#c2621c',
    bgStart: '#fbf5e8',
    bgEnd: '#f3e5cb',
    cardBg: '#fffdf7',
    border: '#e5d3b3',
    bodyText: '#3b2b1d',
    mutedText: '#8a725b',
    accent: '#b45309',
    badgeBg: 'rgba(180, 83, 9, 0.12)',
    badgeText: '#92400e',
    divider: 'rgba(180, 145, 100, 0.28)',
    previewContainer: {
      background: 'linear-gradient(145deg, #fcf7ec 0%, #f3e6cc 100%)',
      borderColor: 'rgba(194, 145, 86, 0.38)',
    },
  },
  {
    id: 'sunset',
    label: '晚霞琥珀',
    swatch: '#f43f5e',
    bgStart: '#fff1f2',
    bgEnd: '#fef3c7',
    cardBg: '#ffffff',
    border: '#fecdd3',
    bodyText: '#331d2c',
    mutedText: '#7c5c6b',
    accent: '#e11d48',
    badgeBg: 'rgba(244, 63, 94, 0.12)',
    badgeText: '#be123c',
    divider: 'rgba(225, 29, 72, 0.18)',
    previewContainer: {
      background: 'linear-gradient(145deg, #fff1f2 0%, #fef3c7 100%)',
      borderColor: 'rgba(244, 63, 94, 0.28)',
    },
  },
];

const uiStore = useUiStore();
const themeStore = useThemeStore();

const selectedStyle = ref<CardStyleId>('aurora');
const copied = ref(false);
const exporting = ref(false);
const shareFeedback = ref<{ type: 'success' | 'error'; message: string } | null>(null);
const nativeShareSupported = computed(() => hasNativeBridge());

let isDialogLocked = false;
let previousBodyOverflow = '';

function onKeyDown(event: KeyboardEvent) {
  if (event.key === 'Escape' && uiStore.shareCardNote) {
    event.preventDefault();
    uiStore.closeShareCard();
  }
}

function lockDialogEffects() {
  if (typeof document === 'undefined' || isDialogLocked) return;
  previousBodyOverflow = document.body.style.overflow;
  document.body.style.overflow = 'hidden';
  window.addEventListener('keydown', onKeyDown);
  isDialogLocked = true;
}

function unlockDialogEffects() {
  if (typeof document === 'undefined' || !isDialogLocked) return;
  document.body.style.overflow = previousBodyOverflow;
  window.removeEventListener('keydown', onKeyDown);
  isDialogLocked = false;
}

watch(
  () => uiStore.shareCardNote,
  (note) => {
    if (note) {
      copied.value = false;
      shareFeedback.value = null;
      selectedStyle.value = themeStore.theme;
      lockDialogEffects();
    } else {
      unlockDialogEffects();
    }
  },
  { immediate: true }
);

watch(selectedStyle, () => {
  shareFeedback.value = null;
});

onBeforeUnmount(() => {
  unlockDialogEffects();
});

const activeStyle = computed(() => {
  return CARD_STYLES.find((s) => s.id === selectedStyle.value) || CARD_STYLES[0];
});

const moodMeta = computed(() => getMoodMeta(uiStore.shareCardNote?.mood));

const cardBody = computed(() => {
  const note = uiStore.shareCardNote;
  if (!note) return '';
  return (note.polished_content || note.raw_content || '').trim();
});

const noteTags = computed(() => uiStore.shareCardNote?.tags || []);

const formattedDate = computed(() => {
  const note = uiStore.shareCardNote;
  if (!note) return '';
  try {
    const d = new Date(note.created_at);
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${d.getFullYear()}年${pad(d.getMonth() + 1)}月${pad(d.getDate())}日 ${pad(d.getHours())}:${pad(d.getMinutes())}`;
  } catch {
    return note.created_at;
  }
});

async function copySummary() {
  if (!uiStore.shareCardNote) return;
  const moodLine = moodMeta.value ? `${moodMeta.value.emoji} ${moodMeta.value.label} · ` : '';
  const tagsLine = noteTags.value.length > 0 ? `\n\n${noteTags.value.map((t) => `#${t}`).join(' ')}` : '';
  const text = `📅 ${moodLine}${formattedDate.value}\n\n${cardBody.value}${tagsLine}\n\n—— ChronoLog 时光足迹`;
  const ok = await copyTextToClipboard(text);
  if (ok) {
    copied.value = true;
    setTimeout(() => {
      copied.value = false;
    }, 2200);
  }
}

function wrapCanvasText(ctx: CanvasRenderingContext2D, text: string, maxWidth: number): string[] {
  const lines: string[] = [];
  const paragraphs = text.split(/\r?\n/);
  for (const para of paragraphs) {
    if (!para) {
      lines.push('');
      continue;
    }
    let current = '';
    for (const ch of para) {
      const test = current + ch;
      if (ctx.measureText(test).width > maxWidth && current.length > 0) {
        lines.push(current);
        current = ch;
      } else {
        current = test;
      }
    }
    if (current) {
      lines.push(current);
    }
  }
  return lines;
}

function drawRoundedRect(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number
) {
  ctx.beginPath();
  ctx.moveTo(x + r, y);
  ctx.arcTo(x + w, y, x + w, y + h, r);
  ctx.arcTo(x + w, y + h, x, y + h, r);
  ctx.arcTo(x, y + h, x, y, r);
  ctx.arcTo(x, y, x + w, y, r);
  ctx.closePath();
}

async function exportPng() {
  const note = uiStore.shareCardNote;
  if (!note || exporting.value) return;
  exporting.value = true;
  shareFeedback.value = null;

  try {
    const style = activeStyle.value;
    const width = 800;
    const outerPad = 48;
    const innerPad = 44;
    const contentWidth = width - outerPad * 2 - innerPad * 2;
    const fontFamily = '"PingFang SC", "Microsoft YaHei", "Segoe UI", sans-serif';

    const measureCanvas = document.createElement('canvas');
    const mCtx = measureCanvas.getContext('2d');
    if (!mCtx) {
      shareFeedback.value = { type: 'error', message: '无法初始化绘图环境，请重试' };
      return;
    }

    mCtx.font = `24px ${fontFamily}`;
    const wrappedLines = wrapCanvasText(mCtx, cardBody.value, contentWidth);
    const lineHeight = 40;
    const maxLines = 28;
    const displayLines = wrappedLines.slice(0, maxLines);
    if (wrappedLines.length > maxLines) {
      displayLines[maxLines - 1] = `${displayLines[maxLines - 1].slice(0, -1)}…`;
    }

    const headerHeight = 64;
    const bodyHeight = Math.max(100, displayLines.length * lineHeight);
    const tagsHeight = noteTags.value.length > 0 ? 52 : 12;
    const footerHeight = 64;
    const cardHeight = innerPad * 2 + headerHeight + bodyHeight + tagsHeight + footerHeight;
    const totalHeight = cardHeight + outerPad * 2;

    const scale = 2;
    const canvas = document.createElement('canvas');
    canvas.width = width * scale;
    canvas.height = totalHeight * scale;
    const ctx = canvas.getContext('2d');
    if (!ctx) {
      shareFeedback.value = { type: 'error', message: '无法创建画布上下文，请重试' };
      return;
    }

    ctx.scale(scale, scale);

    // 外层渐变背景
    const bgGrad = ctx.createLinearGradient(0, 0, width, totalHeight);
    bgGrad.addColorStop(0, style.bgStart);
    bgGrad.addColorStop(1, style.bgEnd);
    ctx.fillStyle = bgGrad;
    ctx.fillRect(0, 0, width, totalHeight);

    // 卡片本体
    drawRoundedRect(ctx, outerPad, outerPad, width - outerPad * 2, cardHeight, 28);
    ctx.fillStyle = style.cardBg;
    ctx.fill();
    ctx.lineWidth = 2;
    ctx.strokeStyle = style.border;
    ctx.stroke();

    const startX = outerPad + innerPad;
    let cursorY = outerPad + innerPad;

    // 日期
    ctx.font = `600 20px ${fontFamily}`;
    ctx.fillStyle = style.mutedText;
    ctx.fillText(formattedDate.value, startX, cursorY + 22);

    // 心情徽标
    if (moodMeta.value) {
      const moodLabel = `${moodMeta.value.emoji} ${moodMeta.value.label}`;
      ctx.font = `600 18px ${fontFamily}`;
      const badgeW = ctx.measureText(moodLabel).width + 28;
      const badgeX = width - outerPad - innerPad - badgeW;
      drawRoundedRect(ctx, badgeX, cursorY - 2, badgeW, 34, 17);
      ctx.fillStyle = style.badgeBg;
      ctx.fill();
      ctx.fillStyle = style.badgeText;
      ctx.fillText(moodLabel, badgeX + 14, cursorY + 21);
    }

    cursorY += 44;

    // 强调短线
    ctx.fillStyle = style.accent;
    drawRoundedRect(ctx, startX, cursorY, 64, 4, 2);
    ctx.fill();
    cursorY += 36;

    // 正文行
    ctx.font = `400 24px ${fontFamily}`;
    ctx.fillStyle = style.bodyText;
    for (const line of displayLines) {
      if (line) {
        ctx.fillText(line, startX, cursorY + 24);
      }
      cursorY += lineHeight;
    }

    // 标签
    if (noteTags.value.length > 0) {
      cursorY += 12;
      ctx.font = `500 17px ${fontFamily}`;
      let tagX = startX;
      for (const tag of noteTags.value) {
        const label = `#${tag}`;
        const pillW = ctx.measureText(label).width + 24;
        if (tagX + pillW > width - outerPad - innerPad) break;
        drawRoundedRect(ctx, tagX, cursorY, pillW, 30, 15);
        ctx.fillStyle = style.badgeBg;
        ctx.fill();
        ctx.fillStyle = style.badgeText;
        ctx.fillText(label, tagX + 12, cursorY + 20);
        tagX += pillW + 10;
      }
      cursorY += 44;
    } else {
      cursorY += 16;
    }

    // 底部分割线与水印
    const footerY = outerPad + cardHeight - innerPad - 12;
    ctx.strokeStyle = style.divider;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(startX, footerY - 28);
    ctx.lineTo(width - outerPad - innerPad, footerY - 28);
    ctx.stroke();

    ctx.font = `600 18px ${fontFamily}`;
    ctx.fillStyle = style.accent;
    ctx.fillText('ChronoLog · 时光足迹', startX, footerY);

    ctx.font = `400 16px ${fontFamily}`;
    ctx.fillStyle = style.mutedText;
    const rightText = '个人智能知识库';
    const rW = ctx.measureText(rightText).width;
    ctx.fillText(rightText, width - outerPad - innerPad - rW, footerY);

    const dataUrl = canvas.toDataURL('image/png');
    const fileName = `chronolog-${note.id}.png`;

    if (hasNativeBridge()) {
      const result = shareNativePng(dataUrl, fileName);
      if (result.supported && result.shared) {
        shareFeedback.value = {
          type: 'success',
          message: '已调起系统分享/保存面板',
        };
      } else if (!result.supported) {
        shareFeedback.value = {
          type: 'error',
          message: '当前原生客户端暂不支持分享图片，请更新安装包',
        };
      } else {
        shareFeedback.value = {
          type: 'error',
          message: '调起系统分享失败，请重试',
        };
      }
      return;
    }

    const a = document.createElement('a');
    a.href = dataUrl;
    a.download = fileName;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    shareFeedback.value = {
      type: 'success',
      message: '已生成并开始下载 PNG 图片',
    };
  } catch (err) {
    console.warn('导出分享卡片 PNG 失败:', err);
    shareFeedback.value = {
      type: 'error',
      message: '导出 PNG 图片失败，请重试',
    };
  } finally {
    exporting.value = false;
  }
}
</script>
