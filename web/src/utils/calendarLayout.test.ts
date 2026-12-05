import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import type { CalendarEventTodo } from '../api/client';
import {
  buildMonthGrid,
  formatReminderRange,
  isReminderExpired,
  layoutMultiDaySpansForWeek,
  layoutTimedBlocksForDay,
} from './calendarLayout';

function makeTodo(overrides: Partial<CalendarEventTodo> = {}): CalendarEventTodo {
  return {
    note_id: 'n1',
    rem_id: 'r1',
    title: '任务',
    remind_at: '2026-12-05T10:00:00+08:00',
    start_at: '2026-12-05T10:00:00+08:00',
    start_date: '2026-12-05',
    end_date: '2026-12-05',
    is_multi_day: false,
    is_time_range: false,
    status: 'pending',
    is_overdue: false,
    tags: [],
    note_preview: '',
    ...overrides,
  };
}

describe('calendarLayout engine', () => {
  it('buildMonthGrid builds Monday-first weeks covering the full month', () => {
    const grid = buildMonthGrid(2026, 12, '2026-12-05');
    assert.equal(grid.gridStart, '2026-11-30');
    assert.equal(grid.gridEnd, '2027-01-03');
    assert.equal(grid.weeks.length, 5);
    assert.equal(grid.weeks[0].days[0].dateStr, '2026-11-30');
    assert.equal(grid.weeks[0].days[5].isToday, true);
  });

  it('layoutMultiDaySpansForWeek packs overlapping multi-day spans into non-colliding lanes with wrap flags', () => {
    const weekDates = [
      '2026-12-07',
      '2026-12-08',
      '2026-12-09',
      '2026-12-10',
      '2026-12-11',
      '2026-12-12',
      '2026-12-13',
    ];
    const todos = [
      makeTodo({
        rem_id: 'r_wrap',
        title: '跨周发布窗',
        start_at: '2026-12-05T09:00:00+08:00',
        end_at: '2026-12-09T18:00:00+08:00',
        start_date: '2026-12-05',
        end_date: '2026-12-09',
        is_multi_day: true,
        is_time_range: true,
      }),
      makeTodo({
        rem_id: 'r_overlap',
        title: '核心联调',
        start_at: '2026-12-08T09:00:00+08:00',
        end_at: '2026-12-11T18:00:00+08:00',
        start_date: '2026-12-08',
        end_date: '2026-12-11',
        is_multi_day: true,
        is_time_range: true,
      }),
      makeTodo({
        rem_id: 'r_tail',
        title: '周末复盘冲刺',
        start_at: '2026-12-10T09:00:00+08:00',
        end_at: '2026-12-15T18:00:00+08:00',
        start_date: '2026-12-10',
        end_date: '2026-12-15',
        is_multi_day: true,
        is_time_range: true,
      }),
    ];

    const { segments, laneCount } = layoutMultiDaySpansForWeek(weekDates, todos);
    assert.equal(laneCount, 2);
    const wrapSeg = segments.find((s) => s.todo.rem_id === 'r_wrap')!;
    assert.equal(wrapSeg.colStart, 0);
    assert.equal(wrapSeg.colEnd, 2);
    assert.equal(wrapSeg.continuesLeft, true);
    assert.equal(wrapSeg.continuesRight, false);
    assert.equal(wrapSeg.lane, 0);

    const overlapSeg = segments.find((s) => s.todo.rem_id === 'r_overlap')!;
    assert.equal(overlapSeg.lane, 1);

    const tailSeg = segments.find((s) => s.todo.rem_id === 'r_tail')!;
    assert.equal(tailSeg.lane, 0);
    assert.equal(tailSeg.continuesRight, true);
  });

  it('layoutTimedBlocksForDay separates concurrent time blocks into columns', () => {
    const blocks = layoutTimedBlocksForDay([
      makeTodo({
        rem_id: 'a',
        start_at: '2026-12-05T09:00:00+08:00',
        end_at: '2026-12-05T11:00:00+08:00',
        is_time_range: true,
      }),
      makeTodo({
        rem_id: 'b',
        start_at: '2026-12-05T10:00:00+08:00',
        end_at: '2026-12-05T11:30:00+08:00',
        is_time_range: true,
      }),
      makeTodo({
        rem_id: 'c',
        start_at: '2026-12-05T14:00:00+08:00',
        end_at: '2026-12-05T15:00:00+08:00',
        is_time_range: true,
      }),
    ]);

    const blockA = blocks.find((b) => b.todo.rem_id === 'a')!;
    const blockB = blocks.find((b) => b.todo.rem_id === 'b')!;
    const blockC = blocks.find((b) => b.todo.rem_id === 'c')!;
    assert.equal(blockA.colCount, 2);
    assert.equal(blockB.colCount, 2);
    assert.notEqual(blockA.colIndex, blockB.colIndex);
    assert.equal(blockC.colCount, 1);
    assert.ok(blockA.heightPct > 0 && blockB.topPct > blockA.topPct);
  });

  it('formatReminderRange and isReminderExpired handle same-day range, multi-day range and point reminders', () => {
    const sameDay = formatReminderRange({
      remind_at: '2026-12-05T14:00:00+08:00',
      start_at: '2026-12-05T14:00:00+08:00',
      end_at: '2026-12-05T16:30:00+08:00',
    });
    assert.match(sameDay, /14:00–16:30/);

    const multiDay = formatReminderRange(
      {
        remind_at: '2026-12-04T09:00:00+08:00',
        start_at: '2026-12-04T09:00:00+08:00',
        end_at: '2026-12-06T18:00:00+08:00',
      },
      { compactMultiDay: true }
    );
    assert.equal(multiDay, '12-04 ~ 12-06');

    const nowMs = Date.parse('2026-12-05T15:00:00+08:00');
    assert.equal(
      isReminderExpired(
        {
          remind_at: '2026-12-05T14:00:00+08:00',
          end_at: '2026-12-05T16:30:00+08:00',
          status: 'pending',
        },
        nowMs
      ),
      false
    );
    assert.equal(
      isReminderExpired(
        {
          remind_at: '2026-12-05T12:00:00+08:00',
          end_at: '2026-12-05T14:00:00+08:00',
          status: 'pending',
        },
        nowMs
      ),
      true
    );
  });
});
