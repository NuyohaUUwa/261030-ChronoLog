import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { useUiStore } from '../stores/ui';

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

function isEditableTarget(target: EventTarget | null): target is HTMLElement {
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

export function useViewportKeyboard() {
  const uiStore = useUiStore();
  const keyboardInset = ref(0);
  const isKeyboardOpen = computed(() => keyboardInset.value > 80);

  let scrollTimer: ReturnType<typeof setTimeout> | undefined;

  const clearScrollTimer = () => {
    if (scrollTimer !== undefined) {
      clearTimeout(scrollTimer);
      scrollTimer = undefined;
    }
  };

  const updateViewportInset = () => {
    if (typeof window === 'undefined' || typeof document === 'undefined') return;
    const vv = window.visualViewport;
    const inset = vv
      ? Math.max(0, Math.round(window.innerHeight - vv.height - vv.offsetTop))
      : 0;
    keyboardInset.value = inset;
    document.documentElement.style.setProperty('--cl-keyboard-inset', `${inset}px`);
  };

  const onFocusIn = (event: FocusEvent) => {
    const target = event.target;
    if (!isEditableTarget(target)) return;

    clearScrollTimer();
    scrollTimer = setTimeout(() => {
      scrollTimer = undefined;
      if (typeof window === 'undefined' || typeof document === 'undefined') return;
      if (document.activeElement !== target) return;
      if (uiStore.isQuickCaptureFocused || target.closest('[data-quick-capture]')) {
        return;
      }
      if (window.innerWidth >= 1024 && keyboardInset.value === 0) {
        return;
      }
      const prefersReduced =
        typeof window.matchMedia === 'function' &&
        window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      target.scrollIntoView({
        block: 'nearest',
        behavior: prefersReduced ? 'auto' : 'smooth',
      });
    }, 150);
  };

  onMounted(() => {
    updateViewportInset();
    if (typeof window !== 'undefined') {
      window.visualViewport?.addEventListener('resize', updateViewportInset);
      window.visualViewport?.addEventListener('scroll', updateViewportInset);
      window.addEventListener('resize', updateViewportInset);
    }
    if (typeof document !== 'undefined') {
      document.addEventListener('focusin', onFocusIn);
    }
  });

  onBeforeUnmount(() => {
    clearScrollTimer();
    if (typeof window !== 'undefined') {
      window.visualViewport?.removeEventListener('resize', updateViewportInset);
      window.visualViewport?.removeEventListener('scroll', updateViewportInset);
      window.removeEventListener('resize', updateViewportInset);
    }
    if (typeof document !== 'undefined') {
      document.removeEventListener('focusin', onFocusIn);
      document.documentElement.style.setProperty('--cl-keyboard-inset', '0px');
    }
  });

  return {
    keyboardInset,
    isKeyboardOpen,
  };
}
