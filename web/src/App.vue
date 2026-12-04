<template>
  <div class="min-h-screen flex flex-col relative z-10 transition-colors">
    <Navbar v-if="authStore.isAuthenticated" />

    <div class="flex-1 cl-main-safe-pad">
      <router-view />
    </div>

    <!-- 移动端悬浮快捷操作 FAB 菜单遮罩 -->
    <div
      v-if="showMobileFab && fabMenuOpen"
      @click="fabMenuOpen = false"
      class="md:hidden fixed inset-0 z-30 bg-black/15 backdrop-blur-[1px]"
    ></div>

    <!-- 移动端悬浮快捷操作 FAB（登录态且非快录聚焦时展示） -->
    <div
      v-if="showMobileFab"
      class="md:hidden fixed right-4 z-40 flex flex-col items-end gap-2.5"
      style="bottom: calc(5.25rem + env(safe-area-inset-bottom, 0px))"
    >
      <!-- 扩展小菜单：🎲 盲盒 / 🎧 心流舱 -->
      <transition
        enter-active-class="transition duration-150 ease-out"
        enter-from-class="opacity-0 translate-y-2 scale-95"
        enter-to-class="opacity-100 translate-y-0 scale-100"
        leave-active-class="transition duration-100 ease-in"
        leave-from-class="opacity-100 translate-y-0 scale-100"
        leave-to-class="opacity-0 translate-y-2 scale-95"
      >
        <div v-if="fabMenuOpen" class="flex flex-col items-end gap-2">
          <button
            type="button"
            @click="openSerendipityFromFab"
            aria-label="打开记忆盲盒"
            class="px-3.5 py-2 rounded-2xl cl-card-solid border cl-border shadow-lg text-xs font-semibold cl-text flex items-center space-x-2 active:scale-95 transition-transform"
          >
            <span>🎲</span>
            <span>记忆盲盒</span>
          </button>

          <button
            type="button"
            @click="openFocusPodFromFab"
            aria-label="打开心流专注舱"
            class="px-3.5 py-2 rounded-2xl cl-card-solid border cl-border shadow-lg text-xs font-semibold cl-text flex items-center space-x-2 active:scale-95 transition-transform"
          >
            <span>🎧</span>
            <span>心流专注舱</span>
          </button>
        </div>
      </transition>

      <!-- 主操作胶囊：小菜单开关 + 一键快录聚焦 -->
      <div class="flex items-center gap-2">
        <button
          type="button"
          @click="fabMenuOpen = !fabMenuOpen"
          :title="fabMenuOpen ? '收起快捷菜单' : '打开盲盒与心流舱快捷菜单'"
          :aria-label="fabMenuOpen ? '收起快捷菜单' : '打开快捷菜单'"
          :aria-expanded="fabMenuOpen"
          class="w-11 h-11 rounded-2xl cl-card-solid border cl-border shadow-lg flex items-center justify-center cl-text hover:cl-accent-text active:scale-95 transition-all"
        >
          <X v-if="fabMenuOpen" class="w-4 h-4" />
          <Sparkles v-else class="w-4 h-4 cl-accent-text" />
        </button>

        <button
          type="button"
          @click="jumpToQuickCapture"
          title="回到首页顶部并聚焦快录框"
          aria-label="回到首页顶部并聚焦快录框"
          class="h-12 px-4 rounded-2xl bg-brand-600 hover:bg-brand-700 text-white shadow-xl shadow-brand-600/30 flex items-center space-x-1.5 font-semibold text-xs active:scale-95 transition-all"
        >
          <PenLine class="w-4 h-4" />
          <span>快录</span>
        </button>
      </div>
    </div>

    <!-- 移动端底部专属导航栏（输入聚焦时隐藏以配合 adjustResize 让出更多可视空间） -->
    <nav
      v-if="authStore.isAuthenticated && !isInputFocused"
      aria-label="移动端主导航"
      class="md:hidden fixed bottom-0 left-0 right-0 z-30 cl-nav border-t flex items-center justify-around pt-2 px-1 safe-area-bottom shadow-lg"
    >
      <router-link
        to="/"
        :aria-current="$route.path === '/' ? 'page' : undefined"
        class="flex flex-col items-center py-1 px-3 text-xs font-medium transition-colors"
        :class="$route.path === '/' ? 'cl-accent-text' : 'cl-text-muted hover:cl-text'"
      >
        <BookOpen class="w-5 h-5 mb-0.5" />
        <span>足迹回顾</span>
      </router-link>

      <router-link
        to="/calendar"
        :aria-current="$route.path === '/calendar' ? 'page' : undefined"
        class="flex flex-col items-center py-1 px-3 text-xs font-medium transition-colors"
        :class="$route.path === '/calendar' ? 'cl-accent-text' : 'cl-text-muted hover:cl-text'"
      >
        <CalendarIcon class="w-5 h-5 mb-0.5" />
        <span>双模日历</span>
      </router-link>

      <router-link
        to="/search"
        :aria-current="$route.path === '/search' ? 'page' : undefined"
        class="flex flex-col items-center py-1 px-3 text-xs font-medium transition-colors"
        :class="$route.path === '/search' ? 'cl-accent-text' : 'cl-text-muted hover:cl-text'"
      >
        <Search class="w-5 h-5 mb-0.5" />
        <span>检索</span>
      </router-link>

      <router-link
        to="/settings"
        :aria-current="$route.path === '/settings' ? 'page' : undefined"
        class="flex flex-col items-center py-1 px-3 text-xs font-medium transition-colors"
        :class="$route.path === '/settings' ? 'cl-accent-text' : 'cl-text-muted hover:cl-text'"
      >
        <Settings class="w-5 h-5 mb-0.5" />
        <span>设置</span>
      </router-link>
    </nav>

    <!-- 全局趣味互动弹窗挂载 -->
    <SerendipityModal />
    <InsightsModal />
    <FocusPodModal />
    <ShareCardModal />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import {
  BookOpen,
  Calendar as CalendarIcon,
  PenLine,
  Search,
  Settings,
  Sparkles,
  X,
} from 'lucide-vue-next';
import { useAuthStore } from './stores/auth';
import { useUiStore } from './stores/ui';
import { consumePendingDeepLinkNoteId } from './utils/nativeBridge';
import Navbar from './components/Navbar.vue';
import SerendipityModal from './components/SerendipityModal.vue';
import InsightsModal from './components/InsightsModal.vue';
import FocusPodModal from './components/FocusPodModal.vue';
import ShareCardModal from './components/ShareCardModal.vue';

const route = useRoute();
const router = useRouter();
const authStore = useAuthStore();
const uiStore = useUiStore();

const fabMenuOpen = ref(false);
const scrollY = ref(0);
const isEditableFocused = ref(false);
let focusOutTimer: number | undefined;

const NON_TEXT_INPUT_TYPES = new Set([
  'checkbox',
  'radio',
  'button',
  'submit',
  'reset',
  'file',
  'range',
  'color',
  'image',
  'hidden',
]);

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  const tag = target.tagName;
  if (tag === 'TEXTAREA' || tag === 'SELECT') return true;
  if (tag === 'INPUT') {
    const input = target as HTMLInputElement;
    return !NON_TEXT_INPUT_TYPES.has((input.type || 'text').toLowerCase());
  }
  return (
    target.isContentEditable ||
    target.closest('[contenteditable]:not([contenteditable="false"])') !== null
  );
}

const isInputFocused = computed(() => {
  return uiStore.isQuickCaptureFocused || isEditableFocused.value;
});

const hasOpenModal = computed(() => {
  return (
    uiStore.showSerendipity ||
    uiStore.showInsights ||
    uiStore.showFocusPod ||
    Boolean(uiStore.shareCardNote)
  );
});

const showMobileFab = computed(() => {
  if (
    !authStore.isAuthenticated ||
    isInputFocused.value ||
    hasOpenModal.value ||
    route.path === '/login'
  ) {
    return false;
  }
  if (route.path === '/') {
    return scrollY.value >= 180;
  }
  return true;
});

watch(showMobileFab, (visible) => {
  if (!visible) {
    fabMenuOpen.value = false;
  }
});

watch(
  () => route.path,
  () => {
    fabMenuOpen.value = false;
    void nextTick(() => {
      updateScrollY();
      refreshEditableFocusState();
    });
  }
);

function updateScrollY() {
  scrollY.value = window.scrollY || window.pageYOffset || 0;
}

function clearFocusOutTimer() {
  if (focusOutTimer !== undefined) {
    window.clearTimeout(focusOutTimer);
    focusOutTimer = undefined;
  }
}

function refreshEditableFocusState() {
  clearFocusOutTimer();
  isEditableFocused.value = isEditableElement(document.activeElement);
}

function onDocumentFocusIn(event: FocusEvent) {
  if (isEditableElement(event.target)) {
    clearFocusOutTimer();
    isEditableFocused.value = true;
  }
}

function onDocumentFocusOut(event: FocusEvent) {
  if (isEditableElement(event.relatedTarget)) {
    clearFocusOutTimer();
    isEditableFocused.value = true;
    return;
  }
  clearFocusOutTimer();
  focusOutTimer = window.setTimeout(() => {
    focusOutTimer = undefined;
    isEditableFocused.value = isEditableElement(document.activeElement);
  }, 80);
}

function handleHardwareBack(): boolean {
  if (uiStore.shareCardNote) {
    uiStore.closeShareCard();
    return true;
  }
  if (uiStore.showFocusPod) {
    uiStore.closeFocusPod();
    return true;
  }
  if (uiStore.showInsights) {
    uiStore.closeInsights();
    return true;
  }
  if (uiStore.showSerendipity) {
    uiStore.closeSerendipity();
    return true;
  }
  if (fabMenuOpen.value) {
    fabMenuOpen.value = false;
    return true;
  }
  if (authStore.isAuthenticated && route.path !== '/' && route.path !== '/login') {
    void router.push('/');
    return true;
  }
  return false;
}

async function jumpToQuickCapture() {
  fabMenuOpen.value = false;
  if (route.path !== '/') {
    uiStore.requestFocusQuickCapture();
    await router.push('/');
    return;
  }
  window.scrollTo({ top: 0, behavior: 'smooth' });
  await nextTick();
  uiStore.requestFocusQuickCapture();
}

function openSerendipityFromFab() {
  fabMenuOpen.value = false;
  uiStore.openSerendipity();
}

function openFocusPodFromFab() {
  fabMenuOpen.value = false;
  uiStore.openFocusPod();
}

async function handleDeepLinkNoteId(rawNoteId: string) {
  const noteId = (rawNoteId || '').trim();
  if (!noteId) return;
  // 同步排空原生层缓存，避免重复消费
  consumePendingDeepLinkNoteId();
  uiStore.triggerHighlightNote(noteId);
  if (route.path !== '/' || route.query.note_id !== noteId) {
    await router.push({ path: '/', query: { note_id: noteId } });
  }
}

function onNativeDeepLinkEvent(event: Event) {
  const custom = event as CustomEvent<{ noteId?: string }>;
  const noteId = custom?.detail?.noteId || '';
  if (noteId) {
    void handleDeepLinkNoteId(noteId);
  }
}

type BackHandlerWindow = Window & { __chronologHandleBack?: () => boolean };

onMounted(() => {
  updateScrollY();
  window.addEventListener('scroll', updateScrollY, { passive: true });
  document.addEventListener('focusin', onDocumentFocusIn);
  document.addEventListener('focusout', onDocumentFocusOut);
  (window as BackHandlerWindow).__chronologHandleBack = handleHardwareBack;

  window.addEventListener('chronolog:deeplink', onNativeDeepLinkEvent as EventListener);
  const pending = consumePendingDeepLinkNoteId();
  if (pending) {
    void handleDeepLinkNoteId(pending);
  }
});

onBeforeUnmount(() => {
  window.removeEventListener('scroll', updateScrollY);
  document.removeEventListener('focusin', onDocumentFocusIn);
  document.removeEventListener('focusout', onDocumentFocusOut);
  clearFocusOutTimer();
  const backWindow = window as BackHandlerWindow;
  if (backWindow.__chronologHandleBack === handleHardwareBack) {
    delete backWindow.__chronologHandleBack;
  }
  window.removeEventListener('chronolog:deeplink', onNativeDeepLinkEvent as EventListener);
});
</script>
