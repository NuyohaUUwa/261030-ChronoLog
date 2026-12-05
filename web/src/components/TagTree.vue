<template>
  <div class="cl-card rounded-2xl p-3.5 transition-colors">
    <div class="flex items-center justify-between gap-2 mb-2.5 px-0.5">
      <h4 class="text-xs font-semibold cl-text flex items-center gap-1.5">
        <TagIcon class="w-3.5 h-3.5 cl-accent-text" />
        <span>标签</span>
        <span class="text-[11px] font-normal cl-text-muted tabular-nums">{{ calendarStore.tags.length }}</span>
      </h4>

      <div class="flex items-center gap-1">
        <button
          v-if="notesStore.selectedTag"
          type="button"
          @click="notesStore.setSelectedTag('')"
          class="px-2 py-0.5 rounded-md text-[11px] cl-accent-soft font-medium hover:opacity-85 transition-opacity"
          title="清除当前标签筛选"
        >
          全部
        </button>
        <button
          type="button"
          @click="toggleViewMode"
          class="p-1 rounded-md cl-text-muted hover:cl-text hover:bg-black/[0.04] dark:hover:bg-white/[0.06] transition-colors"
          :title="viewMode === 'tree' ? '切换为标签云' : '切换为层级树'"
          :aria-label="viewMode === 'tree' ? '切换为标签云视图' : '切换为层级树视图'"
        >
          <Cloud v-if="viewMode === 'tree'" class="w-3.5 h-3.5" />
          <FolderTree v-else class="w-3.5 h-3.5" />
        </button>
      </div>
    </div>

    <div v-if="calendarStore.tags.length === 0" class="py-5 text-center text-xs cl-text-muted">
      记录后将自动归类标签
    </div>

    <!-- 多层级可折叠树状导航 -->
    <div v-else-if="viewMode === 'tree'" class="space-y-0.5 max-h-[calc(100vh-11rem)] overflow-y-auto pr-0.5">
      <div
        v-for="row in visibleRows"
        :key="row.node.fullPath"
        class="group flex items-center justify-between rounded-lg py-1.5 pr-2 text-xs transition-colors"
        :style="{ paddingLeft: `${row.depth * 12 + 4}px` }"
        :class="
          isTagSelected(row.node.fullPath)
            ? 'bg-brand-600 text-white font-medium'
            : isAncestorOfSelected(row.node.fullPath)
              ? 'cl-accent-soft cl-accent-text font-medium'
              : 'cl-text-secondary hover:bg-black/[0.04] dark:hover:bg-white/[0.05]'
        "
      >
        <div class="flex items-center min-w-0 flex-1 gap-1">
          <button
            v-if="row.hasChildren"
            type="button"
            @click.stop="toggleExpand(row.node.fullPath)"
            class="p-0.5 rounded hover:bg-black/10 dark:hover:bg-white/10 transition-colors shrink-0"
            :aria-label="row.isExpanded ? `折叠 ${row.node.name}` : `展开 ${row.node.name}`"
            :title="row.isExpanded ? '折叠子分类' : '展开子分类'"
          >
            <ChevronDown v-if="row.isExpanded" class="w-3.5 h-3.5" />
            <ChevronRight v-else class="w-3.5 h-3.5" />
          </button>
          <span v-else class="w-4 shrink-0 inline-flex items-center justify-center opacity-45">
            <Hash class="w-3 h-3" />
          </span>

          <button
            type="button"
            @click="selectTag(row.node.fullPath)"
            :aria-pressed="isTagSelected(row.node.fullPath)"
            class="flex items-center min-w-0 flex-1 gap-1.5 text-left"
          >
            <FolderOpen v-if="row.hasChildren && row.isExpanded" class="w-3.5 h-3.5 shrink-0 opacity-75" />
            <Folder v-else-if="row.hasChildren" class="w-3.5 h-3.5 shrink-0 opacity-70" />
            <span class="truncate">{{ row.node.name }}</span>
          </button>
        </div>

        <span
          class="ml-2 shrink-0 text-[11px] tabular-nums"
          :class="isTagSelected(row.node.fullPath) ? 'text-white/85' : 'cl-text-muted'"
          :title="
            row.hasChildren && row.node.directCount > 0
              ? `直属 ${row.node.directCount} 条，含子分类共 ${row.node.totalCount} 条`
              : `共 ${row.node.totalCount} 条`
          "
        >
          {{ row.node.totalCount }}
        </span>
      </div>
    </div>

    <!-- 标签云视图 -->
    <div v-else class="flex flex-wrap gap-1.5 max-h-[calc(100vh-11rem)] overflow-y-auto pt-0.5">
      <button
        v-for="item in sortedCloudTags"
        :key="item.tag"
        type="button"
        @click="selectTag(item.tag)"
        :aria-pressed="notesStore.selectedTag === item.tag"
        class="px-2 py-1 rounded-lg text-xs font-medium transition-colors inline-flex items-center gap-1"
        :class="
          notesStore.selectedTag === item.tag
            ? 'bg-brand-600 text-white'
            : 'cl-subtle cl-text-secondary hover:cl-text'
        "
      >
        <span>#{{ item.tag }}</span>
        <span
          class="text-[10px] tabular-nums"
          :class="notesStore.selectedTag === item.tag ? 'text-white/80' : 'cl-text-muted'"
        >
          {{ item.count }}
        </span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import {
  Tag as TagIcon,
  ChevronRight,
  ChevronDown,
  Folder,
  FolderOpen,
  FolderTree,
  Cloud,
  Hash,
} from 'lucide-vue-next';
import { useCalendarStore } from '../stores/calendar';
import { useNotesStore } from '../stores/notes';

interface TagTreeNode {
  name: string;
  fullPath: string;
  directCount: number;
  totalCount: number;
  children: TagTreeNode[];
}

interface VisibleTagRow {
  node: TagTreeNode;
  depth: number;
  hasChildren: boolean;
  isExpanded: boolean;
}

const emit = defineEmits<{
  (e: 'select', tag: string): void;
}>();

const VIEW_MODE_KEY = 'chronolog_tag_view_mode';

const calendarStore = useCalendarStore();
const notesStore = useNotesStore();

const initialMode = (() => {
  try {
    return localStorage.getItem(VIEW_MODE_KEY) === 'cloud' ? 'cloud' : 'tree';
  } catch {
    return 'tree';
  }
})();

const viewMode = ref<'tree' | 'cloud'>(initialMode);
const collapsedMap = ref<Record<string, boolean>>({});

function toggleViewMode() {
  viewMode.value = viewMode.value === 'tree' ? 'cloud' : 'tree';
  try {
    localStorage.setItem(VIEW_MODE_KEY, viewMode.value);
  } catch {
    // ignore storage errors
  }
}

function toggleExpand(fullPath: string) {
  collapsedMap.value[fullPath] = !collapsedMap.value[fullPath];
}

function selectTag(tag: string) {
  const next = notesStore.selectedTag === tag ? '' : tag;
  notesStore.setSelectedTag(next);
  emit('select', next);
}

function isTagSelected(fullPath: string): boolean {
  return notesStore.selectedTag === fullPath;
}

function isAncestorOfSelected(fullPath: string): boolean {
  return !!notesStore.selectedTag && notesStore.selectedTag.startsWith(`${fullPath}/`);
}

const treeRoots = computed<TagTreeNode[]>(() => {
  const roots: TagTreeNode[] = [];
  const nodeMap = new Map<string, TagTreeNode>();

  for (const item of calendarStore.tags) {
    const segments = item.tag
      .split('/')
      .map((s) => s.trim())
      .filter((s) => s.length > 0);
    if (segments.length === 0) continue;

    let currentPath = '';
    let parentChildren = roots;

    segments.forEach((seg, idx) => {
      currentPath = currentPath ? `${currentPath}/${seg}` : seg;
      let node = nodeMap.get(currentPath);
      if (!node) {
        node = {
          name: seg,
          fullPath: currentPath,
          directCount: 0,
          totalCount: 0,
          children: [],
        };
        nodeMap.set(currentPath, node);
        parentChildren.push(node);
      }
      if (idx === segments.length - 1) {
        node.directCount += item.count;
      }
      parentChildren = node.children;
    });
  }

  const finalize = (nodes: TagTreeNode[]): number => {
    let sum = 0;
    for (const node of nodes) {
      const childTotal = finalize(node.children);
      node.totalCount = node.directCount + childTotal;
      sum += node.totalCount;
    }
    nodes.sort((a, b) => b.totalCount - a.totalCount || a.name.localeCompare(b.name, 'zh-CN'));
    return sum;
  };

  finalize(roots);
  return roots;
});

const visibleRows = computed<VisibleTagRow[]>(() => {
  const rows: VisibleTagRow[] = [];
  const walk = (nodes: TagTreeNode[], depth: number) => {
    for (const node of nodes) {
      const hasChildren = node.children.length > 0;
      const isExpanded = !collapsedMap.value[node.fullPath];
      rows.push({ node, depth, hasChildren, isExpanded });
      if (hasChildren && isExpanded) {
        walk(node.children, depth + 1);
      }
    }
  };
  walk(treeRoots.value, 0);
  return rows;
});

const sortedCloudTags = computed(() => {
  return [...calendarStore.tags].sort((a, b) => b.count - a.count || a.tag.localeCompare(b.tag, 'zh-CN'));
});
</script>
