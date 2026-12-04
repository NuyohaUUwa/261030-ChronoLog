<template>
  <header class="sticky top-0 z-30 cl-nav border-b transition-colors safe-area-top">
    <div class="max-w-7xl mx-auto px-4 h-16 flex items-center justify-between gap-2">
      <!-- 品牌 Logo -->
      <router-link to="/" class="flex items-center space-x-2 group shrink-0">
        <div class="w-9 h-9 rounded-xl bg-gradient-to-tr from-brand-600 to-emerald-400 flex items-center justify-center text-white shadow-md shadow-brand-500/20 group-hover:scale-105 transition-transform">
          <Clock class="w-5 h-5" />
        </div>
        <div class="flex flex-col">
          <span class="font-bold text-lg cl-text tracking-tight leading-none">ChronoLog</span>
          <span class="text-[10px] cl-text-muted font-medium tracking-wider">时光足迹</span>
        </div>
      </router-link>

      <!-- 桌面端主导航 -->
      <nav class="hidden md:flex items-center space-x-1">
        <router-link
          to="/"
          class="px-3 py-2 rounded-lg text-sm font-medium transition-colors"
          :class="$route.path === '/' ? 'cl-accent-soft cl-accent-text' : 'cl-text-secondary hover:bg-slate-200/50 dark:hover:bg-slate-700/50'"
        >
          <div class="flex items-center space-x-1.5">
            <BookOpen class="w-4 h-4" />
            <span>回顾工作台</span>
          </div>
        </router-link>

        <router-link
          to="/calendar"
          class="px-3 py-2 rounded-lg text-sm font-medium transition-colors"
          :class="$route.path === '/calendar' ? 'cl-accent-soft cl-accent-text' : 'cl-text-secondary hover:bg-slate-200/50 dark:hover:bg-slate-700/50'"
        >
          <div class="flex items-center space-x-1.5">
            <CalendarIcon class="w-4 h-4" />
            <span>双模日历</span>
          </div>
        </router-link>

        <router-link
          to="/search"
          class="px-3 py-2 rounded-lg text-sm font-medium transition-colors"
          :class="$route.path === '/search' ? 'cl-accent-soft cl-accent-text' : 'cl-text-secondary hover:bg-slate-200/50 dark:hover:bg-slate-700/50'"
        >
          <div class="flex items-center space-x-1.5">
            <Search class="w-4 h-4" />
            <span>检索</span>
          </div>
        </router-link>

        <router-link
          to="/settings"
          class="px-3 py-2 rounded-lg text-sm font-medium transition-colors"
          :class="$route.path === '/settings' ? 'cl-accent-soft cl-accent-text' : 'cl-text-secondary hover:bg-slate-200/50 dark:hover:bg-slate-700/50'"
        >
          <div class="flex items-center space-x-1.5">
            <Settings class="w-4 h-4" />
            <span>设置</span>
          </div>
        </router-link>
      </nav>

      <!-- 右侧：快捷功能入口 + 三重主题切换 + 用户状态 -->
      <div class="flex items-center space-x-1.5 sm:space-x-2.5">
        <!-- 🎧 心流舱与 ✨ 能量站快捷入口（桌面文字，移动端紧凑图标按钮） -->
        <button
          type="button"
          @click="uiStore.openFocusPod()"
          class="px-2.5 py-1.5 rounded-xl text-xs font-medium cl-subtle cl-text-secondary border cl-border-soft hover:border-brand-400 hover:cl-accent-text transition-all flex items-center space-x-1"
          title="打开沉浸式心流专注舱"
          aria-label="打开心流专注舱"
        >
          <span>🎧</span>
          <span class="hidden lg:inline">心流舱</span>
        </button>

        <button
          type="button"
          @click="uiStore.openInsights()"
          class="px-2.5 py-1.5 rounded-xl text-xs font-medium cl-subtle cl-text-secondary border cl-border-soft hover:border-brand-400 hover:cl-accent-text transition-all flex items-center space-x-1"
          title="打开足迹能量站与成就徽章馆"
          aria-label="打开足迹能量站"
        >
          <span>✨</span>
          <span class="hidden lg:inline">能量站</span>
        </button>

        <!-- 桌面端三重氛围主题切换器 -->
        <div class="hidden xl:flex items-center rounded-xl cl-subtle p-0.5 border cl-border-soft">
          <button
            v-for="opt in THEME_OPTIONS"
            :key="opt.id"
            type="button"
            @click="themeStore.setTheme(opt.id)"
            :title="`${opt.label}：${opt.desc}`"
            class="px-2 py-1 rounded-lg text-[11px] font-medium transition-all flex items-center space-x-1"
            :class="
              themeStore.theme === opt.id
                ? 'cl-card-solid cl-text shadow-sm'
                : 'cl-text-muted hover:cl-text'
            "
          >
            <span>{{ opt.icon }}</span>
            <span>{{ opt.shortLabel }}</span>
          </button>
        </div>

        <!-- 紧凑屏单键循环切换主题 -->
        <button
          type="button"
          @click="themeStore.cycleTheme()"
          class="xl:hidden px-2 py-1.5 rounded-xl text-xs font-medium cl-subtle cl-text-secondary border cl-border-soft hover:border-brand-400 transition-all flex items-center space-x-1"
          :title="`当前主题：${themeStore.currentOption.label}（点击切换）`"
          aria-label="切换界面主题"
        >
          <span>{{ themeStore.currentOption.icon }}</span>
          <span class="hidden sm:inline text-[11px]">{{ themeStore.currentOption.shortLabel }}</span>
        </button>

        <!-- 用户状态与徽标 -->
        <div class="hidden sm:flex items-center gap-1.5 text-xs pl-1">
          <span class="hidden lg:block cl-text-muted font-mono max-w-[140px] truncate">{{ authStore.email }}</span>
          <span v-if="authStore.isAdmin" class="px-2 py-0.5 rounded-full bg-purple-500/15 text-purple-700 dark:text-purple-300 font-medium">
            管理员
          </span>
          <span
            :class="
              authStore.aiMode === 'remote'
                ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/30'
                : 'cl-subtle cl-text-muted cl-border-soft'
            "
            class="px-2 py-0.5 rounded-full text-[11px] font-medium border"
            :title="authStore.aiMode === 'remote' ? '当前处于 Remote 真实大模型模式' : '当前处于本地 Mock 模拟测试模式'"
          >
            {{ authStore.aiMode === 'remote' ? 'AI: Remote' : 'AI: Mock' }}
          </span>
        </div>

        <button
          type="button"
          @click="authStore.logout"
          title="退出登录"
          aria-label="退出登录"
          class="p-2 cl-text-muted hover:text-red-500 hover:bg-red-500/10 rounded-lg transition-colors"
        >
          <LogOut class="w-4 h-4" />
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { Clock, BookOpen, Calendar as CalendarIcon, Search, Settings, LogOut } from 'lucide-vue-next';
import { useAuthStore } from '../stores/auth';
import { THEME_OPTIONS, useThemeStore } from '../stores/theme';
import { useUiStore } from '../stores/ui';

const authStore = useAuthStore();
const themeStore = useThemeStore();
const uiStore = useUiStore();
</script>
