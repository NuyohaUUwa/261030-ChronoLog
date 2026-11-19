<template>
  <div class="min-h-screen flex flex-col relative z-10 transition-colors">
    <Navbar v-if="authStore.isAuthenticated" />

    <div class="flex-1 pb-20 md:pb-8">
      <router-view />
    </div>

    <!-- 移动端底部专属导航栏 -->
    <nav
      v-if="authStore.isAuthenticated"
      class="md:hidden fixed bottom-0 left-0 right-0 z-30 cl-nav border-t flex items-center justify-around py-2 px-1 safe-area-bottom shadow-lg"
    >
      <router-link
        to="/"
        class="flex flex-col items-center py-1 px-3 text-xs font-medium transition-colors"
        :class="$route.path === '/' ? 'cl-accent-text' : 'cl-text-muted hover:cl-text'"
      >
        <BookOpen class="w-5 h-5 mb-0.5" />
        <span>足迹回顾</span>
      </router-link>

      <router-link
        to="/calendar"
        class="flex flex-col items-center py-1 px-3 text-xs font-medium transition-colors"
        :class="$route.path === '/calendar' ? 'cl-accent-text' : 'cl-text-muted hover:cl-text'"
      >
        <CalendarIcon class="w-5 h-5 mb-0.5" />
        <span>双模日历</span>
      </router-link>

      <router-link
        to="/search"
        class="flex flex-col items-center py-1 px-3 text-xs font-medium transition-colors"
        :class="$route.path === '/search' ? 'cl-accent-text' : 'cl-text-muted hover:cl-text'"
      >
        <Search class="w-5 h-5 mb-0.5" />
        <span>检索</span>
      </router-link>

      <router-link
        to="/settings"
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
import { BookOpen, Calendar as CalendarIcon, Search, Settings } from 'lucide-vue-next';
import { useAuthStore } from './stores/auth';
import Navbar from './components/Navbar.vue';
import SerendipityModal from './components/SerendipityModal.vue';
import InsightsModal from './components/InsightsModal.vue';
import FocusPodModal from './components/FocusPodModal.vue';
import ShareCardModal from './components/ShareCardModal.vue';

const authStore = useAuthStore();
</script>
