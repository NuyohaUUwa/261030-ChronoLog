<template>
  <div class="max-w-[1260px] mx-auto px-3 sm:px-6 pt-4 sm:pt-6 pb-8 space-y-5">
    <PageHeader
      title="AI 复盘"
      subtitle="数据诊断 · 策略聚焦 · 行动闭环，让每一次回顾真正驱动改变"
    >
      <template #meta>
        <span
          v-if="reviewsStore.total > 0"
          class="px-2.5 py-0.5 rounded-pill text-xs cl-subtle cl-text-secondary cl-tabular"
        >
          {{ reviewsStore.total }} 份归档
        </span>
        <span
          v-if="cadenceBadgeText"
          class="px-2.5 py-0.5 rounded-pill text-xs cl-tabular font-medium"
          :class="cadenceNeedsReview ? 'cl-alert-warning border' : 'cl-accent-soft cl-accent-text'"
        >
          {{ cadenceBadgeText }}
        </span>
      </template>

      <template #actions>
        <button
          type="button"
          @click="studioExpanded = !studioExpanded"
          :aria-expanded="studioExpanded"
          class="cl-btn-secondary cl-touch-target sm:min-h-0 sm:h-8 px-3 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
        >
          <Sparkles class="w-3.5 h-3.5 cl-accent-text" aria-hidden="true" />
          <span>{{ studioExpanded ? '收起生成区' : '新建复盘' }}</span>
        </button>
        <button
          type="button"
          @click="showGuide = !showGuide"
          :aria-expanded="showGuide"
          class="cl-btn-ghost cl-touch-target sm:min-h-0 sm:h-8 px-2.5 rounded-control text-xs font-medium cl-text-muted hover:cl-text inline-flex items-center gap-1.5"
        >
          <HelpCircle class="w-3.5 h-3.5" aria-hidden="true" />
          <span>{{ showGuide ? '收起方法' : '复盘方法' }}</span>
        </button>
      </template>
    </PageHeader>

    <!-- 按需展开的高效复盘方法论卡（默认收起） -->
    <section
      v-if="showGuide"
      aria-label="高效复盘方法指引"
      class="cl-card rounded-outer p-4 space-y-2.5"
    >
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-xs font-semibold cl-text">高杠杆复盘三步法（数据 → 洞察 → 行动）</h2>
        <button
          type="button"
          @click="showGuide = false"
          aria-label="关闭复盘方法"
          class="cl-btn-ghost cl-touch-target md:w-6 md:h-6 rounded-control cl-text-muted hover:cl-text inline-flex items-center justify-center"
        >
          <X class="w-3.5 h-3.5" aria-hidden="true" />
        </button>
      </div>
      <ol class="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
        <li class="flex items-start gap-2.5 min-w-0">
          <span class="w-5 h-5 rounded-pill cl-accent-soft text-[11px] font-semibold cl-tabular shrink-0 inline-flex items-center justify-center mt-0.5">1</span>
          <div class="min-w-0">
            <div class="font-medium cl-text">先看周期素材脉搏</div>
            <p class="text-[11px] cl-text-muted mt-0.5 leading-relaxed">
              切换范围时自动汇总笔记量、待办闭环率与高频标签，先定位问题再生成，避免空泛流水账。
            </p>
          </div>
        </li>
        <li class="flex items-start gap-2.5 min-w-0">
          <span class="w-5 h-5 rounded-pill cl-accent-soft text-[11px] font-semibold cl-tabular shrink-0 inline-flex items-center justify-center mt-0.5">2</span>
          <div class="min-w-0">
            <div class="font-medium cl-text">叠加策略聚焦透镜</div>
            <p class="text-[11px] cl-text-muted mt-0.5 leading-relaxed">
              用 KPT、卡点拆解、300 字团队周报等透镜定向追问；未解封时光胶囊自动隔离保护隐私。
            </p>
          </div>
        </li>
        <li class="flex items-start gap-2.5 min-w-0">
          <span class="w-5 h-5 rounded-pill cl-accent-soft text-[11px] font-semibold cl-tabular shrink-0 inline-flex items-center justify-center mt-0.5">3</span>
          <div class="min-w-0">
            <div class="font-medium cl-text">把结论一键转入行动</div>
            <p class="text-[11px] cl-text-muted mt-0.5 leading-relaxed">
              阅读器自动解析下一步行动清单，1 键转入新记事或排入大日历，告别「复盘完就忘」。
            </p>
          </div>
        </li>
      </ol>
    </section>

    <!-- 策略复盘生成工坊（可按需收起以专注阅读/落地） -->
    <section
      v-if="studioExpanded"
      aria-label="生成新复盘"
      class="cl-card rounded-outer p-4 sm:p-5 space-y-3.5"
    >
      <!-- 第一行：时间范围 + 标签选择 + 3 套目标导向模板 -->
      <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-2.5">
        <div class="flex items-center flex-wrap gap-2 min-w-0">
          <div
            class="grid grid-cols-4 sm:inline-flex items-center w-full sm:w-auto rounded-inner cl-subtle p-0.5 gap-0.5"
            role="group"
            aria-label="复盘时间范围"
          >
            <button
              v-for="preset in RANGE_PRESETS"
              :key="preset.id"
              type="button"
              @click="selectRangePreset(preset.id)"
              :aria-pressed="rangePreset === preset.id"
              class="cl-touch-target sm:min-h-0 sm:h-8 px-2 sm:px-3 rounded-control text-xs font-medium transition-all"
              :class="
                rangePreset === preset.id
                  ? 'cl-card-solid cl-text'
                  : 'cl-text-muted hover:cl-text'
              "
            >
              {{ preset.label }}
            </button>
          </div>

          <div v-if="rangePreset === 'custom'" class="flex items-center gap-1.5 flex-wrap w-full sm:w-auto">
            <input
              v-model="customStartDate"
              type="date"
              aria-label="开始日期"
              class="min-w-0 flex-1 sm:flex-initial h-11 sm:h-9 px-2.5 cl-input rounded-control text-xs font-mono cl-tabular outline-none"
            />
            <span class="text-xs cl-text-muted">至</span>
            <input
              v-model="customEndDate"
              type="date"
              aria-label="结束日期"
              class="min-w-0 flex-1 sm:flex-initial h-11 sm:h-9 px-2.5 cl-input rounded-control text-xs font-mono cl-tabular outline-none"
            />
          </div>

          <div class="flex items-center gap-1.5 min-w-0 w-full sm:w-auto">
            <label for="review-tag-select" class="sr-only">按标签筛选复盘素材</label>
            <SelectMenu
              id="review-tag-select"
              v-model="selectedTag"
              :options="tagSelectOptions"
              aria-label="按标签筛选复盘素材"
              size="sm"
            />
          </div>
        </div>

        <!-- 3 套结果导向模板切换 -->
        <div
          class="grid grid-cols-3 sm:inline-flex items-center w-full sm:w-auto sm:self-start lg:self-auto rounded-inner cl-subtle p-0.5 gap-0.5 shrink-0"
          role="radiogroup"
          aria-label="复盘模板"
        >
          <button
            v-for="tpl in TEMPLATE_OPTIONS"
            :key="tpl.id"
            type="button"
            role="radio"
            :aria-checked="selectedTemplate === tpl.id"
            :title="tpl.desc"
            @click="selectedTemplate = tpl.id"
            class="cl-touch-target sm:min-h-0 sm:h-8 px-2 sm:px-3 rounded-control text-xs font-medium inline-flex items-center justify-center gap-1.5 transition-all"
            :class="
              selectedTemplate === tpl.id
                ? 'cl-card-solid cl-text'
                : 'cl-text-muted hover:cl-text'
            "
          >
            <component
              :is="tpl.icon"
              class="w-3.5 h-3.5 shrink-0"
              :class="selectedTemplate === tpl.id ? 'cl-accent-text' : ''"
              aria-hidden="true"
            />
            <span class="truncate">{{ tpl.label }}</span>
          </button>
        </div>
      </div>

      <!-- 实时周期素材脉搏条（生成前先诊断，杜绝盲目生成） -->
      <div
        data-review-scope-pulse
        class="rounded-inner cl-subtle px-3.5 py-2.5 flex flex-wrap items-center justify-between gap-x-4 gap-y-2 text-xs"
      >
        <div v-if="scopePulseLoading && !scopePulse" class="flex items-center gap-2 cl-text-muted">
          <Loader2 class="w-3.5 h-3.5 animate-spin cl-accent-text" aria-hidden="true" />
          <span>正在盘点 {{ resolvedRangeText }} 区间素材...</span>
        </div>

        <template v-else-if="scopePulse">
          <div class="flex items-center flex-wrap gap-x-3 gap-y-1.5 min-w-0 cl-tabular">
            <span class="inline-flex items-center gap-1.5 font-semibold cl-text">
              <Activity class="w-3.5 h-3.5 cl-accent-text shrink-0" aria-hidden="true" />
              <span>{{ resolvedRangeText }}</span>
            </span>

            <span
              v-if="scopePulse.summary.total_notes === 0"
              class="font-medium"
              style="color: var(--cl-warning-text)"
            >
              该区间暂无记事，建议切换「本周 / 本月」或先记录后再复盘
            </span>

            <template v-else>
              <span class="cl-text-secondary">
                <strong class="cl-text">{{ scopePulse.summary.total_notes }}</strong> 篇笔记
                <span class="cl-text-muted">（活跃 {{ scopePulse.summary.active_days }}/{{ scopePulse.span_days }} 天）</span>
              </span>

              <span v-if="scopePulse.summary.reminders_total > 0" class="cl-text-secondary">
                待办闭环
                <strong
                  :style="{
                    color:
                      scopePulse.summary.completion_rate >= 70
                        ? 'var(--cl-accent-text)'
                        : 'var(--cl-warning-text)',
                  }"
                >
                  {{ scopePulse.summary.reminders_completed }}/{{ scopePulse.summary.reminders_total }}
                </strong>
                <span class="cl-text-muted">（{{ Math.round(scopePulse.summary.completion_rate) }}%）</span>
              </span>

              <span v-if="scopePulseTopTags.length > 0" class="hidden md:inline-flex items-center gap-1">
                <span class="cl-text-muted">高频：</span>
                <button
                  v-for="tg in scopePulseTopTags"
                  :key="tg.tag"
                  type="button"
                  @click="selectedTag = selectedTag === tg.tag ? '' : tg.tag"
                  class="px-1.5 py-0.5 rounded-pill text-[11px] transition-colors"
                  :class="
                    selectedTag === tg.tag
                      ? 'cl-accent-soft cl-accent-text font-medium'
                      : 'cl-card-solid cl-text-secondary hover:cl-text'
                  "
                  :title="`点击按 #${tg.tag} 聚焦复盘`"
                >
                  #{{ tg.tag }}
                </button>
              </span>
            </template>
          </div>

          <!-- 智能策划提示：若本周期有未完待办，一键注入卡点拆解透镜 -->
          <button
            v-if="scopePulse.summary.reminders_pending > 0 && !isChipApplied(PENDING_BLOCK_LENS)"
            type="button"
            @click="applyQuickPromptChip(PENDING_BLOCK_LENS)"
            class="cl-btn-ghost px-2 py-0.5 rounded-control text-[11px] font-medium cl-accent-text hover:underline inline-flex items-center gap-1 shrink-0"
          >
            <Target class="w-3 h-3" aria-hidden="true" />
            <span>发现 {{ scopePulse.summary.reminders_pending }} 项未完待办 · 一键拆解卡点</span>
          </button>
        </template>

        <div v-else class="cl-text-muted">
          当前范围：{{ resolvedRangeText }} · {{ activeTemplateMeta.desc }}
        </div>
      </div>

      <!-- 第二行：补充聚焦输入 + 生成主按钮 + 策略聚焦透镜 -->
      <div class="space-y-2.5">
        <div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
          <div class="relative flex-1 min-w-0">
            <input
              v-model="customPrompt"
              type="text"
              maxlength="300"
              aria-label="补充聚焦要求"
              @keydown.enter.prevent="handleGenerate"
              :placeholder="`补充策略焦点（可选 · ${activeTemplateMeta.outcomeHint}）`"
              class="w-full h-11 sm:h-9 px-3.5 cl-input rounded-control text-xs outline-none"
            />
          </div>

          <button
            type="button"
            @click="handleGenerate"
            :disabled="reviewsStore.generating || (scopePulse !== null && scopePulse.summary.total_notes === 0)"
            class="cl-btn-primary cl-touch-target sm:min-h-0 sm:h-9 px-4 rounded-control text-xs font-medium inline-flex items-center justify-center gap-1.5 shrink-0"
          >
            <Loader2 v-if="reviewsStore.generating" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
            <Sparkles v-else class="w-3.5 h-3.5" aria-hidden="true" />
            <span>{{ reviewsStore.generating ? '正在提炼洞察...' : '生成复盘' }}</span>
          </button>
        </div>

        <div class="flex items-center flex-wrap gap-1.5">
          <span class="text-[11px] cl-text-muted shrink-0">策略透镜：</span>
          <button
            v-for="lens in STRATEGIC_LENSES"
            :key="lens.prompt"
            type="button"
            @click="applyQuickPromptChip(lens.prompt)"
            :title="lens.prompt"
            class="cl-touch-target sm:min-h-0 px-2.5 py-1 rounded-pill text-[11px] font-medium transition-colors"
            :class="
              isChipApplied(lens.prompt)
                ? 'cl-accent-soft cl-accent-text'
                : 'cl-subtle cl-text-secondary hover:cl-text'
            "
          >
            {{ lens.label }}
          </button>
        </div>
      </div>

      <!-- 生成错误提示 -->
      <div
        v-if="generateError"
        role="alert"
        class="cl-alert-danger px-3.5 py-2.5 rounded-control border text-xs flex items-center justify-between gap-2"
      >
        <div class="flex items-center gap-1.5 min-w-0">
          <AlertCircle class="w-4 h-4 shrink-0" aria-hidden="true" />
          <span class="break-words">{{ generateError }}</span>
        </div>
        <button
          type="button"
          @click="generateError = ''"
          aria-label="关闭错误提示"
          class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control flex items-center justify-center shrink-0"
        >
          <X class="w-3.5 h-3.5" aria-hidden="true" />
        </button>
      </div>
    </section>

    <!-- 主工作区：左侧归档目录 + 右侧编辑级阅读器与行动落地闭环 -->
    <section
      aria-label="复盘归档与阅读"
      class="grid grid-cols-1 lg:grid-cols-[308px_minmax(0,1fr)] gap-5 items-start"
    >
      <!-- 左侧：历史复盘归档 -->
      <aside
        class="cl-card rounded-outer overflow-hidden min-w-0 lg:sticky lg:top-[72px]"
        :class="mobilePane === 'reader' ? 'hidden lg:block' : 'block'"
      >
        <div class="px-4 py-3 border-b cl-border-soft space-y-2.5">
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-1.5">
              <h2 class="text-[13px] font-semibold cl-text">历史归档</h2>
              <span class="text-[11px] cl-text-muted cl-tabular">{{ reviewsStore.total }}</span>
            </div>
            <button
              type="button"
              @click="reviewsStore.fetchReviews()"
              :disabled="reviewsStore.loading"
              class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control flex items-center justify-center cl-text-muted hover:cl-text transition-colors"
              title="刷新归档列表"
              aria-label="刷新归档列表"
            >
              <RefreshCw
                class="w-3.5 h-3.5"
                :class="{ 'animate-spin': reviewsStore.loading }"
                aria-hidden="true"
              />
            </button>
          </div>

          <div v-if="reviewsStore.reviews.length > 0" class="relative">
            <label for="review-archive-search" class="sr-only">搜索复盘归档</label>
            <Search
              class="w-3.5 h-3.5 cl-text-muted absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none"
              aria-hidden="true"
            />
            <input
              id="review-archive-search"
              v-model="archiveSearch"
              type="search"
              placeholder="搜索标题、标签或日期..."
              class="w-full min-h-[44px] md:min-h-0 md:h-8 pl-8 pr-8 cl-input rounded-control text-xs outline-none"
            />
            <button
              v-if="archiveSearch"
              type="button"
              @click="archiveSearch = ''"
              aria-label="清除归档搜索"
              class="cl-btn-ghost cl-touch-target md:w-6 md:h-6 absolute right-1 top-1/2 -translate-y-1/2 rounded-control flex items-center justify-center cl-text-muted hover:cl-text"
            >
              <X class="w-3 h-3" aria-hidden="true" />
            </button>
          </div>
        </div>

        <div v-if="reviewsStore.loading && reviewsStore.reviews.length === 0" class="p-3">
          <StatePanel
            variant="loading"
            skeleton-kind="list"
            :skeleton-count="4"
            title="正在加载复盘归档..."
          />
        </div>

        <div v-else-if="reviewsStore.errorMessage && reviewsStore.reviews.length === 0" class="p-3">
          <StatePanel
            variant="error"
            title="复盘归档加载失败"
            :description="reviewsStore.errorMessage"
            action-label="重试加载"
            @action="reviewsStore.fetchReviews()"
          />
        </div>

        <div v-else-if="reviewsStore.reviews.length === 0" class="p-6 text-center space-y-1">
          <p class="text-xs font-medium cl-text-secondary">暂无复盘归档</p>
          <p class="text-[11px] cl-text-muted leading-relaxed">
            在上方选好区间并点击「生成复盘」，开始建立你的复盘复利库
          </p>
        </div>

        <div v-else-if="filteredArchives.length === 0" class="p-6 text-center space-y-2">
          <p class="text-xs cl-text-muted">未找到匹配的复盘</p>
          <button
            type="button"
            @click="archiveSearch = ''"
            class="cl-btn-ghost cl-touch-target md:min-h-0 px-2.5 py-1 rounded-control text-xs cl-accent-text hover:underline"
          >
            清除搜索
          </button>
        </div>

        <div v-else class="divide-y cl-border-soft max-h-[min(66vh,580px)] overflow-y-auto">
          <button
            v-for="item in visibleArchives"
            :key="item.id"
            type="button"
            @click="selectArchiveItem(item.id)"
            :aria-current="activeReview?.id === item.id ? 'true' : undefined"
            class="cl-touch-target md:min-h-0 w-full text-left px-4 py-3 transition-colors space-y-1.5"
            :class="
              activeReview?.id === item.id
                ? 'cl-accent-soft'
                : 'cl-hover-surface'
            "
          >
            <div class="flex items-start justify-between gap-2">
              <span
                class="text-[13px] font-medium leading-snug line-clamp-1"
                :class="activeReview?.id === item.id ? 'cl-accent-text font-semibold' : 'cl-text'"
              >
                {{ item.title || templateLabel(item.template) }}
              </span>
              <span class="shrink-0 text-[10px] px-1.5 py-0.5 rounded-pill cl-subtle cl-text-secondary font-medium">
                {{ templateLabel(item.template) }}
              </span>
            </div>

            <div class="flex items-center flex-wrap gap-1.5 text-[11px] cl-text-muted cl-tabular">
              <span>{{ formatDateRange(item.start_date, item.end_date) }}</span>
              <span
                v-if="item.tag"
                class="px-1.5 py-0.5 rounded-pill cl-subtle cl-text-secondary truncate max-w-[120px]"
              >
                #{{ item.tag }}
              </span>
            </div>

            <div class="flex items-center justify-between text-[11px] cl-text-muted cl-tabular">
              <span>{{ item.note_count }} 笔记 · 闭环 {{ formatCompletionShort(item) }}</span>
              <span>{{ formatShortDateTime(item.updated_at || item.created_at) }}</span>
            </div>
          </button>

          <div v-if="visibleArchives.length < filteredArchives.length" class="p-3 text-center">
            <button
              type="button"
              @click="showMoreArchives"
              class="cl-btn-secondary cl-touch-target md:min-h-0 w-full px-3.5 py-2 rounded-control text-xs font-medium cl-tabular"
            >
              显示更多归档（{{ visibleArchives.length }} / {{ filteredArchives.length }}）
            </button>
          </div>
        </div>
      </aside>

      <!-- 右侧：周期成效卡 + 编辑级文档阅读器 + 行动落地闭环引擎 -->
      <article
        ref="readerPanelRef"
        class="cl-card rounded-outer overflow-hidden min-w-0"
        :class="mobilePane === 'list' ? 'hidden lg:block' : 'block'"
      >
        <div class="lg:hidden border-b cl-border-soft px-3 py-1.5">
          <button
            type="button"
            @click="backToArchiveList"
            class="cl-btn-ghost cl-touch-target w-full justify-start px-2.5 py-2 rounded-control text-xs sm:text-sm font-medium cl-accent-text inline-flex items-center gap-1.5"
          >
            <ArrowLeft class="w-4 h-4 shrink-0" aria-hidden="true" />
            <span>返回归档列表</span>
          </button>
        </div>

        <div v-if="!activeReview" class="p-6 sm:p-10">
          <StatePanel
            variant="empty"
            title="选择或生成一份复盘"
            description="系统会自动盘点周期数据、提炼核心结论与卡点，并把下一步行动项一键转入你的记事与日程。"
          />
        </div>

        <template v-else>
          <!-- 精炼文档页眉 + 周期成效量化栏 -->
          <header class="px-5 sm:px-8 pt-6 pb-4 border-b cl-border-soft space-y-4">
            <div class="flex items-start justify-between gap-3 flex-wrap">
              <div class="min-w-0 flex-1 space-y-1.5">
                <h2 class="text-lg sm:text-xl font-semibold tracking-[-0.02em] cl-text leading-snug break-words">
                  {{ activeReview.title || templateLabel(activeReview.template) }}
                </h2>

                <div class="flex items-center flex-wrap gap-x-2.5 gap-y-1 text-xs cl-text-muted cl-tabular">
                  <span class="px-2 py-0.5 rounded-pill cl-accent-soft font-medium">
                    {{ templateLabel(activeReview.template) }}
                  </span>
                  <span
                    v-if="activeReview.tag"
                    class="px-2 py-0.5 rounded-pill cl-subtle cl-text-secondary truncate max-w-[160px]"
                  >
                    #{{ activeReview.tag }}
                  </span>
                  <span>更新于 {{ formatFullDateTime(activeReview.updated_at || activeReview.created_at) }}</span>
                </div>
              </div>

              <div class="flex items-center gap-1 shrink-0 flex-wrap">
                <button
                  type="button"
                  @click="copyActiveMarkdown"
                  :aria-label="copied ? '已复制复盘 Markdown' : '复制复盘 Markdown'"
                  class="cl-btn-secondary cl-touch-target sm:min-h-0 sm:h-8 px-2.5 rounded-control text-xs font-medium inline-flex items-center gap-1"
                >
                  <Check v-if="copied" class="w-3.5 h-3.5 cl-accent-text" aria-hidden="true" />
                  <Copy v-else class="w-3.5 h-3.5" aria-hidden="true" />
                  <span>{{ copied ? '已复制' : '复制' }}</span>
                </button>

                <button
                  type="button"
                  @click="exportActiveMarkdown"
                  title="导出为 .md 文件"
                  aria-label="导出为 Markdown 文件"
                  class="cl-btn-ghost cl-touch-target sm:min-h-0 sm:h-8 px-2.5 rounded-control text-xs font-medium cl-text-muted hover:cl-text inline-flex items-center gap-1"
                >
                  <Download class="w-3.5 h-3.5" aria-hidden="true" />
                  <span class="hidden sm:inline">导出</span>
                </button>

                <button
                  v-if="!isEditing"
                  type="button"
                  @click="startEdit"
                  :disabled="isActiveBusy"
                  title="微调编辑标题与正文"
                  aria-label="微调编辑"
                  class="cl-btn-ghost cl-touch-target sm:min-h-0 sm:h-8 px-2.5 rounded-control text-xs font-medium cl-text-muted hover:cl-text inline-flex items-center gap-1"
                >
                  <Pencil class="w-3.5 h-3.5" aria-hidden="true" />
                  <span>编辑</span>
                </button>

                <button
                  type="button"
                  @click="handleRegenerate"
                  :disabled="isActiveBusy || isEditing"
                  title="使用相同时间范围、模板与补充要求重新生成"
                  aria-label="同条件重新生成"
                  class="cl-btn-ghost cl-touch-target sm:min-h-0 sm:h-8 px-2.5 rounded-control text-xs font-medium cl-text-muted hover:cl-text inline-flex items-center gap-1"
                >
                  <RefreshCw
                    class="w-3.5 h-3.5"
                    :class="{ 'animate-spin': isRegeneratingActive }"
                    aria-hidden="true"
                  />
                  <span>{{ isRegeneratingActive ? '重生成中' : '重生成' }}</span>
                </button>

                <button
                  type="button"
                  @click="startDeleteConfirm"
                  :disabled="isActiveBusy"
                  title="删除这份复盘归档"
                  aria-label="删除复盘"
                  class="cl-btn-ghost cl-touch-target sm:min-h-0 sm:h-8 sm:w-8 rounded-control flex items-center justify-center cl-text-muted hover:text-[var(--cl-danger-text)] hover:bg-[var(--cl-danger-bg)]"
                >
                  <Trash2 class="w-3.5 h-3.5" aria-hidden="true" />
                </button>
              </div>
            </div>

            <!-- 周期成效量化条（一图看清周期产出与待办闭环率） -->
            <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 pt-3 border-t cl-border-soft">
              <div class="min-w-0">
                <div class="text-[11px] cl-text-muted">复盘跨度</div>
                <div class="mt-0.5 text-sm font-semibold cl-text cl-tabular truncate">
                  {{ activeSpanDays }} 天
                </div>
              </div>
              <div class="min-w-0">
                <div class="text-[11px] cl-text-muted">纳入素材</div>
                <div class="mt-0.5 text-sm font-semibold cl-text cl-tabular">
                  {{ activeReview.note_count }} <span class="text-[11px] font-normal cl-text-muted">篇笔记</span>
                </div>
              </div>
              <div class="min-w-0">
                <div class="text-[11px] cl-text-muted">待办闭环</div>
                <div class="mt-0.5 flex items-center gap-2">
                  <span class="text-sm font-semibold cl-tabular" :class="activeTodoTotal > 0 ? 'cl-accent-text' : 'cl-text-muted'">
                    {{ activeTodoTotal > 0 ? `${activeTodoRate}%` : '无待办' }}
                  </span>
                  <span v-if="activeTodoTotal > 0" class="text-[11px] cl-text-muted cl-tabular">
                    {{ activeReview.todo_completed_count }}/{{ activeTodoTotal }}
                  </span>
                </div>
                <div v-if="activeTodoTotal > 0" class="mt-1 h-1.5 rounded-pill cl-subtle overflow-hidden">
                  <div
                    class="h-full rounded-pill transition-all duration-300"
                    :style="{
                      width: `${activeTodoRate}%`,
                      backgroundColor: activeTodoRate >= 60 ? 'var(--cl-accent-solid)' : 'var(--cl-warning-text)',
                    }"
                  ></div>
                </div>
              </div>
              <div class="min-w-0">
                <div class="text-[11px] cl-text-muted">提取行动项</div>
                <div class="mt-0.5 text-sm font-semibold cl-text cl-tabular">
                  {{ extractedActions.length }} <span class="text-[11px] font-normal cl-text-muted">条待落地</span>
                </div>
              </div>
            </div>

            <div v-if="activeReview.custom_prompt" class="text-xs cl-text-muted break-words">
              策略透镜：{{ activeReview.custom_prompt }}
            </div>
          </header>

          <!-- 操作错误提示 -->
          <div
            v-if="readerError"
            role="alert"
            class="cl-alert-danger mx-5 sm:mx-8 mt-4 px-3.5 py-2.5 rounded-control border text-xs flex items-center justify-between gap-2"
          >
            <div class="flex items-center gap-1.5 min-w-0">
              <AlertCircle class="w-4 h-4 shrink-0" aria-hidden="true" />
              <span class="break-words">{{ readerError }}</span>
            </div>
            <button
              type="button"
              @click="readerError = ''"
              aria-label="关闭错误提示"
              class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control flex items-center justify-center shrink-0"
            >
              <X class="w-3.5 h-3.5" aria-hidden="true" />
            </button>
          </div>

          <!-- 行内微调编辑表单 -->
          <div v-if="isEditing" class="p-5 sm:p-8 space-y-4">
            <div>
              <label for="review-edit-title" class="block text-xs font-medium cl-text-secondary mb-1.5">
                复盘标题
              </label>
              <input
                id="review-edit-title"
                v-model="editTitle"
                type="text"
                maxlength="160"
                class="w-full h-10 px-3.5 cl-input rounded-control text-sm outline-none"
                placeholder="输入复盘标题..."
              />
            </div>

            <div>
              <label for="review-edit-content" class="block text-xs font-medium cl-text-secondary mb-1.5">
                Markdown 正文（使用 `- [ ] 行动项` 可自动纳入下方行动落地闭环）
              </label>
              <textarea
                id="review-edit-content"
                v-model="editContent"
                rows="16"
                class="w-full px-3.5 py-2.5 cl-input rounded-control text-sm font-mono leading-relaxed outline-none resize-y"
                placeholder="编辑复盘 Markdown 内容..."
              ></textarea>
            </div>

            <div class="flex items-center justify-end gap-2 pt-1">
              <button
                type="button"
                @click="cancelEdit"
                :disabled="isSavingActive"
                class="cl-btn-secondary cl-touch-target md:min-h-0 px-3.5 py-2 rounded-control text-xs font-medium"
              >
                取消编辑
              </button>
              <button
                type="button"
                @click="handleSaveEdit"
                :disabled="isSavingActive"
                class="cl-btn-primary cl-touch-target md:min-h-0 px-4 py-2 rounded-control text-xs font-medium inline-flex items-center justify-center gap-1.5"
              >
                <Loader2 v-if="isSavingActive" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
                <span>{{ isSavingActive ? '正在保存...' : '保存更改' }}</span>
              </button>
            </div>
          </div>

          <!-- 阅读主体 + 底部行动落地闭环引擎 -->
          <div v-else class="px-5 sm:px-8 py-6 space-y-6">
            <div
              v-if="isRegeneratingActive"
              class="cl-alert-info inline-flex items-center gap-2 px-3 py-1.5 rounded-control border text-xs"
            >
              <Loader2 class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
              <span>正在基于原条件重新生成复盘内容...</span>
            </div>

            <div
              v-if="renderedActiveContent"
              class="prose prose-sm cl-prose break-words"
              v-html="renderedActiveContent"
            ></div>
            <p v-else class="text-xs cl-text-muted">暂无正文内容</p>

            <!-- ================= 行动落地闭环引擎 ================= -->
            <section
              data-review-action-closure
              aria-label="复盘行动落地闭环"
              class="pt-5 border-t cl-border-soft space-y-3"
            >
              <div class="flex items-center justify-between flex-wrap gap-2">
                <div class="space-y-0.5">
                  <h3 class="text-xs font-semibold cl-text inline-flex items-center gap-1.5">
                    <ListChecks class="w-4 h-4 cl-accent-text" aria-hidden="true" />
                    <span>行动落地闭环</span>
                  </h3>
                  <p class="text-[11px] cl-text-muted">
                    将复盘结论一键转为可追踪的记事/待办，让复盘真正产生结果
                  </p>
                </div>

                <div class="flex items-center gap-2">
                  <router-link
                    to="/calendar/full"
                    class="cl-btn-ghost cl-touch-target sm:min-h-0 px-2.5 py-1 rounded-control text-[11px] font-medium cl-accent-text inline-flex items-center gap-1"
                  >
                    <CalendarRange class="w-3.5 h-3.5" aria-hidden="true" />
                    <span>去大日历排期</span>
                  </router-link>
                </div>
              </div>

              <!-- 自动提取的下一步行动列表 -->
              <ul v-if="extractedActions.length > 0" class="space-y-2">
                <li
                  v-for="item in extractedActions"
                  :key="item.id"
                  class="rounded-inner cl-subtle px-3.5 py-2.5 flex items-center justify-between gap-3"
                >
                  <div class="flex items-start gap-2 min-w-0 flex-1">
                    <CheckCircle2
                      v-if="adoptedActionMap[item.id]"
                      class="w-4 h-4 cl-accent-text shrink-0 mt-0.5"
                      aria-hidden="true"
                    />
                    <Target
                      v-else
                      class="w-3.5 h-3.5 cl-text-muted shrink-0 mt-0.5"
                      aria-hidden="true"
                    />
                    <span
                      class="text-xs leading-relaxed break-words"
                      :class="adoptedActionMap[item.id] ? 'cl-text-muted line-through' : 'cl-text'"
                    >
                      {{ item.text }}
                    </span>
                  </div>

                  <button
                    v-if="!adoptedActionMap[item.id]"
                    type="button"
                    @click="adoptActionToNote(item.id, item.text)"
                    :disabled="adoptingActionId === item.id || notesStore.offlineMode"
                    class="cl-btn-secondary cl-touch-target sm:min-h-0 sm:h-7 px-2.5 rounded-control text-[11px] font-medium shrink-0 inline-flex items-center gap-1"
                  >
                    <Loader2
                      v-if="adoptingActionId === item.id"
                      class="w-3 h-3 animate-spin"
                      aria-hidden="true"
                    />
                    <Plus v-else class="w-3 h-3 cl-accent-text" aria-hidden="true" />
                    <span>转入新记事</span>
                  </button>
                  <button
                    v-else
                    type="button"
                    @click="openAdoptedNote(adoptedActionMap[item.id])"
                    class="cl-btn-ghost cl-touch-target sm:min-h-0 sm:h-7 px-2 rounded-control text-[11px] font-medium cl-accent-text shrink-0 inline-flex items-center gap-1"
                  >
                    <span>已转入</span>
                    <ArrowUpRight class="w-3 h-3" aria-hidden="true" />
                  </button>
                </li>
              </ul>

              <!-- 自由补充一条个人承诺行动 -->
              <form @submit.prevent="submitCustomCommitment" class="flex items-center gap-2">
                <input
                  v-model="customCommitment"
                  type="text"
                  maxlength="200"
                  aria-label="补充一条复盘行动承诺"
                  placeholder="看完这份复盘，记下一条下阶段最想落实的行动（回车直接转入记事）..."
                  class="flex-1 min-w-0 h-10 sm:h-9 px-3 cl-input rounded-control text-xs outline-none"
                />
                <button
                  type="submit"
                  :disabled="!customCommitment.trim() || adoptingCustom || notesStore.offlineMode"
                  class="cl-btn-primary cl-touch-target sm:min-h-0 sm:h-9 px-3.5 rounded-control text-xs font-medium inline-flex items-center gap-1 shrink-0"
                >
                  <Loader2 v-if="adoptingCustom" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
                  <Plus v-else class="w-3.5 h-3.5" aria-hidden="true" />
                  <span>记为行动</span>
                </button>
              </form>
            </section>
          </div>
        </template>
      </article>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import {
  Activity,
  AlertCircle,
  ArrowLeft,
  ArrowUpRight,
  Briefcase,
  CalendarCheck,
  CalendarRange,
  Check,
  CheckCircle2,
  Compass,
  Copy,
  Download,
  HelpCircle,
  ListChecks,
  Loader2,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  Sparkles,
  Target,
  Trash2,
  X,
} from 'lucide-vue-next';
import api, {
  DateAnalyticsResponse,
  getApiErrorMessage,
  isNativePlatform,
  ReviewItem,
  ReviewTemplateId,
} from '../api/client';
import { useCalendarStore } from '../stores/calendar';
import { useNotesStore } from '../stores/notes';
import { useReviewsStore } from '../stores/reviews';
import { useUiStore } from '../stores/ui';
import { copyTextToClipboard } from '../utils/clipboard';
import { hasNativeBridge, shareNativeMarkdown } from '../utils/nativeBridge';
import {
  extractActionItemsFromMarkdown,
  renderSafeMarkdown,
  stripLeadingDuplicateTitle,
} from '../utils/markdown';
import PageHeader from '../components/ui/PageHeader.vue';
import SelectMenu from '../components/ui/SelectMenu.vue';
import StatePanel from '../components/ui/StatePanel.vue';

type RangePresetId = 'today' | 'week' | 'month' | 'custom';

const ARCHIVE_PAGE_SIZE = 20;
const PENDING_BLOCK_LENS = '逐项拆解未完待办的卡点原因，并按优先级给出下阶段收口顺序';

const STRATEGIC_LENSES = [
  {
    label: 'KPT 深度实验',
    prompt: '严格按 KPT（Keep 保持 / Problem 卡点 / Try 尝试）提炼 3 个可验证的下周最小实验',
  },
  {
    label: '拆解逾期卡点',
    prompt: PENDING_BLOCK_LENS,
  },
  {
    label: '300字团队周报',
    prompt: '浓缩为 300 字以内、成果导向、可直接发送团队群的精炼周报',
  },
  {
    label: '精力与情绪审计',
    prompt: '结合高频主题、高效时段与情绪变化，指出最消耗精力和最产生正向复利的事项',
  },
  {
    label: '收敛3个核心目标',
    prompt: '将当前所有未收口事项做减法，收敛为下阶段最重要的 3 个具体目标与交付标准',
  },
] as const;

const RANGE_PRESETS: Array<{ id: RangePresetId; label: string }> = [
  { id: 'today', label: '今日' },
  { id: 'week', label: '本周' },
  { id: 'month', label: '本月' },
  { id: 'custom', label: '自定义' },
];

const TEMPLATE_OPTIONS: Array<{
  id: ReviewTemplateId;
  label: string;
  desc: string;
  outcomeHint: string;
  icon: typeof Briefcase;
}> = [
  {
    id: 'weekly_report',
    label: '工作周报',
    desc: '梳理核心成果、风险卡点与下周交付排期',
    outcomeHint: '输出成果交付、风险阻塞与可直接同步团队的下周清单',
    icon: Briefcase,
  },
  {
    id: 'daily_summary',
    label: '每日总结',
    desc: '汇总当日推进、未竟事项与明日 Top 3',
    outcomeHint: '快速完成今日收口并锁定明日最重要的 3 件事',
    icon: CalendarCheck,
  },
  {
    id: 'personal_review',
    label: '个人复盘',
    desc: 'KPT 框架 + 情绪节奏洞察 + 行为实验',
    outcomeHint: '用 KPT 识别杠杆习惯与隐性卡点，提炼可执行实验',
    icon: Compass,
  },
];

const router = useRouter();
const calendarStore = useCalendarStore();
const notesStore = useNotesStore();
const reviewsStore = useReviewsStore();
const uiStore = useUiStore();

function formatYmd(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

function getMondayOfCurrentWeek(now: Date): Date {
  const copy = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  const day = copy.getDay();
  const diffToMonday = day === 0 ? -6 : 1 - day;
  copy.setDate(copy.getDate() + diffToMonday);
  return copy;
}

const now = new Date();
const showGuide = ref(false);
const studioExpanded = ref(true);
const rangePreset = ref<RangePresetId>('week');
const customStartDate = ref(formatYmd(getMondayOfCurrentWeek(now)));
const customEndDate = ref(formatYmd(now));
const selectedTag = ref('');
const selectedTemplate = ref<ReviewTemplateId>('personal_review');
const customPrompt = ref('');
const generateError = ref('');

// 周期素材实时脉搏
const scopePulse = ref<DateAnalyticsResponse | null>(null);
const scopePulseLoading = ref(false);
let scopePulseReqId = 0;

const archiveSearch = ref('');
const visibleArchiveCount = ref(ARCHIVE_PAGE_SIZE);
const mobilePane = ref<'list' | 'reader'>('list');
const readerPanelRef = ref<HTMLElement | null>(null);

const isEditing = ref(false);
const editTitle = ref('');
const editContent = ref('');
const readerError = ref('');
const copied = ref(false);

// 行动落地闭环状态
const adoptedActionMap = reactive<Record<string, string>>({});
const adoptingActionId = ref('');
const customCommitment = ref('');
const adoptingCustom = ref(false);

const activeReview = computed(() => reviewsStore.activeReview);
const latestReview = computed(() => reviewsStore.reviews[0] || null);

const cadenceInfo = computed(() => {
  if (!latestReview.value) {
    return { text: '尚未开始复盘节奏', needs: false };
  }
  const ts = Date.parse(latestReview.value.updated_at || latestReview.value.created_at);
  if (Number.isNaN(ts)) return { text: '', needs: false };
  const diffDays = Math.max(0, Math.floor((Date.now() - ts) / 86400_000));
  if (diffDays === 0) return { text: '今日已复盘', needs: false };
  if (diffDays <= 6) return { text: `距上次复盘 ${diffDays} 天`, needs: false };
  return { text: `已 ${diffDays} 天未复盘 · 建议做一次周期校准`, needs: true };
});
const cadenceBadgeText = computed(() => cadenceInfo.value.text);
const cadenceNeedsReview = computed(() => cadenceInfo.value.needs);

const activeTemplateMeta = computed(
  () => TEMPLATE_OPTIONS.find((t) => t.id === selectedTemplate.value) || TEMPLATE_OPTIONS[0]
);
const tagSelectOptions = computed(() => [
  { value: '', label: '全部标签' },
  ...calendarStore.tags.map((t) => ({
    value: t.tag,
    label: `#${t.tag} (${t.count})`,
  })),
]);

const scopePulseTopTags = computed(() => {
  return (scopePulse.value?.tag_distribution || []).slice(0, 3);
});

function isChipApplied(chip: string): boolean {
  return customPrompt.value.includes(chip);
}

function applyQuickPromptChip(chip: string) {
  const current = customPrompt.value.trim();
  if (!current) {
    customPrompt.value = chip;
    return;
  }
  if (current.includes(chip)) {
    const parts = current
      .split(/[；;\n]+/)
      .map((s) => s.trim())
      .filter((s) => s && s !== chip);
    customPrompt.value = parts.join('；');
    return;
  }
  const next = `${current}；${chip}`;
  customPrompt.value = next.length <= 300 ? next : customPrompt.value;
}

const filteredArchives = computed(() => {
  const q = archiveSearch.value.trim().toLowerCase();
  if (!q) return reviewsStore.reviews;
  return reviewsStore.reviews.filter((item) => {
    const tpl = templateLabel(item.template).toLowerCase();
    return (
      (item.title || '').toLowerCase().includes(q) ||
      (item.tag || '').toLowerCase().includes(q) ||
      (item.start_date || '').toLowerCase().includes(q) ||
      (item.end_date || '').toLowerCase().includes(q) ||
      tpl.includes(q)
    );
  });
});

const visibleArchives = computed(() => {
  return filteredArchives.value.slice(0, visibleArchiveCount.value);
});

watch(archiveSearch, () => {
  visibleArchiveCount.value = ARCHIVE_PAGE_SIZE;
});

function showMoreArchives() {
  visibleArchiveCount.value += ARCHIVE_PAGE_SIZE;
}

const resolvedRange = computed(() => {
  const today = new Date();
  const todayStr = formatYmd(today);
  if (rangePreset.value === 'today') {
    return { start: todayStr, end: todayStr };
  }
  if (rangePreset.value === 'week') {
    return { start: formatYmd(getMondayOfCurrentWeek(today)), end: todayStr };
  }
  if (rangePreset.value === 'month') {
    const firstOfMonth = new Date(today.getFullYear(), today.getMonth(), 1);
    return { start: formatYmd(firstOfMonth), end: todayStr };
  }
  return {
    start: customStartDate.value.trim(),
    end: customEndDate.value.trim(),
  };
});

const resolvedRangeText = computed(() => {
  const { start, end } = resolvedRange.value;
  if (!start || !end) return '请选择起止日期';
  return start === end ? start : `${start} ~ ${end}`;
});

async function refreshScopePulse() {
  const { start, end } = resolvedRange.value;
  if (!start || !end || start > end) {
    scopePulse.value = null;
    return;
  }
  if (typeof api.getCalendarAnalytics !== 'function') return;
  const reqId = ++scopePulseReqId;
  const sessionNonce = calendarStore.sessionNonce;
  scopePulseLoading.value = true;
  try {
    const res = await api.getCalendarAnalytics({ start_date: start, end_date: end });
    if (reqId !== scopePulseReqId || sessionNonce !== calendarStore.sessionNonce) return;
    scopePulse.value = res.data;
  } catch {
    if (reqId !== scopePulseReqId || sessionNonce !== calendarStore.sessionNonce) return;
    scopePulse.value = null;
  } finally {
    if (reqId === scopePulseReqId && sessionNonce === calendarStore.sessionNonce) {
      scopePulseLoading.value = false;
    }
  }
}

watch(
  () => `${resolvedRange.value.start}_${resolvedRange.value.end}`,
  () => {
    void refreshScopePulse();
  }
);

const isRegeneratingActive = computed(() => {
  return Boolean(activeReview.value && reviewsStore.regeneratingId === activeReview.value.id);
});

const isSavingActive = computed(() => {
  return Boolean(activeReview.value && reviewsStore.savingId === activeReview.value.id);
});

const isDeletingActive = computed(() => {
  return Boolean(activeReview.value && reviewsStore.deletingId === activeReview.value.id);
});

const isActiveBusy = computed(() => {
  return isRegeneratingActive.value || isSavingActive.value || isDeletingActive.value;
});

const renderedActiveContent = computed(() => {
  const raw = activeReview.value?.content || '';
  const deduped = stripLeadingDuplicateTitle(raw, activeReview.value?.title);
  return renderSafeMarkdown(deduped || raw);
});

const extractedActions = computed(() => {
  return extractActionItemsFromMarkdown(activeReview.value?.content || '', 8);
});

const activeSpanDays = computed(() => {
  if (!activeReview.value?.start_date || !activeReview.value?.end_date) return 1;
  const s = Date.parse(`${activeReview.value.start_date}T00:00:00Z`);
  const e = Date.parse(`${activeReview.value.end_date}T00:00:00Z`);
  if (Number.isNaN(s) || Number.isNaN(e) || e < s) return 1;
  return Math.round((e - s) / 86400_000) + 1;
});

const activeTodoTotal = computed(() => {
  if (!activeReview.value) return 0;
  return (activeReview.value.todo_completed_count || 0) + (activeReview.value.todo_pending_count || 0);
});

const activeTodoRate = computed(() => {
  if (!activeReview.value || activeTodoTotal.value <= 0) return 0;
  return Math.round(((activeReview.value.todo_completed_count || 0) / activeTodoTotal.value) * 100);
});

function selectRangePreset(preset: RangePresetId) {
  rangePreset.value = preset;
  generateError.value = '';
  if (preset === 'today' && selectedTemplate.value === 'weekly_report') {
    selectedTemplate.value = 'daily_summary';
  }
}

function templateLabel(id: ReviewTemplateId): string {
  if (id === 'weekly_report') return '工作周报';
  if (id === 'daily_summary') return '每日总结';
  return '个人复盘';
}

function formatCompletionShort(item: ReviewItem): string {
  const total = (item.todo_completed_count || 0) + (item.todo_pending_count || 0);
  if (total === 0) return '无待办';
  return `${item.todo_completed_count}/${total}`;
}

function formatDateRange(start: string, end: string): string {
  if (!start && !end) return '-';
  if (start === end) return start;
  return `${start} ~ ${end}`;
}

function formatShortDateTime(isoStr: string): string {
  if (!isoStr) return '';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return isoStr;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function formatFullDateTime(isoStr: string): string {
  if (!isoStr) return '';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return isoStr;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function scrollReaderIntoFocus() {
  if (typeof window === 'undefined' || window.innerWidth >= 1024) return;
  void nextTick(() => {
    const prefersReduced =
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    readerPanelRef.value?.scrollIntoView({
      block: 'start',
      behavior: prefersReduced ? 'auto' : 'smooth',
    });
  });
}

function selectArchiveItem(id: string) {
  reviewsStore.selectReview(id);
  isEditing.value = false;
  readerError.value = '';
  mobilePane.value = 'reader';
  scrollReaderIntoFocus();
}

function backToArchiveList() {
  mobilePane.value = 'list';
}

watch(
  () => activeReview.value?.id,
  () => {
    isEditing.value = false;
    readerError.value = '';
    copied.value = false;
    for (const key of Object.keys(adoptedActionMap)) {
      delete adoptedActionMap[key];
    }
  }
);

async function handleGenerate() {
  if (reviewsStore.generating) return;
  generateError.value = '';
  const { start, end } = resolvedRange.value;
  if (!start || !end) {
    generateError.value = '请选择完整的开始与结束日期';
    return;
  }
  if (start > end) {
    generateError.value = '开始日期不能晚于结束日期';
    return;
  }

  try {
    await reviewsStore.generateReview({
      template: selectedTemplate.value,
      start_date: start,
      end_date: end,
      ...(selectedTag.value ? { tag: selectedTag.value } : {}),
      ...(customPrompt.value.trim() ? { custom_prompt: customPrompt.value.trim() } : {}),
    });
    isEditing.value = false;
    readerError.value = '';
    mobilePane.value = 'reader';
    uiStore.pushToast({ type: 'success', message: '已生成新复盘归档，下方可一键将行动项转入记事' });
    scrollReaderIntoFocus();
  } catch (err: unknown) {
    generateError.value = getApiErrorMessage(err, '生成复盘失败，请检查该时间范围内是否有笔记或稍后重试');
  }
}

async function copyActiveMarkdown() {
  const text = activeReview.value?.content || '';
  if (!text) return;
  const ok = await copyTextToClipboard(text);
  if (ok) {
    copied.value = true;
    uiStore.pushToast({ type: 'success', message: '已复制复盘 Markdown 到剪贴板' });
    setTimeout(() => {
      copied.value = false;
    }, 2000);
  } else {
    uiStore.pushToast({ type: 'error', message: '复制失败，请检查浏览器剪贴板权限' });
  }
}

async function exportActiveMarkdown() {
  const content = activeReview.value?.content || '';
  if (!content || typeof window === 'undefined') return;
  const cleanedName = (activeReview.value?.title || '')
    .replace(/[\\/:*?"<>|]+/g, '_')
    .replace(/^[._\s]+|[._\s]+$/g, '');
  const fileName = `${cleanedName || 'chronolog-review'}.md`;

  if (isNativePlatform() || hasNativeBridge()) {
    const nativeResult = shareNativeMarkdown(content, fileName);
    if (nativeResult.supported && nativeResult.shared) {
      uiStore.pushToast({ type: 'success', message: `已调起系统分享导出 ${fileName}` });
      return;
    }
    const copiedOk = await copyTextToClipboard(content);
    uiStore.pushToast({
      type: copiedOk ? 'info' : 'error',
      message: copiedOk
        ? '当前移动端暂不支持直接保存文件，已为您复制 Markdown 到剪贴板'
        : '导出失败，请尝试点击「复制」手动保存',
    });
    return;
  }

  const blob = new Blob([content], { type: 'text/markdown;charset=utf-8' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = fileName;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  window.setTimeout(() => {
    URL.revokeObjectURL(url);
  }, 1000);
  uiStore.pushToast({ type: 'success', message: `已导出 ${fileName}` });
}

async function adoptActionToNote(actionId: string, actionText: string) {
  if (adoptingActionId.value || notesStore.offlineMode) return;
  const targetReviewId = activeReview.value?.id || '';
  adoptingActionId.value = actionId;
  try {
    const sourceLabel = activeReview.value?.title ? `（来自「${activeReview.value.title}」）` : '';
    const noteText = `【复盘行动】${actionText}${sourceLabel}`;
    const res = await notesStore.createNote(noteText);
    const createdId = res?.id || '';
    if (targetReviewId && activeReview.value?.id === targetReviewId) {
      adoptedActionMap[actionId] = createdId || 'created';
    }
    uiStore.pushToast({
      type: 'success',
      message: '已转入新记事，AI 将自动协助整理标签与提醒',
      actionLabel: createdId ? '去查看' : undefined,
      onAction: createdId
        ? async () => {
            openAdoptedNote(createdId);
          }
        : undefined,
    });
  } catch (err: unknown) {
    uiStore.pushToast({
      type: 'error',
      message: getApiErrorMessage(err, '转入新记事失败，请稍后重试'),
    });
  } finally {
    adoptingActionId.value = '';
  }
}

async function submitCustomCommitment() {
  const text = customCommitment.value.trim();
  if (!text || adoptingCustom.value || notesStore.offlineMode) return;
  adoptingCustom.value = true;
  try {
    const sourceLabel = activeReview.value?.title ? `（来自「${activeReview.value.title}」）` : '';
    const res = await notesStore.createNote(`【复盘承诺】${text}${sourceLabel}`);
    customCommitment.value = '';
    uiStore.pushToast({
      type: 'success',
      message: '已记录为新行动记事',
      actionLabel: res?.id ? '去查看' : undefined,
      onAction: res?.id
        ? async () => {
            openAdoptedNote(res.id);
          }
        : undefined,
    });
  } catch (err: unknown) {
    uiStore.pushToast({
      type: 'error',
      message: getApiErrorMessage(err, '创建行动记事失败，请稍后重试'),
    });
  } finally {
    adoptingCustom.value = false;
  }
}

function openAdoptedNote(noteId: string) {
  if (noteId && noteId !== 'created') {
    notesStore.$patch({
      selectedDate: '',
      selectedTag: '',
      searchKeyword: '',
      page: 1,
    });
    uiStore.triggerHighlightNote(noteId);
  }
  void router.push('/');
}

function startEdit() {
  if (!activeReview.value || isActiveBusy.value) return;
  readerError.value = '';
  editTitle.value = activeReview.value.title || '';
  editContent.value = activeReview.value.content || '';
  isEditing.value = true;
}

function cancelEdit() {
  isEditing.value = false;
  readerError.value = '';
}

async function handleSaveEdit() {
  if (!activeReview.value || isSavingActive.value) return;
  const targetId = activeReview.value.id;
  const fallbackTitle = activeReview.value.title;
  readerError.value = '';
  const title = editTitle.value.trim();
  const content = editContent.value.trim();
  if (!content) {
    readerError.value = '复盘正文不能为空';
    return;
  }
  try {
    await reviewsStore.updateReview(targetId, {
      title: title || fallbackTitle,
      content: editContent.value,
    });
    if (activeReview.value?.id === targetId) {
      isEditing.value = false;
    }
    uiStore.pushToast({ type: 'success', message: '已保存复盘修改' });
  } catch (err: unknown) {
    if (activeReview.value?.id === targetId) {
      readerError.value = getApiErrorMessage(err, '保存复盘修改失败，请稍后重试');
    }
  }
}

async function handleRegenerate() {
  if (!activeReview.value || isActiveBusy.value) return;
  const targetId = activeReview.value.id;
  const targetTemplate = activeReview.value.template;
  const targetCustomPrompt = activeReview.value.custom_prompt;
  readerError.value = '';
  try {
    await reviewsStore.regenerateReview(targetId, {
      template: targetTemplate,
      ...(targetCustomPrompt ? { custom_prompt: targetCustomPrompt } : {}),
    });
    uiStore.pushToast({ type: 'success', message: '已按原条件重新生成复盘' });
  } catch (err: unknown) {
    if (activeReview.value?.id === targetId) {
      readerError.value = getApiErrorMessage(err, '重新生成复盘失败，请稍后重试');
    }
  }
}

async function startDeleteConfirm() {
  if (!activeReview.value || isActiveBusy.value) return;
  const target = activeReview.value;
  const label = target.title || templateLabel(target.template);
  readerError.value = '';

  const confirmed = await uiStore.openConfirm({
    title: '删除复盘归档',
    message: `确认删除「${label}」吗？删除后将无法恢复。`,
    confirmLabel: '确认删除复盘',
    cancelLabel: '保留复盘',
    variant: 'danger',
    onConfirm: async () => {
      await reviewsStore.deleteReview(target.id);
    },
  });

  if (confirmed) {
    isEditing.value = false;
    readerError.value = '';
    uiStore.pushToast({ type: 'success', message: '已删除复盘归档' });
    if (!reviewsStore.activeReview) {
      mobilePane.value = 'list';
    }
  }
}

onMounted(() => {
  void reviewsStore.fetchReviews();
  void refreshScopePulse();
  if (calendarStore.tags.length === 0) {
    void calendarStore.fetchTags();
  }
});
</script>
