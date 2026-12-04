<template>
  <div class="max-w-7xl mx-auto px-4 py-6 space-y-6">
    <!-- 顶部：时光问候与探索工作栏 -->
    <section class="cl-card rounded-3xl p-4 sm:p-5 relative overflow-hidden">
      <div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
        <div class="space-y-1.5">
          <div class="flex items-center flex-wrap gap-2">
            <h2 class="text-base sm:text-lg font-bold cl-text">{{ greetingInfo.title }}</h2>
            <span
              class="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-500/30"
              title="当前连续打卡天数"
            >
              <span>🔥</span>
              <span>{{ streakDays }} 天</span>
            </span>
          </div>
          <p class="text-xs cl-text-muted">
            {{ todayDateLabel }} · {{ greetingInfo.subtitle }}
          </p>
        </div>

        <div class="flex items-center flex-wrap gap-2">
          <!-- 三大趣味探索按钮 -->
          <button
            type="button"
            @click="uiStore.openSerendipity()"
            class="px-3.5 py-2 rounded-2xl text-xs font-semibold bg-gradient-to-r from-amber-500/15 to-orange-500/15 hover:from-amber-500/25 hover:to-orange-500/25 text-amber-800 dark:text-amber-200 border border-amber-500/30 transition-all flex items-center space-x-1.5 shadow-sm"
          >
            <span>🎲</span>
            <span>记忆盲盒</span>
          </button>

          <button
            type="button"
            @click="uiStore.openFocusPod()"
            class="hidden md:inline-flex px-3.5 py-2 rounded-2xl text-xs font-semibold bg-gradient-to-r from-emerald-500/15 to-teal-500/15 hover:from-emerald-500/25 hover:to-teal-500/25 text-emerald-800 dark:text-emerald-200 border border-emerald-500/30 transition-all items-center space-x-1.5 shadow-sm"
          >
            <span>🎧</span>
            <span>心流专注舱</span>
          </button>

          <button
            type="button"
            @click="uiStore.openInsights()"
            class="hidden md:inline-flex px-3.5 py-2 rounded-2xl text-xs font-semibold bg-gradient-to-r from-violet-500/15 to-sky-500/15 hover:from-violet-500/25 hover:to-sky-500/25 text-violet-800 dark:text-violet-200 border border-violet-500/30 transition-all items-center space-x-1.5 shadow-sm"
          >
            <span>✨</span>
            <span>能量勋章馆</span>
          </button>

          <!-- 当前主题切换快捷胶囊 -->
          <div class="hidden md:flex items-center rounded-2xl cl-subtle p-1 border cl-border-soft">
            <button
              v-for="opt in THEME_OPTIONS"
              :key="opt.id"
              type="button"
              @click="themeStore.setTheme(opt.id)"
              :title="`${opt.label}：${opt.desc}`"
              class="px-2 py-1 rounded-xl text-[11px] font-medium transition-all flex items-center space-x-1"
              :class="
                themeStore.theme === opt.id
                  ? 'bg-brand-600 text-white shadow-sm'
                  : 'cl-text-muted hover:cl-text'
              "
            >
              <span>{{ opt.icon }}</span>
              <span class="hidden sm:inline">{{ opt.shortLabel }}</span>
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- 旧版本地未分域数据迁移确认卡片 -->
    <section
      v-if="legacyMigrationInfo?.hasAny"
      class="cl-card rounded-2xl p-4 sm:p-5 border-sky-500/40 bg-sky-500/10 space-y-3"
    >
      <div class="space-y-1">
        <h3 class="text-sm font-bold cl-text">
          检测到旧版本地离线数据/待发草稿（{{ legacyMigrationInfo.outboxCount }} 条草稿）
        </h3>
        <p class="text-xs cl-text-secondary leading-relaxed">
          是否确认归属当前服务端
          <span class="font-mono font-semibold cl-text break-all">{{ currentServerUrl || '当前实例' }}</span>
          并迁移？<span v-if="legacyMigrationInfo.hasCache || legacyMigrationInfo.hasComposerDraft">（同时包含{{ legacyMigrationInfo.hasCache ? '离线列表缓存' : '' }}{{ legacyMigrationInfo.hasCache && legacyMigrationInfo.hasComposerDraft ? '与' : '' }}{{ legacyMigrationInfo.hasComposerDraft ? '未提交编辑草稿' : '' }}）</span>若这些数据来自其他服务端实例，请勿迁移至当前服务端，或直接丢弃旧数据。
        </p>
      </div>
      <div
        v-if="migrationError"
        class="px-3 py-2 rounded-xl bg-red-500/10 border border-red-500/30 text-xs text-red-600 dark:text-red-300"
      >
        {{ migrationError }}
      </div>
      <div class="flex items-center flex-wrap gap-2">
        <button
          type="button"
          @click="confirmAdoptLegacyData"
          class="px-3.5 py-1.5 rounded-xl text-xs font-semibold bg-brand-600 hover:bg-brand-700 text-white shadow-sm transition-colors"
        >
          确认归属当前服务端
        </button>
        <button
          type="button"
          @click="confirmDiscardLegacyData"
          class="px-3.5 py-1.5 rounded-xl text-xs font-medium cl-card-solid cl-text-secondary border cl-border hover:border-red-400 hover:text-red-600 dark:hover:text-red-300 transition-colors"
        >
          丢弃旧数据
        </button>
      </div>
    </section>

    <div
      v-else-if="migrationNotice"
      class="px-4 py-2.5 rounded-xl bg-emerald-500/10 border border-emerald-500/30 text-xs text-emerald-700 dark:text-emerald-300 flex items-center justify-between gap-2"
    >
      <span>{{ migrationNotice }}</span>
      <button
        type="button"
        @click="migrationNotice = ''"
        class="underline font-medium hover:opacity-80 shrink-0"
      >
        知道了
      </button>
    </div>

    <!-- 桌面端双栏全景布局 -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
      <!-- 左栏: 双模日历 + 紧凑热力图 + 多层级标签树 -->
      <aside class="hidden lg:block lg:col-span-4 space-y-5">
        <DualCalendar />
        <ActivityHeatmap :compact="true" />
        <TagTree />
      </aside>

      <!-- 中栏: 网络/深链提示 + 离线草稿箱 + 极速快录 + 笔记流 -->
      <main class="lg:col-span-8 space-y-5">
        <!-- 🌐 网络恢复快捷提示横幅 -->
        <div
          v-if="showNetworkRestoredBanner"
          role="status"
          class="px-4 py-2.5 rounded-xl bg-emerald-500/12 border border-emerald-500/30 text-xs text-emerald-800 dark:text-emerald-200 flex items-center justify-between flex-wrap gap-2"
        >
          <div class="flex items-center space-x-2">
            <Wifi class="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
            <span class="font-medium">网络已恢复</span>
          </div>
          <div class="flex items-center flex-wrap gap-2">
            <button
              type="button"
              @click="handleRefreshAfterOnline"
              :disabled="notesStore.loading"
              class="px-2.5 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-700 disabled:opacity-50 text-white font-medium transition-colors"
            >
              {{ notesStore.loading ? '刷新中...' : '刷新列表' }}
            </button>
            <button
              v-if="notesStore.outboxDrafts.length > 0"
              type="button"
              @click="handleSyncDraftsAfterOnline"
              :disabled="notesStore.syncingOutbox"
              class="px-2.5 py-1 rounded-lg cl-card-solid cl-text border cl-border hover:border-emerald-500 disabled:opacity-50 font-medium transition-colors"
            >
              {{ notesStore.syncingOutbox ? '同步中...' : '同步草稿' }}
            </button>
            <button
              type="button"
              @click="dismissNetworkRestoredBanner"
              class="p-1 rounded-lg hover:bg-emerald-500/15 transition-colors"
              aria-label="关闭网络恢复提示"
              title="关闭提示"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        <!-- 🔗 深链笔记定位失败提示横幅 -->
        <div
          v-if="deepLinkNotice"
          role="alert"
          class="px-4 py-2.5 rounded-xl bg-amber-500/12 border border-amber-500/30 text-xs text-amber-800 dark:text-amber-200 flex items-center justify-between gap-3"
        >
          <div class="flex items-center space-x-2 min-w-0">
            <AlertTriangle class="w-4 h-4 text-amber-500 shrink-0" />
            <span class="break-words">{{ deepLinkNotice }}</span>
          </div>
          <button
            type="button"
            @click="deepLinkNotice = ''"
            class="p-1 rounded-lg hover:bg-amber-500/15 shrink-0 transition-colors"
            aria-label="关闭深链提示"
            title="关闭提示"
          >
            <X class="w-3.5 h-3.5" />
          </button>
        </div>

        <!-- ☁️ 离线草稿箱卡片（存在待发草稿时展示） -->
        <section
          v-if="notesStore.outboxDrafts.length > 0"
          class="cl-card rounded-2xl p-4 sm:p-5 border-amber-500/35 bg-amber-500/5 space-y-3"
        >
          <div class="flex items-center justify-between flex-wrap gap-2">
            <div class="flex items-center space-x-2">
              <span class="text-sm font-bold cl-text">
                ☁️ 离线草稿箱（{{ notesStore.outboxDrafts.length }} 条待同步）
              </span>
            </div>
            <button
              type="button"
              @click="notesStore.syncOutboxDrafts()"
              :disabled="notesStore.syncingOutbox"
              class="px-3.5 py-1.5 rounded-xl text-xs font-semibold bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white shadow-sm transition-colors flex items-center space-x-1.5"
            >
              <CloudUpload class="w-3.5 h-3.5" :class="{ 'animate-pulse': notesStore.syncingOutbox }" />
              <span>{{ notesStore.syncingOutbox ? '正在同步上云...' : '☁️ 一键同步上云' }}</span>
            </button>
          </div>

          <div
            v-if="notesStore.outboxSyncError"
            class="px-3 py-2 rounded-xl bg-red-500/10 border border-red-500/30 text-xs text-red-600 dark:text-red-300"
          >
            {{ notesStore.outboxSyncError }}
          </div>
          <div
            v-if="notesStore.outboxSyncNotice"
            class="px-3 py-2 rounded-xl bg-emerald-500/10 border border-emerald-500/30 text-xs text-emerald-700 dark:text-emerald-300"
          >
            {{ notesStore.outboxSyncNotice }}
          </div>

          <div class="space-y-2 max-h-72 overflow-y-auto pr-0.5">
            <div
              v-for="draft in notesStore.outboxDrafts"
              :key="draft.localId"
              class="rounded-xl p-3 cl-card-solid border cl-border-soft flex items-start justify-between gap-3"
            >
              <div class="min-w-0 flex-1 space-y-1.5">
                <p class="text-xs cl-text whitespace-pre-line break-words line-clamp-3">
                  {{ draft.rawContent }}
                </p>
                <div class="flex items-center flex-wrap gap-1.5 text-[11px] cl-text-muted">
                  <span>暂存于 {{ formatOfflineTimestamp(draft.createdAt) }}</span>
                  <span
                    v-if="draft.mood && getMoodMeta(draft.mood)"
                    class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] border"
                    :class="getMoodMeta(draft.mood)?.badgeClass"
                  >
                    {{ getMoodMeta(draft.mood)?.emoji }} {{ getMoodMeta(draft.mood)?.label }}
                  </span>
                  <span
                    v-if="draft.unlockAt"
                    class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-500/30"
                  >
                    🌱 胶囊解锁：{{ formatOfflineTimestamp(draft.unlockAt) }}
                  </span>
                </div>
              </div>

              <button
                type="button"
                @click="notesStore.deleteOutboxDraft(draft.localId)"
                :disabled="notesStore.syncingOutbox"
                class="shrink-0 p-1.5 rounded-lg cl-text-muted hover:text-red-500 hover:bg-red-500/10 disabled:opacity-40 transition-colors"
                title="删除这条离线草稿"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          </div>
        </section>

        <!-- 草稿同步完成提示条 -->
        <div
          v-else-if="notesStore.outboxSyncNotice"
          class="px-4 py-2.5 rounded-xl bg-emerald-500/10 border border-emerald-500/30 text-xs text-emerald-700 dark:text-emerald-300 flex items-center justify-between gap-2"
        >
          <span>☁️ {{ notesStore.outboxSyncNotice }}</span>
          <button
            type="button"
            @click="notesStore.clearOutboxNotices()"
            class="underline font-medium hover:opacity-80 shrink-0"
          >
            知道了
          </button>
        </div>

        <QuickCapture />

        <!-- 移动端标签筛选横条（支持折叠展开树状导航） -->
        <div class="lg:hidden">
          <TagFilterBar />
        </div>

        <!-- 列表标题与手动刷新入口 -->
        <div class="flex items-center justify-between px-1 text-xs cl-text-muted">
          <span>足迹列表（共 {{ notesStore.total }} 条）</span>
          <button
            @click="notesStore.fetchNotes()"
            :disabled="notesStore.loading"
            class="inline-flex items-center space-x-1 px-2.5 py-1 rounded-lg cl-card cl-text-secondary hover:cl-accent-text disabled:opacity-50 transition-colors"
          >
            <RotateCcw class="w-3 h-3" :class="{ 'animate-spin': notesStore.loading }" />
            <span>{{ notesStore.loading ? '刷新中...' : '刷新' }}</span>
          </button>
        </div>

        <!-- 📡 离线只读模式横幅（命中当前账号离线缓存时展示） -->
        <div
          v-if="notesStore.offlineMode"
          class="bg-sky-500/12 border border-sky-500/30 rounded-xl px-4 py-2.5 flex items-center justify-between gap-3 text-xs text-sky-800 dark:text-sky-200"
        >
          <div class="space-y-0.5">
            <div class="font-semibold">
              📡 离线只读模式（缓存于 {{ formatOfflineTimestamp(notesStore.offlineCachedAt) }}）
            </div>
            <div class="text-[11px] opacity-85">
              当前展示最近一次联网缓存，笔记修改/删除暂不可用；新想法可存入「离线草稿箱」待恢复后同步。
            </div>
          </div>
        </div>

        <!-- 当前活动过滤器横幅 -->
        <div
          v-if="notesStore.selectedDate || notesStore.selectedTag || notesStore.searchKeyword"
          class="flex items-center justify-between cl-accent-soft border border-brand-500/30 px-4 py-2 rounded-xl text-xs"
        >
          <div class="flex items-center flex-wrap gap-2">
            <Filter class="w-3.5 h-3.5 cl-accent-text" />
            <span>当前筛选:</span>
            <span v-if="notesStore.selectedDate" class="font-semibold">{{ notesStore.selectedDate }}</span>
            <span v-if="notesStore.selectedTag" class="font-semibold">#{{ notesStore.selectedTag }}</span>
            <span v-if="notesStore.searchKeyword" class="font-semibold">"{{ notesStore.searchKeyword }}"</span>
          </div>
          <button
            @click="notesStore.clearFilters"
            class="text-xs cl-accent-text hover:opacity-80 underline font-medium shrink-0"
          >
            重置筛选
          </button>
        </div>

        <!-- 加载失败但已有卡片时的浮动警告条（保留 PT-03 明确断连提示） -->
        <div
          v-if="notesStore.errorMessage && notesStore.notes.length > 0"
          class="bg-amber-500/15 border border-amber-500/30 rounded-xl px-4 py-2.5 flex items-center justify-between text-xs text-amber-700 dark:text-amber-300"
        >
          <div class="flex items-center space-x-2">
            <AlertTriangle class="w-4 h-4 text-amber-500 shrink-0" />
            <span>{{ notesStore.errorMessage }}</span>
          </div>
          <button
            @click="notesStore.retryFetch()"
            class="underline font-medium hover:opacity-80 shrink-0 ml-2"
          >
            重试加载
          </button>
        </div>

        <!-- 结构化卡片流 -->
        <div v-if="notesStore.loading && notesStore.notes.length === 0" class="py-12 text-center cl-text-muted text-sm">
          <div class="w-6 h-6 border-2 border-brand-500 border-t-transparent rounded-full animate-spin mx-auto mb-2"></div>
          正在加载足迹笔记...
        </div>

        <!-- 异常提示横幅 -->
        <div
          v-else-if="notesStore.errorMessage && notesStore.notes.length === 0"
          class="bg-red-500/10 border border-red-500/30 rounded-2xl p-6 text-center space-y-3"
        >
          <AlertTriangle class="w-8 h-8 text-red-500 mx-auto" />
          <div class="text-sm font-medium text-red-600 dark:text-red-300">{{ notesStore.errorMessage }}</div>
          <button
            @click="notesStore.retryFetch()"
            class="px-4 py-1.5 bg-red-600 hover:bg-red-700 text-white text-xs font-medium rounded-lg transition-colors inline-flex items-center space-x-1.5 shadow-sm"
          >
            <RotateCcw class="w-3.5 h-3.5" />
            <span>重新加载</span>
          </button>
        </div>

        <div v-if="!notesStore.loading && !notesStore.errorMessage && notesStore.notes.length === 0" class="cl-card rounded-2xl p-8 text-center space-y-2">
          <Sparkles class="w-8 h-8 cl-text-muted opacity-50 mx-auto" />
          <h4 class="text-sm font-semibold cl-text">暂无足迹记录</h4>
          <p class="text-xs cl-text-muted">在上方输入框敲下一句话，立即开启您的智能知识库</p>
        </div>

        <div v-if="notesStore.notes.length > 0" class="space-y-4">
          <NoteCard
            v-for="note in notesStore.notes"
            :key="note.id"
            :note="note"
          />

          <div v-if="notesStore.notes.length < notesStore.total" class="pt-2 text-center">
            <button
              @click="notesStore.loadMore"
              :disabled="notesStore.loading"
              class="px-5 py-2.5 cl-card hover:opacity-90 cl-text-secondary rounded-xl text-xs font-medium transition-all"
            >
              {{ notesStore.loading ? '正在加载...' : `加载更多 (已展示 ${notesStore.notes.length} / 共 ${notesStore.total} 条)` }}
            </button>
          </div>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, nextTick, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { Filter, Sparkles, AlertTriangle, RotateCcw, CloudUpload, Trash2, Wifi, X } from 'lucide-vue-next';
import api, { getApiErrorMessage, resolveApiBaseUrl } from '../api/client';
import { useAuthStore } from '../stores/auth';
import { useNotesStore } from '../stores/notes';
import { useCalendarStore } from '../stores/calendar';
import { THEME_OPTIONS, useThemeStore } from '../stores/theme';
import { useUiStore } from '../stores/ui';
import { getMoodMeta } from '../utils/moods';
import {
  adoptLegacyOfflineData,
  discardLegacyOfflineData,
  formatOfflineTimestamp,
  getLegacyOfflineMigrationInfo,
  LegacyOfflineMigrationInfo,
} from '../utils/offlineCache';
import { consumePendingDeepLinkNoteId } from '../utils/nativeBridge';
import DualCalendar from '../components/DualCalendar.vue';
import ActivityHeatmap from '../components/ActivityHeatmap.vue';
import TagTree from '../components/TagTree.vue';
import QuickCapture from '../components/QuickCapture.vue';
import NoteCard from '../components/NoteCard.vue';
import TagFilterBar from '../components/TagFilterBar.vue';

const route = useRoute();
const authStore = useAuthStore();
const notesStore = useNotesStore();
const calendarStore = useCalendarStore();
const themeStore = useThemeStore();
const uiStore = useUiStore();

const currentServerUrl = computed(() => resolveApiBaseUrl());
const legacyMigrationInfo = ref<LegacyOfflineMigrationInfo | null>(null);
const migrationNotice = ref('');
const migrationError = ref('');
const deepLinkNotice = ref('');
const networkRestoredVisible = ref(false);

const showNetworkRestoredBanner = computed(() => {
  return networkRestoredVisible.value && (notesStore.offlineMode || notesStore.outboxDrafts.length > 0);
});

function handleWindowOnline() {
  if (notesStore.offlineMode || notesStore.outboxDrafts.length > 0) {
    networkRestoredVisible.value = true;
  }
}

function handleWindowOffline() {
  networkRestoredVisible.value = false;
}

function dismissNetworkRestoredBanner() {
  networkRestoredVisible.value = false;
}

async function handleRefreshAfterOnline() {
  await notesStore.fetchNotes();
  calendarStore.fetchTags();
  calendarStore.fetchHeatmap();
  calendarStore.fetchInsights();
  if (!notesStore.offlineMode && !notesStore.errorMessage && notesStore.outboxDrafts.length === 0) {
    networkRestoredVisible.value = false;
  }
}

async function handleSyncDraftsAfterOnline() {
  await notesStore.syncOutboxDrafts();
  if (!notesStore.offlineMode && notesStore.outboxDrafts.length === 0 && !notesStore.outboxSyncError) {
    networkRestoredVisible.value = false;
  }
}

function refreshLegacyMigrationInfo() {
  const email = authStore.email;
  if (!email) {
    legacyMigrationInfo.value = null;
    return;
  }
  const info = getLegacyOfflineMigrationInfo(email);
  legacyMigrationInfo.value = info.hasAny ? info : null;
}

function confirmAdoptLegacyData() {
  migrationError.value = '';
  const serverUrl = resolveApiBaseUrl();
  const result = adoptLegacyOfflineData(authStore.email, serverUrl);
  if (!result.ok) {
    migrationError.value = '本地存储空间不足或不可用，旧版数据迁移失败，原数据已保留';
    return;
  }
  legacyMigrationInfo.value = null;
  notesStore.loadOutbox();
  if (result.adoptedComposerDraft) {
    uiStore.requestComposerDraftReload();
  }
  if (result.adoptedCache && notesStore.notes.length === 0 && notesStore.errorMessage) {
    void notesStore.fetchNotes();
  }
  migrationNotice.value = `已将旧版离线数据迁移至当前服务端（${serverUrl || '当前实例'}）`;
}

function confirmDiscardLegacyData() {
  migrationError.value = '';
  discardLegacyOfflineData(authStore.email);
  legacyMigrationInfo.value = null;
  migrationNotice.value = '已丢弃旧版本地离线数据';
}

const greetingInfo = computed(() => {
  const hour = new Date().getHours();
  if (hour >= 5 && hour < 9) {
    return { title: '🌅 早安，晨光正好', subtitle: '以一句简短的意图，开启清醒高效的一天' };
  }
  if (hour >= 9 && hour < 12) {
    return { title: '☀️ 上午好，保持专注', subtitle: '把灵感与进展随时归档，让思考轻盈流转' };
  }
  if (hour >= 12 && hour < 14) {
    return { title: '🍵 午安，小憩片刻', subtitle: '整理半日琐事，午后继续从容推进' };
  }
  if (hour >= 14 && hour < 18) {
    return { title: '🌤️ 下午好，灵感不息', subtitle: '试着打开心流专注舱，或封存一枚未来的时光胶囊' };
  }
  if (hour >= 18 && hour < 22) {
    return { title: '🌆 傍晚好，复盘今日足迹', subtitle: '回顾今日待办与收获，点亮你的成长热力图' };
  }
  return { title: '🌙 夜深了，把思绪安放于此', subtitle: '在星夜静谧中写下今天的句点，安心入眠' };
});

const todayDateLabel = computed(() => {
  const now = new Date();
  const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];
  return `${now.getFullYear()} 年 ${now.getMonth() + 1} 月 ${now.getDate()} 日 ${weekdays[now.getDay()]}`;
});

const streakDays = computed(() => {
  return calendarStore.insights?.current_streak ?? calendarStore.heatmap?.current_streak ?? 0;
});

function scrollToAndHighlight(noteId: string) {
  if (!noteId) return;
  nextTick(() => {
    const el = document.getElementById(`note-${noteId}`);
    if (el) {
      const prefersReduced =
        typeof window !== 'undefined' &&
        window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
      el.scrollIntoView({ behavior: prefersReduced ? 'auto' : 'smooth', block: 'center' });
      el.classList.add('ring-2', 'ring-brand-500');
      setTimeout(() => {
        el.classList.remove('ring-2', 'ring-brand-500');
      }, 3000);
    }
  });
}

async function focusNoteById(targetNoteId: string) {
  const trimmed = (targetNoteId || '').trim();
  if (!trimmed) return;
  const sessionNonce = notesStore.sessionNonce;
  deepLinkNotice.value = '';

  let exists = notesStore.notes.some((n) => n.id === trimmed);
  let fetchError = '';
  if (!exists) {
    try {
      const res = await api.getNote(trimmed);
      if (notesStore.sessionNonce !== sessionNonce) return;
      if (res.data) {
        if (!notesStore.notes.some((n) => n.id === trimmed)) {
          notesStore.notes.unshift(res.data);
        }
        exists = true;
      }
    } catch (err) {
      console.warn('深链指定笔记获取失败:', err);
      if (notesStore.sessionNonce !== sessionNonce) return;
      fetchError = getApiErrorMessage(err, '');
    }
  }
  if (notesStore.sessionNonce !== sessionNonce) return;
  if (exists) {
    deepLinkNotice.value = '';
    scrollToAndHighlight(trimmed);
  } else {
    deepLinkNotice.value = fetchError
      ? `未找到指定笔记，可能已被删除或当前处于离线状态（${fetchError}）`
      : '未找到指定笔记，可能已被删除或当前处于离线状态';
  }
  uiStore.clearHighlightNote();
}

watch(
  () => authStore.email,
  () => {
    refreshLegacyMigrationInfo();
  }
);

watch(
  () => uiStore.highlightNonce,
  () => {
    if (uiStore.highlightNoteId) {
      void focusNoteById(uiStore.highlightNoteId);
    }
  }
);

watch(
  () => route.query.note_id,
  (nextNoteId) => {
    if (typeof nextNoteId === 'string' && nextNoteId.trim()) {
      void focusNoteById(nextNoteId);
    }
  }
);

onMounted(async () => {
  if (typeof window !== 'undefined') {
    window.addEventListener('online', handleWindowOnline);
    window.addEventListener('offline', handleWindowOffline);
  }
  refreshLegacyMigrationInfo();
  notesStore.loadOutbox();
  await notesStore.fetchNotes();
  calendarStore.fetchTags();
  calendarStore.fetchHeatmap();
  calendarStore.fetchInsights();

  const targetNoteId =
    (typeof route.query.note_id === 'string' ? route.query.note_id : '') ||
    uiStore.highlightNoteId ||
    consumePendingDeepLinkNoteId();
  if (targetNoteId) {
    await focusNoteById(targetNoteId);
  }
});

onBeforeUnmount(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('online', handleWindowOnline);
    window.removeEventListener('offline', handleWindowOffline);
  }
});
</script>
