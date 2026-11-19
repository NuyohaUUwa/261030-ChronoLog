<template>
  <div class="space-y-2">
    <div class="flex items-center space-x-1.5 overflow-x-auto py-1 scrollbar-none">
      <button
        @click="showMobileTree = !showMobileTree"
        class="px-2.5 py-1 rounded-full text-xs font-medium shrink-0 flex items-center space-x-1 border cl-border transition-colors"
        :class="showMobileTree ? 'bg-brand-600 text-white border-transparent' : 'cl-card cl-text-secondary hover:opacity-85'"
        title="展开或收起多层级标签树"
      >
        <FolderTree class="w-3.5 h-3.5" />
        <span>标签树</span>
      </button>

      <button
        @click="notesStore.setSelectedTag('')"
        class="px-3 py-1 rounded-full text-xs font-medium shrink-0 transition-colors"
        :class="!notesStore.selectedTag ? 'bg-brand-600 text-white shadow-sm' : 'cl-subtle cl-text-secondary hover:opacity-85'"
      >
        全部
      </button>

      <button
        v-for="item in calendarStore.tags"
        :key="item.tag"
        @click="toggleTag(item.tag)"
        class="px-3 py-1 rounded-full text-xs font-medium shrink-0 flex items-center space-x-1 transition-colors"
        :class="notesStore.selectedTag === item.tag ? 'bg-brand-600 text-white shadow-sm' : 'cl-subtle cl-text-secondary hover:opacity-85'"
      >
        <span>#{{ item.tag }}</span>
        <span
          class="text-[10px] px-1.5 py-0.2 rounded-full"
          :class="notesStore.selectedTag === item.tag ? 'bg-white/20 text-white' : 'opacity-70'"
        >
          {{ item.count }}
        </span>
      </button>
    </div>

    <!-- 移动端折叠展开的多层级标签树面板 -->
    <div v-if="showMobileTree" class="pt-1">
      <TagTree />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { FolderTree } from 'lucide-vue-next';
import { useCalendarStore } from '../stores/calendar';
import { useNotesStore } from '../stores/notes';
import TagTree from './TagTree.vue';

const calendarStore = useCalendarStore();
const notesStore = useNotesStore();
const showMobileTree = ref(false);

onMounted(() => {
  if (calendarStore.tags.length === 0) {
    calendarStore.fetchTags();
  }
});

function toggleTag(tag: string) {
  if (notesStore.selectedTag === tag) {
    notesStore.setSelectedTag('');
  } else {
    notesStore.setSelectedTag(tag);
  }
}
</script>
