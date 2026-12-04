<template>
  <div class="max-w-4xl mx-auto px-4 py-6 space-y-6">
    <!-- 搜索框 -->
    <div class="cl-card rounded-2xl p-4 space-y-3">
      <div class="relative">
        <input
          v-model="keywordInput"
          @keydown.enter="handleSearch"
          type="text"
          placeholder="输入关键词进行 SQLite FTS5 全文秒级检索... (按 Enter 搜索)"
          class="w-full pl-10 pr-24 py-3 cl-input rounded-xl text-sm outline-none transition-all"
        />
        <Search class="w-4 h-4 cl-text-muted absolute left-3.5 top-3.5" />
        <button
          @click="handleSearch"
          class="absolute right-2 top-2 px-4 py-1.5 rounded-lg text-xs font-medium bg-brand-600 hover:bg-brand-700 text-white transition-colors"
        >
          检索
        </button>
      </div>

      <!-- 快速标签筛选（含标签树展开） -->
      <TagFilterBar />
    </div>

    <!-- 结果列表 -->
    <div class="space-y-4">
      <div class="flex items-center justify-between flex-wrap gap-2 text-xs cl-text-muted px-1">
        <div class="flex items-center flex-wrap gap-2">
          <span>检索结果 (共 {{ notesStore.total }} 条)</span>
          <span
            v-if="notesStore.selectedDate"
            class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full cl-accent-soft border border-brand-500/30 font-medium"
          >
            日期: {{ notesStore.selectedDate }}
          </span>
          <span
            v-if="notesStore.selectedTag"
            class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full cl-accent-soft border border-brand-500/30 font-medium"
          >
            #{{ notesStore.selectedTag }}
          </span>
          <span
            v-if="notesStore.searchKeyword"
            class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full cl-accent-soft border border-brand-500/30 font-medium"
          >
            "{{ notesStore.searchKeyword }}"
          </span>
        </div>
        <button
          v-if="notesStore.searchKeyword || notesStore.selectedTag || notesStore.selectedDate"
          type="button"
          @click="clearSearch"
          class="cl-accent-text hover:underline font-medium shrink-0"
        >
          清空搜索条件
        </button>
      </div>

      <!-- 检索失败但已有结果时的浮动警告条 -->
      <div
        v-if="notesStore.errorMessage && notesStore.notes.length > 0"
        class="bg-amber-500/15 border border-amber-500/30 rounded-xl px-4 py-2.5 flex items-center justify-between text-xs text-amber-700 dark:text-amber-300"
      >
        <div class="flex items-center space-x-2">
          <AlertTriangle class="w-4 h-4 text-amber-500 shrink-0" />
          <span>{{ notesStore.errorMessage }}</span>
        </div>
        <button
          type="button"
          @click="notesStore.retryFetch()"
          class="underline font-medium hover:opacity-80 shrink-0 ml-2"
        >
          重试检索
        </button>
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
          <span>重新检索</span>
        </button>
      </div>

      <div v-if="notesStore.loading && notesStore.notes.length === 0" class="py-12 text-center cl-text-muted text-sm">
        正在检索足迹...
      </div>

      <div v-if="!notesStore.loading && !notesStore.errorMessage && notesStore.notes.length === 0" class="cl-card rounded-2xl p-8 text-center cl-text-muted text-sm">
        未找到匹配的笔记
      </div>

      <template v-if="notesStore.notes.length > 0">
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
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue';
import { Search, AlertTriangle, RotateCcw } from 'lucide-vue-next';
import { useNotesStore } from '../stores/notes';
import NoteCard from '../components/NoteCard.vue';
import TagFilterBar from '../components/TagFilterBar.vue';

const notesStore = useNotesStore();
const keywordInput = ref(notesStore.searchKeyword);

watch(
  () => notesStore.searchKeyword,
  (next) => {
    keywordInput.value = next;
  }
);

onMounted(() => {
  notesStore.fetchNotes();
});

function handleSearch() {
  notesStore.setSearchKeyword(keywordInput.value.trim());
}

function clearSearch() {
  keywordInput.value = '';
  notesStore.clearFilters();
}
</script>
