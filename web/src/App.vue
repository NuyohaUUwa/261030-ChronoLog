<template>
  <div class="min-h-screen flex flex-col relative z-10 transition-colors">
    <a
      href="#main-content"
      class="cl-skip-link sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 cl-btn-primary px-3.5 py-2 rounded-[var(--cl-radius-control,8px)] text-sm font-medium shadow-lg"
    >
      跳到主要内容
    </a>

    <Navbar v-if="authStore.isAuthenticated" />

    <main id="main-content" tabindex="-1" class="flex-1 cl-main-safe-pad outline-none">
      <router-view />
    </main>

    <!-- 移动端底部导航栏（输入聚焦或软键盘弹出时隐藏以让出操作空间） -->
    <nav
      v-if="authStore.isAuthenticated && !uiStore.isInputFocused && !isKeyboardOpen"
      aria-label="移动端主导航"
      class="md:hidden fixed bottom-0 left-0 right-0 z-30 cl-nav border-t safe-area-bottom"
    >
      <div class="min-h-[3.5rem] grid grid-cols-4 items-stretch px-1">
        <router-link
          to="/"
          :aria-current="$route.path === '/' ? 'page' : undefined"
          class="cl-touch-target min-h-[44px] flex flex-col items-center justify-center gap-0.5 py-1.5 text-[11px] font-medium transition-colors"
          :class="$route.path === '/' ? 'cl-accent-text' : 'cl-text-muted hover:cl-text'"
        >
          <PenLine class="w-[18px] h-[18px]" aria-hidden="true" />
          <span>记事</span>
        </router-link>

        <router-link
          to="/reviews"
          :aria-current="$route.path === '/reviews' ? 'page' : undefined"
          class="cl-touch-target min-h-[44px] flex flex-col items-center justify-center gap-0.5 py-1.5 text-[11px] font-medium transition-colors"
          :class="$route.path === '/reviews' ? 'cl-accent-text' : 'cl-text-muted hover:cl-text'"
        >
          <FileText class="w-[18px] h-[18px]" aria-hidden="true" />
          <span>复盘</span>
        </router-link>

        <router-link
          to="/calendar"
          :aria-current="$route.path === '/calendar' ? 'page' : undefined"
          class="cl-touch-target min-h-[44px] flex flex-col items-center justify-center gap-0.5 py-1.5 text-[11px] font-medium transition-colors"
          :class="$route.path === '/calendar' ? 'cl-accent-text' : 'cl-text-muted hover:cl-text'"
        >
          <CalendarIcon class="w-[18px] h-[18px]" aria-hidden="true" />
          <span>日历</span>
        </router-link>

        <router-link
          to="/settings"
          :aria-current="$route.path === '/settings' ? 'page' : undefined"
          class="cl-touch-target min-h-[44px] flex flex-col items-center justify-center gap-0.5 py-1.5 text-[11px] font-medium transition-colors"
          :class="$route.path === '/settings' ? 'cl-accent-text' : 'cl-text-muted hover:cl-text'"
        >
          <Settings class="w-[18px] h-[18px]" aria-hidden="true" />
          <span>设置</span>
        </router-link>
      </div>
    </nav>

    <ToastContainer />
    <ConfirmDialog />
  </div>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import {
  Calendar as CalendarIcon,
  FileText,
  PenLine,
  Settings,
} from 'lucide-vue-next';
import { useAuthStore } from './stores/auth';
import { useUiStore } from './stores/ui';
import { consumePendingDeepLinkNoteId } from './utils/nativeBridge';
import { useViewportKeyboard } from './composables/useViewportKeyboard';
import Navbar from './components/Navbar.vue';
import ToastContainer from './components/ui/ToastContainer.vue';
import ConfirmDialog from './components/ui/ConfirmDialog.vue';

const route = useRoute();
const router = useRouter();
const authStore = useAuthStore();
const uiStore = useUiStore();
const { isKeyboardOpen } = useViewportKeyboard();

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

watch(
  () => route.path,
  () => {
    void nextTick(() => {
      refreshEditableFocusState();
    });
  }
);

function clearFocusOutTimer() {
  if (focusOutTimer !== undefined) {
    window.clearTimeout(focusOutTimer);
    focusOutTimer = undefined;
  }
}

function refreshEditableFocusState() {
  clearFocusOutTimer();
  uiStore.setEditableFocused(isEditableElement(document.activeElement));
}

function onDocumentFocusIn(event: FocusEvent) {
  if (isEditableElement(event.target)) {
    clearFocusOutTimer();
    uiStore.setEditableFocused(true);
  }
}

function onDocumentFocusOut(event: FocusEvent) {
  if (isEditableElement(event.relatedTarget)) {
    clearFocusOutTimer();
    uiStore.setEditableFocused(true);
    return;
  }
  clearFocusOutTimer();
  focusOutTimer = window.setTimeout(() => {
    focusOutTimer = undefined;
    uiStore.setEditableFocused(isEditableElement(document.activeElement));
  }, 80);
}

function handleHardwareBack(): boolean {
  if (uiStore.confirmState) {
    if (!uiStore.confirmState.busy) {
      void uiStore.resolveConfirm(false);
    }
    return true;
  }
  if (authStore.isAuthenticated && route.path !== '/' && route.path !== '/login') {
    void router.push('/');
    return true;
  }
  return false;
}

async function handleDeepLinkNoteId(rawNoteId: string) {
  const noteId = (rawNoteId || '').trim();
  if (!noteId) return;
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

<style>
:where(.cl-skip-link.cl-btn-primary) {
  background-color: var(--cl-accent-solid, #047857);
  color: var(--cl-accent-on-solid, #ffffff);
}
</style>
