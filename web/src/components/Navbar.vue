<template>
  <header class="sticky top-0 z-30 cl-nav border-b transition-colors safe-area-top">
    <div class="max-w-5xl mx-auto px-3 sm:px-4 h-14 flex items-center justify-between gap-2 sm:gap-3">
      <!-- 品牌标识 + 移动端当前页面定位 + 桌面端主导航 -->
      <div class="flex items-center gap-2.5 md:gap-6 min-w-0 flex-1">
        <router-link to="/" class="flex items-center gap-2 group shrink-0">
          <div
            class="w-7 h-7 rounded-[var(--cl-radius-control,8px)] flex items-center justify-center transition-transform group-hover:scale-[1.03]"
            :style="{
              backgroundColor: 'var(--cl-accent-solid, #047857)',
              color: 'var(--cl-accent-on-solid, #ffffff)',
            }"
          >
            <Clock class="w-4 h-4" aria-hidden="true" />
          </div>
          <span class="font-semibold text-[15px] cl-text tracking-tight">ChronoLog</span>
        </router-link>

        <div v-if="currentRouteTitle" class="md:hidden flex items-center gap-2 min-w-0">
          <span class="cl-text-muted text-xs select-none" aria-hidden="true">/</span>
          <span
            class="px-2 py-0.5 rounded-[var(--cl-radius-control,8px)] text-xs font-medium cl-subtle cl-text-secondary truncate max-w-[120px]"
          >
            {{ currentRouteTitle }}
          </span>
        </div>

        <nav class="hidden md:flex items-center gap-1" aria-label="主导航">
          <router-link
            v-for="item in NAV_ITEMS"
            :key="item.to"
            :to="item.to"
            :aria-current="$route.path === item.to ? 'page' : undefined"
            class="px-3 py-1.5 rounded-[var(--cl-radius-control,8px)] text-sm font-medium transition-colors flex items-center gap-1.5"
            :class="
              $route.path === item.to
                ? 'cl-accent-soft cl-accent-text'
                : 'cl-text-muted hover:cl-text hover:bg-black/[0.04] dark:hover:bg-white/[0.05]'
            "
          >
            <component :is="item.icon" class="w-4 h-4" aria-hidden="true" />
            <span>{{ item.label }}</span>
          </router-link>
        </nav>
      </div>

      <!-- 右侧：单图标主题循环切换 + 账号标识 + 退出 -->
      <div class="flex items-center gap-1 sm:gap-2 shrink-0">
        <div v-if="authStore.email" class="hidden lg:flex items-center gap-1.5 text-xs mr-1">
          <span class="cl-text-muted max-w-[160px] truncate">{{ authStore.email }}</span>
          <span
            v-if="authStore.isAdmin"
            class="px-1.5 py-0.5 rounded-[var(--cl-radius-control,8px)] text-[10px] font-medium cl-subtle cl-text-secondary border cl-border-soft"
          >
            管理员
          </span>
        </div>

        <button
          type="button"
          @click="themeStore.cycleTheme()"
          class="cl-btn-ghost cl-touch-target min-w-[44px] min-h-[44px] md:min-w-0 md:min-h-0 md:w-8 md:h-8 rounded-[var(--cl-radius-control,8px)] flex items-center justify-center cl-text-muted hover:cl-text hover:bg-black/[0.04] dark:hover:bg-white/[0.06] transition-colors"
          :title="`当前主题：${themeStore.currentOption.label}（点击切换）`"
          :aria-label="`切换主题，当前：${themeStore.currentOption.label}`"
        >
          <Sun v-if="themeStore.theme === 'aurora'" class="w-4 h-4" aria-hidden="true" />
          <Moon v-else-if="themeStore.theme === 'midnight'" class="w-4 h-4" aria-hidden="true" />
          <BookOpen v-else class="w-4 h-4" aria-hidden="true" />
        </button>

        <button
          type="button"
          @click="handleLogout"
          title="退出登录"
          aria-label="退出登录"
          class="cl-btn-ghost cl-touch-target min-w-[44px] min-h-[44px] md:min-w-0 md:min-h-0 md:w-8 md:h-8 rounded-[var(--cl-radius-control,8px)] flex items-center justify-center cl-text-muted hover:text-[var(--cl-danger-text)] hover:bg-[var(--cl-danger-bg)] transition-colors"
        >
          <LogOut class="w-4 h-4" aria-hidden="true" />
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import {
  BookOpen,
  Calendar as CalendarIcon,
  Clock,
  FileText,
  LogOut,
  Moon,
  PenLine,
  Settings,
  Sun,
} from 'lucide-vue-next';
import { useAuthStore } from '../stores/auth';
import { useThemeStore } from '../stores/theme';
import { useUiStore } from '../stores/ui';

const NAV_ITEMS = [
  { to: '/', label: '记事', icon: PenLine },
  { to: '/reviews', label: '复盘', icon: FileText },
  { to: '/calendar', label: '日历', icon: CalendarIcon },
  { to: '/settings', label: '设置', icon: Settings },
] as const;

const route = useRoute();
const authStore = useAuthStore();
const themeStore = useThemeStore();
const uiStore = useUiStore();

const currentRouteTitle = computed(() => {
  if (typeof route.meta?.title === 'string' && route.meta.title) {
    return route.meta.title;
  }
  const matched = NAV_ITEMS.find((item) => item.to === route.path);
  return matched ? matched.label : '';
});

function handleLogout() {
  void uiStore.openConfirm({
    title: '确认退出登录',
    message: '退出后将清除当前设备的登录凭证，未同步的本地离线草稿仍会安全保留。',
    confirmLabel: '退出登录',
    cancelLabel: '继续使用',
    variant: 'danger',
    onConfirm: () => {
      authStore.logout();
    },
  });
}
</script>
