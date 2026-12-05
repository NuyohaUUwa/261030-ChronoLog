<template>
  <div class="max-w-[1260px] mx-auto px-3 sm:px-6 pt-4 sm:pt-6 pb-8">
    <!-- 语义标题（视觉保持克制，移动端顶部与桌面端工作台一步直达） -->
    <h1 class="sr-only">随手记事工作台</h1>

    <!-- 旧版本地未分域数据迁移确认卡片 -->
    <section
      v-if="legacyMigrationInfo?.hasAny"
      aria-label="旧版离线数据迁移"
      class="mb-4 cl-card cl-alert-info rounded-outer border p-4 space-y-3"
    >
      <div class="space-y-1">
        <h2 class="text-sm font-semibold cl-text">
          检测到旧版本地离线数据（<span class="cl-tabular">{{ legacyMigrationInfo.outboxCount }}</span> 条草稿）
        </h2>
        <p class="text-xs cl-text-secondary leading-relaxed">
          是否归属当前服务端
          <span class="font-mono font-medium cl-text break-all">{{ currentServerUrl || '当前实例' }}</span>
          并迁移？<span v-if="legacyMigrationInfo.hasCache || legacyMigrationInfo.hasComposerDraft">（含{{ legacyMigrationInfo.hasCache ? '离线列表缓存' : '' }}{{ legacyMigrationInfo.hasCache && legacyMigrationInfo.hasComposerDraft ? '与' : '' }}{{ legacyMigrationInfo.hasComposerDraft ? '未提交草稿' : '' }}）</span>若来自其他实例请勿迁移。
        </p>
      </div>
      <div
        v-if="migrationError"
        role="alert"
        class="cl-alert-danger px-3 py-2 rounded-control border text-xs break-words"
      >
        {{ migrationError }}
      </div>
      <div class="flex items-center flex-wrap gap-2">
        <button
          type="button"
          @click="confirmAdoptLegacyData"
          class="cl-btn-primary cl-touch-target md:min-h-0 px-3.5 py-2 md:py-1.5 rounded-control text-xs font-medium"
        >
          确认迁移数据
        </button>
        <button
          type="button"
          @click="confirmDiscardLegacyData"
          class="cl-btn-secondary cl-touch-target md:min-h-0 px-3.5 py-2 md:py-1.5 rounded-control text-xs font-medium"
        >
          丢弃旧数据
        </button>
      </div>
    </section>

    <div
      v-else-if="migrationNotice"
      role="status"
      class="cl-alert-success mb-4 px-3.5 py-2 rounded-inner border text-xs flex items-center justify-between gap-2"
    >
      <span class="break-words">{{ migrationNotice }}</span>
      <button
        type="button"
        @click="migrationNotice = ''"
        class="cl-btn-ghost cl-touch-target md:min-h-0 px-2 py-1 rounded-control underline font-medium shrink-0"
      >
        关闭
      </button>
    </div>

    <!-- 移动端/平板折叠概览条（置于三栏网格外侧，确保桌面端三栏顶部像素级平齐） -->
    <div class="xl:hidden mb-4 space-y-3">
      <button
        type="button"
        @click="showCompactOverview = !showCompactOverview"
        :aria-expanded="showCompactOverview"
        class="cl-card w-full min-h-[44px] px-3.5 py-2.5 rounded-inner flex items-center justify-between gap-2 text-left transition-colors hover:cl-border-strong"
      >
        <div class="flex items-center gap-2 min-w-0 text-xs">
          <CalendarIcon class="w-4 h-4 cl-accent-text shrink-0" aria-hidden="true" />
          <span class="font-medium cl-text cl-tabular shrink-0">{{ todayLabel }}</span>
          <span class="cl-text-muted">·</span>
          <span
            v-if="calendarStore.overview"
            class="truncate cl-tabular"
            :style="
              calendarStore.overview.overdue_count > 0
                ? { color: 'var(--cl-danger-text)', fontWeight: '500' }
                : undefined
            "
            :class="calendarStore.overview.overdue_count === 0 ? 'cl-text-secondary' : ''"
          >
            {{
              calendarStore.overview.pending_total > 0
                ? `待办 ${calendarStore.overview.pending_total} 项${calendarStore.overview.overdue_count > 0 ? `（逾期 ${calendarStore.overview.overdue_count}）` : ''}`
                : `近 ${calendarStore.overview.recent_days} 天记事 ${calendarStore.overview.past_stats.notes_last_7d} 篇`
            }}
          </span>
          <span v-else class="cl-text-muted truncate">日历与近期待办</span>
        </div>
        <span class="inline-flex items-center gap-1 text-[11px] font-medium cl-accent-text shrink-0">
          <span>{{ showCompactOverview ? '收起' : '日历与待办' }}</span>
          <ChevronDown
            class="w-3.5 h-3.5 transition-transform duration-150"
            :class="{ 'rotate-180': showCompactOverview }"
            aria-hidden="true"
          />
        </span>
      </button>

      <div
        v-if="showCompactOverview"
        class="grid grid-cols-1 md:grid-cols-2 gap-4 items-start"
      >
        <div class="lg:hidden min-w-0">
          <DualCalendar @select-date="showCompactOverview = false" />
        </div>
        <div class="min-w-0 md:col-span-1 lg:col-span-2">
          <HomeOverviewPanel @locate-note="showCompactOverview = false" />
        </div>
      </div>
    </div>

    <!-- 平衡三栏桌面工作台：左(月历+标签) | 中(固定快录+搜索+滚动时间流) | 右(待办与近期足迹) -->
    <div class="grid grid-cols-1 lg:grid-cols-[264px_minmax(0,1fr)] xl:grid-cols-[264px_minmax(0,1fr)_312px] gap-5 xl:gap-6 items-start">
      <!-- 左粘滞侧栏：紧凑月历 + 标签树（无大块留白空洞） -->
      <aside
        class="hidden lg:block lg:sticky lg:top-[72px] space-y-4 min-w-0"
        aria-label="月历与标签导航"
      >
        <DualCalendar />
        <TagTree />
      </aside>

      <!-- 中央主工作台：快录与搜索固定停靠顶部，与左右侧栏像素级齐平 -->
      <section class="min-w-0" aria-label="随手记事时间流">
        <!-- 顶部固定停靠区：快录框 + 搜索栏 + 激活筛选条 -->
        <div
          data-home-sticky-dock
          class="lg:sticky lg:top-[56px] z-20 lg:-mx-1.5 lg:px-1.5 lg:pt-4 lg:-mt-4 pb-3 space-y-2.5 bg-[var(--cl-bg-base)] border-b border-transparent lg:border-[var(--cl-border-subtle)]/70"
        >
          <!-- 快录输入区（顶部与左右侧栏严格平齐） -->
          <QuickCapture :auto-focus="false" />

          <!-- 搜索栏 + 移动端标签抽屉触发器 + 唯一激活筛选条 -->
          <div class="space-y-2">
          <div class="flex items-center gap-2">
            <form @submit.prevent="handleSearch" class="relative flex-1 min-w-0">
              <Search
                class="w-4 h-4 cl-text-muted absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
                aria-hidden="true"
              />
              <input
                v-model="keywordInput"
                type="text"
                aria-label="全文检索笔记关键词"
                placeholder="搜索笔记关键词..."
                class="w-full min-h-[44px] md:min-h-0 md:h-9 pl-9 pr-9 cl-input rounded-inner text-xs sm:text-[13px] outline-none"
              />
              <button
                v-if="keywordInput || notesStore.searchKeyword"
                type="button"
                @click="clearKeyword"
                aria-label="清空搜索词"
                class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 absolute right-1 top-1/2 -translate-y-1/2 rounded-control cl-text-muted hover:cl-text inline-flex items-center justify-center"
              >
                <X class="w-3.5 h-3.5" aria-hidden="true" />
              </button>
            </form>

            <!-- 移动端与平板端折叠标签筛选按钮 -->
            <button
              type="button"
              @click="showMobileTags = !showMobileTags"
              :aria-expanded="showMobileTags"
              aria-label="展开或收起标签筛选"
              class="lg:hidden cl-btn-secondary cl-touch-target shrink-0 min-h-[44px] md:min-h-0 md:h-9 px-3 rounded-inner text-xs font-medium inline-flex items-center gap-1.5"
              :class="showMobileTags || notesStore.selectedTag ? 'cl-accent-soft border-[color:var(--cl-accent)]' : ''"
            >
              <TagIcon class="w-3.5 h-3.5" aria-hidden="true" />
              <span>标签</span>
              <span
                v-if="notesStore.selectedTag"
                class="w-1.5 h-1.5 rounded-full"
                style="background-color: var(--cl-accent)"
                aria-hidden="true"
              ></span>
            </button>
          </div>

          <!-- 移动端标签抽屉（纯净移动文案，无桌面 Esc 提示） -->
          <div
            v-if="showMobileTags"
            role="region"
            aria-label="标签筛选面板"
            class="lg:hidden space-y-2"
          >
            <div class="flex items-center justify-between px-1">
              <span class="text-xs font-medium cl-text-muted">按标签筛选</span>
              <button
                type="button"
                @click="showMobileTags = false"
                aria-label="收起标签筛选"
                class="cl-btn-ghost cl-touch-target px-2 py-1 rounded-control text-xs cl-accent-text font-medium inline-flex items-center gap-1"
              >
                <span>完成</span>
              </button>
            </div>
            <TagTree @select="showMobileTags = false" />
          </div>

          <!-- 唯一权威激活筛选胶囊 -->
          <div v-if="hasActiveFilters" class="flex items-center flex-wrap gap-1.5 text-xs pt-0.5">
            <span
              v-if="notesStore.searchKeyword"
              class="cl-accent-soft inline-flex items-center gap-1 pl-2.5 pr-1 py-0.5 rounded-pill font-medium max-w-full"
            >
              <Search class="w-3 h-3 shrink-0" aria-hidden="true" />
              <span class="truncate max-w-[180px]">"{{ notesStore.searchKeyword }}"</span>
              <button
                type="button"
                @click="clearKeyword"
                aria-label="清除关键词筛选"
                class="cl-btn-ghost cl-touch-target md:w-5 md:h-5 rounded-pill inline-flex items-center justify-center"
              >
                <X class="w-3 h-3" aria-hidden="true" />
              </button>
            </span>

            <span
              v-if="notesStore.selectedTag"
              class="cl-accent-soft inline-flex items-center gap-1 pl-2.5 pr-1 py-0.5 rounded-pill font-medium max-w-full"
            >
              <span class="truncate max-w-[180px]">#{{ notesStore.selectedTag }}</span>
              <button
                type="button"
                @click="notesStore.setSelectedTag('')"
                aria-label="清除标签筛选"
                class="cl-btn-ghost cl-touch-target md:w-5 md:h-5 rounded-pill inline-flex items-center justify-center"
              >
                <X class="w-3 h-3" aria-hidden="true" />
              </button>
            </span>

            <span
              v-if="notesStore.selectedDate"
              class="cl-accent-soft inline-flex items-center gap-1 pl-2.5 pr-1 py-0.5 rounded-pill font-medium cl-tabular"
            >
              <CalendarIcon class="w-3 h-3 shrink-0" aria-hidden="true" />
              <span>{{ notesStore.selectedDate }}</span>
              <button
                type="button"
                @click="notesStore.setSelectedDate('')"
                aria-label="清除日期筛选"
                class="cl-btn-ghost cl-touch-target md:w-5 md:h-5 rounded-pill inline-flex items-center justify-center"
              >
                <X class="w-3 h-3" aria-hidden="true" />
              </button>
            </span>

            <button
              v-if="activeFilterCount > 1"
              type="button"
              @click="clearAllFilters"
              class="cl-btn-ghost cl-touch-target md:min-h-0 px-2 py-0.5 rounded-pill text-xs cl-text-muted hover:cl-text"
            >
              清除全部
            </button>
          </div>
          </div>
        </div>

        <!-- 下方滚动时间流（与固定停靠区保持清晰视觉节奏） -->
        <div class="pt-3.5 space-y-3.5">
        <!-- 网络恢复快捷提示横幅 -->
        <div
          v-if="showNetworkRestoredBanner"
          role="status"
          class="cl-alert-success px-3.5 py-2.5 rounded-inner border text-xs flex items-center justify-between flex-wrap gap-2"
        >
          <div class="flex items-center gap-2">
            <Wifi class="w-4 h-4 shrink-0" aria-hidden="true" />
            <span class="font-medium">网络已恢复</span>
          </div>
          <div class="flex items-center flex-wrap gap-2">
            <button
              type="button"
              @click="handleRefreshAfterOnline"
              :disabled="notesStore.loading"
              class="cl-btn-primary cl-touch-target md:min-h-0 px-3 py-1.5 md:py-1 rounded-control font-medium"
            >
              {{ notesStore.loading ? '刷新中...' : '刷新列表' }}
            </button>
            <button
              v-if="notesStore.outboxDrafts.length > 0"
              type="button"
              @click="handleSyncDraftsAfterOnline"
              :disabled="notesStore.syncingOutbox"
              class="cl-btn-secondary cl-touch-target md:min-h-0 px-3 py-1.5 md:py-1 rounded-control font-medium"
            >
              {{ notesStore.syncingOutbox ? '同步中...' : '同步草稿' }}
            </button>
            <button
              type="button"
              @click="dismissNetworkRestoredBanner"
              class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control inline-flex items-center justify-center"
              aria-label="关闭网络恢复提示"
            >
              <X class="w-3.5 h-3.5" aria-hidden="true" />
            </button>
          </div>
        </div>

        <!-- 深链定位失败提示横幅 -->
        <div
          v-if="deepLinkNotice"
          role="alert"
          class="cl-alert-warning px-3.5 py-2.5 rounded-inner border text-xs flex items-center justify-between gap-3"
        >
          <div class="flex items-center gap-2 min-w-0">
            <AlertTriangle class="w-4 h-4 shrink-0" aria-hidden="true" />
            <span class="break-words">{{ deepLinkNotice }}</span>
          </div>
          <button
            type="button"
            @click="deepLinkNotice = ''"
            class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control shrink-0 inline-flex items-center justify-center"
            aria-label="关闭深链提示"
          >
            <X class="w-3.5 h-3.5" aria-hidden="true" />
          </button>
        </div>

        <!-- 离线只读模式横幅 -->
        <div
          v-if="notesStore.offlineMode"
          role="status"
          class="cl-alert-info rounded-inner border px-3.5 py-2.5 text-xs space-y-0.5"
        >
          <div class="font-medium flex items-center gap-1.5">
            <WifiOff class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
            <span class="cl-tabular">离线只读模式（缓存于 {{ formatOfflineTimestamp(notesStore.offlineCachedAt) }}）</span>
          </div>
          <div class="opacity-90">
            当前展示最近一次联网缓存，修改/删除暂不可用；新内容可暂存至离线草稿箱。
          </div>
        </div>

        <!-- 离线草稿箱卡片（仅存在待发草稿时展示） -->
        <section
          v-if="notesStore.outboxDrafts.length > 0"
          aria-label="离线草稿箱"
          class="cl-card rounded-outer p-4 space-y-3"
        >
          <div class="flex items-center justify-between flex-wrap gap-2">
            <div class="flex items-center gap-2 text-xs font-semibold cl-text">
              <Inbox class="w-4 h-4 cl-accent-text shrink-0" aria-hidden="true" />
              <span class="cl-tabular">离线草稿箱（{{ notesStore.outboxDrafts.length }} 条待同步）</span>
            </div>
            <button
              type="button"
              @click="notesStore.syncOutboxDrafts()"
              :disabled="notesStore.syncingOutbox"
              class="cl-btn-primary cl-touch-target md:min-h-0 px-3 py-1.5 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
            >
              <CloudUpload
                class="w-3.5 h-3.5"
                :class="{ 'animate-pulse': notesStore.syncingOutbox }"
                aria-hidden="true"
              />
              <span>{{ notesStore.syncingOutbox ? '正在同步...' : '一键同步草稿' }}</span>
            </button>
          </div>

          <div
            v-if="notesStore.outboxSyncError"
            role="alert"
            class="cl-alert-danger px-3 py-2 rounded-control border text-xs break-words"
          >
            {{ notesStore.outboxSyncError }}
          </div>
          <div
            v-if="notesStore.outboxSyncNotice"
            role="status"
            class="cl-alert-success px-3 py-2 rounded-control border text-xs break-words"
          >
            {{ notesStore.outboxSyncNotice }}
          </div>

          <div class="divide-y cl-border-soft max-h-60 overflow-y-auto">
            <div
              v-for="draft in notesStore.outboxDrafts"
              :key="draft.localId"
              class="py-2.5 flex items-start justify-between gap-3"
            >
              <div class="min-w-0 flex-1 space-y-1">
                <p class="text-xs cl-text whitespace-pre-line break-words line-clamp-3">
                  {{ draft.rawContent }}
                </p>
                <div class="flex items-center flex-wrap gap-1.5 text-[11px] cl-text-muted cl-tabular">
                  <span>{{ formatOfflineTimestamp(draft.createdAt) }}</span>
                  <MoodBadge v-if="draft.mood" :mood="draft.mood" size="xs" />
                  <span
                    v-if="draft.unlockAt"
                    class="cl-alert-warning inline-flex items-center gap-1 px-1.5 py-0.5 rounded-pill text-[10px] border"
                  >
                    <Hourglass class="w-3 h-3" aria-hidden="true" />
                    <span>{{ formatOfflineTimestamp(draft.unlockAt) }}</span>
                  </span>
                </div>
              </div>

              <button
                type="button"
                @click="handleDeleteOutboxDraft(draft)"
                :disabled="notesStore.syncingOutbox"
                class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 shrink-0 rounded-control cl-text-muted hover:text-[var(--cl-danger-text)] inline-flex items-center justify-center"
                title="删除离线草稿"
                aria-label="删除离线草稿"
              >
                <Trash2 class="w-3.5 h-3.5" aria-hidden="true" />
              </button>
            </div>
          </div>
        </section>

        <!-- 草稿同步完成提示条 -->
        <div
          v-else-if="notesStore.outboxSyncNotice"
          role="status"
          class="cl-alert-success px-3.5 py-2 rounded-inner border text-xs flex items-center justify-between gap-2"
        >
          <span class="break-words">{{ notesStore.outboxSyncNotice }}</span>
          <button
            type="button"
            @click="notesStore.clearOutboxNotices()"
            class="cl-btn-ghost cl-touch-target md:min-h-0 px-2 py-0.5 rounded-control underline font-medium shrink-0"
          >
            关闭
          </button>
        </div>

        <!-- 列表统计与刷新栏 -->
        <div class="flex items-center justify-between px-1 text-xs cl-text-muted">
          <span class="cl-tabular">
            {{
              hasActiveFilters
                ? `筛选结果 ${notesStore.notes.length} / ${notesStore.total} 条`
                : `共 ${notesStore.total} 条记事`
            }}
          </span>
          <button
            type="button"
            @click="notesStore.fetchNotes()"
            :disabled="notesStore.loading"
            class="cl-btn-ghost cl-touch-target md:min-h-0 inline-flex items-center gap-1 px-2 py-1 rounded-control hover:cl-text"
          >
            <RefreshCw
              class="w-3.5 h-3.5"
              :class="{ 'animate-spin': notesStore.loading }"
              aria-hidden="true"
            />
            <span>{{ notesStore.loading ? '刷新中...' : '刷新' }}</span>
          </button>
        </div>

        <!-- 加载失败但已有卡片时的警告条 -->
        <div
          v-if="notesStore.errorMessage && notesStore.notes.length > 0"
          role="alert"
          class="cl-alert-warning rounded-inner border px-3.5 py-2.5 flex items-center justify-between flex-wrap gap-2 text-xs"
        >
          <div class="flex items-center gap-2 min-w-0">
            <AlertTriangle class="w-4 h-4 shrink-0" aria-hidden="true" />
            <span class="break-words">{{ notesStore.errorMessage }}</span>
          </div>
          <button
            type="button"
            @click="notesStore.retryFetch()"
            :disabled="notesStore.loading"
            class="cl-btn-secondary cl-touch-target md:min-h-0 px-3 py-1 rounded-control font-medium shrink-0"
          >
            重试加载
          </button>
        </div>

        <!-- 骨架屏加载态 -->
        <StatePanel
          v-if="notesStore.loading && notesStore.notes.length === 0"
          variant="loading"
          skeleton-kind="cards"
          :skeleton-count="3"
          title="正在加载笔记列表..."
        />

        <!-- 空白加载失败态 -->
        <StatePanel
          v-else-if="notesStore.errorMessage && notesStore.notes.length === 0"
          variant="error"
          title="加载笔记列表失败"
          :description="notesStore.errorMessage"
          action-label="重试加载"
          @action="notesStore.retryFetch()"
        />

        <!-- 空状态 -->
        <StatePanel
          v-else-if="!notesStore.loading && notesStore.notes.length === 0"
          variant="empty"
          :title="hasActiveFilters ? '没有匹配的记录' : '还没有记事'"
          :description="
            hasActiveFilters
              ? '当前筛选条件下暂无笔记，可尝试调整关键词或清除筛选条件。'
              : '在上方输入框写下一句话，AI 会自动帮你整理标签与待办。'
          "
          :action-label="hasActiveFilters ? '清除筛选并查看全部' : '立即记一条'"
          @action="hasActiveFilters ? clearAllFilters() : uiStore.requestFocusQuickCapture()"
        />

        <!-- 倒序笔记时间流 -->
        <div v-if="notesStore.notes.length > 0" class="space-y-3">
          <NoteCard
            v-for="note in notesStore.notes"
            :key="note.id"
            :note="note"
          />

          <div v-if="notesStore.notes.length < notesStore.total" class="pt-2 text-center">
            <button
              type="button"
              @click="notesStore.loadMore()"
              :disabled="notesStore.loading"
              class="cl-btn-secondary cl-touch-target md:min-h-0 px-5 py-2 rounded-inner text-xs font-medium cl-tabular inline-flex items-center justify-center gap-1.5"
            >
              <Loader2 v-if="notesStore.loading" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
              <span>
                {{
                  notesStore.loading
                    ? '正在加载...'
                    : `加载更多（${notesStore.notes.length} / ${notesStore.total}）`
                }}
              </span>
            </button>
          </div>
        </div>
        </div>
      </section>

      <!-- 右粘滞焦点栏（仅大屏 xl 展示）：待办提醒与近期足迹 -->
      <aside
        class="hidden xl:block xl:sticky xl:top-[72px] min-w-0"
        aria-label="近期待办与足迹侧栏"
      >
        <HomeOverviewPanel />
      </aside>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import {
  AlertTriangle,
  Calendar as CalendarIcon,
  ChevronDown,
  CloudUpload,
  Hourglass,
  Inbox,
  Loader2,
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
import { useDebouncedFn } from '../composables/useDebounce';
import {
  adoptLegacyOfflineData,
  discardLegacyOfflineData,
  formatOfflineTimestamp,
  getLegacyOfflineMigrationInfo,
  LegacyOfflineMigrationInfo,
  OutboxDraft,
} from '../utils/offlineCache';
import { consumePendingDeepLinkNoteId } from '../utils/nativeBridge';
import MoodBadge from '../components/ui/MoodBadge.vue';
import StatePanel from '../components/ui/StatePanel.vue';
import DualCalendar from '../components/DualCalendar.vue';
import HomeOverviewPanel from '../components/HomeOverviewPanel.vue';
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
const showCompactOverview = ref(false);
let syncingKeywordFromStore = false;

const todayLabel = computed(() => {
  const todayStr = calendarStore.overview?.today;
  if (todayStr) {
    const parts = todayStr.split('-');
    if (parts.length === 3) {
      return `${Number(parts[1])}月${Number(parts[2])}日`;
    }
  }
  const d = new Date();
  return `${d.getMonth() + 1}月${d.getDate()}日`;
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

const debouncedSearch = useDebouncedFn((val: string) => {
  const trimmed = val.trim();
  if (trimmed !== notesStore.searchKeyword) {
    notesStore.setSearchKeyword(trimmed);
  }
}, 320);

watch(
  () => notesStore.searchKeyword,
  (next) => {
    if (keywordInput.value.trim() !== next) {
      syncingKeywordFromStore = true;
      keywordInput.value = next;
      void nextTick(() => {
        syncingKeywordFromStore = false;
      });
    }
  }
);

watch(keywordInput, (val) => {
  if (syncingKeywordFromStore) return;
  debouncedSearch(val);
});

function handleSearch() {
  debouncedSearch.cancel();
  const trimmed = keywordInput.value.trim();
  if (trimmed !== notesStore.searchKeyword) {
    notesStore.setSearchKeyword(trimmed);
  }
}

function clearKeyword() {
  debouncedSearch.cancel();
  syncingKeywordFromStore = true;
  keywordInput.value = '';
  void nextTick(() => {
    syncingKeywordFromStore = false;
  });
  if (notesStore.searchKeyword) {
    notesStore.setSearchKeyword('');
  }
}

function clearAllFilters() {
  const prev = {
    date: notesStore.selectedDate,
    tag: notesStore.selectedTag,
    keyword: notesStore.searchKeyword,
  };
  debouncedSearch.cancel();
  syncingKeywordFromStore = true;
  keywordInput.value = '';
  void nextTick(() => {
    syncingKeywordFromStore = false;
  });
  notesStore.clearFilters();

  if (prev.date || prev.tag || prev.keyword) {
    uiStore.pushToast({
      type: 'info',
      message: '已清除筛选条件',
      actionLabel: '撤销',
      onAction: async () => {
        debouncedSearch.cancel();
        syncingKeywordFromStore = true;
        keywordInput.value = prev.keyword;
        notesStore.$patch({
          selectedDate: prev.date,
          selectedTag: prev.tag,
          searchKeyword: prev.keyword,
          page: 1,
        });
        await nextTick();
        syncingKeywordFromStore = false;
        await notesStore.fetchNotes();
      },
    });
  }
}

function handleDeleteOutboxDraft(draft: OutboxDraft) {
  const snapshot = {
    rawContent: draft.rawContent,
    mood: draft.mood,
    unlockAt: draft.unlockAt,
  };
  notesStore.deleteOutboxDraft(draft.localId);
  uiStore.pushToast({
    type: 'info',
    message: '已删除离线草稿',
    actionLabel: '撤销',
    onAction: () => {
      notesStore.saveToOutbox(snapshot);
    },
  });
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

function handleDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && showMobileTags.value) {
    showMobileTags.value = false;
  }
}

async function handleRefreshAfterOnline() {
  await notesStore.fetchNotes();
  calendarStore.refreshAllLinkedStats();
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
  void uiStore.openConfirm({
    title: '确认丢弃旧数据',
    message: '丢弃后旧版本地未分域离线草稿与缓存将被永久清除，无法恢复。',
    confirmLabel: '确认丢弃旧数据',
    cancelLabel: '保留旧数据',
    variant: 'warning',
    onConfirm: () => {
      discardLegacyOfflineData(authStore.email);
      legacyMigrationInfo.value = null;
      migrationNotice.value = '已丢弃旧版本地离线数据';
    },
  });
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
      el.classList.remove('cl-note-highlight');
      void el.offsetWidth;
      el.classList.add('cl-note-highlight');
      setTimeout(() => {
        el.classList.remove('cl-note-highlight');
      }, 2400);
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
    document.addEventListener('keydown', handleDocumentKeydown);
  }
  refreshLegacyMigrationInfo();
  notesStore.loadOutbox();
  if (!calendarStore.overviewLoading) {
    void calendarStore.fetchOverview();
  }
  await notesStore.fetchNotes();
  void calendarStore.fetchTags();

  const targetNoteId =
    (typeof route.query.note_id === 'string' ? route.query.note_id : '') ||
    uiStore.highlightNoteId ||
    consumePendingDeepLinkNoteId();
  if (targetNoteId) {
    await focusNoteById(targetNoteId);
  }
});

onBeforeUnmount(() => {
  debouncedSearch.cancel();
  if (typeof window !== 'undefined') {
    window.removeEventListener('online', handleWindowOnline);
    window.removeEventListener('offline', handleWindowOffline);
    document.removeEventListener('keydown', handleDocumentKeydown);
  }
});
</script>
