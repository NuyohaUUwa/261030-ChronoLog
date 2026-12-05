<template>
  <div ref="rootRef" class="relative" :class="fullWidth ? 'w-full' : 'w-full sm:w-auto'">
    <button
      ref="triggerRef"
      :id="id"
      type="button"
      role="combobox"
      aria-haspopup="listbox"
      :aria-expanded="open"
      :aria-label="ariaLabel"
      :disabled="disabled"
      @click="toggleOpen"
      @keydown="onTriggerKeydown"
      class="cl-input cl-touch-target w-full rounded-control flex items-center justify-between gap-2 text-left outline-none transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
      :class="[
        sizeClass,
        open ? 'border-[color:var(--cl-accent)] shadow-[0_0_0_3px_var(--cl-accent-ring)] bg-[var(--cl-surface-solid)]' : '',
      ]"
    >
      <span class="truncate min-w-0 flex-1" :class="selectedOption ? 'cl-text' : 'cl-text-muted'">
        {{ selectedOption?.label ?? placeholder }}
      </span>
      <ChevronDown
        class="w-3.5 h-3.5 cl-text-muted shrink-0 transition-transform duration-150"
        :class="{ 'rotate-180': open }"
        aria-hidden="true"
      />
    </button>

    <Teleport to="body">
      <Transition name="cl-select-pop">
        <ul
          v-if="open"
          ref="listboxRef"
          role="listbox"
          :aria-label="ariaLabel"
          :style="menuStyle"
          class="fixed z-[60] cl-popover rounded-inner p-1 max-h-60 overflow-y-auto space-y-0.5"
        >
          <li v-for="opt in options" :key="opt.value" role="presentation">
            <button
              type="button"
              role="option"
              :aria-selected="opt.value === modelValue"
              @click="selectOption(opt.value)"
              class="w-full px-2.5 py-2 sm:py-1.5 rounded-control text-left flex items-center justify-between gap-2 transition-colors"
              :class="[
                size === 'sm' ? 'text-xs' : 'text-[13px]',
                opt.value === modelValue
                  ? 'cl-accent-soft cl-accent-text font-medium'
                  : 'cl-text-secondary hover:cl-subtle hover:cl-text',
              ]"
            >
              <span class="truncate min-w-0 flex-1">{{ opt.label }}</span>
              <Check
                v-if="opt.value === modelValue"
                class="w-3.5 h-3.5 cl-accent-text shrink-0"
                aria-hidden="true"
              />
            </button>
          </li>
        </ul>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue';
import { Check, ChevronDown } from 'lucide-vue-next';

export interface SelectMenuOption {
  value: string;
  label: string;
}

const props = withDefaults(
  defineProps<{
    modelValue: string;
    options: SelectMenuOption[];
    id?: string;
    ariaLabel?: string;
    placeholder?: string;
    size?: 'sm' | 'md';
    fullWidth?: boolean;
    disabled?: boolean;
  }>(),
  {
    id: undefined,
    ariaLabel: undefined,
    placeholder: '请选择',
    size: 'sm',
    fullWidth: false,
    disabled: false,
  }
);

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void;
}>();

const rootRef = ref<HTMLElement | null>(null);
const triggerRef = ref<HTMLElement | null>(null);
const listboxRef = ref<HTMLElement | null>(null);
const open = ref(false);
const menuStyle = ref<Record<string, string>>({});

function updateMenuPosition() {
  const trigger = triggerRef.value;
  if (!trigger || typeof window === 'undefined') return;
  const rect = trigger.getBoundingClientRect();
  const minWidth = Math.max(rect.width, 168);
  const maxWidth = Math.min(minWidth, window.innerWidth - 16);
  const left = Math.max(8, Math.min(rect.left, window.innerWidth - maxWidth - 8));
  const spaceBelow = window.innerHeight - rect.bottom - 8;
  const spaceAbove = rect.top - 8;
  const preferTop = spaceBelow < 200 && spaceAbove > spaceBelow;

  if (preferTop) {
    menuStyle.value = {
      left: `${left}px`,
      bottom: `${window.innerHeight - rect.top + 6}px`,
      width: `${maxWidth}px`,
    };
  } else {
    menuStyle.value = {
      left: `${left}px`,
      top: `${rect.bottom + 6}px`,
      width: `${maxWidth}px`,
    };
  }
}

const selectedOption = computed(() => {
  return props.options.find((opt) => opt.value === props.modelValue) || null;
});

const sizeClass = computed(() => {
  if (props.size === 'md') {
    return 'min-h-[44px] sm:min-h-0 sm:h-10 px-3.5 text-sm';
  }
  return 'min-h-[44px] sm:min-h-0 sm:h-9 px-3 text-xs sm:min-w-[144px]';
});

function toggleOpen() {
  if (props.disabled) return;
  open.value = !open.value;
  if (open.value) {
    updateMenuPosition();
    void nextTick(updateMenuPosition);
  }
}

function selectOption(value: string) {
  emit('update:modelValue', value);
  open.value = false;
}

function onTriggerKeydown(event: KeyboardEvent) {
  if (props.disabled) return;
  if (event.key === 'Escape' && open.value) {
    event.preventDefault();
    open.value = false;
    return;
  }
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault();
    if (props.options.length === 0) return;
    const idx = props.options.findIndex((o) => o.value === props.modelValue);
    const delta = event.key === 'ArrowDown' ? 1 : -1;
    const nextIdx = idx === -1 ? 0 : (idx + delta + props.options.length) % props.options.length;
    emit('update:modelValue', props.options[nextIdx].value);
  }
}

function onDocumentClick(event: MouseEvent) {
  if (!open.value) return;
  const target = event.target as Node | null;
  if (
    target &&
    !rootRef.value?.contains(target) &&
    !listboxRef.value?.contains(target)
  ) {
    open.value = false;
  }
}

function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && open.value) {
    open.value = false;
  }
}

function onViewportChange() {
  if (open.value) {
    updateMenuPosition();
  }
}

onMounted(() => {
  document.addEventListener('click', onDocumentClick);
  document.addEventListener('keydown', onDocumentKeydown);
  window.addEventListener('resize', onViewportChange);
  window.addEventListener('scroll', onViewportChange, true);
});

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocumentClick);
  document.removeEventListener('keydown', onDocumentKeydown);
  window.removeEventListener('resize', onViewportChange);
  window.removeEventListener('scroll', onViewportChange, true);
});
</script>

<style scoped>
.cl-select-pop-enter-active,
.cl-select-pop-leave-active {
  transition:
    opacity var(--cl-duration-fast) var(--cl-ease-out),
    transform var(--cl-duration-fast) var(--cl-ease-out);
}

.cl-select-pop-enter-from,
.cl-select-pop-leave-to {
  opacity: 0;
  transform: translateY(-4px) scale(0.98);
}
</style>
