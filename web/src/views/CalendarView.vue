<template>
  <div class="max-w-[1260px] mx-auto px-3 sm:px-6 pt-4 sm:pt-6 pb-8 space-y-5">
    <PageHeader
      title="时光日历"
      subtitle="年度足迹热力图与按日多维节奏剖析"
    >
      <template #actions>
        <router-link
          to="/calendar/full"
          class="cl-btn-primary cl-touch-target md:min-h-0 px-3.5 py-2 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
        >
          <CalendarRange class="w-3.5 h-3.5" aria-hidden="true" />
          <span>进入大日历</span>
        </router-link>
      </template>
    </PageHeader>

    <!-- 顶部：年度足迹热力图（桌面端零溢出、移动端默认展示最新月份） -->
    <ActivityHeatmap
      :compact="false"
      :emit-only="true"
      :selected-date="inspectedDate"
      @select-date="handleHeatmapSelectDate"
    />

    <!-- 主区：精炼多维统计与选中日剖析 -->
    <DateAnalyticsPanel
      :inspected-date="inspectedDate"
      @update:inspected-date="handlePanelSelectDate"
    />
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue';
import { CalendarRange } from 'lucide-vue-next';
import { useNotesStore } from '../stores/notes';
import { useCalendarStore } from '../stores/calendar';
import PageHeader from '../components/ui/PageHeader.vue';
import ActivityHeatmap from '../components/ActivityHeatmap.vue';
import DateAnalyticsPanel from '../components/DateAnalyticsPanel.vue';

function getLocalTodayYmd(): string {
  const now = new Date();
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

const notesStore = useNotesStore();
const calendarStore = useCalendarStore();

const userPickedDate = ref(false);
const inspectedDate = ref(
  notesStore.selectedDate || calendarStore.analytics?.end_date || getLocalTodayYmd()
);

function handleHeatmapSelectDate(date: string) {
  if (!date) return;
  userPickedDate.value = true;
  inspectedDate.value = date;
}

function handlePanelSelectDate(date: string) {
  if (!date) return;
  userPickedDate.value = true;
  inspectedDate.value = date;
}

watch(
  () => calendarStore.analytics?.end_date,
  (endDate) => {
    if (!userPickedDate.value && !notesStore.selectedDate && endDate) {
      inspectedDate.value = endDate;
    }
  }
);

onMounted(() => {
  void calendarStore.fetchHeatmap();
});
</script>
