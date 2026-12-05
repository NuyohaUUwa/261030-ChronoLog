<template>
  <header class="sticky top-0 z-30 cl-nav border-b transition-colors safe-area-top">
    <div class="max-w-[1260px] mx-auto px-3 sm:px-6 h-14 flex items-center justify-between gap-3">
      <!-- 左侧：品牌标识 + 移动端路由标题 -->
      <div class="flex items-center gap-2.5 min-w-0 shrink-0">
        <router-link to="/" class="flex items-center gap-2.5 group shrink-0">
          <div
            class="w-7 h-7 rounded-[9px] flex items-center justify-center transition-transform duration-150 group-hover:scale-[1.04]"
            :style="{
              backgroundColor: 'var(--cl-accent-solid, #0f766e)',
              color: 'var(--cl-accent-on-solid, #ffffff)',
            }"
          >
            <Clock class="w-4 h-4" stroke-width="2.2" aria-hidden="true" />
          </div>
          <span class="font-semibold text-[15px] cl-text tracking-[-0.02em]">ChronoLog</span>
        </router-link>

        <div v-if="currentRouteTitle" class="md:hidden flex items-center gap-2 min-w-0">
          <span class="cl-text-muted/60 text-xs select-none" aria-hidden="true">/</span>
          <span class="text-xs font-medium cl-text-secondary truncate max-w-[120px]">
            {{ currentRouteTitle }}
          </span>
        </div>
      </div>

      <!-- 中央：桌面端主导航（精致分段轨道，无厚重边框） -->
      <nav
        class="hidden md:flex items-center gap-0.5 rounded-inner cl-subtle p-1"
        aria-label="主导航"
      >
        <router-link
          v-for="item in NAV_ITEMS"
          :key="item.to"
          :to="item.to"
          :aria-current="isNavActive(item.to) ? 'page' : undefined"
          class="px-3.5 py-1.5 rounded-control text-[13px] font-medium transition-all flex items-center gap-1.5"
          :class="
            isNavActive(item.to)
              ? 'cl-card-solid cl-text'
              : 'cl-text-muted hover:cl-text'
          "
        >
          <component
            :is="item.icon"
            class="w-3.5 h-3.5"
            :class="isNavActive(item.to) ? 'cl-accent-text' : ''"
            aria-hidden="true"
          />
          <span>{{ item.label }}</span>
        </router-link>
      </nav>

      <!-- 右侧：账号标识 + 主题速切弹窗 + 退出 -->
      <div class="flex items-center gap-1 sm:gap-1.5 shrink-0">
        <div v-if="authStore.email" class="hidden lg:flex items-center gap-1.5 text-xs mr-1.5">
          <span class="cl-text-muted max-w-[168px] truncate">{{ authStore.email }}</span>
          <span
            v-if="authStore.isAdmin"
            class="px-1.5 py-0.5 rounded-pill text-[10px] font-medium cl-accent-soft cl-accent-text"
          >
            管理员
          </span>
        </div>

        <!-- 主题切换弹出菜单 -->
        <div ref="themeMenuRef" class="relative">
          <button
            type="button"
            @click="toggleThemeMenu"
            :aria-expanded="themeMenuOpen"
            aria-haspopup="menu"
            :title="`外观主题：${themeStore.currentOption.label}`"
            :aria-label="`切换外观主题，当前：${themeStore.currentOption.label}`"
            class="cl-btn-ghost cl-touch-target min-w-[44px] min-h-[44px] md:min-w-0 md:min-h-0 md:h-8 md:px-2.5 rounded-control flex items-center justify-center gap-1.5 cl-text-muted hover:cl-text transition-colors"
            :class="themeMenuOpen ? 'cl-subtle cl-text' : ''"
          >
            <Sun v-if="themeStore.theme === 'aurora'" class="w-4 h-4" aria-hidden="true" />
            <Moon v-else-if="themeStore.theme === 'midnight'" class="w-4 h-4" aria-hidden="true" />
            <BookOpen v-else class="w-4 h-4" aria-hidden="true" />
            <span class="hidden sm:inline text-xs font-medium">{{ themeStore.currentOption.shortLabel }}</span>
          </button>

          <Transition name="cl-menu">
            <div
              v-if="themeMenuOpen"
              role="menu"
              aria-label="选择外观主题"
              class="absolute right-0 top-full mt-2 w-64 cl-popover rounded-inner p-1.5 z-50 space-y-0.5"
            >
              <button
                v-for="opt in THEME_OPTIONS"
                :key="opt.id"
                type="button"
                role="menuitemradio"
                :aria-checked="themeStore.theme === opt.id"
                @click="chooseTheme(opt.id)"
                class="w-full px-2.5 py-2 rounded-control text-left flex items-center gap-2.5 transition-colors"
                :class="
                  themeStore.theme === opt.id
                    ? 'cl-accent-soft'
                    : 'hover:cl-subtle'
                "
              >
                <span
                  class="w-5 h-5 rounded-full shrink-0 border flex items-center justify-center overflow-hidden"
                  :style="{
                    backgroundColor: opt.preview.bg,
                    borderColor: opt.preview.accent,
                  }"
                  aria-hidden="true"
                >
                  <span
                    class="w-2 h-2 rounded-full"
                    :style="{ backgroundColor: opt.preview.accent }"
                  ></span>
                </span>
                <span class="min-w-0 flex-1">
                  <span
                    class="block text-xs font-medium leading-snug"
                    :class="themeStore.theme === opt.id ? 'cl-accent-text' : 'cl-text'"
                  >
                    {{ opt.label }}
                  </span>
                  <span class="block text-[11px] cl-text-muted truncate">{{ opt.desc }}</span>
                </span>
                <Check
                  v-if="themeStore.theme === opt.id"
                  class="w-3.5 h-3.5 cl-accent-text shrink-0"
                  aria-hidden="true"
                />
              </button>
            </div>
          </Transition>
        </div>

        <button
          type="button"
          @click="handleLogout"
          title="退出登录"
          aria-label="退出登录"
          class="cl-btn-ghost cl-touch-target min-w-[44px] min-h-[44px] md:min-w-0 md:min-h-0 md:w-8 md:h-8 rounded-control flex items-center justify-center cl-text-muted hover:text-[var(--cl-danger-text)] hover:bg-[var(--cl-danger-bg)] transition-colors"
        >
          <LogOut class="w-4 h-4" aria-hidden="true" />
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';
import {
  BookOpen,
  Calendar as CalendarIcon,
  Check,
  Clock,
  FileText,
  LogOut,
  Moon,
  PenLine,
  Settings,
  Sun,
} from 'lucide-vue-next';
import { useAuthStore } from '../stores/auth';
import { THEME_OPTIONS, ThemeMode, useThemeStore } from '../stores/theme';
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

const themeMenuOpen = ref(false);
const themeMenuRef = ref<HTMLElement | null>(null);

function isNavActive(to: string): boolean {
  if (to === '/calendar') {
    return route.path === '/calendar' || route.path.startsWith('/calendar/');
  }
  return route.path === to;
}

const currentRouteTitle = computed(() => {
  if (typeof route.meta?.title === 'string' && route.meta.title) {
    return route.meta.title;
  }
  const matched = NAV_ITEMS.find((item) => item.to === route.path);
  return matched ? matched.label : '';
});

function toggleThemeMenu() {
  themeMenuOpen.value = !themeMenuOpen.value;
}

function chooseTheme(id: ThemeMode) {
  themeStore.setTheme(id);
  themeMenuOpen.value = false;
}

function onDocumentClick(event: MouseEvent) {
  if (!themeMenuOpen.value) return;
  const target = event.target as Node | null;
  if (themeMenuRef.value && target && !themeMenuRef.value.contains(target)) {
    themeMenuOpen.value = false;
  }
}

function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && themeMenuOpen.value) {
    themeMenuOpen.value = false;
  }
}

onMounted(() => {
  document.addEventListener('click', onDocumentClick);
  document.addEventListener('keydown', onDocumentKeydown);
});

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocumentClick);
  document.removeEventListener('keydown', onDocumentKeydown);
});

function handleLogout() {
  themeMenuOpen.value = false;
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

<style scoped>
.cl-menu-enter-active,
.cl-menu-leave-active {
  transition:
    opacity var(--cl-duration-fast) var(--cl-ease-out),
    transform var(--cl-duration-fast) var(--cl-ease-out);
}

.cl-menu-enter-from,
.cl-menu-leave-to {
  opacity: 0;
  transform: translateY(-4px) scale(0.98);
}
</style>
