<template>
  <div class="min-h-screen flex items-center justify-center p-4 safe-area-top safe-area-bottom relative">
    <!-- 右上角主题快速预览切换 -->
    <div
      class="fixed right-4 flex items-center rounded-xl cl-card p-1 shadow-sm"
      style="top: calc(1rem + env(safe-area-inset-top, 0px))"
    >
      <button
        v-for="opt in THEME_OPTIONS"
        :key="opt.id"
        type="button"
        @click="themeStore.setTheme(opt.id)"
        :title="opt.label"
        class="px-2.5 py-1 rounded-lg text-xs font-medium transition-all flex items-center space-x-1"
        :class="
          themeStore.theme === opt.id
            ? 'bg-brand-600 text-white shadow-sm'
            : 'cl-text-muted hover:cl-text'
        "
      >
        <span>{{ opt.icon }}</span>
        <span class="hidden sm:inline">{{ opt.shortLabel }}</span>
      </button>
    </div>

    <div class="w-full max-w-md cl-card rounded-3xl p-8 space-y-6">
      <!-- 品牌标识 -->
      <div class="text-center space-y-2">
        <div class="w-12 h-12 mx-auto rounded-2xl bg-gradient-to-tr from-brand-600 to-emerald-400 flex items-center justify-center text-white shadow-lg shadow-brand-500/25">
          <Clock class="w-7 h-7" />
        </div>
        <h1 class="text-2xl font-bold tracking-tight cl-text">ChronoLog 时光足迹</h1>
        <p class="text-xs cl-text-muted">个人智能知识库、每日足迹与双模日历系统</p>
      </div>

      <!-- 切换登录 / 注册 -->
      <div class="flex rounded-xl cl-subtle p-1">
        <button
          type="button"
          @click="isRegister = false"
          class="flex-1 py-1.5 rounded-lg text-xs font-semibold transition-all"
          :class="!isRegister ? 'cl-card-solid cl-text shadow-sm' : 'cl-text-muted hover:cl-text'"
        >
          登录
        </button>
        <button
          type="button"
          @click="isRegister = true"
          class="flex-1 py-1.5 rounded-lg text-xs font-semibold transition-all"
          :class="isRegister ? 'cl-card-solid cl-text shadow-sm' : 'cl-text-muted hover:cl-text'"
        >
          注册
        </button>
      </div>

      <!-- 表单 -->
      <form @submit.prevent="handleSubmit" class="space-y-4">
        <div>
          <label for="login-email" class="block text-xs font-medium cl-text-secondary mb-1">邮箱地址</label>
          <div class="relative">
            <input
              id="login-email"
              v-model="email"
              type="email"
              autocomplete="email"
              required
              placeholder="user@example.com"
              class="w-full pl-10 pr-4 py-2.5 cl-input rounded-xl text-sm outline-none transition-all"
            />
            <Mail class="w-4 h-4 cl-text-muted absolute left-3.5 top-3" />
          </div>
        </div>

        <div>
          <label for="login-password" class="block text-xs font-medium cl-text-secondary mb-1">密码</label>
          <div class="relative">
            <input
              id="login-password"
              v-model="password"
              type="password"
              :autocomplete="isRegister ? 'new-password' : 'current-password'"
              required
              minlength="6"
              placeholder="至少 6 位密码"
              class="w-full pl-10 pr-4 py-2.5 cl-input rounded-xl text-sm outline-none transition-all"
            />
            <Lock class="w-4 h-4 cl-text-muted absolute left-3.5 top-3" />
          </div>
        </div>

        <div v-if="isRegister">
          <label for="login-admin-key" class="block text-xs font-medium cl-text-secondary mb-1">管理员初始化密钥 (普通用户免填)</label>
          <div class="relative">
            <input
              id="login-admin-key"
              v-model="adminKey"
              type="password"
              autocomplete="off"
              placeholder="普通用户留空；管理员请输入部署密钥"
              class="w-full pl-10 pr-4 py-2.5 cl-input rounded-xl text-sm outline-none transition-all"
            />
            <ShieldCheck class="w-4 h-4 cl-text-muted absolute left-3.5 top-3" />
          </div>
        </div>

        <div v-if="errorMsg" class="p-3 rounded-xl bg-red-500/10 text-red-600 dark:text-red-300 text-xs flex items-center space-x-2 border border-red-500/30">
          <AlertCircle class="w-4 h-4 shrink-0" />
          <span>{{ errorMsg }}</span>
        </div>

        <button
          type="submit"
          :disabled="authStore.loading"
          class="w-full py-2.5 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white font-medium text-sm shadow-md shadow-brand-500/20 transition-all flex items-center justify-center space-x-2"
        >
          <span>{{ authStore.loading ? '提交中...' : (isRegister ? '立即注册并登录' : '登 录') }}</span>
          <ArrowRight class="w-4 h-4" />
        </button>
      </form>

      <!-- 移动端服务端地址配置（仅原生环境可见） -->
      <div v-if="nativeApp" class="pt-2 border-t cl-border-soft space-y-2">
        <div class="flex items-center justify-between text-[11px] cl-text-muted">
          <span class="truncate pr-2">服务端：{{ currentServerUrl || '未配置' }}</span>
          <button
            type="button"
            @click="toggleServerEditor"
            class="shrink-0 cl-accent-text hover:opacity-80 font-medium"
          >
            {{ showServerEditor ? '收起' : '修改地址' }}
          </button>
        </div>

        <div v-if="showServerEditor" class="space-y-2 p-3 rounded-xl cl-subtle border cl-border-soft">
          <input
            v-model="serverUrlInput"
            type="url"
            placeholder="例如 https://chronolog.uufang.space"
            class="w-full px-3 py-2 cl-input rounded-lg text-xs outline-none"
          />
          <div class="flex items-center space-x-2">
            <button
              type="button"
              @click="saveServerUrl"
              class="flex-1 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-900 text-white text-xs font-medium transition-colors"
            >
              保存地址
            </button>
            <button
              type="button"
              @click="resetServerUrl"
              class="px-3 py-1.5 rounded-lg cl-card-solid cl-text-secondary border cl-border text-xs transition-colors"
            >
              恢复默认
            </button>
          </div>
          <p v-if="serverNotice" class="text-[11px] text-emerald-600 dark:text-emerald-300">{{ serverNotice }}</p>
        </div>
      </div>

      <div class="text-center text-[11px] cl-text-muted">
        所有笔记均平铺存储为纯文本 Markdown，数据 100% 归个人所有
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { Clock, Mail, Lock, AlertCircle, ArrowRight, ShieldCheck } from 'lucide-vue-next';
import { useAuthStore } from '../stores/auth';
import { THEME_OPTIONS, useThemeStore } from '../stores/theme';
import {
  getApiErrorMessage,
  isNativePlatform,
  resolveApiBaseUrl,
  setNativeApiBaseUrl,
} from '../api/client';

const router = useRouter();
const route = useRoute();
const authStore = useAuthStore();
const themeStore = useThemeStore();

const isRegister = ref(false);
const email = ref('');
const password = ref('');
const adminKey = ref('');
const errorMsg = ref('');

const nativeApp = isNativePlatform();
const currentServerUrl = ref(resolveApiBaseUrl());
const showServerEditor = ref(false);
const serverUrlInput = ref(currentServerUrl.value);
const serverNotice = ref('');

function toggleServerEditor() {
  showServerEditor.value = !showServerEditor.value;
  serverUrlInput.value = currentServerUrl.value;
  serverNotice.value = '';
}

function saveServerUrl() {
  errorMsg.value = '';
  serverNotice.value = '';
  try {
    currentServerUrl.value = setNativeApiBaseUrl(serverUrlInput.value);
    serverUrlInput.value = currentServerUrl.value;
    serverNotice.value = '已更新服务端地址';
  } catch (err: unknown) {
    errorMsg.value = err instanceof Error ? err.message : '服务端地址格式无效';
  }
}

function resetServerUrl() {
  errorMsg.value = '';
  currentServerUrl.value = setNativeApiBaseUrl('');
  serverUrlInput.value = currentServerUrl.value;
  serverNotice.value = '已恢复默认地址';
}

async function handleSubmit() {
  errorMsg.value = '';
  try {
    if (isRegister.value) {
      await authStore.register(email.value, password.value, adminKey.value);
    } else {
      await authStore.login(email.value, password.value);
    }
    const redirect = (route.query.redirect as string) || '';
    if (redirect && redirect.startsWith('/') && !redirect.startsWith('//') && !redirect.includes('\\')) {
      router.push(redirect);
    } else {
      router.push('/');
    }
  } catch (err: unknown) {
    errorMsg.value = getApiErrorMessage(err, '请求失败，请稍后重试');
  }
}
</script>
