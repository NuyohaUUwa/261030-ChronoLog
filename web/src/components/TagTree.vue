<template>
  <div class="cl-card rounded-2xl p-4 transition-colors">
    <div class="flex items-center justify-between gap-2 mb-3">
      <h4 class="text-xs font-semibold cl-text flex items-center space-x-1.5">
        <TagIcon class="w-3.5 h-3.5 cl-accent-text" />
        <span>{{ viewMode === 'tree' ? '层级标签树' : '灵感标签云' }}</span>
        <span class="text-[10px] font-normal cl-text-muted">({{ calendarStore.tags.length }})</span>
      </h4>

      <div class="flex items-center space-x-1">
        <button
          v-if="notesStore.selectedTag"
          @click="notesStore.setSelectedTag('')"
          class="px-2 py-0.5 rounded-md text-[11px] cl-accent-soft font-medium hover:opacity-85 transition-opacity"
          title="清除当前标签筛选"
        >
          全部
        </button>
        <button
          @click="toggleViewMode"
          class="px-2 py-0.5 rounded-lg text-[11px] font-medium cl-subtle cl-text-secondary hover:opacity-85 border cl-border-soft transition-all"
          :title="viewMode === 'tree' ? '切换为标签云视图' : '切换为树状导航视图'"
        >
          {{ viewMode === 'tree' ? '☁️ 标签云' : '🌳 树状导航' }}
        </button>
      </div>
    </div>

    <div v-if="calendarStore.tags.length === 0" class="py-4 text-center text-xs cl-text-muted">
      暂无标签，记录带分类的笔记后自动生成
    </div>

    <!-- 🌳 多层级可折叠树状导航 -->
    <div v-else-if="viewMode === 'tree'" class="space-y-0.5 max-h-72 overflow-y-auto pr-0.5">
      <div
        v-for="row in visibleRows"
        :key="row.node.fullPath"
        @click="selectTag(row.node.fullPath)"
        class="group flex items-center justify-between rounded-xl py-1.5 pr-2.5 text-xs cursor-pointer transition-all select-none"
        :style="{ paddingLeft: `${row.depth * 14 + 6}px` }"
        :class="
          isTagSelected(row.node.fullPath)
            ? 'bg-brand-600 text-white font-semibold shadow-sm'
            : isAncestorOfSelected(row.node.fullPath)
              ? 'cl-accent-soft cl-accent-text font-medium'
              : 'cl-text-secondary hover:bg-black/5 dark:hover:bg-white/10'
        "
      >
        <div class="flex items-center min-w-0 flex-1 space-x-1">
          <button
            v-if="row.hasChildren"
            type="button"
            @click.stop="toggleExpand(row.node.fullPath)"
            class="p-0.5 rounded hover:bg-black/10 dark:hover:bg-white/10 transition-colors shrink-0"
            :title="row.isExpanded ? '折叠子分类' : '展开子分类'"
          >
            <ChevronDown v-if="row.isExpanded" class="w-3.5 h-3.5" />
            <ChevronRight v-else class="w-3.5 h-3.5" />
          </button>
          <span v-else class="w-4 shrink-0 inline-flex items-center justify-center opacity-50">
            <Hash class="w-3 h-3" />
          </span>

          <FolderOpen v-if="row.hasChildren && row.isExpanded" class="w-3.5 h-3.5 shrink-0 opacity-80" />
          <Folder v-else-if="row.hasChildren" class="w-3.5 h-3.5 shrink-0 opacity-75" />

          <span class="truncate">{{ row.node.name }}</span>
        </div>

        <span
          class="ml-2 shrink-0 px-1.5 py-0.2 rounded-full text-[10px] font-medium"
          :class="
            isTagSelected(row.node.fullPath)
              ? 'bg-white/20 text-white'
              : 'cl-subtle cl-text-muted'
          "
          :title="
            row.hasChildren && row.node.directCount > 0
              ? `直属 ${row.node.directCount} 次，含子分类共 ${row.node.totalCount} 次`
              : `共 ${row.node.totalCount} 次引用`
          "
        >
          {{ row.node.totalCount }}
        </span>
      </div>
    </div>

    <!-- ☁️ 标签云视图 -->
    <div v-else class="flex flex-wrap gap-1.5 max-h-72 overflow-y-auto pt-0.5">
      <button
        v-for="item in sortedCloudTags"
        :key="item.tag"
        @click="selectTag(item.tag)"
        class="px-2.5 py-1 rounded-xl font-medium transition-all inline-flex items-center space-x-1"
        :class="[
          cloudSizeClass(item.count),
          notesStore.selectedTag === item.tag
            ? 'bg-brand-600 text-white shadow-sm'
            : 'cl-subtle cl-text-secondary hover:opacity-85',
        ]"
      >
        <span>#{{ item.tag }}</span>
        <span
          class="text-[10px] px-1.5 rounded-full"
          :class="notesStore.selectedTag === item.tag ? 'bg-white/20 text-white' : 'opacity-70'"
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
  if (notesStore.selectedTag === tag) {
    notesStore.setSelectedTag('');
  } else {
    notesStore.setSelectedTag(tag);
  }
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

const maxCloudCount = computed(() => {
  return sortedCloudTags.value.reduce((max, t) => Math.max(max, t.count), 1);
});

function cloudSizeClass(count: number): string {
  const ratio = count / maxCloudCount.value;
  if (ratio >= 0.75 && count > 1) return 'text-xs font-semibold';
  if (ratio >= 0.4 && count > 1) return 'text-xs';
  return 'text-[11px]';
}
</script>
