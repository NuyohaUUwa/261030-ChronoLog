<template>
  <section
    aria-label="标签导航"
    class="cl-card rounded-[var(--cl-radius-outer)] p-3.5 transition-colors"
  >
    <div class="flex items-center justify-between gap-2 mb-2.5 px-0.5">
      <h2 class="text-xs font-semibold cl-text flex items-center gap-1.5">
        <TagIcon class="w-3.5 h-3.5 cl-accent-text shrink-0" aria-hidden="true" />
        <span>标签</span>
        <span class="text-xs font-normal cl-text-muted cl-tabular">{{ calendarStore.tags.length }}</span>
      </h2>

      <div class="flex items-center gap-1">
        <button
          v-if="notesStore.selectedTag"
          type="button"
          @click="clearSelectedTag"
          class="cl-btn-ghost cl-touch-target px-2.5 py-1 rounded-[var(--cl-radius-control)] text-xs cl-accent-soft font-medium"
          title="清除当前标签筛选"
        >
          全部
        </button>
        <button
          type="button"
          @click="toggleViewMode"
          class="cl-btn-ghost cl-touch-target inline-flex items-center justify-center p-1.5 rounded-[var(--cl-radius-control)] cl-text-muted hover:cl-text"
          :title="viewMode === 'tree' ? '切换为标签云' : '切换为层级树'"
          :aria-label="viewMode === 'tree' ? '切换为标签云视图' : '切换为层级树视图'"
        >
          <Cloud v-if="viewMode === 'tree'" class="w-4 h-4 md:w-3.5 md:h-3.5" aria-hidden="true" />
          <FolderTree v-else class="w-4 h-4 md:w-3.5 md:h-3.5" aria-hidden="true" />
        </button>
      </div>
    </div>

    <!-- 空状态：提供明确操作引导 -->
    <StatePanel
      v-if="calendarStore.tags.length === 0"
      variant="empty"
      title="还没有标签"
      description="在上方记一条带 #标签 的内容，或保存后由 AI 自动归类标签。"
      action-label="去记一条"
      @action="handleEmptyAction"
    />

    <template v-else>
      <!-- 超过 30 个标签时提供快速筛选输入框 -->
      <div v-if="calendarStore.tags.length > 30" class="mb-2.5 relative">
        <Search
          class="w-3.5 h-3.5 cl-text-muted absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none"
          aria-hidden="true"
        />
        <input
          v-model="tagFilter"
          type="text"
          aria-label="快速筛选标签"
          placeholder="筛选标签名称..."
          class="w-full min-h-[44px] md:min-h-[34px] pl-8 pr-8 py-1.5 cl-input rounded-[var(--cl-radius-control)] text-xs outline-none"
        />
        <button
          v-if="tagFilter"
          type="button"
          @click="tagFilter = ''"
          aria-label="清空标签筛选词"
          class="cl-touch-target absolute right-1 top-1/2 -translate-y-1/2 p-1 rounded-[var(--cl-radius-control)] cl-text-muted hover:cl-text flex items-center justify-center"
        >
          <X class="w-3.5 h-3.5" aria-hidden="true" />
        </button>
      </div>

      <div
        v-if="normalizedTagFilter && filteredTags.length === 0"
        class="py-5 px-3 text-center text-xs cl-text-muted rounded-[var(--cl-radius-inner)] cl-subtle space-y-2"
      >
        <p class="break-words">没有匹配「{{ tagFilter.trim() }}」的标签</p>
        <button
          type="button"
          @click="tagFilter = ''"
          class="cl-btn-secondary cl-touch-target px-3 py-1 rounded-[var(--cl-radius-control)] text-xs font-medium"
        >
          清空标签筛选
        </button>
      </div>

      <!-- 多层级可折叠树状导航 -->
      <div
        v-else-if="viewMode === 'tree'"
        class="space-y-0.5 max-h-[min(60vh,calc(100vh-14rem))] overflow-y-auto pr-0.5"
      >
        <div
          v-for="row in visibleRows"
          :key="row.node.fullPath"
          class="group flex items-center justify-between rounded-[var(--cl-radius-control)] py-1 md:py-1 pr-2 text-xs transition-colors"
          :style="{ paddingLeft: `${row.depth * 12 + 4}px` }"
          :class="
            isTagSelected(row.node.fullPath)
              ? 'cl-btn-primary font-medium'
              : isAncestorOfSelected(row.node.fullPath)
                ? 'cl-accent-soft font-medium'
                : 'cl-text-secondary hover:cl-subtle'
          "
        >
          <div class="flex items-center min-w-0 flex-1 gap-1">
            <button
              v-if="row.hasChildren"
              type="button"
              @click.stop="toggleExpand(row.node.fullPath)"
              class="cl-touch-target inline-flex items-center justify-center p-1 md:p-0.5 rounded-[var(--cl-radius-control)] hover:bg-black/10 dark:hover:bg-white/10 transition-colors shrink-0"
              :aria-label="row.isExpanded ? `折叠 ${row.node.name}` : `展开 ${row.node.name}`"
              :aria-expanded="row.isExpanded"
              :title="row.isExpanded ? '折叠子分类' : '展开子分类'"
            >
              <ChevronDown v-if="row.isExpanded" class="w-3.5 h-3.5" aria-hidden="true" />
              <ChevronRight v-else class="w-3.5 h-3.5" aria-hidden="true" />
            </button>
            <span v-else class="w-4 shrink-0 inline-flex items-center justify-center opacity-60" aria-hidden="true">
              <Hash class="w-3 h-3" />
            </span>

            <button
              type="button"
              @click="selectTag(row.node.fullPath)"
              :aria-pressed="isTagSelected(row.node.fullPath)"
              :title="row.node.fullPath"
              class="cl-touch-target flex items-center min-w-0 flex-1 gap-1.5 text-left py-1 md:py-0.5"
            >
              <FolderOpen
                v-if="row.hasChildren && row.isExpanded"
                class="w-3.5 h-3.5 shrink-0 opacity-80"
                aria-hidden="true"
              />
              <Folder
                v-else-if="row.hasChildren"
                class="w-3.5 h-3.5 shrink-0 opacity-75"
                aria-hidden="true"
              />
              <span class="truncate">{{ row.node.name }}</span>
            </button>
          </div>

          <span
            class="ml-2 shrink-0 text-xs cl-tabular"
            :class="isTagSelected(row.node.fullPath) ? 'opacity-90' : 'cl-text-muted'"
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
      <div
        v-else
        class="flex flex-wrap gap-1.5 max-h-[min(60vh,calc(100vh-14rem))] overflow-y-auto pt-0.5 pr-0.5"
      >
        <button
          v-for="item in sortedCloudTags"
          :key="item.tag"
          type="button"
          @click="selectTag(item.tag)"
          :aria-pressed="notesStore.selectedTag === item.tag"
          :title="`#${item.tag}（${item.count} 条）`"
          class="cl-touch-target max-w-full px-2.5 py-1.5 md:py-1 rounded-[var(--cl-radius-control)] text-xs font-medium transition-colors inline-flex items-center gap-1"
          :class="
            notesStore.selectedTag === item.tag
              ? 'cl-btn-primary'
              : 'cl-subtle cl-text-secondary hover:cl-text'
          "
        >
          <span class="truncate max-w-[160px]">#{{ item.tag }}</span>
          <span
            class="text-[11px] cl-tabular shrink-0"
            :class="notesStore.selectedTag === item.tag ? 'opacity-90' : 'cl-text-muted'"
          >
            {{ item.count }}
          </span>
        </button>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import {
  ChevronDown,
  ChevronRight,
  Cloud,
  Folder,
  FolderOpen,
  FolderTree,
  Hash,
  Search,
  Tag as TagIcon,
  X,
} from 'lucide-vue-next';
import { useCalendarStore } from '../stores/calendar';
import { useNotesStore } from '../stores/notes';
import { useUiStore } from '../stores/ui';
import StatePanel from './ui/StatePanel.vue';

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
const uiStore = useUiStore();

const initialMode = (() => {
  try {
    return localStorage.getItem(VIEW_MODE_KEY) === 'cloud' ? 'cloud' : 'tree';
  } catch {
    return 'tree';
  }
})();

const viewMode = ref<'tree' | 'cloud'>(initialMode);
const collapsedMap = ref<Record<string, boolean>>({});
const tagFilter = ref('');

const normalizedTagFilter = computed(() => tagFilter.value.trim().toLowerCase());

const filteredTags = computed(() => {
  const q = normalizedTagFilter.value;
  if (!q) return calendarStore.tags;
  return calendarStore.tags.filter((item) => item.tag.toLowerCase().includes(q));
});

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

function clearSelectedTag() {
  notesStore.setSelectedTag('');
  emit('select', '');
}

function handleEmptyAction() {
  emit('select', '');
  uiStore.requestFocusQuickCapture();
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

  for (const item of filteredTags.value) {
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
  const forceExpanded = normalizedTagFilter.value.length > 0;
  const walk = (nodes: TagTreeNode[], depth: number) => {
    for (const node of nodes) {
      const hasChildren = node.children.length > 0;
      const isExpanded = forceExpanded || !collapsedMap.value[node.fullPath];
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
  return [...filteredTags.value].sort((a, b) => b.count - a.count || a.tag.localeCompare(b.tag, 'zh-CN'));
});
</script>
