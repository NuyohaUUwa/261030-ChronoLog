<template>
  <header class="sticky top-0 z-30 cl-nav border-b transition-colors safe-area-top">
    <div class="max-w-5xl mx-auto px-4 h-14 flex items-center justify-between gap-3">
      <!-- 品牌标识 + 桌面端主导航 -->
      <div class="flex items-center gap-6 min-w-0">
        <router-link to="/" class="flex items-center gap-2 group shrink-0">
          <div class="w-7 h-7 rounded-lg bg-brand-600 flex items-center justify-center text-white transition-transform group-hover:scale-[1.03]">
            <Clock class="w-4 h-4" />
          </div>
          <span class="font-semibold text-[15px] cl-text tracking-tight">ChronoLog</span>
        </router-link>

        <nav class="hidden md:flex items-center gap-1" aria-label="主导航">
          <router-link
            v-for="item in NAV_ITEMS"
            :key="item.to"
            :to="item.to"
            :aria-current="$route.path === item.to ? 'page' : undefined"
            class="px-3 py-1.5 rounded-lg text-sm font-medium transition-colors flex items-center gap-1.5"
            :class="
              $route.path === item.to
                ? 'cl-accent-soft cl-accent-text'
                : 'cl-text-muted hover:cl-text hover:bg-black/[0.04] dark:hover:bg-white/[0.05]'
            "
          >
            <component :is="item.icon" class="w-4 h-4" />
            <span>{{ item.label }}</span>
          </router-link>
        </nav>
      </div>

      <!-- 右侧：单图标主题循环切换 + 账号标识 + 退出 -->
      <div class="flex items-center gap-1.5 sm:gap-2 shrink-0">
        <div v-if="authStore.email" class="hidden lg:flex items-center gap-1.5 text-xs mr-1">
          <span class="cl-text-muted max-w-[160px] truncate">{{ authStore.email }}</span>
          <span
            v-if="authStore.isAdmin"
            class="px-1.5 py-0.5 rounded-md text-[10px] font-medium cl-subtle cl-text-secondary border cl-border-soft"
          >
            管理员
          </span>
        </div>

        <button
          type="button"
          @click="themeStore.cycleTheme()"
          class="w-8 h-8 rounded-lg flex items-center justify-center cl-text-muted hover:cl-text hover:bg-black/[0.04] dark:hover:bg-white/[0.06] transition-colors"
          :title="`当前主题：${themeStore.currentOption.label}（点击切换）`"
          :aria-label="`切换主题，当前：${themeStore.currentOption.label}`"
        >
          <Sun v-if="themeStore.theme === 'aurora'" class="w-4 h-4" />
          <Moon v-else-if="themeStore.theme === 'midnight'" class="w-4 h-4" />
          <BookOpen v-else class="w-4 h-4" />
        </button>

        <button
          type="button"
          @click="authStore.logout"
          title="退出登录"
          aria-label="退出登录"
          class="w-8 h-8 rounded-lg flex items-center justify-center cl-text-muted hover:text-red-600 dark:hover:text-red-400 hover:bg-red-500/10 transition-colors"
        >
          <LogOut class="w-4 h-4" />
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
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

const NAV_ITEMS = [
  { to: '/', label: '记事', icon: PenLine },
  { to: '/reviews', label: '复盘', icon: FileText },
  { to: '/calendar', label: '日历', icon: CalendarIcon },
  { to: '/settings', label: '设置', icon: Settings },
] as const;

const authStore = useAuthStore();
const themeStore = useThemeStore();
</script>
