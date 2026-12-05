<template>
  <div class="max-w-5xl mx-auto px-4 py-4 md:py-6 pb-28 md:pb-6">
    <!-- 旧版本地未分域数据迁移确认卡片 -->
    <section
      v-if="legacyMigrationInfo?.hasAny"
      class="mb-4 cl-card rounded-2xl p-4 border-sky-500/35 bg-sky-500/[0.06] space-y-3"
    >
      <div class="space-y-1">
        <h3 class="text-sm font-semibold cl-text">
          检测到旧版本地离线数据（{{ legacyMigrationInfo.outboxCount }} 条草稿）
        </h3>
        <p class="text-xs cl-text-secondary leading-relaxed">
          是否归属当前服务端
          <span class="font-mono font-medium cl-text break-all">{{ currentServerUrl || '当前实例' }}</span>
          并迁移？<span v-if="legacyMigrationInfo.hasCache || legacyMigrationInfo.hasComposerDraft">（含{{ legacyMigrationInfo.hasCache ? '离线列表缓存' : '' }}{{ legacyMigrationInfo.hasCache && legacyMigrationInfo.hasComposerDraft ? '与' : '' }}{{ legacyMigrationInfo.hasComposerDraft ? '未提交草稿' : '' }}）</span>若来自其他实例请勿迁移。
        </p>
      </div>
      <div
        v-if="migrationError"
        role="alert"
        class="px-3 py-2 rounded-xl bg-red-500/10 border border-red-500/25 text-xs text-red-600 dark:text-red-300"
      >
        {{ migrationError }}
      </div>
      <div class="flex items-center flex-wrap gap-2">
        <button
          type="button"
          @click="confirmAdoptLegacyData"
          class="px-3.5 py-1.5 rounded-lg text-xs font-medium bg-brand-600 hover:bg-brand-700 text-white transition-colors"
        >
          确认迁移
        </button>
        <button
          type="button"
          @click="confirmDiscardLegacyData"
          class="px-3.5 py-1.5 rounded-lg text-xs font-medium cl-card-solid cl-text-secondary border cl-border hover:border-red-400 hover:text-red-600 dark:hover:text-red-300 transition-colors"
        >
          丢弃旧数据
        </button>
      </div>
    </section>

    <div
      v-else-if="migrationNotice"
      role="status"
      class="mb-4 px-3.5 py-2 rounded-xl bg-emerald-500/10 border border-emerald-500/25 text-xs text-emerald-700 dark:text-emerald-300 flex items-center justify-between gap-2"
    >
      <span>{{ migrationNotice }}</span>
      <button
        type="button"
        @click="migrationNotice = ''"
        class="underline font-medium hover:opacity-80 shrink-0"
      >
        关闭
      </button>
    </div>

    <!-- 极简双栏主工作区：左侧仅标签树，右侧搜索 + 快录 + 时间流 -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <aside class="hidden lg:block lg:col-span-3 lg:sticky lg:top-20">
        <TagTree />
      </aside>

      <main class="lg:col-span-9 space-y-4 min-w-0">
        <!-- 顶部集成精简搜索栏 + 移动端/平板折叠标签筛选按钮 -->
        <div class="space-y-2.5">
          <div class="flex items-center gap-2">
            <form @submit.prevent="handleSearch" class="relative flex-1 min-w-0">
              <Search class="w-4 h-4 cl-text-muted absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
              <input
                v-model="keywordInput"
                type="text"
                aria-label="全文检索笔记关键词"
                placeholder="搜索笔记关键词..."
                class="w-full h-10 pl-10 pr-20 cl-card rounded-xl text-sm cl-text placeholder:text-[var(--cl-text-muted)] placeholder:opacity-80 outline-none focus:border-brand-500 transition-colors"
              />
              <div class="absolute right-1.5 top-1/2 -translate-y-1/2 flex items-center gap-0.5">
                <button
                  v-if="keywordInput || notesStore.searchKeyword"
                  type="button"
                  @click="clearKeyword"
                  aria-label="清空搜索词"
                  class="p-1.5 rounded-lg cl-text-muted hover:cl-text transition-colors"
                >
                  <X class="w-3.5 h-3.5" />
                </button>
                <button
                  type="submit"
                  class="px-2.5 py-1 rounded-lg text-xs font-medium cl-subtle cl-text-secondary hover:cl-text transition-colors"
                >
                  搜索
                </button>
              </div>
            </form>

            <!-- 移动端与平板端折叠标签筛选触发器 -->
            <button
              type="button"
              @click="showMobileTags = !showMobileTags"
              :aria-expanded="showMobileTags"
              aria-label="展开或收起标签筛选"
              class="lg:hidden shrink-0 h-10 px-3 rounded-xl cl-card text-xs font-medium inline-flex items-center gap-1.5 transition-colors"
              :class="showMobileTags || notesStore.selectedTag ? 'cl-accent-text border-brand-500/40' : 'cl-text-secondary'"
            >
              <TagIcon class="w-3.5 h-3.5" />
              <span>标签</span>
              <span
                v-if="notesStore.selectedTag"
                class="w-1.5 h-1.5 rounded-full bg-brand-600"
              ></span>
            </button>
          </div>

          <!-- 移动端折叠标签树抽屉 -->
          <div v-if="showMobileTags" class="lg:hidden">
            <TagTree @select="showMobileTags = false" />
          </div>

          <!-- 当前激活筛选条件胶囊 -->
          <div v-if="hasActiveFilters" class="flex items-center flex-wrap gap-1.5 text-xs">
            <span
              v-if="notesStore.searchKeyword"
              class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg cl-accent-soft border border-brand-500/25 font-medium"
            >
              <Search class="w-3 h-3" />
              <span>"{{ notesStore.searchKeyword }}"</span>
              <button
                type="button"
                @click="clearKeyword"
                aria-label="清除关键词筛选"
                class="ml-0.5 hover:opacity-75"
              >
                <X class="w-3 h-3" />
              </button>
            </span>

            <span
              v-if="notesStore.selectedTag"
              class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg cl-accent-soft border border-brand-500/25 font-medium"
            >
              <span>#{{ notesStore.selectedTag }}</span>
              <button
                type="button"
                @click="notesStore.setSelectedTag('')"
                aria-label="清除标签筛选"
                class="ml-0.5 hover:opacity-75"
              >
                <X class="w-3 h-3" />
              </button>
            </span>

            <span
              v-if="notesStore.selectedDate"
              class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg cl-accent-soft border border-brand-500/25 font-medium tabular-nums"
            >
              <CalendarIcon class="w-3 h-3" />
              <span>{{ notesStore.selectedDate }}</span>
              <button
                type="button"
                @click="notesStore.setSelectedDate('')"
                aria-label="清除日期筛选"
                class="ml-0.5 hover:opacity-75"
              >
                <X class="w-3 h-3" />
              </button>
            </span>

            <button
              v-if="activeFilterCount > 1"
              type="button"
              @click="clearAllFilters"
              class="px-2 py-1 text-xs cl-text-muted hover:cl-text transition-colors"
            >
              清除全部
            </button>
          </div>
        </div>

        <!-- 网络恢复快捷提示横幅 -->
        <div
          v-if="showNetworkRestoredBanner"
          role="status"
          class="px-3.5 py-2 rounded-xl bg-emerald-500/10 border border-emerald-500/25 text-xs text-emerald-800 dark:text-emerald-200 flex items-center justify-between flex-wrap gap-2"
        >
          <div class="flex items-center gap-2">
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
            >
              <X class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        <!-- 深链定位失败提示横幅 -->
        <div
          v-if="deepLinkNotice"
          role="alert"
          class="px-3.5 py-2 rounded-xl bg-amber-500/12 border border-amber-500/30 text-xs text-amber-800 dark:text-amber-200 flex items-center justify-between gap-3"
        >
          <div class="flex items-center gap-2 min-w-0">
            <AlertTriangle class="w-4 h-4 text-amber-600 dark:text-amber-400 shrink-0" />
            <span class="break-words">{{ deepLinkNotice }}</span>
          </div>
          <button
            type="button"
            @click="deepLinkNotice = ''"
            class="p-1 rounded-lg hover:bg-amber-500/15 shrink-0 transition-colors"
            aria-label="关闭深链提示"
          >
            <X class="w-3.5 h-3.5" />
          </button>
        </div>

        <!-- 离线只读模式横幅 -->
        <div
          v-if="notesStore.offlineMode"
          class="bg-sky-500/10 border border-sky-500/25 rounded-xl px-3.5 py-2.5 text-xs text-sky-800 dark:text-sky-200 space-y-0.5"
        >
          <div class="font-medium flex items-center gap-1.5">
            <WifiOff class="w-3.5 h-3.5 shrink-0" />
            <span>离线只读模式（缓存于 {{ formatOfflineTimestamp(notesStore.offlineCachedAt) }}）</span>
          </div>
          <div class="text-[11px] opacity-85">
            当前展示最近一次联网缓存，修改/删除暂不可用；新内容可暂存至离线草稿箱。
          </div>
        </div>

        <!-- 离线草稿箱卡片（仅存在待发草稿时展示） -->
        <section
          v-if="notesStore.outboxDrafts.length > 0"
          class="cl-card rounded-2xl p-4 border-amber-500/30 bg-amber-500/[0.04] space-y-3"
        >
          <div class="flex items-center justify-between flex-wrap gap-2">
            <div class="flex items-center gap-2 text-xs font-semibold cl-text">
              <Inbox class="w-4 h-4 text-amber-600 dark:text-amber-400" />
              <span>离线草稿箱（{{ notesStore.outboxDrafts.length }} 条待同步）</span>
            </div>
            <button
              type="button"
              @click="notesStore.syncOutboxDrafts()"
              :disabled="notesStore.syncingOutbox"
              class="px-3 py-1.5 rounded-lg text-xs font-medium bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white transition-colors inline-flex items-center gap-1.5"
            >
              <CloudUpload class="w-3.5 h-3.5" :class="{ 'animate-pulse': notesStore.syncingOutbox }" />
              <span>{{ notesStore.syncingOutbox ? '同步中...' : '一键同步' }}</span>
            </button>
          </div>

          <div
            v-if="notesStore.outboxSyncError"
            role="alert"
            class="px-3 py-2 rounded-lg bg-red-500/10 border border-red-500/25 text-xs text-red-600 dark:text-red-300"
          >
            {{ notesStore.outboxSyncError }}
          </div>
          <div
            v-if="notesStore.outboxSyncNotice"
            role="status"
            class="px-3 py-2 rounded-lg bg-emerald-500/10 border border-emerald-500/25 text-xs text-emerald-700 dark:text-emerald-300"
          >
            {{ notesStore.outboxSyncNotice }}
          </div>

          <div class="space-y-2 max-h-60 overflow-y-auto pr-0.5">
            <div
              v-for="draft in notesStore.outboxDrafts"
              :key="draft.localId"
              class="rounded-xl p-3 cl-card-solid border cl-border-soft flex items-start justify-between gap-3"
            >
              <div class="min-w-0 flex-1 space-y-1">
                <p class="text-xs cl-text whitespace-pre-line break-words line-clamp-3">
                  {{ draft.rawContent }}
                </p>
                <div class="flex items-center flex-wrap gap-1.5 text-[11px] cl-text-muted tabular-nums">
                  <span>{{ formatOfflineTimestamp(draft.createdAt) }}</span>
                  <span
                    v-if="draft.mood && getMoodMeta(draft.mood)"
                    class="inline-flex items-center px-1.5 py-0.5 rounded-md text-[10px] border"
                    :class="getMoodMeta(draft.mood)?.badgeClass"
                  >
                    {{ getMoodMeta(draft.mood)?.emoji }} {{ getMoodMeta(draft.mood)?.label }}
                  </span>
                  <span
                    v-if="draft.unlockAt"
                    class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md text-[10px] bg-amber-500/12 text-amber-700 dark:text-amber-300 border border-amber-500/25"
                  >
                    <Hourglass class="w-2.5 h-2.5" />
                    <span>{{ formatOfflineTimestamp(draft.unlockAt) }}</span>
                  </span>
                </div>
              </div>

              <button
                type="button"
                @click="notesStore.deleteOutboxDraft(draft.localId)"
                :disabled="notesStore.syncingOutbox"
                class="shrink-0 p-1.5 rounded-lg cl-text-muted hover:text-red-500 hover:bg-red-500/10 disabled:opacity-40 transition-colors"
                title="删除离线草稿"
                aria-label="删除离线草稿"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </section>

        <!-- 草稿同步完成提示条 -->
        <div
          v-else-if="notesStore.outboxSyncNotice"
          role="status"
          class="px-3.5 py-2 rounded-xl bg-emerald-500/10 border border-emerald-500/25 text-xs text-emerald-700 dark:text-emerald-300 flex items-center justify-between gap-2"
        >
          <span>{{ notesStore.outboxSyncNotice }}</span>
          <button
            type="button"
            @click="notesStore.clearOutboxNotices()"
            class="underline font-medium hover:opacity-80 shrink-0"
          >
            关闭
          </button>
        </div>

        <!-- 响应式快录组件：桌面端居上卡片 / 移动端固定底部聊天栏 -->
        <QuickCapture
          :mode="isDesktop ? 'desktop' : 'mobile'"
          :auto-focus="shouldAutoFocusCapture"
        />

        <!-- 列表统计与刷新栏 -->
        <div class="flex items-center justify-between px-0.5 pt-1 text-xs cl-text-muted">
          <span class="tabular-nums">共 {{ notesStore.total }} 条记录</span>
          <button
            type="button"
            @click="notesStore.fetchNotes()"
            :disabled="notesStore.loading"
            class="inline-flex items-center gap-1 px-2 py-1 rounded-lg hover:cl-text hover:bg-black/[0.04] dark:hover:bg-white/[0.06] disabled:opacity-45 transition-colors"
          >
            <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': notesStore.loading }" />
            <span>{{ notesStore.loading ? '刷新中' : '刷新' }}</span>
          </button>
        </div>

        <!-- 加载失败但已有卡片时的警告条 -->
        <div
          v-if="notesStore.errorMessage && notesStore.notes.length > 0"
          role="alert"
          class="bg-amber-500/12 border border-amber-500/30 rounded-xl px-3.5 py-2.5 flex items-center justify-between text-xs text-amber-800 dark:text-amber-300"
        >
          <div class="flex items-center gap-2 min-w-0">
            <AlertTriangle class="w-4 h-4 text-amber-600 dark:text-amber-400 shrink-0" />
            <span class="break-words">{{ notesStore.errorMessage }}</span>
          </div>
          <button
            type="button"
            @click="notesStore.retryFetch()"
            class="underline font-medium hover:opacity-80 shrink-0 ml-2"
          >
            重试
          </button>
        </div>

        <!-- 骨架屏加载态 -->
        <div v-if="notesStore.loading && notesStore.notes.length === 0" class="space-y-3.5">
          <div v-for="idx in 3" :key="idx" class="cl-card rounded-2xl p-5 space-y-3 animate-pulse">
            <div class="h-3 w-28 rounded cl-subtle"></div>
            <div class="space-y-2">
              <div class="h-3.5 w-full rounded cl-subtle"></div>
              <div class="h-3.5 w-4/5 rounded cl-subtle"></div>
            </div>
          </div>
        </div>

        <!-- 空白加载失败态 -->
        <div
          v-else-if="notesStore.errorMessage && notesStore.notes.length === 0"
          role="alert"
          class="cl-card rounded-2xl p-6 text-center space-y-3 border-red-500/25"
        >
          <AlertTriangle class="w-7 h-7 text-red-500 mx-auto" />
          <div class="text-sm font-medium text-red-600 dark:text-red-300">{{ notesStore.errorMessage }}</div>
          <button
            type="button"
            @click="notesStore.retryFetch()"
            class="px-4 py-1.5 bg-red-600 hover:bg-red-700 text-white text-xs font-medium rounded-lg transition-colors inline-flex items-center gap-1.5"
          >
            <RefreshCw class="w-3.5 h-3.5" />
            <span>重新加载</span>
          </button>
        </div>

        <!-- 空状态 -->
        <div
          v-else-if="!notesStore.loading && notesStore.notes.length === 0"
          class="cl-card rounded-2xl p-10 text-center space-y-2"
        >
          <PenLine class="w-6 h-6 cl-text-muted opacity-50 mx-auto" />
          <h4 class="text-sm font-medium cl-text">
            {{ hasActiveFilters ? '没有匹配的记录' : '还没有记事' }}
          </h4>
          <p class="text-xs cl-text-muted">
            {{ hasActiveFilters ? '换个关键词或清除筛选条件试试' : '在输入框写下一句话，AI 会自动帮你整理标签与待办' }}
          </p>
          <button
            v-if="hasActiveFilters"
            type="button"
            @click="clearAllFilters"
            class="mt-2 px-3.5 py-1.5 rounded-lg text-xs font-medium cl-accent-soft hover:opacity-85 transition-opacity"
          >
            清除筛选
          </button>
        </div>

        <!-- 倒序笔记时间流 -->
        <div v-if="notesStore.notes.length > 0" class="space-y-3.5">
          <NoteCard
            v-for="note in notesStore.notes"
            :key="note.id"
            :note="note"
          />

          <div v-if="notesStore.notes.length < notesStore.total" class="pt-2 text-center">
            <button
              type="button"
              @click="notesStore.loadMore"
              :disabled="notesStore.loading"
              class="px-5 py-2 cl-card hover:cl-subtle cl-text-secondary rounded-xl text-xs font-medium transition-colors tabular-nums"
            >
              {{ notesStore.loading ? '正在加载...' : `加载更多（${notesStore.notes.length} / ${notesStore.total}）` }}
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
import {
  AlertTriangle,
  Calendar as CalendarIcon,
  CloudUpload,
  Hourglass,
  Inbox,
  PenLine,
  RefreshCw,
  Search,
  Tag as TagIcon,
  Trash2,
  Wifi,
  WifiOff,
  X,
} from 'lucide-vue-next';
import api, { getApiErrorMessage, resolveApiBaseUrl } from '../api/client';
import { useAuthStore } from '../stores/auth';
import { useNotesStore } from '../stores/notes';
import { useCalendarStore } from '../stores/calendar';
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
import TagTree from '../components/TagTree.vue';
import QuickCapture from '../components/QuickCapture.vue';
import NoteCard from '../components/NoteCard.vue';

const route = useRoute();
const authStore = useAuthStore();
const notesStore = useNotesStore();
const calendarStore = useCalendarStore();
const uiStore = useUiStore();

const currentServerUrl = computed(() => resolveApiBaseUrl());
const legacyMigrationInfo = ref<LegacyOfflineMigrationInfo | null>(null);
const migrationNotice = ref('');
const migrationError = ref('');
const deepLinkNotice = ref('');
const networkRestoredVisible = ref(false);
const keywordInput = ref(notesStore.searchKeyword);
const showMobileTags = ref(false);

const isDesktop = ref(
  typeof window !== 'undefined' ? window.matchMedia('(min-width: 768px)').matches : true
);
let mediaQueryList: MediaQueryList | null = null;

function handleMediaChange(event: MediaQueryListEvent) {
  isDesktop.value = event.matches;
}

const shouldAutoFocusCapture = computed(() => {
  const hasDeepLink = Boolean(
    (typeof route.query.note_id === 'string' && route.query.note_id.trim()) ||
      uiStore.highlightNoteId
  );
  return !hasDeepLink;
});

const activeFilterCount = computed(() => {
  let count = 0;
  if (notesStore.searchKeyword) count++;
  if (notesStore.selectedTag) count++;
  if (notesStore.selectedDate) count++;
  return count;
});

const hasActiveFilters = computed(() => activeFilterCount.value > 0);

const showNetworkRestoredBanner = computed(() => {
  return networkRestoredVisible.value && (notesStore.offlineMode || notesStore.outboxDrafts.length > 0);
});

watch(
  () => notesStore.searchKeyword,
  (next) => {
    keywordInput.value = next;
  }
);

function handleSearch() {
  notesStore.setSearchKeyword(keywordInput.value.trim());
}

function clearKeyword() {
  keywordInput.value = '';
  if (notesStore.searchKeyword) {
    notesStore.setSearchKeyword('');
  }
}

function clearAllFilters() {
  keywordInput.value = '';
  notesStore.clearFilters();
}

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
    mediaQueryList = window.matchMedia('(min-width: 768px)');
    isDesktop.value = mediaQueryList.matches;
    mediaQueryList.addEventListener('change', handleMediaChange);
    window.addEventListener('online', handleWindowOnline);
    window.addEventListener('offline', handleWindowOffline);
  }
  refreshLegacyMigrationInfo();
  notesStore.loadOutbox();
  await notesStore.fetchNotes();
  calendarStore.fetchTags();

  const targetNoteId =
    (typeof route.query.note_id === 'string' ? route.query.note_id : '') ||
    uiStore.highlightNoteId ||
    consumePendingDeepLinkNoteId();
  if (targetNoteId) {
    await focusNoteById(targetNoteId);
  }
});

onBeforeUnmount(() => {
  if (mediaQueryList) {
    mediaQueryList.removeEventListener('change', handleMediaChange);
  }
  if (typeof window !== 'undefined') {
    window.removeEventListener('online', handleWindowOnline);
    window.removeEventListener('offline', handleWindowOffline);
  }
});
</script>
