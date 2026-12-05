<template>
  <section
    aria-label="标签导航"
    class="cl-card rounded-outer p-3.5 transition-colors"
  >
    <div class="flex items-center justify-between gap-2 mb-2.5 px-0.5">
      <h2 class="text-[13px] font-semibold cl-text flex items-center gap-1.5 tracking-[-0.01em]">
        <TagIcon class="w-3.5 h-3.5 cl-accent-text shrink-0" aria-hidden="true" />
        <span>标签</span>
        <span class="text-[11px] font-normal cl-text-muted cl-tabular">{{ calendarStore.tags.length }}</span>
      </h2>

      <div class="flex items-center gap-1">
        <button
          v-if="notesStore.selectedTag"
          type="button"
          @click="clearSelectedTag"
          class="cl-btn-ghost cl-touch-target md:min-h-0 px-2 py-0.5 rounded-control text-[11px] cl-accent-text hover:underline font-medium"
          title="清除当前标签筛选"
        >
          全部
        </button>
        <button
          type="button"
          @click="toggleViewMode"
          class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 inline-flex items-center justify-center rounded-control cl-text-muted hover:cl-text"
          :title="viewMode === 'tree' ? '切换为标签云' : '切换为层级树'"
          :aria-label="viewMode === 'tree' ? '切换为标签云视图' : '切换为层级树视图'"
        >
          <Cloud v-if="viewMode === 'tree'" class="w-3.5 h-3.5" aria-hidden="true" />
          <FolderTree v-else class="w-3.5 h-3.5" aria-hidden="true" />
        </button>
      </div>
    </div>

    <!-- 空状态 -->
    <div
      v-if="calendarStore.tags.length === 0"
      class="py-5 px-2 text-center space-y-2"
    >
      <p class="text-xs cl-text-muted leading-relaxed">
        记事中加入 #标签，或等待 AI 自动归类
      </p>
      <button
        type="button"
        @click="handleEmptyAction"
        class="cl-btn-secondary cl-touch-target md:min-h-0 px-3 py-1 rounded-control text-xs font-medium"
      >
        去记一条
      </button>
    </div>

    <template v-else>
      <!-- 超过 18 个标签时提供快速筛选输入框 -->
      <div v-if="calendarStore.tags.length > 18" class="mb-2 relative">
        <Search
          class="w-3.5 h-3.5 cl-text-muted absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none"
          aria-hidden="true"
        />
        <input
          v-model="tagFilter"
          type="text"
          aria-label="快速筛选标签"
          placeholder="筛选标签..."
          class="w-full min-h-[44px] md:min-h-0 md:h-8 pl-8 pr-7 cl-input rounded-control text-xs outline-none"
        />
        <button
          v-if="tagFilter"
          type="button"
          @click="tagFilter = ''"
          aria-label="清空标签筛选词"
          class="cl-touch-target md:w-6 md:h-6 absolute right-1 top-1/2 -translate-y-1/2 rounded-control cl-text-muted hover:cl-text flex items-center justify-center"
        >
          <X class="w-3 h-3" aria-hidden="true" />
        </button>
      </div>

      <div
        v-if="normalizedTagFilter && filteredTags.length === 0"
        class="py-4 px-2 text-center text-xs cl-text-muted space-y-1.5"
      >
        <p class="break-words">未匹配到「{{ tagFilter.trim() }}」</p>
        <button
          type="button"
          @click="tagFilter = ''"
          class="cl-btn-ghost cl-touch-target md:min-h-0 px-2 py-0.5 rounded-control text-xs cl-accent-text hover:underline"
        >
          清空筛选
        </button>
      </div>

      <!-- 多层级可折叠树状导航 -->
      <div
        v-else-if="viewMode === 'tree'"
        class="space-y-0.5 max-h-[min(44vh,340px)] overflow-y-auto pr-0.5"
      >
        <div
          v-for="row in visibleRows"
          :key="row.node.fullPath"
          class="group flex items-center justify-between rounded-control py-1 pr-2 text-xs transition-colors"
          :style="{ paddingLeft: `${row.depth * 12 + 4}px` }"
          :class="
            isTagSelected(row.node.fullPath)
              ? 'cl-accent-soft font-semibold'
              : isAncestorOfSelected(row.node.fullPath)
                ? 'cl-subtle cl-text font-medium'
                : 'cl-text-secondary hover:cl-subtle hover:cl-text'
          "
        >
          <div class="flex items-center min-w-0 flex-1 gap-1">
            <button
              v-if="row.hasChildren"
              type="button"
              @click.stop="toggleExpand(row.node.fullPath)"
              class="cl-touch-target md:w-5 md:h-5 inline-flex items-center justify-center rounded-control hover:bg-black/5 dark:hover:bg-white/10 transition-colors shrink-0"
              :aria-label="row.isExpanded ? `折叠 ${row.node.name}` : `展开 ${row.node.name}`"
              :aria-expanded="row.isExpanded"
            >
              <ChevronDown v-if="row.isExpanded" class="w-3 h-3" aria-hidden="true" />
              <ChevronRight v-else class="w-3 h-3" aria-hidden="true" />
            </button>
            <span v-else class="w-4 shrink-0 inline-flex items-center justify-center opacity-50" aria-hidden="true">
              <Hash class="w-3 h-3" />
            </span>

            <button
              type="button"
              @click="selectTag(row.node.fullPath)"
              :aria-pressed="isTagSelected(row.node.fullPath)"
              :title="row.node.fullPath"
              class="cl-touch-target md:min-h-0 flex items-center min-w-0 flex-1 gap-1.5 text-left py-1 md:py-0.5"
            >
              <FolderOpen
                v-if="row.hasChildren && row.isExpanded"
                class="w-3.5 h-3.5 shrink-0 opacity-75"
                aria-hidden="true"
              />
              <Folder
                v-else-if="row.hasChildren"
                class="w-3.5 h-3.5 shrink-0 opacity-70"
                aria-hidden="true"
              />
              <span class="truncate">{{ row.node.name }}</span>
            </button>
          </div>

          <span
            class="ml-2 shrink-0 text-[11px] cl-tabular"
            :class="isTagSelected(row.node.fullPath) ? 'cl-accent-text font-medium' : 'cl-text-muted'"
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

      <!-- 紧凑标签云视图（单行可并排展示） -->
      <div
        v-else
        class="flex flex-wrap gap-1.5 max-h-[min(44vh,340px)] overflow-y-auto pt-0.5 pr-0.5"
      >
        <button
          v-for="item in sortedCloudTags"
          :key="item.tag"
          type="button"
          @click="selectTag(item.tag)"
          :aria-pressed="notesStore.selectedTag === item.tag"
          :title="`#${item.tag}（${item.count} 条）`"
          class="cl-touch-target md:min-h-0 max-w-full px-2 py-1 rounded-pill text-[11px] font-medium transition-colors inline-flex items-center gap-1"
          :class="
            notesStore.selectedTag === item.tag
              ? 'cl-btn-primary'
              : 'cl-subtle cl-text-secondary hover:cl-text'
          "
        >
          <span class="truncate max-w-[116px]">#{{ shortTagLabel(item.tag) }}</span>
          <span
            class="text-[10px] cl-tabular shrink-0"
            :class="notesStore.selectedTag === item.tag ? 'opacity-85' : 'cl-text-muted'"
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

const emit = defineEmits<{
  (e: 'select', tag: string): void;
}>();

interface TagTreeNode {
  name: string;
  fullPath: string;
  directCount: number;
  totalCount: number;
  children: Map<string, TagTreeNode>;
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
const uiStore = useUiStore();

const tagFilter = ref('');
const normalizedTagFilter = computed(() => tagFilter.value.trim().toLowerCase());

const filteredTags = computed(() => {
  const q = normalizedTagFilter.value;
  if (!q) return calendarStore.tags;
  return calendarStore.tags.filter((item) => item.tag.toLowerCase().includes(q));
});

function initialMode(): 'tree' | 'cloud' {
  try {
    const saved = localStorage.getItem(VIEW_MODE_KEY);
    if (saved === 'cloud' || saved === 'tree') return saved;
  } catch {
    // ignore
  }
  return 'tree';
}

const viewMode = ref<'tree' | 'cloud'>(initialMode());
const expandedPaths = ref<Set<string>>(new Set());

function toggleViewMode() {
  viewMode.value = viewMode.value === 'tree' ? 'cloud' : 'tree';
  try {
    localStorage.setItem(VIEW_MODE_KEY, viewMode.value);
  } catch {
    // ignore
  }
}

function toggleExpand(path: string) {
  const next = new Set(expandedPaths.value);
  if (next.has(path)) {
    next.delete(path);
  } else {
    next.add(path);
  }
  expandedPaths.value = next;
}

function selectTag(tagPath: string) {
  const next = notesStore.selectedTag === tagPath ? '' : tagPath;
  notesStore.setSelectedTag(next);
  emit('select', next);
}

function clearSelectedTag() {
  notesStore.setSelectedTag('');
  emit('select', '');
}

function handleEmptyAction() {
  uiStore.requestFocusQuickCapture();
}

function shortTagLabel(fullTag: string): string {
  const parts = fullTag.split('/').filter(Boolean);
  return parts.length > 1 ? parts[parts.length - 1] : fullTag;
}

function isTagSelected(path: string): boolean {
  return notesStore.selectedTag === path;
}

function isAncestorOfSelected(path: string): boolean {
  const sel = notesStore.selectedTag;
  return Boolean(sel) && sel.startsWith(`${path}/`);
}

const treeRoots = computed<TagTreeNode[]>(() => {
  const rootMap = new Map<string, TagTreeNode>();

  for (const item of filteredTags.value) {
    const raw = (item.tag || '').trim().replace(/^\/+|\/+$/g, '');
    if (!raw) continue;
    const segments = raw
      .split('/')
      .map((s) => s.trim())
      .filter(Boolean);
    if (segments.length === 0) continue;

    let currentMap = rootMap;
    let currentPath = '';
    for (let i = 0; i < segments.length; i++) {
      const seg = segments[i];
      currentPath = currentPath ? `${currentPath}/${seg}` : seg;
      let node = currentMap.get(seg);
      if (!node) {
        node = {
          name: seg,
          fullPath: currentPath,
          directCount: 0,
          totalCount: 0,
          children: new Map(),
        };
        currentMap.set(seg, node);
      }
      node.totalCount += item.count;
      if (i === segments.length - 1) {
        node.directCount += item.count;
      }
      currentMap = node.children;
    }
  }

  return Array.from(rootMap.values()).sort(
    (a, b) => b.totalCount - a.totalCount || a.name.localeCompare(b.name)
  );
});

const visibleRows = computed<VisibleTagRow[]>(() => {
  const rows: VisibleTagRow[] = [];
  const forceExpand = Boolean(normalizedTagFilter.value);

  function walk(nodes: TagTreeNode[], depth: number) {
    for (const node of nodes) {
      const childList = Array.from(node.children.values()).sort(
        (a, b) => b.totalCount - a.totalCount || a.name.localeCompare(b.name)
      );
      const hasChildren = childList.length > 0;
      const isExpanded =
        hasChildren &&
        (forceExpand || expandedPaths.value.has(node.fullPath) || isAncestorOfSelected(node.fullPath));
      rows.push({ node, depth, hasChildren, isExpanded });
      if (isExpanded) {
        walk(childList, depth + 1);
      }
    }
  }

  walk(treeRoots.value, 0);
  return rows;
});

const sortedCloudTags = computed(() => {
  return [...filteredTags.value].sort((a, b) => b.count - a.count || a.tag.localeCompare(b.tag));
});
</script>
