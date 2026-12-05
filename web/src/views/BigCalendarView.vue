<template>
  <div class="max-w-[1440px] mx-auto px-3 sm:px-6 pt-4 sm:pt-5 pb-8 space-y-4">
    <!-- 顶部大日历控制栏 -->
    <header class="cl-card rounded-outer px-3.5 sm:px-5 py-3 flex flex-col lg:flex-row lg:items-center justify-between gap-3">
      <div class="flex items-center flex-wrap gap-2 sm:gap-3 min-w-0">
        <router-link
          to="/calendar"
          class="cl-btn-ghost cl-touch-target md:h-8 px-2 rounded-control inline-flex items-center gap-1 text-xs font-medium cl-text-secondary hover:cl-text shrink-0"
          title="返回时光日历与统计分析"
        >
          <ArrowLeft class="w-3.5 h-3.5" aria-hidden="true" />
          <span class="hidden sm:inline">统计分析</span>
        </router-link>

        <div class="h-4 w-px cl-border-soft border-l hidden sm:block" aria-hidden="true"></div>

        <!-- 周期切换器 -->
        <div class="inline-flex items-center rounded-inner cl-subtle p-0.5 shrink-0">
          <button
            type="button"
            @click="navigatePeriod(-1)"
            :disabled="calendarStore.eventsLoading"
            class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control inline-flex items-center justify-center cl-text-secondary hover:cl-text"
            :aria-label="viewMode === 'month' ? '上个月' : '上一周'"
            :title="viewMode === 'month' ? '上个月' : '上一周'"
          >
            <ChevronLeft class="w-4 h-4" aria-hidden="true" />
          </button>
          <button
            type="button"
            @click="jumpToday"
            :disabled="calendarStore.eventsLoading"
            class="cl-btn-ghost cl-touch-target md:h-7 px-2.5 rounded-control text-xs font-medium cl-text-secondary hover:cl-text"
          >
            今天
          </button>
          <button
            type="button"
            @click="navigatePeriod(1)"
            :disabled="calendarStore.eventsLoading"
            class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 rounded-control inline-flex items-center justify-center cl-text-secondary hover:cl-text"
            :aria-label="viewMode === 'month' ? '下个月' : '下一周'"
            :title="viewMode === 'month' ? '下个月' : '下一周'"
          >
            <ChevronRight class="w-4 h-4" aria-hidden="true" />
          </button>
        </div>

        <!-- 当前周期标题 + 加载态 -->
        <div class="flex items-center gap-2 min-w-0">
          <h1 class="text-base sm:text-lg font-semibold cl-text tracking-[-0.02em] cl-tabular truncate">
            {{ periodHeading }}
          </h1>
          <Loader2
            v-if="calendarStore.eventsLoading"
            class="w-4 h-4 animate-spin cl-accent-text shrink-0"
            aria-label="正在加载日历事件"
          />
        </div>

        <!-- 周期轻量脉搏计数 -->
        <div class="hidden xl:flex items-center gap-2 text-xs cl-text-muted cl-tabular">
          <span class="px-2 py-0.5 rounded-pill cl-subtle">
            记事 {{ totalNotesInRange }}
          </span>
          <span class="px-2 py-0.5 rounded-pill cl-subtle">
            待办 {{ totalTodosInRange }}
          </span>
          <span
            v-if="rangeTodosCount > 0"
            class="px-2 py-0.5 rounded-pill cl-accent-soft cl-accent-text font-medium"
          >
            时间段 {{ rangeTodosCount }}
          </span>
        </div>
      </div>

      <!-- 右侧：视图切换 + 内容筛选 + 新建待办 -->
      <div class="flex items-center flex-wrap gap-2 shrink-0">
        <!-- 月视图 / 周视图 -->
        <div class="inline-flex items-center rounded-inner cl-subtle p-0.5" role="tablist" aria-label="大日历视图切换">
          <button
            type="button"
            role="tab"
            :aria-selected="viewMode === 'month'"
            @click="switchViewMode('month')"
            class="cl-touch-target md:min-h-0 px-3 py-1 rounded-control text-xs font-medium inline-flex items-center gap-1.5 transition-all"
            :class="viewMode === 'month' ? 'cl-card-solid cl-text' : 'cl-text-muted hover:cl-text'"
          >
            <CalendarDays class="w-3.5 h-3.5" aria-hidden="true" />
            <span>月视图</span>
          </button>
          <button
            type="button"
            role="tab"
            :aria-selected="viewMode === 'week'"
            @click="switchViewMode('week')"
            class="cl-touch-target md:min-h-0 px-3 py-1 rounded-control text-xs font-medium inline-flex items-center gap-1.5 transition-all"
            :class="viewMode === 'week' ? 'cl-card-solid cl-text' : 'cl-text-muted hover:cl-text'"
          >
            <Clock class="w-3.5 h-3.5" aria-hidden="true" />
            <span>周时间轴</span>
          </button>
        </div>

        <!-- 内容筛选：全部 / 待办 / 记事 -->
        <div class="inline-flex items-center rounded-inner cl-subtle p-0.5" role="group" aria-label="筛选显示内容">
          <button
            v-for="opt in CONTENT_FILTERS"
            :key="opt.id"
            type="button"
            @click="contentFilter = opt.id"
            :aria-pressed="contentFilter === opt.id"
            class="cl-touch-target md:min-h-0 px-2.5 py-1 rounded-control text-xs font-medium transition-all"
            :class="contentFilter === opt.id ? 'cl-card-solid cl-text' : 'cl-text-muted hover:cl-text'"
          >
            {{ opt.label }}
          </button>
        </div>

        <!-- 新建时间段待办按钮 -->
        <button
          type="button"
          @click="openCreateTodoForm(selectedDate)"
          :disabled="notesStore.offlineMode"
          class="cl-btn-primary cl-touch-target md:min-h-0 px-3.5 py-1.5 rounded-control text-xs font-medium inline-flex items-center gap-1.5 shrink-0"
        >
          <Plus class="w-3.5 h-3.5" aria-hidden="true" />
          <span>新建时间段待办</span>
        </button>
      </div>
    </header>

    <!-- 错误提示条 -->
    <div
      v-if="calendarStore.eventsError"
      role="alert"
      class="cl-alert-warning px-4 py-2.5 rounded-inner border text-xs flex items-center justify-between gap-3"
    >
      <span>{{ calendarStore.eventsError }}</span>
      <button
        type="button"
        @click="reloadCurrentRange"
        class="cl-btn-secondary cl-touch-target md:min-h-0 px-2.5 py-1 rounded-control text-xs font-medium shrink-0"
      >
        重试
      </button>
    </div>

    <!-- 主画布：左侧大日历 + 右侧常驻当日日程/记录检查器 -->
    <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_344px] gap-4 items-start">
      <!-- ================= 左侧：日历主画布 ================= -->
      <section aria-label="大日历画布" class="cl-card rounded-outer overflow-hidden min-w-0">
        <!-- ========== 月视图（桌面端大格子 + 真正跨天色带） ========== -->
        <template v-if="viewMode === 'month'">
          <!-- 星期表头（周一 ~ 周日） -->
          <div class="grid grid-cols-7 border-b cl-border-soft cl-subtle">
            <div
              v-for="(label, idx) in WEEKDAY_LABELS"
              :key="label"
              class="py-2 text-center text-[11px] font-semibold tracking-wide select-none"
              :class="idx >= 5 ? 'cl-text-muted' : 'cl-text-secondary'"
            >
              {{ label }}
            </div>
          </div>

          <!-- 桌面端（md+）大日历网格 -->
          <div class="hidden md:block divide-y cl-border-soft">
            <div
              v-for="week in monthWeeksWithLayout"
              :key="week.weekStart"
              class="relative"
            >
              <!-- 1. 该周 7 天的日期数字行 -->
              <div class="grid grid-cols-7 divide-x cl-border-soft">
                <div
                  v-for="day in week.days"
                  :key="day.dateStr"
                  @click="selectDay(day.dateStr)"
                  class="group/cell px-2 pt-1.5 pb-1 flex items-center justify-between gap-1 cursor-pointer transition-colors"
                  :class="dayHeaderCellClass(day)"
                >
                  <button
                    type="button"
                    @click.stop="selectDay(day.dateStr)"
                    class="w-6 h-6 rounded-full text-xs font-semibold cl-tabular inline-flex items-center justify-center transition-colors"
                    :class="
                      day.isToday
                        ? 'cl-btn-primary'
                        : selectedDate === day.dateStr
                          ? 'cl-accent-soft cl-accent-text'
                          : day.isCurrentMonth
                            ? 'cl-text'
                            : 'cl-text-muted/60'
                    "
                  >
                    {{ day.dayNum }}
                  </button>

                  <div class="flex items-center gap-1">
                    <span
                      v-if="dayNoteCount(day.dateStr) > 0 && showNotes"
                      class="text-[10px] cl-text-muted cl-tabular"
                      :title="`${dayNoteCount(day.dateStr)} 篇记事`"
                    >
                      {{ dayNoteCount(day.dateStr) }}记
                    </span>
                    <button
                      type="button"
                      @click.stop="openCreateTodoForm(day.dateStr)"
                      :disabled="notesStore.offlineMode"
                      :aria-label="`在 ${day.dateStr} 新建时间段待办`"
                      title="在此日新建待办"
                      class="w-5 h-5 rounded-control opacity-0 group-hover/cell:opacity-100 focus-visible:opacity-100 inline-flex items-center justify-center cl-text-muted hover:cl-accent-text hover:cl-accent-soft transition-all"
                    >
                      <Plus class="w-3 h-3" aria-hidden="true" />
                    </button>
                  </div>
                </div>
              </div>

              <!-- 2. 跨天时间段待办连续色带层 -->
              <div
                v-if="showTodos && week.visibleSpanLanes.length > 0"
                class="px-0.5 py-0.5 space-y-1 border-b cl-border-soft/50"
                :style="{ backgroundColor: 'var(--cl-surface)' }"
              >
                <div
                  v-for="(laneSegs, laneIdx) in week.visibleSpanLanes"
                  :key="`${week.weekStart}-lane-${laneIdx}`"
                  class="grid grid-cols-7 gap-0.5"
                >
                  <button
                    v-for="seg in laneSegs"
                    :key="`${seg.todo.note_id}:${seg.todo.rem_id}:${week.weekStart}`"
                    type="button"
                    @click="inspectTodo(seg.todo, week.days[seg.colStart].dateStr)"
                    :style="{ gridColumn: `${seg.colStart + 1} / span ${seg.spanCols}` }"
                    class="h-[22px] px-2 text-[11px] font-medium flex items-center gap-1.5 truncate text-left transition-opacity hover:opacity-90"
                    :class="[
                      spanRibbonClass(seg.todo),
                      seg.continuesLeft ? 'rounded-l-[2px] border-l-0' : 'rounded-l-control',
                      seg.continuesRight ? 'rounded-r-[2px]' : 'rounded-r-control',
                    ]"
                    :title="`${seg.todo.title}（${formatTodoRangeLabel(seg.todo)}）`"
                  >
                    <span v-if="seg.continuesLeft" class="text-[10px] opacity-75 shrink-0">←</span>
                    <Check
                      v-if="seg.todo.status === 'completed'"
                      class="w-3 h-3 shrink-0"
                      aria-hidden="true"
                    />
                    <CalendarRange v-else class="w-3 h-3 shrink-0 opacity-85" aria-hidden="true" />
                    <span
                      class="truncate"
                      :class="seg.todo.status !== 'pending' ? 'line-through opacity-75' : ''"
                    >
                      {{ seg.todo.title }}
                    </span>
                    <span class="ml-auto text-[10px] opacity-75 cl-tabular shrink-0 hidden lg:inline">
                      {{ formatSpanRibbonBadge(seg.todo) }}
                    </span>
                    <span v-if="seg.continuesRight" class="text-[10px] opacity-75 shrink-0">→</span>
                  </button>
                </div>
              </div>

              <!-- 3. 该周 7 天的单日待办时间段 + 记事列表 -->
              <div class="grid grid-cols-7 divide-x cl-border-soft min-h-[104px]">
                <div
                  v-for="day in week.days"
                  :key="day.dateStr"
                  @click="selectDay(day.dateStr)"
                  class="p-1.5 space-y-1 cursor-pointer transition-colors min-w-0"
                  :class="dayBodyCellClass(day)"
                >
                  <!-- 单日待办（优先展示时间段块） -->
                  <template v-if="showTodos">
                    <button
                      v-for="todo in visibleCellTodos(day.dateStr)"
                      :key="`${todo.note_id}:${todo.rem_id}`"
                      type="button"
                      @click.stop="inspectTodo(todo, day.dateStr)"
                      class="w-full px-1.5 py-1 rounded-control text-left text-[11px] leading-tight flex items-start gap-1 transition-colors border"
                      :class="singleTodoChipClass(todo)"
                      :title="`${todo.title}（${formatTodoRangeLabel(todo)}）`"
                    >
                      <span
                        class="w-1.5 h-1.5 rounded-full mt-1 shrink-0"
                        :style="{ backgroundColor: todoDotColor(todo) }"
                      ></span>
                      <span class="min-w-0 flex-1">
                        <span
                          class="block text-[10px] cl-tabular font-medium opacity-85 truncate"
                        >
                          {{ formatReminderRange(todo, { showDate: false }) }}
                        </span>
                        <span
                          class="block font-medium truncate"
                          :class="todo.status !== 'pending' ? 'line-through opacity-70' : ''"
                        >
                          {{ todo.title }}
                        </span>
                      </span>
                    </button>
                  </template>

                  <!-- 当日记事条目 -->
                  <template v-if="showNotes">
                    <button
                      v-for="noteItem in visibleCellNotes(day.dateStr)"
                      :key="noteItem.id"
                      type="button"
                      @click.stop="selectDay(day.dateStr)"
                      class="w-full px-1.5 py-1 rounded-control text-left text-[11px] leading-tight flex items-center gap-1.5 cl-subtle hover:cl-accent-soft transition-colors"
                      :title="noteItem.preview"
                    >
                      <FileText class="w-3 h-3 cl-text-muted shrink-0" aria-hidden="true" />
                      <span class="cl-text-secondary truncate min-w-0 flex-1">
                        {{ noteItem.preview || '随手记' }}
                      </span>
                    </button>
                  </template>

                  <!-- 溢出数量提示 -->
                  <button
                    v-if="hiddenCellCount(day.dateStr) > 0"
                    type="button"
                    @click.stop="selectDay(day.dateStr)"
                    class="w-full px-1.5 py-0.5 text-[10px] font-medium cl-accent-text hover:underline text-left cl-tabular"
                  >
                    +{{ hiddenCellCount(day.dateStr) }} 更多
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- 移动端（< md）紧凑 7 列月历矩阵（零溢出，下方衔接当日详情检查器） -->
          <div class="md:hidden divide-y cl-border-soft">
            <div v-for="week in monthWeeksWithLayout" :key="`m-${week.weekStart}`" class="p-1.5 space-y-1">
              <div class="grid grid-cols-7 gap-1">
                <button
                  v-for="day in week.days"
                  :key="`m-d-${day.dateStr}`"
                  type="button"
                  @click="selectDay(day.dateStr)"
                  class="min-h-[48px] rounded-control flex flex-col items-center justify-center gap-1 transition-colors cl-tabular"
                  :class="
                    selectedDate === day.dateStr
                      ? 'cl-btn-primary font-semibold'
                      : day.isToday
                        ? 'cl-accent-soft cl-accent-text font-semibold'
                        : day.isCurrentMonth
                          ? 'cl-text hover:cl-subtle'
                          : 'cl-text-muted/55'
                  "
                >
                  <span class="text-xs leading-none">{{ day.dayNum }}</span>
                  <span class="flex items-center gap-0.5 h-1.5">
                    <span
                      v-if="showTodos && dayAllTodos(day.dateStr).length > 0"
                      class="w-1.5 h-1.5 rounded-full"
                      :style="{
                        backgroundColor:
                          selectedDate === day.dateStr ? '#fde68a' : 'var(--cl-warning-text)',
                      }"
                    ></span>
                    <span
                      v-if="showNotes && dayNoteCount(day.dateStr) > 0"
                      class="w-1.5 h-1.5 rounded-full"
                      :style="{
                        backgroundColor:
                          selectedDate === day.dateStr ? 'var(--cl-accent-on-solid)' : 'var(--cl-accent)',
                      }"
                    ></span>
                  </span>
                </button>
              </div>
              <!-- 移动端周内跨天指示细带 -->
              <div v-if="showTodos && week.visibleSpanLanes.length > 0" class="space-y-0.5">
                <div
                  v-for="(laneSegs, laneIdx) in week.visibleSpanLanes.slice(0, 2)"
                  :key="`m-lane-${week.weekStart}-${laneIdx}`"
                  class="grid grid-cols-7 gap-0.5"
                >
                  <button
                    v-for="seg in laneSegs"
                    :key="`m-seg-${seg.todo.note_id}-${seg.todo.rem_id}`"
                    type="button"
                    @click="inspectTodo(seg.todo, week.days[seg.colStart].dateStr)"
                    :style="{ gridColumn: `${seg.colStart + 1} / span ${seg.spanCols}` }"
                    class="h-4 px-1.5 text-[10px] font-medium truncate text-left rounded-[3px]"
                    :class="spanRibbonClass(seg.todo)"
                  >
                    {{ seg.todo.title }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </template>

        <!-- ========== 周时间轴视图（跨天色带 + 07:00~23:00 比例时间块） ========== -->
        <template v-else>
          <div class="overflow-x-auto">
            <div class="min-w-[680px]">
              <!-- 周头部：7 天日期 -->
              <div class="grid grid-cols-[56px_repeat(7,minmax(0,1fr))] border-b cl-border-soft cl-subtle">
                <div class="p-2 text-[10px] font-medium cl-text-muted flex items-center justify-center">
                  时段
                </div>
                <button
                  v-for="(day, idx) in weekDays"
                  :key="`wh-${day.dateStr}`"
                  type="button"
                  @click="selectDay(day.dateStr)"
                  class="py-2 px-1.5 text-center border-l cl-border-soft transition-colors"
                  :class="selectedDate === day.dateStr ? 'cl-accent-soft/60' : 'hover:cl-hover-surface'"
                >
                  <div class="text-[11px] font-medium" :class="idx >= 5 ? 'cl-text-muted' : 'cl-text-secondary'">
                    {{ WEEKDAY_LABELS[idx] }}
                  </div>
                  <div class="mt-0.5 flex items-center justify-center gap-1">
                    <span
                      class="w-6 h-6 rounded-full text-xs font-semibold cl-tabular inline-flex items-center justify-center"
                      :class="day.isToday ? 'cl-btn-primary' : 'cl-text'"
                    >
                      {{ day.dayNum }}
                    </span>
                    <span
                      v-if="showNotes && dayNoteCount(day.dateStr) > 0"
                      class="text-[10px] px-1 rounded-pill cl-subtle cl-text-muted cl-tabular"
                    >
                      {{ dayNoteCount(day.dateStr) }}记
                    </span>
                  </div>
                </button>
              </div>

              <!-- 跨天排期全天带 -->
              <div
                v-if="showTodos && weekSpanLayout.laneCount > 0"
                class="grid grid-cols-[56px_minmax(0,1fr)] border-b cl-border-soft"
              >
                <div class="px-1.5 py-2 text-[10px] font-medium cl-text-muted flex items-center justify-center text-center leading-tight">
                  跨天
                </div>
                <div class="border-l cl-border-soft p-1.5 space-y-1">
                  <div
                    v-for="(laneSegs, laneIdx) in weekSpanLanes"
                    :key="`w-span-${laneIdx}`"
                    class="grid grid-cols-7 gap-0.5"
                  >
                    <button
                      v-for="seg in laneSegs"
                      :key="`w-seg-${seg.todo.note_id}:${seg.todo.rem_id}`"
                      type="button"
                      @click="inspectTodo(seg.todo, weekDays[seg.colStart].dateStr)"
                      :style="{ gridColumn: `${seg.colStart + 1} / span ${seg.spanCols}` }"
                      class="h-6 px-2 text-[11px] font-medium flex items-center gap-1.5 truncate text-left"
                      :class="[
                        spanRibbonClass(seg.todo),
                        seg.continuesLeft ? 'rounded-l-[2px] border-l-0' : 'rounded-l-control',
                        seg.continuesRight ? 'rounded-r-[2px]' : 'rounded-r-control',
                      ]"
                    >
                      <CalendarRange class="w-3 h-3 shrink-0" aria-hidden="true" />
                      <span class="truncate">{{ seg.todo.title }}</span>
                      <span class="ml-auto text-[10px] opacity-80 cl-tabular shrink-0">
                        {{ formatSpanRibbonBadge(seg.todo) }}
                      </span>
                    </button>
                  </div>
                </div>
              </div>

              <!-- 周视图每日记事条（保留记事可见性） -->
              <div
                v-if="showNotes && weekHasAnyNotes"
                class="grid grid-cols-[56px_repeat(7,minmax(0,1fr))] border-b cl-border-soft"
              >
                <div class="px-1.5 py-2 text-[10px] font-medium cl-text-muted flex items-center justify-center">
                  记事
                </div>
                <div
                  v-for="day in weekDays"
                  :key="`wn-${day.dateStr}`"
                  @click="selectDay(day.dateStr)"
                  class="border-l cl-border-soft p-1 space-y-1 cursor-pointer min-w-0"
                  :class="selectedDate === day.dateStr ? 'cl-accent-soft/25' : ''"
                >
                  <button
                    v-for="noteItem in (notesByDate.get(day.dateStr) || []).slice(0, 2)"
                    :key="`wn-i-${noteItem.id}`"
                    type="button"
                    @click.stop="selectDay(day.dateStr)"
                    class="w-full px-1.5 py-0.5 rounded-control text-[10px] cl-subtle cl-text-secondary hover:cl-accent-soft truncate text-left block"
                  >
                    {{ noteItem.preview || '随手记' }}
                  </button>
                  <div
                    v-if="(notesByDate.get(day.dateStr) || []).length > 2"
                    class="text-[10px] cl-accent-text px-1 cl-tabular"
                  >
                    +{{ (notesByDate.get(day.dateStr) || []).length - 2 }} 篇
                  </div>
                </div>
              </div>

              <!-- 07:00 ~ 23:00 比例时间轴网格 -->
              <div class="relative grid grid-cols-[56px_repeat(7,minmax(0,1fr))]">
                <!-- 左侧时间刻度 -->
                <div class="select-none">
                  <div
                    v-for="hour in TIMELINE_HOURS"
                    :key="`h-${hour}`"
                    class="h-[60px] pr-2 text-right text-[10px] cl-text-muted cl-tabular relative"
                  >
                    <span class="-top-2 relative">{{ String(hour).padStart(2, '0') }}:00</span>
                  </div>
                </div>

                <!-- 7 列日程画布 -->
                <div
                  v-for="day in weekDays"
                  :key="`col-${day.dateStr}`"
                  class="relative border-l cl-border-soft"
                  :style="{ height: `${TIMELINE_HOURS.length * 60}px` }"
                  :class="day.isWeekend ? 'cl-subtle/40' : ''"
                >
                  <!-- 可点击的小时背景槽（点击直接按该小时新建时间段待办） -->
                  <button
                    v-for="hour in TIMELINE_HOURS"
                    :key="`slot-${day.dateStr}-${hour}`"
                    type="button"
                    @click="openCreateTodoAtHour(day.dateStr, hour)"
                    :aria-label="`在 ${day.dateStr} ${String(hour).padStart(2, '0')}:00 新建待办`"
                    class="block w-full h-[60px] border-b cl-border-soft/60 hover:cl-accent-soft/25 transition-colors text-left"
                  ></button>

                  <!-- 当前时间红线（仅当日显示） -->
                  <div
                    v-if="day.isToday && currentTimeLinePct !== null"
                    aria-hidden="true"
                    class="pointer-events-none absolute inset-x-0 z-20 flex items-center"
                    :style="{ top: `${currentTimeLinePct}%` }"
                  >
                    <span
                      class="w-2 h-2 rounded-full -ml-1 shrink-0"
                      style="background-color: var(--cl-danger-text)"
                    ></span>
                    <span
                      class="h-[1.5px] flex-1"
                      style="background-color: var(--cl-danger-text)"
                    ></span>
                  </div>

                  <!-- 比例定位的时间段待办块 -->
                  <template v-if="showTodos">
                    <button
                      v-for="block in weekBlocksByDate.get(day.dateStr) || []"
                      :key="`blk-${block.todo.note_id}:${block.todo.rem_id}`"
                      type="button"
                      @click.stop="inspectTodo(block.todo, day.dateStr)"
                      :style="{
                        top: `calc(${block.topPct}% + 1px)`,
                        height: `calc(${block.heightPct}% - 2px)`,
                        left: `calc(${(block.colIndex / block.colCount) * 100}% + 2px)`,
                        width: `calc(${100 / block.colCount}% - 4px)`,
                      }"
                      class="absolute z-10 rounded-control px-1.5 py-0.5 text-left overflow-hidden border shadow-xs transition-transform hover:z-30 flex flex-col items-start justify-start min-h-[28px]"
                      :class="timelineBlockClass(block.todo)"
                      :title="`${block.todo.title}（${block.timeLabel}）`"
                    >
                      <template v-if="block.endMinute - block.startMinute < 45">
                        <span class="w-full text-[10px] leading-tight truncate flex items-center gap-1">
                          <span class="font-semibold cl-tabular shrink-0">{{ block.timeLabel }}</span>
                          <span
                            class="font-medium truncate"
                            :class="block.todo.status !== 'pending' ? 'line-through opacity-75' : ''"
                          >
                            {{ block.todo.title }}
                          </span>
                        </span>
                      </template>
                      <template v-else>
                        <span class="w-full text-[10px] font-semibold cl-tabular leading-tight shrink-0 truncate">
                          {{ block.timeLabel }}
                        </span>
                        <span
                          class="w-full text-[11px] font-medium leading-tight mt-0.5"
                          :class="[
                            block.endMinute - block.startMinute >= 75 ? 'line-clamp-2' : 'truncate',
                            block.todo.status !== 'pending' ? 'line-through opacity-75' : '',
                          ]"
                        >
                          {{ block.todo.title }}
                        </span>
                      </template>
                    </button>
                  </template>
                </div>
              </div>
            </div>
          </div>
        </template>
      </section>

      <!-- ================= 右侧：选中日检查器 + 时间段待办创建/编辑 ================= -->
      <aside
        aria-label="当日日程与记录详情"
        class="cl-card rounded-outer overflow-hidden xl:sticky xl:top-[72px] xl:max-h-[calc(100vh-88px)] xl:flex xl:flex-col"
      >
        <!-- 检查器顶栏 -->
        <div class="px-4 py-3.5 border-b cl-border-soft flex items-center justify-between gap-2 shrink-0">
          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-semibold cl-text cl-tabular truncate">
                {{ formatSelectedDateTitle(selectedDate) }}
              </h2>
              <span
                v-if="selectedDate === todayYmd"
                class="px-1.5 py-0.5 rounded-pill text-[10px] font-medium cl-accent-soft cl-accent-text shrink-0"
              >
                今天
              </span>
            </div>
            <p class="text-[11px] cl-text-muted cl-tabular mt-0.5">
              {{ selectedDayTodos.length }} 项待办 · {{ selectedDayNotes.length }} 篇记事
            </p>
          </div>

          <button
            type="button"
            @click="toggleComposerForm"
            :disabled="notesStore.offlineMode"
            class="cl-btn-secondary cl-touch-target md:min-h-0 px-2.5 py-1 rounded-control text-xs font-medium inline-flex items-center gap-1 shrink-0"
          >
            <X v-if="formMode !== 'closed'" class="w-3.5 h-3.5" aria-hidden="true" />
            <Plus v-else class="w-3.5 h-3.5 cl-accent-text" aria-hidden="true" />
            <span>{{ formMode !== 'closed' ? '收起' : '加待办' }}</span>
          </button>
        </div>

        <!-- 滚动主体 -->
        <div class="p-4 space-y-4 overflow-y-auto flex-1">
          <!-- 新建 / 编辑时间段待办表单 -->
          <form
            v-if="formMode !== 'closed'"
            @submit.prevent="submitTodoForm"
            class="p-3.5 rounded-inner cl-subtle border cl-border-soft space-y-3"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-semibold cl-text inline-flex items-center gap-1.5">
                <CalendarRange class="w-3.5 h-3.5 cl-accent-text" aria-hidden="true" />
                <span>{{ formMode === 'edit' ? '编辑待办时间段' : '新建时间段待办' }}</span>
              </span>
              <button
                type="button"
                @click="closeTodoForm"
                class="cl-btn-ghost w-6 h-6 rounded-control inline-flex items-center justify-center cl-text-muted hover:cl-text"
                aria-label="关闭表单"
              >
                <X class="w-3.5 h-3.5" aria-hidden="true" />
              </button>
            </div>

            <div
              v-if="formError"
              role="alert"
              class="cl-alert-danger px-2.5 py-1.5 rounded-control border text-xs break-words"
            >
              {{ formError }}
            </div>

            <div class="space-y-1">
              <label for="bigcal-todo-title" class="block text-[11px] font-medium cl-text-secondary">
                待办标题
              </label>
              <input
                id="bigcal-todo-title"
                v-model="todoForm.title"
                type="text"
                maxlength="120"
                required
                placeholder="例如：架构评审会 / 版本冲刺联调"
                class="w-full min-h-[40px] md:min-h-0 md:h-9 px-3 cl-input rounded-control text-xs outline-none"
              />
            </div>

            <div class="grid grid-cols-1 gap-2.5">
              <div class="space-y-1">
                <label for="bigcal-todo-start" class="block text-[11px] font-medium cl-text-secondary">
                  开始时间
                </label>
                <input
                  id="bigcal-todo-start"
                  v-model="todoForm.startLocal"
                  type="datetime-local"
                  required
                  class="w-full min-h-[40px] md:min-h-0 md:h-9 px-2.5 cl-input rounded-control text-xs font-mono outline-none"
                />
              </div>

              <div class="space-y-1">
                <div class="flex items-center justify-between gap-2">
                  <label for="bigcal-todo-end" class="block text-[11px] font-medium cl-text-secondary">
                    结束时间（可选，支持跨天或时段）
                  </label>
                  <button
                    v-if="todoForm.endLocal"
                    type="button"
                    @click="todoForm.endLocal = ''"
                    class="text-[11px] cl-text-muted hover:cl-text"
                  >
                    清除
                  </button>
                </div>
                <input
                  id="bigcal-todo-end"
                  v-model="todoForm.endLocal"
                  type="datetime-local"
                  class="w-full min-h-[40px] md:min-h-0 md:h-9 px-2.5 cl-input rounded-control text-xs font-mono outline-none"
                />
              </div>
            </div>

            <!-- 快捷时长预设 -->
            <div class="flex items-center flex-wrap gap-1.5">
              <span class="text-[10px] cl-text-muted">快捷时长：</span>
              <button
                v-for="preset in DURATION_PRESETS"
                :key="preset.label"
                type="button"
                @click="applyDurationPreset(preset)"
                class="px-2 py-0.5 rounded-pill text-[11px] cl-card-solid cl-text-secondary hover:cl-accent-text hover:cl-accent-soft transition-colors"
              >
                {{ preset.label }}
              </button>
            </div>

            <template v-if="formMode === 'create'">
              <div class="space-y-1">
                <label for="bigcal-todo-tag" class="block text-[11px] font-medium cl-text-secondary">
                  关联标签（可选）
                </label>
                <input
                  id="bigcal-todo-tag"
                  v-model="todoForm.tag"
                  type="text"
                  placeholder="例如：工作/排期"
                  class="w-full min-h-[40px] md:min-h-0 md:h-8 px-2.5 cl-input rounded-control text-xs outline-none"
                />
              </div>

              <div class="space-y-1">
                <label for="bigcal-todo-note" class="block text-[11px] font-medium cl-text-secondary">
                  补充说明（可选，将同步生成一条记事）
                </label>
                <textarea
                  id="bigcal-todo-note"
                  v-model="todoForm.detail"
                  rows="2"
                  placeholder="补充目标、参与人或交付标准..."
                  class="w-full px-2.5 py-1.5 cl-input rounded-control text-xs outline-none resize-none"
                ></textarea>
              </div>
            </template>

            <div class="flex items-center justify-end gap-2 pt-1">
              <button
                type="button"
                @click="closeTodoForm"
                :disabled="formSaving"
                class="cl-btn-secondary cl-touch-target md:min-h-0 px-3 py-1.5 rounded-control text-xs font-medium"
              >
                取消
              </button>
              <button
                type="submit"
                :disabled="formSaving"
                class="cl-btn-primary cl-touch-target md:min-h-0 px-3.5 py-1.5 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
              >
                <Loader2 v-if="formSaving" class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />
                <span>{{ formSaving ? '保存中...' : formMode === 'edit' ? '保存时段' : '创建待办' }}</span>
              </button>
            </div>
          </form>

          <!-- 区块 1：当日覆盖待办（含跨天进行中 & 当日时段） -->
          <div class="space-y-2">
            <div class="flex items-center justify-between">
              <h3 class="text-xs font-semibold cl-text-secondary inline-flex items-center gap-1.5">
                <Bell class="w-3.5 h-3.5 cl-accent-text" aria-hidden="true" />
                <span>日程与待办</span>
              </h3>
              <span class="text-[11px] cl-text-muted cl-tabular">{{ selectedDayTodos.length }} 项</span>
            </div>

            <div v-if="selectedDayTodos.length === 0" class="rounded-inner cl-subtle px-3.5 py-4 text-center space-y-1">
              <p class="text-xs cl-text-secondary">当日暂无待办排期</p>
              <p class="text-[11px] cl-text-muted">点击上方「加待办」可设定起止时间段或跨天任务</p>
            </div>

            <ul v-else class="space-y-2">
              <li
                v-for="todo in selectedDayTodos"
                :key="`insp-${todo.note_id}:${todo.rem_id}`"
                class="rounded-inner border p-2.5 space-y-1.5 transition-colors"
                :class="
                  focusedTodoKey === `${todo.note_id}:${todo.rem_id}`
                    ? 'cl-accent-soft/45 border-[var(--cl-accent)]'
                    : 'cl-card-solid cl-border-soft'
                "
              >
                <div class="flex items-start gap-2">
                  <button
                    type="button"
                    @click="toggleTodoStatus(todo)"
                    :disabled="notesStore.offlineMode || isTodoBusy(todo)"
                    :aria-label="todo.status === 'pending' ? `完成待办「${todo.title}」` : `恢复待办「${todo.title}」`"
                    class="cl-touch-target md:w-5 md:h-5 mt-0.5 rounded-full shrink-0 inline-flex items-center justify-center cl-text-muted hover:cl-accent-text"
                  >
                    <Loader2
                      v-if="isTodoBusy(todo)"
                      class="w-3.5 h-3.5 animate-spin cl-accent-text"
                      aria-hidden="true"
                    />
                    <CheckCircle2
                      v-else-if="todo.status === 'completed'"
                      class="w-4 h-4 cl-accent-text"
                      aria-hidden="true"
                    />
                    <Circle v-else class="w-4 h-4" aria-hidden="true" />
                  </button>

                  <div class="min-w-0 flex-1 space-y-1">
                    <div
                      class="text-xs font-semibold leading-snug break-words"
                      :class="todo.status !== 'pending' ? 'line-through cl-text-muted' : 'cl-text'"
                    >
                      {{ todo.title }}
                    </div>

                    <!-- 清晰时间段标签 -->
                    <div class="flex items-center flex-wrap gap-1.5 text-[11px] cl-tabular">
                      <span
                        class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-control font-medium"
                        :class="
                          todo.is_overdue
                            ? 'cl-alert-danger'
                            : todo.is_time_range
                              ? 'cl-accent-soft cl-accent-text'
                              : 'cl-subtle cl-text-secondary'
                        "
                      >
                        <CalendarRange v-if="todo.is_multi_day" class="w-3 h-3 shrink-0" aria-hidden="true" />
                        <Clock v-else class="w-3 h-3 shrink-0" aria-hidden="true" />
                        <span>{{ formatTodoRangeLabel(todo) }}</span>
                      </span>

                      <span
                        v-if="todo.is_multi_day"
                        class="text-[10px] px-1.5 py-0.5 rounded-pill cl-subtle cl-text-muted"
                      >
                        跨天
                      </span>
                      <span
                        v-if="todo.is_overdue"
                        class="text-[10px] font-medium"
                        style="color: var(--cl-danger-text)"
                      >
                        已逾期
                      </span>
                    </div>

                    <p v-if="todo.note_preview" class="text-[11px] cl-text-muted line-clamp-2">
                      {{ todo.note_preview }}
                    </p>
                  </div>
                </div>

                <!-- 快捷操作行：调时段 / 去记事页 -->
                <div class="flex items-center justify-end gap-1 pt-1 border-t cl-border-soft/70">
                  <button
                    type="button"
                    @click="openEditTodoForm(todo)"
                    :disabled="notesStore.offlineMode"
                    class="cl-btn-ghost px-2 py-0.5 rounded-control text-[11px] cl-text-secondary hover:cl-text inline-flex items-center gap-1"
                  >
                    <Pencil class="w-3 h-3" aria-hidden="true" />
                    <span>调时段</span>
                  </button>
                  <button
                    type="button"
                    @click="jumpToNoteInHome(todo.note_id, todo.start_date)"
                    class="cl-btn-ghost px-2 py-0.5 rounded-control text-[11px] cl-accent-text inline-flex items-center gap-1"
                  >
                    <span>看原记事</span>
                    <ArrowUpRight class="w-3 h-3" aria-hidden="true" />
                  </button>
                </div>
              </li>
            </ul>
          </div>

          <!-- 区块 2：当日记事列表 -->
          <div class="space-y-2 pt-2 border-t cl-border-soft">
            <div class="flex items-center justify-between">
              <h3 class="text-xs font-semibold cl-text-secondary inline-flex items-center gap-1.5">
                <FileText class="w-3.5 h-3.5 cl-accent-text" aria-hidden="true" />
                <span>当日记事</span>
              </h3>
              <button
                type="button"
                @click="jumpToDateInHome(selectedDate)"
                class="text-[11px] cl-accent-text hover:underline font-medium inline-flex items-center gap-0.5"
              >
                <span>在记事页查看</span>
                <ArrowUpRight class="w-3 h-3" aria-hidden="true" />
              </button>
            </div>

            <div v-if="selectedDayNotes.length === 0" class="rounded-inner cl-subtle px-3.5 py-4 text-center">
              <p class="text-xs cl-text-muted">当日暂无随手记录</p>
            </div>

            <ul v-else class="space-y-2">
              <li
                v-for="noteItem in selectedDayNotes"
                :key="`insp-note-${noteItem.id}`"
                class="rounded-inner cl-subtle px-3 py-2.5 space-y-1.5"
              >
                <div class="flex items-center justify-between gap-2 text-[11px] cl-text-muted">
                  <div class="flex items-center gap-1.5">
                    <span class="font-medium cl-tabular">{{ formatTimeOfDay(noteItem.created_at) }}</span>
                    <MoodBadge
                      v-if="!noteItem.is_locked_capsule && getMoodMeta(noteItem.mood)"
                      :mood="getMoodMeta(noteItem.mood)!"
                      size="xs"
                    />
                  </div>
                  <button
                    type="button"
                    @click="jumpToNoteInHome(noteItem.id, noteItem.date)"
                    class="cl-accent-text hover:underline font-medium shrink-0"
                  >
                    定位
                  </button>
                </div>
                <p class="text-xs cl-text-secondary leading-relaxed break-words line-clamp-3">
                  {{ noteItem.preview || '随手记' }}
                </p>
                <div v-if="noteItem.tags.length > 0" class="flex items-center flex-wrap gap-1">
                  <span
                    v-for="tag in noteItem.tags.slice(0, 4)"
                    :key="tag"
                    class="px-1.5 py-0.5 rounded-pill text-[10px] cl-card-solid cl-text-muted"
                  >
                    #{{ tag }}
                  </span>
                </div>
              </li>
            </ul>
          </div>
        </div>
      </aside>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import {
  ArrowLeft,
  ArrowUpRight,
  Bell,
  CalendarDays,
  CalendarRange,
  Check,
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Circle,
  Clock,
  FileText,
  Loader2,
  Pencil,
  Plus,
  X,
} from 'lucide-vue-next';
import api, { CalendarEventNote, CalendarEventTodo, getApiErrorMessage } from '../api/client';
import { useCalendarStore } from '../stores/calendar';
import { useNotesStore } from '../stores/notes';
import { useUiStore } from '../stores/ui';
import {
  addDaysYmd,
  buildMonthGrid,
  buildWeekDays,
  formatReminderRange,
  getTodayYmd,
  layoutMultiDaySpansForWeek,
  layoutTimedBlocksForDay,
  MonthDayCell,
  pad2,
  parseYmd,
  WeekSpanSegment,
} from '../utils/calendarLayout';
import { getMoodMeta } from '../utils/moods';
import MoodBadge from '../components/ui/MoodBadge.vue';

const WEEKDAY_LABELS = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'] as const;
const TIMELINE_START_HOUR = 7;
const TIMELINE_END_HOUR = 23;
const TIMELINE_HOURS = Array.from(
  { length: TIMELINE_END_HOUR - TIMELINE_START_HOUR },
  (_, i) => TIMELINE_START_HOUR + i
);
const MAX_CELL_ITEMS = 4;

const CONTENT_FILTERS = [
  { id: 'all', label: '全部' },
  { id: 'todos', label: '待办' },
  { id: 'notes', label: '记事' },
] as const;

type ContentFilter = (typeof CONTENT_FILTERS)[number]['id'];

interface DurationPreset {
  label: string;
  addMinutes?: number;
  addDays?: number;
}

const DURATION_PRESETS: DurationPreset[] = [
  { label: '+30分', addMinutes: 30 },
  { label: '+1小时', addMinutes: 60 },
  { label: '+2小时', addMinutes: 120 },
  { label: '跨2天', addDays: 1 },
  { label: '跨3天', addDays: 2 },
];

const router = useRouter();
const calendarStore = useCalendarStore();
const notesStore = useNotesStore();
const uiStore = useUiStore();

const todayYmd = getTodayYmd();
const viewMode = ref<'month' | 'week'>('month');
const contentFilter = ref<ContentFilter>('all');
const selectedDate = ref(notesStore.selectedDate || todayYmd);
const anchorDate = ref(selectedDate.value);
const focusedTodoKey = ref('');

const showTodos = computed(() => contentFilter.value !== 'notes');
const showNotes = computed(() => contentFilter.value !== 'todos');

const anchorParts = computed(() => {
  const d = parseYmd(anchorDate.value);
  return { year: d.getFullYear(), month: d.getMonth() + 1 };
});

const monthGrid = computed(() =>
  buildMonthGrid(anchorParts.value.year, anchorParts.value.month, todayYmd)
);
const weekDays = computed(() => buildWeekDays(anchorDate.value, todayYmd));

const activeRange = computed(() => {
  if (viewMode.value === 'month') {
    return {
      startDate: monthGrid.value.gridStart,
      endDate: monthGrid.value.gridEnd,
    };
  }
  return {
    startDate: weekDays.value[0].dateStr,
    endDate: weekDays.value[6].dateStr,
  };
});

const periodHeading = computed(() => {
  if (viewMode.value === 'month') {
    return `${anchorParts.value.year} 年 ${anchorParts.value.month} 月`;
  }
  const s = weekDays.value[0].dateStr;
  const e = weekDays.value[6].dateStr;
  const sParts = s.split('-');
  const eParts = e.split('-');
  return `${sParts[0]} 年 ${Number(sParts[1])}/${Number(sParts[2])} – ${Number(eParts[1])}/${Number(eParts[2])}`;
});

const allNotes = computed<CalendarEventNote[]>(() => calendarStore.events?.notes || []);
const allTodos = computed<CalendarEventTodo[]>(() => calendarStore.events?.todos || []);

const totalNotesInRange = computed(() => allNotes.value.length);
const totalTodosInRange = computed(() => allTodos.value.length);
const rangeTodosCount = computed(() => allTodos.value.filter((t) => t.is_time_range).length);

const notesByDate = computed(() => {
  const map = new Map<string, CalendarEventNote[]>();
  for (const n of allNotes.value) {
    const list = map.get(n.date) || [];
    list.push(n);
    map.set(n.date, list);
  }
  return map;
});

const singleDayTodosByDate = computed(() => {
  const map = new Map<string, CalendarEventTodo[]>();
  for (const t of allTodos.value) {
    if (t.is_multi_day) continue;
    const list = map.get(t.start_date) || [];
    list.push(t);
    map.set(t.start_date, list);
  }
  return map;
});

function groupSegmentsByLane(segments: WeekSpanSegment[]): WeekSpanSegment[][] {
  const byLane: WeekSpanSegment[][] = [];
  for (const seg of segments) {
    while (byLane.length <= seg.lane) {
      byLane.push([]);
    }
    byLane[seg.lane].push(seg);
  }
  return byLane;
}

const monthWeeksWithLayout = computed(() => {
  return monthGrid.value.weeks.map((week) => {
    const dates = week.days.map((d) => d.dateStr);
    const { segments, laneCount } = layoutMultiDaySpansForWeek(dates, allTodos.value);
    const lanes = groupSegmentsByLane(segments);
    return {
      ...week,
      laneCount,
      visibleSpanLanes: lanes.slice(0, 4),
    };
  });
});

const weekSpanLayout = computed(() =>
  layoutMultiDaySpansForWeek(
    weekDays.value.map((d) => d.dateStr),
    allTodos.value
  )
);
const weekSpanLanes = computed(() => groupSegmentsByLane(weekSpanLayout.value.segments));

const weekHasAnyNotes = computed(() =>
  weekDays.value.some((d) => (notesByDate.value.get(d.dateStr) || []).length > 0)
);

const weekBlocksByDate = computed(() => {
  const map = new Map<string, ReturnType<typeof layoutTimedBlocksForDay>>();
  for (const d of weekDays.value) {
    const dayTodos = singleDayTodosByDate.value.get(d.dateStr) || [];
    map.set(d.dateStr, layoutTimedBlocksForDay(dayTodos, TIMELINE_START_HOUR, TIMELINE_END_HOUR));
  }
  return map;
});

const currentTimeLinePct = computed(() => {
  const now = new Date();
  const mins = now.getHours() * 60 + now.getMinutes();
  const minBound = TIMELINE_START_HOUR * 60;
  const maxBound = TIMELINE_END_HOUR * 60;
  if (mins < minBound || mins > maxBound) return null;
  return ((mins - minBound) / (maxBound - minBound)) * 100;
});

function dayNoteCount(dateStr: string): number {
  return (notesByDate.value.get(dateStr) || []).length;
}

function dayAllTodos(dateStr: string): CalendarEventTodo[] {
  return allTodos.value.filter((t) => t.start_date <= dateStr && t.end_date >= dateStr);
}

function visibleCellTodos(dateStr: string): CalendarEventTodo[] {
  const list = singleDayTodosByDate.value.get(dateStr) || [];
  return list.slice(0, MAX_CELL_ITEMS);
}

function visibleCellNotes(dateStr: string): CalendarEventNote[] {
  const todosShown = showTodos.value ? visibleCellTodos(dateStr).length : 0;
  const remaining = Math.max(0, MAX_CELL_ITEMS - todosShown);
  if (remaining === 0) return [];
  return (notesByDate.value.get(dateStr) || []).slice(0, remaining);
}

function hiddenCellCount(dateStr: string): number {
  const totalTodos = showTodos.value ? (singleDayTodosByDate.value.get(dateStr) || []).length : 0;
  const totalNotes = showNotes.value ? (notesByDate.value.get(dateStr) || []).length : 0;
  const shown =
    (showTodos.value ? visibleCellTodos(dateStr).length : 0) +
    (showNotes.value ? visibleCellNotes(dateStr).length : 0);
  return Math.max(0, totalTodos + totalNotes - shown);
}

const selectedDayTodos = computed(() => dayAllTodos(selectedDate.value));
const selectedDayNotes = computed(() => notesByDate.value.get(selectedDate.value) || []);

function dayHeaderCellClass(day: MonthDayCell): string {
  if (selectedDate.value === day.dateStr) return 'cl-accent-soft/35';
  if (day.isWeekend) return 'cl-subtle/40';
  return '';
}

function dayBodyCellClass(day: MonthDayCell): string {
  if (selectedDate.value === day.dateStr) return 'cl-accent-soft/25';
  if (!day.isCurrentMonth) return 'opacity-65 cl-subtle/30';
  if (day.isWeekend) return 'cl-subtle/35';
  return 'hover:cl-hover-surface';
}

function spanRibbonClass(todo: CalendarEventTodo): string {
  if (todo.status === 'completed') {
    return 'cl-subtle cl-text-muted border-l-[3px] border-[var(--cl-accent)]';
  }
  if (todo.status === 'cancelled') {
    return 'cl-subtle cl-text-muted opacity-70';
  }
  if (todo.is_overdue) {
    return 'cl-alert-danger border-l-[3px] border-[var(--cl-danger-text)]';
  }
  return 'cl-accent-soft cl-accent-text border-l-[3px] border-[var(--cl-accent-solid)]';
}

function singleTodoChipClass(todo: CalendarEventTodo): string {
  if (todo.status === 'completed') {
    return 'cl-subtle cl-text-muted border-transparent';
  }
  if (todo.is_overdue) {
    return 'cl-alert-danger border-[var(--cl-danger-border)]';
  }
  if (todo.is_time_range) {
    return 'cl-accent-soft cl-accent-text border-[var(--cl-accent)]/30';
  }
  return 'cl-card-solid cl-text border-[var(--cl-border-subtle)] hover:border-[var(--cl-accent)]';
}

function timelineBlockClass(todo: CalendarEventTodo): string {
  if (todo.status === 'completed') {
    return 'cl-subtle cl-text-muted border-[var(--cl-border-subtle)]';
  }
  if (todo.is_overdue) {
    return 'cl-alert-danger border-[var(--cl-danger-border)] border-l-[3px] border-l-[var(--cl-danger-text)]';
  }
  if (todo.is_time_range) {
    return 'cl-accent-soft cl-accent-text border-[var(--cl-accent)]/40 border-l-[3px] border-l-[var(--cl-accent-solid)]';
  }
  return 'cl-alert-warning border-[var(--cl-warning-border)] border-l-[3px] border-l-[var(--cl-warning-text)]';
}

function todoDotColor(todo: CalendarEventTodo): string {
  if (todo.status === 'completed') return 'var(--cl-text-muted)';
  if (todo.is_overdue) return 'var(--cl-danger-text)';
  if (todo.is_time_range) return 'var(--cl-accent-solid)';
  return 'var(--cl-warning-text)';
}

function formatTodoRangeLabel(todo: CalendarEventTodo): string {
  return formatReminderRange(todo, { showDate: true, todayYmd });
}

function formatSpanRibbonBadge(todo: CalendarEventTodo): string {
  return formatReminderRange(todo, { showDate: true, compactMultiDay: true });
}

function formatTimeOfDay(isoStr: string): string {
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return '';
  return `${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

function formatSelectedDateTitle(ymd: string): string {
  const d = parseYmd(ymd);
  const wds = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 · ${wds[d.getDay()]}`;
}

function toDatetimeLocalValue(isoStr: string): string {
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return '';
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}T${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

function reloadCurrentRange() {
  void calendarStore.fetchEvents(activeRange.value.startDate, activeRange.value.endDate);
}

watch(
  () => `${activeRange.value.startDate}_${activeRange.value.endDate}`,
  () => {
    reloadCurrentRange();
  }
);

onMounted(() => {
  reloadCurrentRange();
});

function navigatePeriod(delta: number) {
  if (viewMode.value === 'month') {
    const d = parseYmd(anchorDate.value);
    const next = new Date(d.getFullYear(), d.getMonth() + delta, 1);
    anchorDate.value = `${next.getFullYear()}-${pad2(next.getMonth() + 1)}-01`;
    selectedDate.value = anchorDate.value;
  } else {
    anchorDate.value = addDaysYmd(anchorDate.value, delta * 7);
    selectedDate.value = anchorDate.value;
  }
}

function jumpToday() {
  anchorDate.value = todayYmd;
  selectedDate.value = todayYmd;
}

function switchViewMode(next: 'month' | 'week') {
  viewMode.value = next;
  anchorDate.value = selectedDate.value || todayYmd;
}

function selectDay(dateStr: string) {
  selectedDate.value = dateStr;
  focusedTodoKey.value = '';
}

function inspectTodo(todo: CalendarEventTodo, clickedDate: string) {
  selectedDate.value = clickedDate;
  focusedTodoKey.value = `${todo.note_id}:${todo.rem_id}`;
}

// ==================== 待办完成/恢复 ====================
const busyTodoMap = reactive<Record<string, boolean>>({});

function isTodoBusy(todo: CalendarEventTodo): boolean {
  return Boolean(busyTodoMap[`${todo.note_id}:${todo.rem_id}`]);
}

async function toggleTodoStatus(todo: CalendarEventTodo) {
  const key = `${todo.note_id}:${todo.rem_id}`;
  if (notesStore.offlineMode || busyTodoMap[key]) return;
  busyTodoMap[key] = true;
  try {
    if (todo.status === 'pending') {
      await notesStore.completeReminder(todo.note_id, todo.rem_id);
      uiStore.pushToast({
        type: 'success',
        message: `已完成待办「${todo.title}」`,
        actionLabel: '撤销',
        onAction: async () => {
          await notesStore.reopenReminder(todo.note_id, todo.rem_id);
        },
      });
    } else {
      await notesStore.reopenReminder(todo.note_id, todo.rem_id);
      uiStore.pushToast({
        type: 'success',
        message: `已恢复待办「${todo.title}」`,
      });
    }
  } catch (err: unknown) {
    uiStore.pushToast({
      type: 'error',
      message: getApiErrorMessage(err, '更新待办状态失败，请稍后重试'),
    });
  } finally {
    delete busyTodoMap[key];
  }
}

// ==================== 新建 / 编辑时间段待办表单 ====================
const formMode = ref<'closed' | 'create' | 'edit'>('closed');
const formSaving = ref(false);
const formError = ref('');
const editingTarget = ref<{ noteId: string; remId: string } | null>(null);
const formClientReqId = ref('');

function nextFormClientReqId(): string {
  return `cal_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`;
}

const todoForm = reactive({
  title: '',
  startLocal: '',
  endLocal: '',
  tag: '',
  detail: '',
});

function buildLocalDateTime(dateStr: string, hour: number, minute = 0): string {
  return `${dateStr}T${pad2(hour)}:${pad2(minute)}`;
}

function openCreateTodoForm(dateStr: string) {
  if (notesStore.offlineMode) return;
  selectedDate.value = dateStr;
  editingTarget.value = null;
  formClientReqId.value = nextFormClientReqId();
  formError.value = '';
  todoForm.title = '';
  todoForm.startLocal = buildLocalDateTime(dateStr, 9, 0);
  todoForm.endLocal = buildLocalDateTime(dateStr, 10, 30);
  todoForm.tag = '';
  todoForm.detail = '';
  formMode.value = 'create';
}

function openCreateTodoAtHour(dateStr: string, hour: number) {
  if (notesStore.offlineMode) return;
  selectedDate.value = dateStr;
  editingTarget.value = null;
  formClientReqId.value = nextFormClientReqId();
  formError.value = '';
  todoForm.title = '';
  todoForm.startLocal = buildLocalDateTime(dateStr, hour, 0);
  const endHour = Math.min(23, hour + 1);
  todoForm.endLocal = buildLocalDateTime(dateStr, endHour, endHour === hour ? 59 : 0);
  todoForm.tag = '';
  todoForm.detail = '';
  formMode.value = 'create';
}

function openEditTodoForm(todo: CalendarEventTodo) {
  if (notesStore.offlineMode) return;
  editingTarget.value = { noteId: todo.note_id, remId: todo.rem_id };
  formError.value = '';
  todoForm.title = todo.title;
  todoForm.startLocal = toDatetimeLocalValue(todo.start_at || todo.remind_at);
  todoForm.endLocal = todo.end_at ? toDatetimeLocalValue(todo.end_at) : '';
  todoForm.tag = '';
  todoForm.detail = '';
  formMode.value = 'edit';
}

function toggleComposerForm() {
  if (formMode.value !== 'closed') {
    closeTodoForm();
  } else {
    openCreateTodoForm(selectedDate.value);
  }
}

function closeTodoForm() {
  formMode.value = 'closed';
  formError.value = '';
  editingTarget.value = null;
}

function applyDurationPreset(preset: DurationPreset) {
  const base = todoForm.startLocal ? new Date(todoForm.startLocal) : parseYmd(selectedDate.value);
  if (Number.isNaN(base.getTime())) return;
  const end = new Date(base.getTime());
  if (preset.addMinutes) {
    end.setMinutes(end.getMinutes() + preset.addMinutes);
  }
  if (preset.addDays) {
    end.setDate(end.getDate() + preset.addDays);
    end.setHours(18, 0, 0, 0);
  }
  todoForm.endLocal = toDatetimeLocalValue(end.toISOString());
}

async function submitTodoForm() {
  if (formSaving.value) return;
  formError.value = '';

  const title = todoForm.title.trim();
  if (!title) {
    formError.value = '请填写待办标题';
    return;
  }
  if (!todoForm.startLocal) {
    formError.value = '请选择开始时间';
    return;
  }
  const startDateObj = new Date(todoForm.startLocal);
  if (Number.isNaN(startDateObj.getTime())) {
    formError.value = '开始时间格式无效';
    return;
  }

  let endIso = '';
  if (todoForm.endLocal) {
    const endDateObj = new Date(todoForm.endLocal);
    if (Number.isNaN(endDateObj.getTime())) {
      formError.value = '结束时间格式无效';
      return;
    }
    if (endDateObj.getTime() < startDateObj.getTime()) {
      formError.value = '结束时间不能早于开始时间';
      return;
    }
    if (endDateObj.getTime() > startDateObj.getTime()) {
      endIso = endDateObj.toISOString();
    }
  }

  const startIso = startDateObj.toISOString();
  formSaving.value = true;

  try {
    if (formMode.value === 'edit' && editingTarget.value) {
      const { noteId, remId } = editingTarget.value;
      const noteRes = await api.getNote(noteId);
      const note = noteRes.data;
      if (!(note.reminders || []).some((r) => r.id === remId)) {
        formError.value = '该待办已被移除，已为您刷新当前日历数据';
        reloadCurrentRange();
        return;
      }
      const nextReminders = (note.reminders || []).map((r) => {
        if (r.id !== remId) return r;
        return {
          ...r,
          title,
          remind_at: startIso,
          start_at: startIso,
          end_at: endIso || undefined,
        };
      });
      const updated = await notesStore.updateNote(noteId, {
        reminders: nextReminders,
        updated_at: note.updated_at,
      });
      const savedRem = (updated.reminders || []).find((r) => r.id === remId);
      if (endIso && savedRem && !savedRem.end_at) {
        uiStore.pushToast({
          type: 'info',
          message: '时间已保存；如需持久化结束时间段，请重启本地后端服务',
        });
      } else {
        uiStore.pushToast({
          type: 'success',
          message: '已更新待办时间段',
        });
      }
      closeTodoForm();
      return;
    }

    // Create mode
    const rawTags = todoForm.tag
      .split(/[,，\s]+/)
      .map((t) => t.trim().replace(/^#/, ''))
      .filter(Boolean);
    const rangeDesc = formatReminderRange(
      { remind_at: startIso, start_at: startIso, end_at: endIso || undefined },
      { showDate: true }
    );
    const detail = todoForm.detail.trim();
    const rawContent = detail ? `${title}\n\n排期：${rangeDesc}\n${detail}` : `${title}（${rangeDesc}）`;

    const createRes = await api.createNote(rawContent, {
      client_request_id: formClientReqId.value || nextFormClientReqId(),
      tags: rawTags.length > 0 ? rawTags : ['日程'],
      reminders: [
        {
          title,
          remind_at: startIso,
          start_at: startIso,
          ...(endIso ? { end_at: endIso } : {}),
          status: 'pending',
        },
      ],
    });

    // 若连接的旧版后端忽略了 POST 中的 reminders（返回 processing），自动补写一次 updateNote（留空 updated_at 避免与异步 AI 竞态 409）
    if (createRes.data.status !== 'ready') {
      await notesStore.updateNote(createRes.data.id, {
        polished_content: rawContent,
        tags: rawTags.length > 0 ? rawTags : ['日程'],
        reminders: [
          {
            id: '',
            title,
            remind_at: startIso,
            start_at: startIso,
            ...(endIso ? { end_at: endIso } : {}),
            status: 'pending',
            notification_status: 'pending',
          },
        ],
        updated_at: '',
      });
    } else {
      calendarStore.refreshAllLinkedStats();
    }

    uiStore.pushToast({
      type: 'success',
      message: `已创建待办「${title}」`,
    });
    closeTodoForm();
  } catch (err: unknown) {
    formError.value = getApiErrorMessage(err, '保存待办失败，请稍后重试');
  } finally {
    formSaving.value = false;
  }
}

function jumpToNoteInHome(noteId: string, dateStr: string) {
  notesStore.setSelectedDate(dateStr);
  uiStore.triggerHighlightNote(noteId);
  void router.push('/');
}

function jumpToDateInHome(dateStr: string) {
  notesStore.setSelectedDate(dateStr);
  void router.push('/');
}
</script>
