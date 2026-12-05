<template>
  <span
    v-if="meta"
    class="inline-flex items-center gap-1 rounded-pill font-medium leading-none select-none shrink-0"
    :class="[meta.badgeClass, sizeClass]"
  >
    <component :is="iconComponent" :class="iconClass" aria-hidden="true" />
    <span>{{ meta.label }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { CircleDot, CloudRain, Moon, Sparkles, Sun, Zap } from 'lucide-vue-next';
import { getMoodMeta, MoodIconName, MoodMeta } from '../../utils/moods';

const props = withDefaults(
  defineProps<{
    mood?: string | MoodMeta | null;
    size?: 'xs' | 'sm';
  }>(),
  {
    size: 'sm',
  }
);

const meta = computed<MoodMeta | null>(() => {
  if (!props.mood) return null;
  if (typeof props.mood === 'string') return getMoodMeta(props.mood);
  return props.mood;
});

const ICON_MAP: Record<MoodIconName, typeof Sun> = {
  sun: Sun,
  zap: Zap,
  'cloud-rain': CloudRain,
  sparkles: Sparkles,
  moon: Moon,
  'circle-dot': CircleDot,
};

const iconComponent = computed(() => {
  if (!meta.value) return CircleDot;
  return ICON_MAP[meta.value.iconName] || CircleDot;
});

const sizeClass = computed(() => {
  return props.size === 'xs' ? 'px-1.5 py-0.5 text-[11px]' : 'px-2 py-0.5 text-xs';
});

const iconClass = computed(() => {
  return props.size === 'xs' ? 'w-3 h-3 shrink-0' : 'w-3.5 h-3.5 shrink-0';
});
</script>
