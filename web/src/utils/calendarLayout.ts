import type { CalendarEventTodo } from '../api/client';

export interface MonthDayCell {
  dateStr: string;
  dayNum: number;
  isCurrentMonth: boolean;
  isToday: boolean;
  isWeekend: boolean;
}

export interface MonthWeekRow {
  weekStart: string;
  weekEnd: string;
  days: MonthDayCell[];
}

export interface WeekSpanSegment {
  todo: CalendarEventTodo;
  lane: number;
  colStart: number; // 0..6
  colEnd: number;   // 0..6
  spanCols: number;
  continuesLeft: boolean;
  continuesRight: boolean;
}

export interface PositionedDayBlock {
  todo: CalendarEventTodo;
  topPct: number;
  heightPct: number;
  colIndex: number;
  colCount: number;
  startMinute: number;
  endMinute: number;
  timeLabel: string;
}

export function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

export function formatYmd(d: Date): string {
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`;
}

export function getTodayYmd(): string {
  return formatYmd(new Date());
}

export function parseYmd(ymd: string): Date {
  const [y, m, d] = ymd.split('-').map((part) => Number(part));
  return new Date(y, (m || 1) - 1, d || 1, 0, 0, 0, 0);
}

export function addDaysYmd(ymd: string, delta: number): string {
  const d = parseYmd(ymd);
  d.setDate(d.getDate() + delta);
  return formatYmd(d);
}

export function getMondayOfWeek(ymd: string): string {
  const d = parseYmd(ymd);
  const dow = d.getDay(); // 0=Sun..6=Sat
  const offsetToMon = dow === 0 ? -6 : 1 - dow;
  d.setDate(d.getDate() + offsetToMon);
  return formatYmd(d);
}

/**
 * 构建周一至周日排布的月视图矩阵（5 或 6 行，每行 7 天）
 */
export function buildMonthGrid(year: number, month: number, todayYmd = getTodayYmd()): {
  gridStart: string;
  gridEnd: string;
  weeks: MonthWeekRow[];
} {
  const firstOfMonth = new Date(year, month - 1, 1);
  const lastOfMonth = new Date(year, month, 0);

  const firstDow = firstOfMonth.getDay(); // 0=Sun..6=Sat
  const leadingDays = firstDow === 0 ? 6 : firstDow - 1;
  const startDate = new Date(year, month - 1, 1 - leadingDays);

  const lastDow = lastOfMonth.getDay();
  const trailingDays = lastDow === 0 ? 0 : 7 - lastDow;
  const endDate = new Date(year, month - 1, lastOfMonth.getDate() + trailingDays);

  const weeks: MonthWeekRow[] = [];
  const cur = new Date(startDate);
  while (cur <= endDate) {
    const days: MonthDayCell[] = [];
    for (let i = 0; i < 7; i++) {
      const dateStr = formatYmd(cur);
      const dow = cur.getDay();
      days.push({
        dateStr,
        dayNum: cur.getDate(),
        isCurrentMonth: cur.getMonth() === month - 1 && cur.getFullYear() === year,
        isToday: dateStr === todayYmd,
        isWeekend: dow === 0 || dow === 6,
      });
      cur.setDate(cur.getDate() + 1);
    }
    weeks.push({
      weekStart: days[0].dateStr,
      weekEnd: days[6].dateStr,
      days,
    });
  }

  return {
    gridStart: weeks[0].weekStart,
    gridEnd: weeks[weeks.length - 1].weekEnd,
    weeks,
  };
}

/**
 * 构建周一至周日的 7 天周视图序列
 */
export function buildWeekDays(anchorYmd: string, todayYmd = getTodayYmd()): MonthDayCell[] {
  const monday = getMondayOfWeek(anchorYmd);
  const start = parseYmd(monday);
  const days: MonthDayCell[] = [];
  for (let i = 0; i < 7; i++) {
    const d = new Date(start);
    d.setDate(start.getDate() + i);
    const dateStr = formatYmd(d);
    const dow = d.getDay();
    days.push({
      dateStr,
      dayNum: d.getDate(),
      isCurrentMonth: true,
      isToday: dateStr === todayYmd,
      isWeekend: dow === 0 || dow === 6,
    });
  }
  return days;
}

/**
 * 为单行 7 天计算跨天时间段待办的轨道布局（避免重叠，最长跨度优先排在上层）
 */
export function layoutMultiDaySpansForWeek(
  weekDates: string[],
  todos: CalendarEventTodo[]
): { segments: WeekSpanSegment[]; laneCount: number } {
  if (weekDates.length !== 7) {
    return { segments: [], laneCount: 0 };
  }
  const weekStart = weekDates[0];
  const weekEnd = weekDates[6];

  const matching = todos
    .filter((t) => t.is_multi_day && t.end_date >= weekStart && t.start_date <= weekEnd)
    .map((todo) => {
      const clampedStart = todo.start_date < weekStart ? weekStart : todo.start_date;
      const clampedEnd = todo.end_date > weekEnd ? weekEnd : todo.end_date;
      const colStart = Math.max(0, weekDates.indexOf(clampedStart));
      const colEnd = Math.max(colStart, weekDates.indexOf(clampedEnd));
      return {
        todo,
        colStart,
        colEnd,
        spanCols: colEnd - colStart + 1,
        continuesLeft: todo.start_date < weekStart,
        continuesRight: todo.end_date > weekEnd,
      };
    })
    .sort((a, b) => {
      if (a.colStart !== b.colStart) return a.colStart - b.colStart;
      if (a.spanCols !== b.spanCols) return b.spanCols - a.spanCols;
      return a.todo.start_at.localeCompare(b.todo.start_at);
    });

  // laneOccupancy[lane][col] = occupied
  const laneOccupancy: boolean[][] = [];
  const segments: WeekSpanSegment[] = [];

  for (const item of matching) {
    let assignedLane = -1;
    for (let l = 0; l < laneOccupancy.length; l++) {
      let free = true;
      for (let c = item.colStart; c <= item.colEnd; c++) {
        if (laneOccupancy[l][c]) {
          free = false;
          break;
        }
      }
      if (free) {
        assignedLane = l;
        break;
      }
    }
    if (assignedLane === -1) {
      assignedLane = laneOccupancy.length;
      laneOccupancy.push([false, false, false, false, false, false, false]);
    }
    for (let c = item.colStart; c <= item.colEnd; c++) {
      laneOccupancy[assignedLane][c] = true;
    }
    segments.push({
      ...item,
      lane: assignedLane,
    });
  }

  return { segments, laneCount: laneOccupancy.length };
}

/**
 * 为周视图中某一天的单日时间段/定点待办计算垂直定位与并发分栏
 */
export function layoutTimedBlocksForDay(
  dayTodos: CalendarEventTodo[],
  startHour = 7,
  endHour = 23
): PositionedDayBlock[] {
  const minBound = startHour * 60;
  const maxBound = endHour * 60;
  const totalMinutes = Math.max(60, maxBound - minBound);

  interface RawBlock {
    todo: CalendarEventTodo;
    startMinute: number;
    endMinute: number;
    clampedStart: number;
    clampedEnd: number;
    timeLabel: string;
  }

  const raw: RawBlock[] = [];
  for (const todo of dayTodos) {
    if (todo.is_multi_day) continue;
    const st = new Date(todo.start_at || todo.remind_at);
    if (Number.isNaN(st.getTime())) continue;

    const startMinute = st.getHours() * 60 + st.getMinutes();
    let endMinute = startMinute + 50;
    let timeLabel = `${pad2(st.getHours())}:${pad2(st.getMinutes())}`;

    if (todo.is_time_range && todo.end_at) {
      const et = new Date(todo.end_at);
      if (!Number.isNaN(et.getTime()) && et.getTime() > st.getTime()) {
        endMinute = et.getHours() * 60 + et.getMinutes();
        if (endMinute <= startMinute) {
          endMinute = 24 * 60;
        }
        timeLabel = `${pad2(st.getHours())}:${pad2(st.getMinutes())}–${pad2(et.getHours())}:${pad2(et.getMinutes())}`;
      }
    }

    const clampedStart = Math.max(minBound, Math.min(maxBound - 30, startMinute));
    const clampedEnd = Math.max(clampedStart + 30, Math.min(maxBound, endMinute));

    raw.push({
      todo,
      startMinute,
      endMinute,
      clampedStart,
      clampedEnd,
      timeLabel,
    });
  }

  raw.sort((a, b) => {
    if (a.clampedStart !== b.clampedStart) return a.clampedStart - b.clampedStart;
    return b.clampedEnd - a.clampedEnd;
  });

  // 按重叠簇分栏
  const clusters: RawBlock[][] = [];
  let currentCluster: RawBlock[] = [];
  let clusterEnd = -1;

  for (const item of raw) {
    if (currentCluster.length === 0 || item.clampedStart < clusterEnd) {
      currentCluster.push(item);
      clusterEnd = Math.max(clusterEnd, item.clampedEnd);
    } else {
      clusters.push(currentCluster);
      currentCluster = [item];
      clusterEnd = item.clampedEnd;
    }
  }
  if (currentCluster.length > 0) {
    clusters.push(currentCluster);
  }

  const positioned: PositionedDayBlock[] = [];
  for (const cluster of clusters) {
    const colEnds: number[] = [];
    const assignments: { block: RawBlock; colIndex: number }[] = [];

    for (const block of cluster) {
      let placed = -1;
      for (let c = 0; c < colEnds.length; c++) {
        if (colEnds[c] <= block.clampedStart) {
          placed = c;
          break;
        }
      }
      if (placed === -1) {
        placed = colEnds.length;
        colEnds.push(block.clampedEnd);
      } else {
        colEnds[placed] = block.clampedEnd;
      }
      assignments.push({ block, colIndex: placed });
    }

    const colCount = Math.max(1, colEnds.length);
    for (const { block, colIndex } of assignments) {
      const topPct = ((block.clampedStart - minBound) / totalMinutes) * 100;
      const heightPct = Math.max(
        (30 / totalMinutes) * 100,
        ((block.clampedEnd - block.clampedStart) / totalMinutes) * 100
      );
      positioned.push({
        todo: block.todo,
        topPct,
        heightPct,
        colIndex,
        colCount,
        startMinute: block.startMinute,
        endMinute: block.endMinute,
        timeLabel: block.timeLabel,
      });
    }
  }

  return positioned;
}

export interface ReminderTimeLike {
  remind_at: string;
  start_at?: string;
  end_at?: string;
  status?: string;
}

export function formatReminderRange(
  rem: ReminderTimeLike,
  options?: { showDate?: boolean; todayYmd?: string; compactMultiDay?: boolean }
): string {
  const showDate = options?.showDate ?? true;
  const startRaw = rem.start_at || rem.remind_at;
  const st = new Date(startRaw);
  if (Number.isNaN(st.getTime())) {
    return rem.remind_at || '';
  }

  const sYmd = formatYmd(st);
  const sMd = `${pad2(st.getMonth() + 1)}-${pad2(st.getDate())}`;
  const sHm = `${pad2(st.getHours())}:${pad2(st.getMinutes())}`;
  const sDateLabel = options?.todayYmd && sYmd === options.todayYmd ? '今天' : sMd;

  if (rem.end_at) {
    const et = new Date(rem.end_at);
    if (!Number.isNaN(et.getTime()) && et.getTime() > st.getTime()) {
      const eYmd = formatYmd(et);
      const eMd = `${pad2(et.getMonth() + 1)}-${pad2(et.getDate())}`;
      const eHm = `${pad2(et.getHours())}:${pad2(et.getMinutes())}`;
      if (sYmd === eYmd) {
        return showDate ? `${sDateLabel} ${sHm}–${eHm}` : `${sHm}–${eHm}`;
      }
      if (options?.compactMultiDay) {
        return `${sDateLabel} ~ ${eMd}`;
      }
      return `${sDateLabel} ${sHm} ~ ${eMd} ${eHm}`;
    }
  }

  return showDate ? `${sDateLabel} ${sHm}` : sHm;
}

export function isReminderExpired(rem: ReminderTimeLike, nowMs = Date.now()): boolean {
  if (rem.status && rem.status !== 'pending') return false;
  const refRaw = rem.end_at || rem.remind_at || rem.start_at;
  if (!refRaw) return false;
  const ms = Date.parse(refRaw);
  return !Number.isNaN(ms) && ms < nowMs;
}
