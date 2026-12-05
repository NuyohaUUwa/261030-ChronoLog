<template>
  <section
    aria-label="账号登录与注册"
    class="min-h-screen flex items-center justify-center px-4 pt-16 pb-6 safe-area-top safe-area-bottom relative"
  >
    <!-- 右上角单图标主题循环切换 -->
    <button
      type="button"
      @click="themeStore.cycleTheme()"
      class="cl-btn-secondary cl-touch-target fixed right-4 w-11 h-11 md:w-9 md:h-9 rounded-[var(--cl-radius-inner)] flex items-center justify-center cl-text-secondary hover:cl-text transition-colors"
      style="top: calc(1rem + env(safe-area-inset-top, 0px))"
      :title="`当前主题：${themeStore.currentOption.label}（点击切换）`"
      :aria-label="`切换主题，当前：${themeStore.currentOption.label}`"
    >
      <Sun v-if="themeStore.theme === 'aurora'" class="w-4 h-4" aria-hidden="true" />
      <Moon v-else-if="themeStore.theme === 'midnight'" class="w-4 h-4" aria-hidden="true" />
      <BookOpen v-else class="w-4 h-4" aria-hidden="true" />
    </button>

    <div class="w-full max-w-md cl-card rounded-[var(--cl-radius-outer)] p-6 sm:p-8 space-y-6">
      <!-- 品牌标识 -->
      <div class="text-center space-y-2">
        <div
          class="w-11 h-11 mx-auto rounded-[var(--cl-radius-inner)] flex items-center justify-center"
          style="background-color: var(--cl-accent-solid); color: var(--cl-accent-on-solid)"
          aria-hidden="true"
        >
          <Clock class="w-6 h-6" />
        </div>
        <h1 class="text-xl font-bold tracking-tight cl-text">ChronoLog</h1>
        <p class="text-xs sm:text-sm cl-text-muted">极简记录、AI 复盘与双模日历</p>
      </div>

      <!-- 切换登录 / 注册 -->
      <div
        role="tablist"
        aria-label="认证模式切换"
        class="flex rounded-[var(--cl-radius-inner)] cl-subtle p-1 gap-1"
      >
        <button
          type="button"
          role="tab"
          :aria-selected="!isRegister"
          @click="switchMode(false)"
          class="cl-touch-target flex-1 py-2 md:py-1.5 rounded-[var(--cl-radius-control)] text-xs font-semibold transition-colors"
          :class="!isRegister ? 'cl-card-solid cl-text shadow-sm' : 'cl-text-muted hover:cl-text'"
        >
          登录账号
        </button>
        <button
          type="button"
          role="tab"
          :aria-selected="isRegister"
          @click="switchMode(true)"
          class="cl-touch-target flex-1 py-2 md:py-1.5 rounded-[var(--cl-radius-control)] text-xs font-semibold transition-colors"
          :class="isRegister ? 'cl-card-solid cl-text shadow-sm' : 'cl-text-muted hover:cl-text'"
        >
          注册新账号
        </button>
      </div>

      <!-- 表单 -->
      <form @submit.prevent="handleSubmit" class="space-y-4" novalidate>
        <div>
          <label for="login-email" class="block text-xs font-medium cl-text-secondary mb-1.5">
            邮箱地址
          </label>
          <div class="relative">
            <input
              id="login-email"
              v-model="email"
              type="email"
              autocomplete="email"
              required
              placeholder="user@example.com"
              class="w-full min-h-[44px] md:min-h-0 pl-10 pr-4 py-2.5 cl-input rounded-[var(--cl-radius-control)] text-sm outline-none"
            />
            <Mail
              class="w-4 h-4 cl-text-muted absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
              aria-hidden="true"
            />
          </div>
        </div>

        <div>
          <label for="login-password" class="block text-xs font-medium cl-text-secondary mb-1.5">
            密码
          </label>
          <div class="relative">
            <input
              id="login-password"
              v-model="password"
              type="password"
              :autocomplete="isRegister ? 'new-password' : 'current-password'"
              required
              minlength="6"
              placeholder="至少 6 位密码"
              class="w-full min-h-[44px] md:min-h-0 pl-10 pr-4 py-2.5 cl-input rounded-[var(--cl-radius-control)] text-sm outline-none"
            />
            <Lock
              class="w-4 h-4 cl-text-muted absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
              aria-hidden="true"
            />
          </div>
        </div>

        <div v-if="isRegister">
          <label for="login-admin-key" class="block text-xs font-medium cl-text-secondary mb-1.5">
            管理员初始化密钥（普通用户留空）
          </label>
          <div class="relative">
            <input
              id="login-admin-key"
              v-model="adminKey"
              type="password"
              autocomplete="off"
              placeholder="普通用户留空；管理员请输入部署密钥"
              class="w-full min-h-[44px] md:min-h-0 pl-10 pr-4 py-2.5 cl-input rounded-[var(--cl-radius-control)] text-sm outline-none"
            />
            <ShieldCheck
              class="w-4 h-4 cl-text-muted absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
              aria-hidden="true"
            />
          </div>
        </div>

        <div
          v-if="errorMsg"
          role="alert"
          class="cl-alert-danger p-3 rounded-[var(--cl-radius-control)] border text-xs flex items-start gap-2 leading-relaxed"
        >
          <AlertCircle class="w-4 h-4 shrink-0 mt-0.5" aria-hidden="true" />
          <span class="break-words">{{ errorMsg }}</span>
        </div>

        <button
          type="submit"
          :disabled="authStore.loading"
          class="cl-btn-primary cl-touch-target w-full py-2.5 px-4 rounded-[var(--cl-radius-control)] font-medium text-sm flex items-center justify-center gap-2"
        >
          <Loader2 v-if="authStore.loading" class="w-4 h-4 animate-spin" aria-hidden="true" />
          <span>{{ submitButtonLabel }}</span>
          <ArrowRight v-if="!authStore.loading" class="w-4 h-4" aria-hidden="true" />
        </button>
      </form>

      <!-- 移动端服务端地址配置（仅原生环境可见） -->
      <div v-if="nativeApp" class="pt-3 border-t cl-border-soft space-y-2.5">
        <div class="flex items-center justify-between gap-2 text-xs cl-text-muted">
          <span class="truncate pr-2">服务端：{{ currentServerUrl || '未配置' }}</span>
          <button
            type="button"
            @click="toggleServerEditor"
            :aria-expanded="showServerEditor"
            class="cl-btn-ghost cl-touch-target shrink-0 px-2 py-1 rounded-[var(--cl-radius-control)] cl-accent-text font-medium"
          >
            {{ showServerEditor ? '收起' : '修改地址' }}
          </button>
        </div>

        <div
          v-if="showServerEditor"
          class="space-y-2.5 p-3 rounded-[var(--cl-radius-inner)] cl-subtle border cl-border-soft"
        >
          <div>
            <label for="login-server-url" class="block text-xs font-medium cl-text-secondary mb-1">
              服务端 API 地址
            </label>
            <input
              id="login-server-url"
              v-model="serverUrlInput"
              type="url"
              placeholder="例如 https://chronolog.uufang.space"
              class="w-full min-h-[44px] md:min-h-0 px-3 py-2 cl-input rounded-[var(--cl-radius-control)] text-xs outline-none"
            />
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              @click="saveServerUrl"
              class="cl-btn-primary cl-touch-target flex-1 py-2 md:py-1.5 px-3 rounded-[var(--cl-radius-control)] text-xs font-medium"
            >
              保存服务端地址
            </button>
            <button
              type="button"
              @click="resetServerUrl"
              class="cl-btn-secondary cl-touch-target px-3 py-2 md:py-1.5 rounded-[var(--cl-radius-control)] text-xs font-medium"
            >
              恢复默认
            </button>
          </div>
          <p
            v-if="serverNotice"
            role="status"
            class="cl-alert-success px-2.5 py-1.5 rounded-[var(--cl-radius-control)] border text-xs"
          >
            {{ serverNotice }}
          </p>
        </div>
      </div>

      <p class="text-center text-xs cl-text-muted leading-relaxed">
        所有笔记均平铺存储为纯文本 Markdown，数据 100% 归个人所有
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import {
  AlertCircle,
  ArrowRight,
  BookOpen,
  Clock,
  Loader2,
  Lock,
  Mail,
  Moon,
  ShieldCheck,
  Sun,
} from 'lucide-vue-next';
import { useAuthStore } from '../stores/auth';
import { useThemeStore } from '../stores/theme';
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

const submitButtonLabel = computed(() => {
  if (authStore.loading) {
    return isRegister.value ? '正在注册...' : '正在登录...';
  }
  return isRegister.value ? '注册并登录' : '登录账号';
});

function switchMode(registerMode: boolean) {
  if (authStore.loading) return;
  isRegister.value = registerMode;
  errorMsg.value = '';
}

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
    errorMsg.value = err instanceof Error ? err.message : '服务端地址格式无效，请检查后重试';
  }
}

function resetServerUrl() {
  errorMsg.value = '';
  currentServerUrl.value = setNativeApiBaseUrl('');
  serverUrlInput.value = currentServerUrl.value;
  serverNotice.value = '已恢复默认地址';
}

async function handleSubmit() {
  if (authStore.loading) return;
  errorMsg.value = '';

  const trimmedEmail = email.value.trim();
  if (!trimmedEmail) {
    errorMsg.value = '请输入有效的邮箱地址';
    return;
  }
  if (password.value.length < 6) {
    errorMsg.value = '密码长度至少为 6 位，请补充后重试';
    return;
  }

  try {
    if (isRegister.value) {
      await authStore.register(trimmedEmail, password.value, adminKey.value);
    } else {
      await authStore.login(trimmedEmail, password.value);
    }
    const redirect = (route.query.redirect as string) || '';
    if (redirect && redirect.startsWith('/') && !redirect.startsWith('//') && !redirect.includes('\\')) {
      await router.push(redirect);
    } else {
      await router.push('/');
    }
  } catch (err: unknown) {
    errorMsg.value = getApiErrorMessage(err, '认证未能完成，请检查邮箱、密码或网络连接');
  }
}
</script>
