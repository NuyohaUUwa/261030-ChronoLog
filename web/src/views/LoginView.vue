<template>
  <section
    aria-label="账号登录与注册"
    class="min-h-[100dvh] flex flex-col items-center justify-center px-4 py-8 safe-area-top safe-area-bottom relative"
  >
    <!-- 右上角三主题直选分段条 -->
    <div
      class="fixed right-4 flex items-center gap-0.5 rounded-inner cl-card p-1"
      style="top: calc(1rem + env(safe-area-inset-top, 0px))"
      role="radiogroup"
      aria-label="切换外观主题"
    >
      <button
        v-for="opt in THEME_OPTIONS"
        :key="opt.id"
        type="button"
        role="radio"
        :aria-checked="themeStore.theme === opt.id"
        @click="themeStore.setTheme(opt.id)"
        :title="opt.label"
        :aria-label="opt.label"
        class="cl-touch-target md:min-w-0 md:min-h-0 px-2.5 py-1.5 md:py-1 rounded-control text-xs font-medium inline-flex items-center gap-1.5 transition-colors"
        :class="
          themeStore.theme === opt.id
            ? 'cl-subtle cl-text'
            : 'cl-text-muted hover:cl-text'
        "
      >
        <span
          class="w-2.5 h-2.5 rounded-full shrink-0 border"
          :style="{ backgroundColor: opt.preview.bg, borderColor: opt.preview.accent }"
          aria-hidden="true"
        ></span>
        <span class="hidden sm:inline">{{ opt.shortLabel }}</span>
      </button>
    </div>

    <div class="w-full max-w-[400px] space-y-6">
      <!-- 品牌标识 -->
      <div class="text-center space-y-2.5">
        <div
          class="w-11 h-11 mx-auto rounded-inner flex items-center justify-center shadow-sm"
          style="background-color: var(--cl-accent-solid); color: var(--cl-accent-on-solid)"
          aria-hidden="true"
        >
          <Clock class="w-5 h-5" stroke-width="2.2" />
        </div>
        <div class="space-y-1">
          <h1 class="text-2xl font-semibold tracking-[-0.03em] cl-text">ChronoLog</h1>
          <p class="text-[13px] cl-text-muted">随手记事、待办提醒与 AI 复盘</p>
        </div>
      </div>

      <!-- 主登录卡片 -->
      <div class="cl-card rounded-outer p-6 sm:p-7 space-y-5">
        <!-- 切换登录 / 注册 -->
        <div
          role="tablist"
          aria-label="认证模式切换"
          class="grid grid-cols-2 rounded-inner cl-subtle p-1 gap-1"
        >
          <button
            type="button"
            role="tab"
            :aria-selected="!isRegister"
            @click="switchMode(false)"
            class="cl-touch-target md:min-h-0 py-2 md:py-1.5 rounded-control text-xs font-medium transition-all"
            :class="!isRegister ? 'cl-card-solid cl-text' : 'cl-text-muted hover:cl-text'"
          >
            登录账号
          </button>
          <button
            type="button"
            role="tab"
            :aria-selected="isRegister"
            @click="switchMode(true)"
            class="cl-touch-target md:min-h-0 py-2 md:py-1.5 rounded-control text-xs font-medium transition-all"
            :class="isRegister ? 'cl-card-solid cl-text' : 'cl-text-muted hover:cl-text'"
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
                placeholder="name@example.com"
                class="w-full min-h-[44px] md:min-h-0 md:h-10 pl-9 pr-3.5 cl-input rounded-control text-sm outline-none"
              />
              <Mail
                class="w-4 h-4 cl-text-muted absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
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
                :type="showPassword ? 'text' : 'password'"
                :autocomplete="isRegister ? 'new-password' : 'current-password'"
                required
                minlength="6"
                placeholder="至少 6 位密码"
                class="w-full min-h-[44px] md:min-h-0 md:h-10 pl-9 pr-10 cl-input rounded-control text-sm outline-none"
              />
              <Lock
                class="w-4 h-4 cl-text-muted absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
                aria-hidden="true"
              />
              <button
                type="button"
                @click="showPassword = !showPassword"
                :aria-label="showPassword ? '隐藏密码' : '显示密码'"
                class="absolute right-1 top-1/2 -translate-y-1/2 cl-btn-ghost p-2 md:p-1.5 rounded-control cl-text-muted hover:cl-text"
              >
                <EyeOff v-if="showPassword" class="w-4 h-4" aria-hidden="true" />
                <Eye v-else class="w-4 h-4" aria-hidden="true" />
              </button>
            </div>
          </div>

          <div v-if="isRegister">
            <label for="login-admin-key" class="block text-xs font-medium cl-text-secondary mb-1.5">
              管理员初始化密钥 <span class="cl-text-muted font-normal">（普通用户留空）</span>
            </label>
            <div class="relative">
              <input
                id="login-admin-key"
                v-model="adminKey"
                type="password"
                autocomplete="off"
                placeholder="管理员部署密钥"
                class="w-full min-h-[44px] md:min-h-0 md:h-10 pl-9 pr-3.5 cl-input rounded-control text-sm outline-none"
              />
              <ShieldCheck
                class="w-4 h-4 cl-text-muted absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
                aria-hidden="true"
              />
            </div>
          </div>

          <div
            v-if="errorMsg"
            role="alert"
            class="cl-alert-danger px-3 py-2.5 rounded-control border text-xs flex items-start gap-2 leading-relaxed"
          >
            <AlertCircle class="w-4 h-4 shrink-0 mt-0.5" aria-hidden="true" />
            <span class="break-words">{{ errorMsg }}</span>
          </div>

          <button
            type="submit"
            :disabled="authStore.loading"
            class="cl-btn-primary cl-touch-target w-full h-11 md:h-10 px-4 rounded-control font-medium text-sm flex items-center justify-center gap-2"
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
              class="cl-btn-ghost cl-touch-target shrink-0 px-2 py-1 rounded-control cl-accent-text font-medium"
            >
              {{ showServerEditor ? '收起' : '修改地址' }}
            </button>
          </div>

          <div v-if="showServerEditor" class="space-y-2.5 p-3 rounded-inner cl-subtle">
            <div>
              <label for="login-server-url" class="block text-xs font-medium cl-text-secondary mb-1">
                服务端 API 地址
              </label>
              <input
                id="login-server-url"
                v-model="serverUrlInput"
                type="url"
                placeholder="例如 https://chronolog.uufang.space"
                class="w-full min-h-[44px] md:min-h-0 px-3 py-2 cl-input rounded-control text-xs outline-none font-mono"
              />
            </div>
            <div class="flex items-center gap-2">
              <button
                type="button"
                @click="saveServerUrl"
                class="cl-btn-primary cl-touch-target flex-1 py-2 md:py-1.5 px-3 rounded-control text-xs font-medium"
              >
                保存服务端地址
              </button>
              <button
                type="button"
                @click="resetServerUrl"
                class="cl-btn-secondary cl-touch-target px-3 py-2 md:py-1.5 rounded-control text-xs font-medium"
              >
                恢复默认
              </button>
            </div>
            <p
              v-if="serverNotice"
              role="status"
              class="cl-alert-success px-2.5 py-1.5 rounded-control border text-xs"
            >
              {{ serverNotice }}
            </p>
          </div>
        </div>
      </div>

      <p class="text-center text-xs cl-text-muted cl-tabular">
        ChronoLog {{ appVersionLabel }} · 纯文本 Markdown 本地落盘存储 · 数据 100% 归个人所有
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
  Clock,
  Eye,
  EyeOff,
  Loader2,
  Lock,
  Mail,
  ShieldCheck,
} from 'lucide-vue-next';
import { useAuthStore } from '../stores/auth';
import { THEME_OPTIONS, useThemeStore } from '../stores/theme';
import {
  getApiErrorMessage,
  isNativePlatform,
  resolveApiBaseUrl,
  setNativeApiBaseUrl,
} from '../api/client';
import { getNativeAppVersion } from '../utils/nativeBridge';
import { resolveClientAppVersion } from '../utils/version';

const router = useRouter();
const route = useRoute();
const authStore = useAuthStore();
const themeStore = useThemeStore();
const appVersionLabel = computed(() => resolveClientAppVersion(getNativeAppVersion()));

const isRegister = ref(false);
const email = ref('');
const password = ref('');
const showPassword = ref(false);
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
