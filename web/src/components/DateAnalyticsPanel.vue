<template>
  <section aria-label="按日期统计与深度分析" class="space-y-5 min-w-0">
    <!-- 1. 精炼周期切换工具条（移动端刷新按钮与标题同行，消除孤行按钮） -->
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-2.5">
      <div class="flex items-center justify-between md:justify-start gap-2 min-w-0">
        <div class="flex items-center flex-wrap gap-2 min-w-0">
          <h2 class="text-sm font-semibold cl-text shrink-0">周期统计剖析</h2>
          <span
            v-if="analytics"
            class="px-2.5 py-0.5 rounded-pill cl-subtle text-[11px] cl-text-secondary cl-tabular"
          >
            {{ analytics.start_date }} ~ {{ analytics.end_date }} · {{ analytics.span_days }} 天
          </span>
        </div>

        <button
          type="button"
          @click="refreshCurrentAnalytics"
          :disabled="calendarStore.analyticsLoading"
          title="刷新统计分析"
          aria-label="刷新统计分析"
          class="md:hidden cl-btn-ghost cl-touch-target w-9 h-9 rounded-control inline-flex items-center justify-center cl-text-muted hover:cl-text shrink-0"
        >
          <RefreshCw
            class="w-3.5 h-3.5"
            :class="{ 'animate-spin': calendarStore.analyticsLoading }"
            aria-hidden="true"
          />
        </button>
      </div>

      <div class="flex items-center gap-2">
        <div
          class="grid grid-cols-5 md:inline-flex items-center w-full md:w-auto rounded-inner cl-subtle p-0.5 gap-0.5"
          role="group"
          aria-label="统计分析时间区间"
        >
          <button
            v-for="preset in RANGE_PRESETS"
            :key="preset.id"
            type="button"
            @click="selectPreset(preset.id)"
            :aria-pressed="activePreset === preset.id"
            :disabled="calendarStore.analyticsLoading"
            class="cl-touch-target sm:min-h-0 sm:h-8 px-1.5 sm:px-3 rounded-control text-[11px] sm:text-xs font-medium transition-all whitespace-nowrap"
            :class="
              activePreset === preset.id
                ? 'cl-card-solid cl-text'
                : 'cl-text-muted hover:cl-text'
            "
          >
            {{ preset.label }}
          </button>
        </div>

        <button
          type="button"
          @click="refreshCurrentAnalytics"
          :disabled="calendarStore.analyticsLoading"
          title="刷新统计分析"
          aria-label="刷新统计分析"
          class="hidden md:inline-flex cl-btn-ghost w-8 h-8 rounded-control items-center justify-center cl-text-muted hover:cl-text shrink-0"
        >
          <RefreshCw
            class="w-3.5 h-3.5"
            :class="{ 'animate-spin': calendarStore.analyticsLoading }"
            aria-hidden="true"
          />
        </button>
      </div>
    </div>

    <!-- 自定义区间行（仅选中自定义时出现） -->
    <form
      v-if="activePreset === 'custom'"
      @submit.prevent="applyCustomRange"
      class="cl-card rounded-inner px-3.5 py-2.5 flex items-center flex-wrap gap-2"
    >
      <input
        v-model="customStartDate"
        type="date"
        aria-label="统计开始日期"
        class="min-w-0 flex-1 sm:flex-initial h-11 sm:h-9 px-2.5 cl-input rounded-control text-xs font-mono cl-tabular outline-none"
      />
      <span class="text-xs cl-text-muted shrink-0">至</span>
      <input
        v-model="customEndDate"
        type="date"
        aria-label="统计结束日期"
        class="min-w-0 flex-1 sm:flex-initial h-11 sm:h-9 px-2.5 cl-input rounded-control text-xs font-mono cl-tabular outline-none"
      />
      <button
        type="submit"
        :disabled="calendarStore.analyticsLoading"
        class="cl-btn-primary cl-touch-target sm:min-h-0 sm:h-9 px-3.5 rounded-control text-xs font-medium shrink-0"
      >
        应用区间
      </button>
    </form>

    <div
      v-if="rangeValidationError"
      role="alert"
      class="cl-alert-danger px-3.5 py-2 rounded-inner border text-xs flex items-center gap-1.5"
    >
      <AlertCircle class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
      <span>{{ rangeValidationError }}</span>
    </div>

    <!-- 非阻塞刷新错误提示 -->
    <div
      v-if="calendarStore.analyticsError && analytics"
      role="alert"
      class="cl-alert-warning px-3.5 py-2.5 rounded-inner border text-xs flex items-center justify-between flex-wrap gap-2"
    >
      <span class="min-w-0 break-words">{{ calendarStore.analyticsError }}</span>
      <button
        type="button"
        @click="refreshCurrentAnalytics"
        class="cl-btn-secondary cl-touch-target md:min-h-0 px-3 py-1 rounded-control text-xs font-medium shrink-0"
      >
        重试
      </button>
    </div>

    <!-- 骨架态 / 失败态 -->
    <StatePanel
      v-if="calendarStore.analyticsLoading && !analytics"
      variant="loading"
      skeleton-kind="cards"
      :skeleton-count="3"
      title="正在加载日期统计分析..."
    />

    <StatePanel
      v-else-if="calendarStore.analyticsError && !analytics"
      variant="error"
      title="日期统计分析加载失败"
      :description="calendarStore.analyticsError"
      action-label="重新加载"
      @action="refreshCurrentAnalytics"
    />

    <template v-else-if="analytics">
      <!-- 2. 一体式 4 栏架构指标条（替代 5 个分散大卡片） -->
      <div class="cl-card rounded-outer overflow-hidden">
        <div class="grid grid-cols-2 lg:grid-cols-4 divide-y lg:divide-y-0 lg:divide-x cl-border-soft">
          <div class="p-4 sm:px-5 min-w-0">
            <div class="text-xs cl-text-muted">累计记事</div>
            <div class="mt-1 text-2xl font-semibold cl-text cl-tabular tracking-[-0.02em]">
              {{ analytics.summary.total_notes }}<span class="text-xs font-normal cl-text-muted ml-1">篇</span>
            </div>
            <div class="mt-1 text-[11px] cl-text-muted cl-tabular truncate">
              活跃日均 {{ analytics.summary.avg_notes_per_active_day.toFixed(1) }} 篇
            </div>
          </div>

          <div class="p-4 sm:px-5 min-w-0">
            <div class="text-xs cl-text-muted">活跃天数</div>
            <div class="mt-1 text-2xl font-semibold cl-accent-text cl-tabular tracking-[-0.02em]">
              {{ analytics.summary.active_days }}<span class="text-xs font-normal cl-text-muted ml-1">天</span>
            </div>
            <div class="mt-1 text-[11px] cl-text-muted cl-tabular truncate">
              活跃率 {{ analytics.summary.activity_rate.toFixed(1) }}%
            </div>
          </div>

          <div class="p-4 sm:px-5 min-w-0">
            <div class="text-xs cl-text-muted">总字数</div>
            <div class="mt-1 text-2xl font-semibold cl-text cl-tabular tracking-[-0.02em]">
              {{ analytics.summary.total_words.toLocaleString() }}<span class="text-xs font-normal cl-text-muted ml-1">字</span>
            </div>
            <div class="mt-1 text-[11px] cl-text-muted cl-tabular truncate">
              篇均 {{ analytics.summary.avg_words_per_note }} 字
            </div>
          </div>

          <div class="p-4 sm:px-5 min-w-0">
            <div class="text-xs cl-text-muted">待办履约率</div>
            <div class="mt-1 text-2xl font-semibold cl-text cl-tabular tracking-[-0.02em]">
              {{
                analytics.summary.reminders_total > 0
                  ? `${analytics.summary.completion_rate.toFixed(1)}%`
                  : '—'
              }}
            </div>
            <div class="mt-1 text-[11px] cl-text-muted cl-tabular truncate">
              完成 {{ analytics.summary.reminders_completed }} / 共 {{ analytics.summary.reminders_total }}
              <span v-if="analytics.summary.reminders_pending > 0">· 待办 {{ analytics.summary.reminders_pending }}</span>
            </div>
          </div>
        </div>

        <div class="px-4 sm:px-5 py-2.5 border-t cl-border-soft flex items-center justify-between flex-wrap gap-2 text-[11px] cl-text-muted cl-tabular">
          <div class="flex items-center flex-wrap gap-x-4 gap-y-1">
            <span class="inline-flex items-center gap-1.5">
              <Clock class="w-3.5 h-3.5 cl-accent-text shrink-0" aria-hidden="true" />
              <span>最常记录时段 <strong class="cl-text-secondary font-medium">{{ formatPeakHour(analytics.summary.peak_hour) }}</strong></span>
            </span>
            <span class="inline-flex items-center gap-1.5">
              <Hourglass class="w-3.5 h-3.5 shrink-0" :style="{ color: 'var(--cl-warning-text)' }" aria-hidden="true" />
              <span>时光胶囊 <strong class="cl-text-secondary font-medium">{{ analytics.summary.capsule_count }} 枚</strong></span>
            </span>
          </div>
          <span v-if="analytics.summary.reminders_cancelled > 0">
            已取消待办 {{ analytics.summary.reminders_cancelled }} 项
          </span>
        </div>
      </div>

      <!-- 空区间引导 -->
      <StatePanel
        v-if="isAnalyticsEmpty"
        variant="empty"
        title="该日期区间暂无记录"
        description="该时间范围尚未产生记事或待办数据，试试切换近 90 天或前往记事首页写一条。"
        :action-label="activePreset !== '90d' ? '切换为近 90 天' : '前往记事首页'"
        @action="handleEmptyRangeAction"
      />

      <template v-else>
        <!-- 3. 每日趋势图 + 统一分布洞察（情绪 / 标签 / 星期三合一，消除纵向冗余） -->
        <div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-stretch">
          <!-- 每日趋势柱状图 -->
          <div class="lg:col-span-8 cl-card rounded-outer p-4 sm:p-5 space-y-3 min-w-0 flex flex-col">
            <div class="flex items-center justify-between flex-wrap gap-2">
              <div class="min-w-0">
                <h3 class="text-[13px] font-semibold cl-text">每日记录与待办趋势</h3>
                <p class="text-[11px] cl-text-muted cl-tabular mt-0.5 truncate">
                  {{ activeChartReadout }}
                </p>
              </div>

              <div
                class="inline-flex items-center rounded-inner cl-subtle p-0.5 gap-0.5 shrink-0"
                role="group"
                aria-label="趋势指标切换"
              >
                <button
                  v-for="m in CHART_METRICS"
                  :key="m.id"
                  type="button"
                  @click="chartMetric = m.id"
                  :aria-pressed="chartMetric === m.id"
                  class="cl-touch-target sm:min-h-0 sm:h-7 px-2.5 rounded-control text-[11px] font-medium transition-all"
                  :class="
                    chartMetric === m.id
                      ? 'cl-card-solid cl-text'
                      : 'cl-text-muted hover:cl-text'
                  "
                >
                  {{ m.label }}
                </button>
              </div>
            </div>

            <div class="overflow-x-auto pb-1 flex-1">
              <div :style="{ minWidth: `${chartMinWidth}px` }">
                <svg
                  :viewBox="`0 0 ${chartSvgWidth} ${CHART_HEIGHT}`"
                  class="w-full h-[186px] select-none overflow-visible"
                  role="img"
                  :aria-label="`每日${currentMetricLabel}柱状趋势图`"
                >
                  <line
                    :x1="CHART_PAD_X"
                    :y1="CHART_TOP"
                    :x2="chartSvgWidth - CHART_PAD_X"
                    :y2="CHART_TOP"
                    stroke="var(--cl-border-soft)"
                    stroke-dasharray="3 3"
                  />
                  <line
                    :x1="CHART_PAD_X"
                    :y1="CHART_TOP + CHART_PLOT_HEIGHT / 2"
                    :x2="chartSvgWidth - CHART_PAD_X"
                    :y2="CHART_TOP + CHART_PLOT_HEIGHT / 2"
                    stroke="var(--cl-border-soft)"
                    stroke-dasharray="3 3"
                  />
                  <line
                    :x1="CHART_PAD_X"
                    :y1="CHART_TOP + CHART_PLOT_HEIGHT"
                    :x2="chartSvgWidth - CHART_PAD_X"
                    :y2="CHART_TOP + CHART_PLOT_HEIGHT"
                    stroke="var(--cl-border)"
                  />

                  <text
                    :x="CHART_PAD_X"
                    :y="CHART_TOP - 10"
                    font-size="10"
                    fill="var(--cl-text-muted)"
                    class="cl-tabular"
                  >
                    峰值 {{ chartMaxValue }}
                  </text>

                  <g
                    v-for="(bar, idx) in chartBars"
                    :key="bar.point.date"
                    role="button"
                    tabindex="0"
                    :aria-label="bar.ariaLabel"
                    :aria-pressed="bar.isSelected"
                    class="cursor-pointer outline-none"
                    @click="selectDate(bar.point.date)"
                    @keydown.enter.prevent="selectDate(bar.point.date)"
                    @keydown.space.prevent="selectDate(bar.point.date)"
                    @mouseenter="hoveredChartPoint = bar.point"
                    @mouseleave="hoveredChartPoint = null"
                    @focus="hoveredChartPoint = bar.point"
                    @blur="hoveredChartPoint = null"
                  >
                    <rect
                      :x="bar.slotX"
                      :y="CHART_TOP"
                      :width="bar.slotWidth"
                      :height="CHART_PLOT_HEIGHT"
                      rx="3"
                      :fill="
                        bar.isSelected
                          ? 'var(--cl-accent-soft)'
                          : hoveredChartPoint?.date === bar.point.date
                            ? 'var(--cl-surface-subtle)'
                            : 'transparent'
                      "
                    />

                    <rect
                      v-if="chartMetric !== 'reminders'"
                      :x="bar.barX"
                      :y="bar.totalHeight > 0 ? CHART_TOP + CHART_PLOT_HEIGHT - bar.totalHeight : CHART_TOP + CHART_PLOT_HEIGHT - 2"
                      :width="bar.barWidth"
                      :height="bar.totalHeight > 0 ? bar.totalHeight : 2"
                      rx="2.5"
                      :fill="
                        bar.totalHeight > 0
                          ? bar.isSelected
                            ? 'var(--cl-accent-solid-hover)'
                            : 'var(--cl-accent)'
                          : 'var(--cl-border-soft)'
                      "
                    />

                    <template v-else>
                      <rect
                        v-if="bar.completedH > 0"
                        :x="bar.barX"
                        :y="CHART_TOP + CHART_PLOT_HEIGHT - bar.completedH"
                        :width="bar.barWidth"
                        :height="bar.completedH"
                        rx="2"
                        fill="var(--cl-accent)"
                      />
                      <rect
                        v-if="bar.pendingH > 0"
                        :x="bar.barX"
                        :y="CHART_TOP + CHART_PLOT_HEIGHT - bar.completedH - bar.pendingH"
                        :width="bar.barWidth"
                        :height="bar.pendingH"
                        rx="2"
                        fill="var(--cl-warning-text)"
                      />
                      <rect
                        v-if="bar.cancelledH > 0"
                        :x="bar.barX"
                        :y="CHART_TOP + CHART_PLOT_HEIGHT - bar.completedH - bar.pendingH - bar.cancelledH"
                        :width="bar.barWidth"
                        :height="bar.cancelledH"
                        rx="2"
                        fill="var(--cl-text-muted)"
                        opacity="0.55"
                      />
                      <rect
                        v-if="bar.totalHeight === 0"
                        :x="bar.barX"
                        :y="CHART_TOP + CHART_PLOT_HEIGHT - 2"
                        :width="bar.barWidth"
                        height="2"
                        rx="1"
                        fill="var(--cl-border-soft)"
                      />
                    </template>

                    <circle
                      v-if="bar.isSelected"
                      :cx="bar.barX + bar.barWidth / 2"
                      :cy="CHART_TOP - 4"
                      r="3"
                      fill="var(--cl-accent)"
                    />

                    <text
                      v-if="shouldShowXAxisTick(idx, chartBars.length)"
                      :x="bar.barX + bar.barWidth / 2"
                      :y="CHART_TOP + CHART_PLOT_HEIGHT + 16"
                      text-anchor="middle"
                      font-size="10"
                      :fill="bar.isSelected ? 'var(--cl-accent)' : 'var(--cl-text-muted)'"
                      :font-weight="bar.isSelected ? '600' : '400'"
                      class="cl-tabular"
                    >
                      {{ bar.point.date.slice(5) }}
                    </text>
                  </g>
                </svg>
              </div>
            </div>

            <div class="flex items-center justify-between flex-wrap gap-2 text-[11px] cl-text-muted pt-2 border-t cl-border-soft">
              <span>点击任意柱条可同步切换下方日期剖析</span>
              <div v-if="chartMetric === 'reminders'" class="flex items-center gap-3">
                <span class="inline-flex items-center gap-1">
                  <span class="w-2 h-2 rounded-sm inline-block" style="background-color: var(--cl-accent)"></span>
                  已完成
                </span>
                <span class="inline-flex items-center gap-1">
                  <span class="w-2 h-2 rounded-sm inline-block" style="background-color: var(--cl-warning-text)"></span>
                  待处理
                </span>
                <span class="inline-flex items-center gap-1">
                  <span class="w-2 h-2 rounded-sm inline-block opacity-55" style="background-color: var(--cl-text-muted)"></span>
                  已取消
                </span>
              </div>
            </div>
          </div>

          <!-- 分布洞察卡（情绪 / 高频标签 / 周几规律三合一） -->
          <div class="lg:col-span-4 cl-card rounded-outer p-4 sm:p-5 space-y-3.5 min-w-0 flex flex-col">
            <div class="flex items-center justify-between gap-2">
              <h3 class="text-[13px] font-semibold cl-text">分布洞察</h3>
              <div
                class="inline-flex items-center rounded-inner cl-subtle p-0.5 gap-0.5"
                role="tablist"
                aria-label="分布维度切换"
              >
                <button
                  v-for="tab in DISTRIBUTION_TABS"
                  :key="tab.id"
                  type="button"
                  role="tab"
                  :aria-selected="distributionTab === tab.id"
                  @click="distributionTab = tab.id"
                  class="cl-touch-target sm:min-h-0 sm:h-7 px-2.5 rounded-control text-[11px] font-medium transition-all"
                  :class="
                    distributionTab === tab.id
                      ? 'cl-card-solid cl-text'
                      : 'cl-text-muted hover:cl-text'
                  "
                >
                  {{ tab.label }}
                </button>
              </div>
            </div>

            <!-- 情绪分布 -->
            <div v-if="distributionTab === 'mood'" role="tabpanel" class="flex-1 space-y-3">
              <div v-if="analytics.mood_distribution.length > 0" class="space-y-3">
                <div
                  v-for="item in analytics.mood_distribution"
                  :key="item.mood"
                  class="space-y-1.5"
                >
                  <div class="flex items-center justify-between gap-2 text-xs">
                    <MoodBadge :mood="item.mood" size="xs" />
                    <span class="text-[11px] cl-text-secondary cl-tabular">
                      {{ item.count }} 次 · {{ moodPercent(item.count) }}%
                    </span>
                  </div>
                  <div class="h-1.5 rounded-pill cl-subtle overflow-hidden">
                    <div
                      class="h-full rounded-pill transition-all duration-200"
                      :style="{
                        width: `${moodPercent(item.count)}%`,
                        backgroundColor: getMoodMeta(item.mood)?.barColor || 'var(--cl-accent)',
                      }"
                    ></div>
                  </div>
                </div>
              </div>
              <p v-else class="text-xs cl-text-muted py-10 text-center">
                该区间暂无心情标记记录
              </p>
            </div>

            <!-- 高频标签 Top 榜 -->
            <div v-else-if="distributionTab === 'tags'" role="tabpanel" class="flex-1 space-y-2.5 overflow-y-auto max-h-[240px] pr-0.5">
              <div v-if="analytics.tag_distribution.length > 0" class="space-y-2.5">
                <div
                  v-for="item in topTagsList"
                  :key="item.tag"
                  class="space-y-1"
                >
                  <div class="flex items-center justify-between gap-2 text-xs">
                    <span class="font-medium cl-text truncate">#{{ item.tag }}</span>
                    <span class="text-[11px] cl-text-secondary cl-tabular shrink-0">
                      {{ item.count }} 篇 · {{ tagSharePercent(item.count) }}%
                    </span>
                  </div>
                  <div class="h-1.5 rounded-pill cl-subtle overflow-hidden">
                    <div
                      class="h-full rounded-pill transition-all duration-200"
                      :style="{
                        width: `${tagBarPercent(item.count)}%`,
                        backgroundColor: 'var(--cl-accent)',
                      }"
                    ></div>
                  </div>
                </div>
              </div>
              <p v-else class="text-xs cl-text-muted py-10 text-center">
                该区间暂无标签记录
              </p>
            </div>

            <!-- 周几规律 -->
            <div v-else role="tabpanel" class="flex-1 space-y-2.5">
              <div
                v-for="item in analytics.weekday_distribution"
                :key="item.weekday"
                class="space-y-1"
              >
                <div class="flex items-center justify-between gap-2 text-xs cl-tabular">
                  <span class="font-medium cl-text">{{ item.label }}</span>
                  <span class="text-[11px] cl-text-secondary">
                    {{ item.notes_count }} 篇 · {{ item.words_count.toLocaleString() }} 字
                  </span>
                </div>
                <div class="h-1.5 rounded-pill cl-subtle overflow-hidden">
                  <div
                    class="h-full rounded-pill transition-all duration-200"
                    :style="{
                      width: `${weekdayBarPercent(item.notes_count)}%`,
                      backgroundColor: 'var(--cl-accent)',
                    }"
                  ></div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 4. 按日期明细表 + 选中日期深度剖析 -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
        <!-- 左侧：按日期统计明细表 -->
        <section
          aria-label="按日期统计明细表"
          class="lg:col-span-7 cl-card rounded-outer overflow-hidden min-w-0"
        >
          <div class="px-4 sm:px-5 py-3 border-b cl-border-soft flex items-center justify-between flex-wrap gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <h3 class="text-[13px] font-semibold cl-text">按日明细</h3>
              <span class="text-[11px] cl-text-muted cl-tabular">
                {{ tableRows.length }} 天
              </span>
            </div>

            <button
              type="button"
              @click="onlyActiveDays = !onlyActiveDays"
              :aria-pressed="onlyActiveDays"
              class="cl-touch-target sm:min-h-0 sm:h-7 px-2.5 rounded-control text-[11px] font-medium transition-colors"
              :class="
                onlyActiveDays
                  ? 'cl-accent-soft cl-accent-text'
                  : 'cl-subtle cl-text-secondary hover:cl-text'
              "
            >
              {{ onlyActiveDays ? '仅活跃日' : '全部日期' }}
            </button>
          </div>

          <div v-if="tableRows.length === 0" class="p-8 text-center text-xs cl-text-muted">
            当前区间内暂无有活动记录的日期，可切换「全部日期」查看空日。
          </div>

          <div v-else class="overflow-x-auto max-h-[480px] overflow-y-auto">
            <table class="w-full text-left border-collapse text-xs">
              <thead class="sticky top-0 cl-card-header z-10 text-[11px] cl-text-muted">
                <tr>
                  <th class="px-4 py-2.5 font-medium whitespace-nowrap">日期</th>
                  <th class="px-2.5 py-2.5 font-medium whitespace-nowrap text-right">记事</th>
                  <th class="px-2.5 py-2.5 font-medium whitespace-nowrap text-right">字数</th>
                  <th class="px-2.5 py-2.5 font-medium whitespace-nowrap text-right">待办</th>
                  <th class="px-4 py-2.5 font-medium whitespace-nowrap">心情与高频标签</th>
                </tr>
              </thead>
              <tbody class="divide-y cl-border-soft">
                <tr
                  v-for="row in tableRows"
                  :key="row.date"
                  @click="selectDate(row.date)"
                  @keydown.enter.prevent="selectDate(row.date)"
                  @keydown.space.prevent="selectDate(row.date)"
                  tabindex="0"
                  role="button"
                  :aria-pressed="inspectedDate === row.date"
                  class="cursor-pointer transition-colors"
                  :class="
                    inspectedDate === row.date
                      ? 'cl-accent-soft'
                      : 'cl-hover-surface'
                  "
                >
                  <td class="px-4 py-2.5 whitespace-nowrap cl-tabular">
                    <span
                      class="font-medium"
                      :class="inspectedDate === row.date ? 'cl-accent-text' : 'cl-text'"
                    >
                      {{ row.date }}
                    </span>
                    <span class="ml-1.5 text-[11px] cl-text-muted">{{ weekdayShort(row.weekday) }}</span>
                  </td>
                  <td class="px-2.5 py-2.5 whitespace-nowrap text-right cl-tabular cl-text">
                    {{ row.notes_count }}
                  </td>
                  <td class="px-2.5 py-2.5 whitespace-nowrap text-right cl-tabular cl-text-secondary">
                    {{ row.words_count.toLocaleString() }}
                  </td>
                  <td class="px-2.5 py-2.5 whitespace-nowrap text-right cl-tabular">
                    <span v-if="row.reminders_total > 0" class="cl-text-secondary">
                      {{ row.reminders_completed }}/{{ row.reminders_total }}
                    </span>
                    <span v-else class="cl-text-muted">—</span>
                  </td>
                  <td class="px-4 py-2.5 min-w-[148px]">
                    <div class="flex items-center flex-wrap gap-1.5">
                      <MoodBadge
                        v-if="primaryMoodForRow(row.moods)"
                        :mood="primaryMoodForRow(row.moods)"
                        size="xs"
                      />
                      <span
                        v-for="tag in row.top_tags.slice(0, 2)"
                        :key="tag.tag"
                        class="px-1.5 py-0.5 rounded-pill cl-subtle cl-text-secondary text-[10px] truncate max-w-[96px]"
                      >
                        #{{ tag.tag }}
                      </span>
                      <span
                        v-if="!primaryMoodForRow(row.moods) && row.top_tags.length === 0"
                        class="cl-text-muted text-[11px]"
                      >
                        —
                      </span>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <!-- 右侧：选中日期深度剖析（粘滞且清晰区分当日记事与跨日关联待办） -->
        <section
          id="date-deep-dive"
          aria-label="选中日期深度剖析"
          class="lg:col-span-5 lg:sticky lg:top-[72px] cl-card rounded-outer overflow-hidden min-w-0"
        >
          <div class="px-4 sm:px-5 py-3.5 border-b cl-border-soft flex items-center justify-between flex-wrap gap-2">
            <div class="min-w-0">
              <div class="flex items-center gap-1.5">
                <CalendarDays class="w-4 h-4 cl-accent-text shrink-0" aria-hidden="true" />
                <h3 class="text-[13px] font-semibold cl-text cl-tabular truncate">
                  {{ inspectedDate || '未选择日期' }}
                </h3>
                <span v-if="inspectedDate" class="text-xs cl-text-muted">
                  {{ formatWeekdayFromYmd(inspectedDate) }}
                </span>
              </div>
            </div>

            <button
              v-if="inspectedDate"
              type="button"
              @click="filterInHome"
              class="cl-btn-secondary cl-touch-target sm:min-h-0 sm:h-7 px-2.5 rounded-control text-[11px] font-medium inline-flex items-center gap-1 shrink-0"
            >
              <span>首页筛选此日</span>
              <ArrowUpRight class="w-3 h-3" aria-hidden="true" />
            </button>
          </div>

          <div class="p-4 sm:p-5 space-y-4">
            <!-- 区间外提示 -->
            <div
              v-if="isInspectedOutOfRange"
              role="status"
              class="cl-alert-warning rounded-inner border p-3 space-y-2 text-xs"
            >
              <div class="font-medium break-words">
                {{ inspectedDate }} 不在当前分析区间（{{ analytics.start_date }} ~ {{ analytics.end_date }}）内
              </div>
              <button
                type="button"
                @click="switchRangeToIncludeInspectedDate"
                class="cl-btn-primary cl-touch-target sm:min-h-0 sm:h-7 px-3 rounded-control text-xs font-medium"
              >
                扩展区间包含此日
              </button>
            </div>

            <!-- 当日细线指标条 -->
            <div class="grid grid-cols-3 divide-x cl-border-soft text-center py-2 rounded-inner cl-subtle">
              <div class="px-2 min-w-0">
                <div class="text-[10px] cl-text-muted">当日写下</div>
                <div class="text-sm font-semibold cl-text cl-tabular mt-0.5">
                  {{ inspectedDaySummary.notesCount }} 篇
                </div>
              </div>
              <div class="px-2 min-w-0">
                <div class="text-[10px] cl-text-muted">字数</div>
                <div class="text-sm font-semibold cl-text cl-tabular mt-0.5">
                  {{ inspectedDaySummary.wordsCount.toLocaleString() }}
                </div>
              </div>
              <div class="px-2 min-w-0">
                <div class="text-[10px] cl-text-muted">当日待办</div>
                <div class="text-sm font-semibold cl-text cl-tabular mt-0.5">
                  {{
                    inspectedDaySummary.remindersTotal > 0
                      ? `${inspectedDaySummary.remindersCompleted}/${inspectedDaySummary.remindersTotal}`
                      : '—'
                  }}
                </div>
              </div>
            </div>

            <div
              v-if="inspectedDayPoint && inspectedDayPoint.peak_hour >= 0"
              class="text-[11px] cl-text-muted cl-tabular flex items-center gap-1.5"
            >
              <Clock class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />
              <span>当日活跃时段：{{ formatPeakHour(inspectedDayPoint.peak_hour) }}</span>
            </div>

            <!-- 当日记录与关联待办摘要列表 -->
            <div class="space-y-2.5 pt-2 border-t cl-border-soft">
              <div class="flex items-center justify-between text-xs">
                <span class="font-semibold cl-text">当日记录与关联待办</span>
                <span class="text-[11px] cl-text-muted cl-tabular">
                  <template v-if="linkedReminderNotesCount > 0">
                    当日 {{ createdOnDateNotesCount }} 篇 · 关联提醒 {{ linkedReminderNotesCount }} 篇
                  </template>
                  <template v-else>
                    共 {{ inspectedNotesTotal }} 条
                  </template>
                </span>
              </div>

              <StatePanel
                v-if="inspectedNotesLoading"
                variant="loading"
                skeleton-kind="list"
                :skeleton-count="2"
                title="正在加载当日记录..."
              />

              <StatePanel
                v-else-if="inspectedNotesError"
                variant="error"
                title="当日记录加载失败"
                :description="inspectedNotesError"
                action-label="重试"
                @action="loadInspectedDateNotes(inspectedDate)"
              />

              <div
                v-else-if="inspectedNotes.length === 0"
                class="py-6 text-center space-y-2"
              >
                <p class="text-xs cl-text-muted">该日暂无记事或待办记录</p>
                <router-link
                  to="/"
                  class="cl-btn-secondary cl-touch-target md:min-h-0 inline-flex items-center justify-center px-3 py-1.5 rounded-control text-xs font-medium"
                >
                  去记事首页写一条
                </router-link>
              </div>

              <div v-else class="divide-y cl-border-soft max-h-[400px] overflow-y-auto -mx-4 sm:-mx-5">
                <article
                  v-for="note in inspectedNotes"
                  :key="note.id"
                  class="px-4 sm:px-5 py-3 space-y-1.5 min-w-0 transition-colors cl-hover-surface"
                >
                  <div class="flex items-center justify-between gap-2 flex-wrap">
                    <div class="flex items-center flex-wrap gap-1.5 text-[11px]">
                      <span class="font-medium cl-text-secondary cl-tabular">
                        {{ formatInspectedNoteTimestamp(note.created_at) }}
                      </span>
                      <span
                        v-if="isLinkedReminderNote(note)"
                        class="cl-alert-info px-1.5 py-0.5 rounded-pill text-[10px] font-medium"
                      >
                        关联今日待办
                      </span>
                      <MoodBadge
                        v-if="!isNoteLocked(note) && note.mood"
                        :mood="note.mood"
                        size="xs"
                      />
                      <span
                        v-if="isNoteLocked(note)"
                        class="cl-alert-warning inline-flex items-center gap-1 px-1.5 py-0.5 rounded-pill text-[10px] font-medium"
                      >
                        <Lock class="w-2.5 h-2.5" aria-hidden="true" />
                        <span>封印中</span>
                      </span>
                    </div>

                    <button
                      type="button"
                      @click="goToNoteInHome(note.id)"
                      class="cl-btn-ghost cl-touch-target sm:min-h-0 px-1.5 py-0.5 rounded-control text-[11px] font-medium cl-accent-text hover:underline inline-flex items-center gap-0.5 shrink-0"
                    >
                      <span>查看</span>
                      <ArrowUpRight class="w-3 h-3" aria-hidden="true" />
                    </button>
                  </div>

                  <p v-if="isNoteLocked(note)" class="text-xs cl-text-muted italic">
                    时光胶囊封印中（到达解锁时间后可见）
                  </p>
                  <template v-else>
                    <p class="text-xs cl-text-secondary leading-relaxed break-words [overflow-wrap:anywhere] line-clamp-3">
                      {{ noteSnippet(note) }}
                    </p>

                    <div
                      v-if="note.tags && note.tags.length > 0"
                      class="flex items-center flex-wrap gap-1.5 pt-0.5"
                    >
                      <span
                        v-for="tag in note.tags.slice(0, 5)"
                        :key="tag"
                        class="text-[10px] cl-text-muted truncate max-w-[120px]"
                      >
                        #{{ tag }}
                      </span>
                    </div>

                    <div
                      v-if="note.reminders && note.reminders.length > 0"
                      class="flex items-center flex-wrap gap-1.5 pt-0.5"
                    >
                      <span
                        v-for="rem in note.reminders"
                        :key="rem.id"
                        class="px-2 py-0.5 rounded-pill text-[10px] font-medium inline-flex items-center gap-1 max-w-full"
                        :class="
                          rem.status === 'completed'
                            ? 'cl-alert-success'
                            : rem.status === 'cancelled'
                              ? 'cl-subtle cl-text-muted line-through'
                              : 'cl-alert-warning'
                        "
                      >
                        <span class="truncate max-w-[180px]">{{ rem.title }}</span>
                        <span class="shrink-0 opacity-80">
                          {{
                            rem.status === 'completed'
                              ? '已完成'
                              : rem.status === 'cancelled'
                                ? '已取消'
                                : '待办'
                          }}
                        </span>
                      </span>
                    </div>
                  </template>
                </article>
              </div>
            </div>
          </div>
        </section>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import {
  AlertCircle,
  ArrowUpRight,
  CalendarDays,
  Clock,
  Hourglass,
  Lock,
  RefreshCw,
} from 'lucide-vue-next';
import api, {
  DailyAnalyticsPoint,
  getApiErrorMessage,
  Note,
} from '../api/client';
import { useCalendarStore } from '../stores/calendar';
import { useNotesStore } from '../stores/notes';
import { getMoodMeta, MoodMeta } from '../utils/moods';
import { stripMarkdownToPlainText } from '../utils/markdown';
import MoodBadge from './ui/MoodBadge.vue';
import StatePanel from './ui/StatePanel.vue';

type AnalyticsPresetId = '7d' | '30d' | '90d' | 'year' | 'custom';
type ChartMetricId = 'notes' | 'words' | 'reminders';
type DistributionTabId = 'mood' | 'tags' | 'weekday';

const RANGE_PRESETS: Array<{ id: AnalyticsPresetId; label: string }> = [
  { id: '7d', label: '近 7 天' },
  { id: '30d', label: '近 30 天' },
  { id: '90d', label: '近 90 天' },
  { id: 'year', label: '今年' },
  { id: 'custom', label: '自定义' },
];

const CHART_METRICS: Array<{ id: ChartMetricId; label: string }> = [
  { id: 'notes', label: '记事' },
  { id: 'words', label: '字数' },
  { id: 'reminders', label: '待办' },
];

const DISTRIBUTION_TABS: Array<{ id: DistributionTabId; label: string }> = [
  { id: 'mood', label: '情绪' },
  { id: 'tags', label: '标签' },
  { id: 'weekday', label: '星期' },
];

const CHART_HEIGHT = 186;
const CHART_TOP = 24;
const CHART_PLOT_HEIGHT = 132;
const CHART_PAD_X = 12;

const props = defineProps<{
  inspectedDate: string;
}>();

const emit = defineEmits<{
  (e: 'update:inspectedDate', date: string): void;
}>();

const router = useRouter();
const calendarStore = useCalendarStore();
const notesStore = useNotesStore();

function formatYmd(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

function parseYmdToUtcMs(ymd: string): number {
  const parts = ymd.split('-').map(Number);
  if (parts.length !== 3 || parts.some((n) => Number.isNaN(n))) return NaN;
  return Date.UTC(parts[0], parts[1] - 1, parts[2]);
}

function addDaysYmd(ymd: string, deltaDays: number): string {
  const ms = parseYmdToUtcMs(ymd);
  if (Number.isNaN(ms)) return ymd;
  const d = new Date(ms + deltaDays * 86_400_000);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getUTCFullYear()}-${pad(d.getUTCMonth() + 1)}-${pad(d.getUTCDate())}`;
}

function diffDaysInclusive(startYmd: string, endYmd: string): number {
  const startMs = parseYmdToUtcMs(startYmd);
  const endMs = parseYmdToUtcMs(endYmd);
  if (Number.isNaN(startMs) || Number.isNaN(endMs)) return 0;
  return Math.floor((endMs - startMs) / 86_400_000) + 1;
}

const activePreset = ref<AnalyticsPresetId>('30d');
const customStartDate = ref(addDaysYmd(formatYmd(new Date()), -29));
const customEndDate = ref(formatYmd(new Date()));
const rangeValidationError = ref('');

const chartMetric = ref<ChartMetricId>('notes');
const distributionTab = ref<DistributionTabId>('mood');
const hoveredChartPoint = ref<DailyAnalyticsPoint | null>(null);
const onlyActiveDays = ref(true);

const inspectedNotes = ref<Note[]>([]);
const inspectedNotesTotal = ref(0);
const inspectedNotesLoading = ref(false);
const inspectedNotesError = ref('');
let inspectedNotesRequestId = 0;

const analytics = computed(() => calendarStore.analytics);
const serverTodayYmd = ref('');

watch(
  () => calendarStore.sessionNonce,
  () => {
    serverTodayYmd.value = '';
  }
);

watch(
  analytics,
  (next) => {
    if (
      next?.end_date &&
      !calendarStore.analyticsStartDate &&
      !calendarStore.analyticsEndDate
    ) {
      serverTodayYmd.value = next.end_date;
    }
  },
  { immediate: true }
);

const anchorTodayYmd = computed(() => {
  return serverTodayYmd.value || calendarStore.overview?.today || formatYmd(new Date());
});

const isAnalyticsEmpty = computed(() => {
  if (!analytics.value) return false;
  return (
    analytics.value.summary.total_notes === 0 &&
    analytics.value.summary.reminders_total === 0
  );
});

function selectDate(date: string) {
  if (!date) return;
  emit('update:inspectedDate', date);
}

function selectPreset(preset: AnalyticsPresetId) {
  activePreset.value = preset;
  rangeValidationError.value = '';
  if (preset === '30d') {
    void calendarStore.fetchAnalytics();
    return;
  }
  if (preset === '7d') {
    const end = anchorTodayYmd.value;
    const start = addDaysYmd(end, -6);
    void calendarStore.fetchAnalytics(start, end);
    return;
  }
  if (preset === '90d') {
    const end = anchorTodayYmd.value;
    const start = addDaysYmd(end, -89);
    void calendarStore.fetchAnalytics(start, end);
    return;
  }
  if (preset === 'year') {
    const end = anchorTodayYmd.value;
    const yearStart = `${end.slice(0, 4)}-01-01`;
    void calendarStore.fetchAnalytics(yearStart, end);
    return;
  }
  if (preset === 'custom' && analytics.value) {
    customStartDate.value = analytics.value.start_date;
    customEndDate.value = analytics.value.end_date;
  }
}

function applyCustomRange() {
  rangeValidationError.value = '';
  const start = customStartDate.value.trim();
  const end = customEndDate.value.trim();
  if (!start || !end) {
    rangeValidationError.value = '请选择完整的开始与结束日期';
    return;
  }
  if (start > end) {
    rangeValidationError.value = '开始日期不能晚于结束日期';
    return;
  }
  const span = diffDaysInclusive(start, end);
  if (span <= 0 || span > 366) {
    rangeValidationError.value = '自定义分析区间最多支持 366 天';
    return;
  }
  void calendarStore.fetchAnalytics(start, end);
}

function refreshCurrentAnalytics() {
  if (activePreset.value === 'custom') {
    applyCustomRange();
    return;
  }
  void calendarStore.fetchAnalytics(
    calendarStore.analyticsStartDate || undefined,
    calendarStore.analyticsEndDate || undefined
  );
}

function handleEmptyRangeAction() {
  if (activePreset.value !== '90d') {
    selectPreset('90d');
  } else {
    void router.push('/');
  }
}

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

function formatPeakHour(hour: number): string {
  if (hour < 0 || hour > 23) return '暂无记录时段';
  return `${pad2(hour)}:00–${pad2((hour + 1) % 24)}:00`;
}

// 趋势图计算
const currentMetricLabel = computed(() => {
  return CHART_METRICS.find((m) => m.id === chartMetric.value)?.label || '';
});

const dailySeries = computed(() => analytics.value?.daily_series || []);

const chartMinWidth = computed(() => {
  const count = dailySeries.value.length;
  if (count <= 35) return 0;
  return Math.max(600, count * 14);
});

const chartSvgWidth = computed(() => {
  const count = dailySeries.value.length;
  return Math.max(560, count * 14 + CHART_PAD_X * 2);
});

const chartMaxValue = computed(() => {
  let max = 0;
  for (const pt of dailySeries.value) {
    const val =
      chartMetric.value === 'notes'
        ? pt.notes_count
        : chartMetric.value === 'words'
          ? pt.words_count
          : pt.reminders_total;
    if (val > max) max = val;
  }
  return Math.max(1, max);
});

const chartBars = computed(() => {
  const list = dailySeries.value;
  if (list.length === 0) return [];
  const innerW = chartSvgWidth.value - CHART_PAD_X * 2;
  const slotWidth = innerW / list.length;
  const barWidth = Math.max(4, Math.min(20, slotWidth * 0.65));
  const maxVal = chartMaxValue.value;

  return list.map((point, idx) => {
    const slotX = CHART_PAD_X + idx * slotWidth;
    const barX = slotX + (slotWidth - barWidth) / 2;

    let totalHeight = 0;
    let completedH = 0;
    let pendingH = 0;
    let cancelledH = 0;
    let ariaLabel = '';

    if (chartMetric.value === 'notes') {
      totalHeight = point.notes_count > 0 ? Math.max(4, (point.notes_count / maxVal) * CHART_PLOT_HEIGHT) : 0;
      ariaLabel = `${point.date}: 记事 ${point.notes_count} 篇`;
    } else if (chartMetric.value === 'words') {
      totalHeight = point.words_count > 0 ? Math.max(4, (point.words_count / maxVal) * CHART_PLOT_HEIGHT) : 0;
      ariaLabel = `${point.date}: 字数 ${point.words_count} 字`;
    } else {
      const total = point.reminders_total;
      totalHeight = total > 0 ? Math.max(4, (total / maxVal) * CHART_PLOT_HEIGHT) : 0;
      if (total > 0) {
        completedH = (point.reminders_completed / total) * totalHeight;
        pendingH = (point.reminders_pending / total) * totalHeight;
        cancelledH = Math.max(0, totalHeight - completedH - pendingH);
      }
      ariaLabel = `${point.date}: 待办共 ${point.reminders_total} 项，完成 ${point.reminders_completed} 项，待处理 ${point.reminders_pending} 项`;
    }

    return {
      point,
      slotX,
      slotWidth,
      barX,
      barWidth,
      totalHeight,
      completedH,
      pendingH,
      cancelledH,
      isSelected: point.date === props.inspectedDate,
      ariaLabel,
    };
  });
});

function shouldShowXAxisTick(idx: number, total: number): boolean {
  if (total <= 10) return true;
  if (idx === 0 || idx === total - 1) return true;
  const step = Math.ceil(total / 7);
  return idx % step === 0;
}

const inspectedDayPoint = computed<DailyAnalyticsPoint | null>(() => {
  if (!analytics.value || !props.inspectedDate) return null;
  return analytics.value.daily_series.find((p) => p.date === props.inspectedDate) || null;
});

const activeChartReadout = computed(() => {
  const pt = hoveredChartPoint.value || inspectedDayPoint.value;
  if (!pt) {
    return props.inspectedDate
      ? `当前选中：${props.inspectedDate}（点击柱条切换查看）`
      : '点击柱条查看对应日期数据';
  }
  if (chartMetric.value === 'notes') {
    return `${pt.date} · 记事 ${pt.notes_count} 篇 · ${pt.words_count.toLocaleString()} 字`;
  }
  if (chartMetric.value === 'words') {
    return `${pt.date} · 字数投入 ${pt.words_count.toLocaleString()} 字（${pt.notes_count} 篇）`;
  }
  return `${pt.date} · 待办完成 ${pt.reminders_completed} / 总计 ${pt.reminders_total}（待处理 ${pt.reminders_pending}）`;
});

// 周几分布
const maxWeekdayNotes = computed(() => {
  const list = analytics.value?.weekday_distribution || [];
  return Math.max(1, ...list.map((w) => w.notes_count));
});

function weekdayBarPercent(count: number): number {
  if (count <= 0) return 0;
  return Math.max(6, Math.round((count / maxWeekdayNotes.value) * 100));
}

// 情绪 & 标签分布
const totalMoodCount = computed(() => {
  const list = analytics.value?.mood_distribution || [];
  return list.reduce((sum, item) => sum + item.count, 0);
});

function moodPercent(count: number): number {
  if (totalMoodCount.value <= 0 || count <= 0) return 0;
  return Math.round((count / totalMoodCount.value) * 100);
}

const topTagsList = computed(() => {
  return (analytics.value?.tag_distribution || []).slice(0, 8);
});

const maxTagCount = computed(() => {
  return Math.max(1, ...topTagsList.value.map((t) => t.count));
});

function tagBarPercent(count: number): number {
  if (count <= 0) return 0;
  return Math.max(6, Math.round((count / maxTagCount.value) * 100));
}

function tagSharePercent(count: number): number {
  const totalNotes = analytics.value?.summary.total_notes || 0;
  if (totalNotes <= 0 || count <= 0) return 0;
  return Math.min(100, Math.round((count / totalNotes) * 100));
}

// 明细表
const tableRows = computed(() => {
  const list = [...dailySeries.value].reverse();
  if (!onlyActiveDays.value) return list;
  return list.filter((row) => row.notes_count > 0 || row.reminders_total > 0);
});

function weekdayShort(weekday: number): string {
  const names = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];
  return names[weekday] || '';
}

function formatWeekdayFromYmd(ymd: string): string {
  const ms = parseYmdToUtcMs(ymd);
  if (Number.isNaN(ms)) return '';
  return weekdayShort(new Date(ms).getUTCDay());
}

function primaryMoodForRow(moods: Record<string, number>): MoodMeta | null {
  const entries = Object.entries(moods || {});
  if (entries.length === 0) return null;
  entries.sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]));
  return getMoodMeta(entries[0][0]);
}

// 选中日期深度剖析 + 跨日关联待办明确区分
const isInspectedOutOfRange = computed(() => {
  if (!analytics.value || !props.inspectedDate) return false;
  return (
    props.inspectedDate < analytics.value.start_date ||
    props.inspectedDate > analytics.value.end_date
  );
});

function isNoteLocked(note: Note): boolean {
  if (!note.unlock_at) return false;
  const ms = Date.parse(note.unlock_at);
  return !Number.isNaN(ms) && ms > Date.now();
}

function noteLocalYmd(isoStr: string): string {
  if (!isoStr) return '';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return '';
  return formatYmd(d);
}

function isLinkedReminderNote(note: Note): boolean {
  if (!props.inspectedDate) return false;
  const createdYmd = noteLocalYmd(note.created_at);
  return Boolean(createdYmd && createdYmd !== props.inspectedDate);
}

const createdOnDateNotesCount = computed(() => {
  return inspectedNotes.value.filter((n) => !isLinkedReminderNote(n)).length;
});

const linkedReminderNotesCount = computed(() => {
  return inspectedNotes.value.filter((n) => isLinkedReminderNote(n)).length;
});

function formatInspectedNoteTimestamp(isoStr: string): string {
  if (!isoStr) return '';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return '';
  const ymd = formatYmd(d);
  const timeStr = `${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
  if (props.inspectedDate && ymd !== props.inspectedDate) {
    return `记于 ${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${timeStr}`;
  }
  return timeStr;
}

function countNonWhitespaceChars(text: string): number {
  return Array.from((text || '').replace(/\s+/g, '')).length;
}

const heatmapMatchForInspected = computed(() => {
  if (!props.inspectedDate || !calendarStore.heatmap?.days) return null;
  return calendarStore.heatmap.days.find((d) => d.date === props.inspectedDate) || null;
});

const inspectedDaySummary = computed(() => {
  if (inspectedDayPoint.value) {
    return {
      notesCount: inspectedDayPoint.value.notes_count,
      wordsCount: inspectedDayPoint.value.words_count,
      remindersTotal: inspectedDayPoint.value.reminders_total,
      remindersCompleted: inspectedDayPoint.value.reminders_completed,
    };
  }
  const hm = heatmapMatchForInspected.value;
  let wordsCount = 0;
  let remindersTotal = 0;
  let remindersCompleted = 0;
  for (const n of inspectedNotes.value) {
    if (isNoteLocked(n) || isLinkedReminderNote(n)) continue;
    const text = (n.polished_content || '').trim() || n.raw_content || '';
    wordsCount += countNonWhitespaceChars(text);
    for (const r of n.reminders || []) {
      remindersTotal++;
      if (r.status === 'completed') remindersCompleted++;
    }
  }
  return {
    notesCount: hm ? hm.notes_count : createdOnDateNotesCount.value,
    wordsCount,
    remindersTotal: hm ? Math.max(hm.reminders_count, remindersTotal) : remindersTotal,
    remindersCompleted: hm ? Math.max(hm.completed_count, remindersCompleted) : remindersCompleted,
  };
});

function switchRangeToIncludeInspectedDate() {
  const target = props.inspectedDate;
  if (!target) return;
  let newStart = target;
  let newEnd = target;
  if (analytics.value) {
    const candidateStart = target < analytics.value.start_date ? target : analytics.value.start_date;
    const candidateEnd = target > analytics.value.end_date ? target : analytics.value.end_date;
    const span = diffDaysInclusive(candidateStart, candidateEnd);
    if (span > 0 && span <= 366) {
      newStart = candidateStart;
      newEnd = candidateEnd;
    } else {
      newStart = addDaysYmd(target, -14);
      newEnd = addDaysYmd(target, 15);
    }
  } else {
    newStart = addDaysYmd(target, -14);
    newEnd = addDaysYmd(target, 15);
  }
  activePreset.value = 'custom';
  customStartDate.value = newStart;
  customEndDate.value = newEnd;
  rangeValidationError.value = '';
  void calendarStore.fetchAnalytics(newStart, newEnd);
}

async function loadInspectedDateNotes(dateStr: string) {
  const reqId = ++inspectedNotesRequestId;
  const sessionNonce = calendarStore.sessionNonce;
  if (!dateStr) {
    inspectedNotes.value = [];
    inspectedNotesTotal.value = 0;
    inspectedNotesError.value = '';
    inspectedNotesLoading.value = false;
    return;
  }
  inspectedNotesLoading.value = true;
  inspectedNotesError.value = '';
  try {
    const res = await api.listNotes({ date: dateStr, page: 1, limit: 20 });
    if (reqId !== inspectedNotesRequestId || sessionNonce !== calendarStore.sessionNonce) return;
    inspectedNotes.value = res.data.items || [];
    inspectedNotesTotal.value =
      typeof res.data.total === 'number' ? res.data.total : inspectedNotes.value.length;
  } catch (err: unknown) {
    if (reqId !== inspectedNotesRequestId || sessionNonce !== calendarStore.sessionNonce) return;
    inspectedNotesError.value = getApiErrorMessage(err, '加载当日记事详情失败，请稍后重试');
    inspectedNotes.value = [];
    inspectedNotesTotal.value = 0;
  } finally {
    if (reqId === inspectedNotesRequestId && sessionNonce === calendarStore.sessionNonce) {
      inspectedNotesLoading.value = false;
    }
  }
}

watch(
  () => props.inspectedDate,
  (nextDate) => {
    void loadInspectedDateNotes(nextDate);
  },
  { immediate: true }
);

function noteSnippet(note: Note): string {
  const raw = (note.polished_content || '').trim() || (note.raw_content || '').trim();
  const plain = stripMarkdownToPlainText(raw);
  return plain || '（暂无正文内容）';
}

function goToNoteInHome(noteId: string) {
  void router.push({ path: '/', query: { note_id: noteId } });
}

function filterInHome() {
  if (!props.inspectedDate) return;
  notesStore.setSelectedDate(props.inspectedDate);
  void router.push('/');
}

onMounted(() => {
  void calendarStore.fetchAnalytics();
});
</script>
