<template>
  <div class="max-w-3xl mx-auto px-4 py-6 space-y-6">
    <!-- 账号基本信息 + 今日 AI 润色配额 -->
    <div class="cl-card rounded-2xl p-6 space-y-5">
      <div class="flex items-center justify-between flex-wrap gap-3">
        <div class="flex items-center space-x-3">
          <div class="w-11 h-11 rounded-xl cl-accent-soft flex items-center justify-center font-bold">
            <User class="w-5 h-5" />
          </div>
          <div>
            <h3 class="text-sm font-semibold cl-text">{{ authStore.email }}</h3>
            <p class="text-xs cl-text-muted">
              角色权限: {{ authStore.isAdmin ? '系统管理员 (具备配额与提示词管理权限)' : '普通用户' }}
            </p>
          </div>
        </div>

        <span
          class="px-2.5 py-1 rounded-full text-xs font-medium border"
          :class="
            authStore.aiMode === 'remote'
              ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/30'
              : 'cl-subtle cl-text-muted cl-border-soft'
          "
        >
          {{ authStore.aiMode === 'remote' ? 'AI 服务：Remote' : 'AI 服务：Mock' }}
        </span>
      </div>

      <!-- 今日 AI 润色配额可视化进度条 -->
      <div class="rounded-2xl p-4 cl-subtle border cl-border-soft space-y-2.5">
        <div class="flex items-center justify-between text-xs">
          <span class="font-semibold cl-text flex items-center space-x-1.5">
            <Sparkles class="w-3.5 h-3.5 cl-accent-text" />
            <span>今日 AI 润色配额</span>
          </span>

          <span v-if="authStore.dailyAiQuota < 0" class="font-semibold cl-accent-text">
            ∞ 无限配额（今日已用 {{ authStore.aiCallsToday }} 次）
          </span>
          <span v-else-if="authStore.dailyAiQuota === 0" class="font-semibold text-amber-600 dark:text-amber-300">
            已禁用自动 AI（仅保存原稿）
          </span>
          <span v-else class="font-semibold cl-text tabular-nums">
            {{ authStore.aiCallsToday }} / {{ authStore.dailyAiQuota }} 次 ({{ quotaPercent }}%)
          </span>
        </div>

        <div class="w-full h-2.5 rounded-full bg-slate-200/80 dark:bg-slate-700/70 overflow-hidden">
          <div
            v-if="authStore.dailyAiQuota < 0"
            class="h-full w-full rounded-full bg-gradient-to-r from-emerald-500 via-teal-400 to-sky-500 opacity-85"
          ></div>
          <div
            v-else-if="authStore.dailyAiQuota === 0"
            class="h-full w-full rounded-full bg-amber-500/40"
          ></div>
          <div
            v-else
            class="h-full rounded-full transition-all duration-500"
            :class="quotaBarClass"
            :style="{ width: `${quotaPercent}%` }"
          ></div>
        </div>

        <p class="text-[11px] cl-text-muted">
          <template v-if="authStore.dailyAiQuota < 0">
            当前账号享有无限制每日 AI 结构化润色与标签/待办抽取额度。
          </template>
          <template v-else-if="authStore.dailyAiQuota === 0">
            管理员已关闭当前账号的自动 AI 调用，您的随手记原稿仍会安全无损落盘。
          </template>
          <template v-else>
            配额将于每日 {{ timezone }} 零点自动重置；额度用尽后依然支持原稿落盘与手动编辑。
          </template>
        </p>
      </div>
    </div>

    <!-- 视觉氛围主题偏好 -->
    <div class="cl-card rounded-2xl p-6 space-y-3">
      <div class="flex items-center space-x-2 border-b cl-border-soft pb-3">
        <Palette class="w-4 h-4 cl-accent-text" />
        <h3 class="text-sm font-semibold cl-text">界面氛围主题</h3>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
        <button
          v-for="opt in THEME_OPTIONS"
          :key="opt.id"
          type="button"
          @click="themeStore.setTheme(opt.id)"
          class="text-left rounded-2xl p-3.5 border transition-all"
          :class="
            themeStore.theme === opt.id
              ? 'cl-accent-soft border-brand-500 ring-2 ring-brand-500/20 shadow-sm'
              : 'cl-subtle cl-border-soft hover:border-brand-400/60'
          "
        >
          <div class="flex items-center justify-between">
            <span class="text-lg">{{ opt.icon }}</span>
            <span
              v-if="themeStore.theme === opt.id"
              class="text-[10px] font-semibold px-2 py-0.5 rounded-full bg-brand-600 text-white"
            >
              使用中
            </span>
          </div>
          <div class="mt-2 text-xs font-semibold cl-text">{{ opt.label }}</div>
          <div class="text-[11px] cl-text-muted mt-0.5">{{ opt.desc }}</div>
        </button>
      </div>
    </div>

    <!-- 多渠道通知与个人时区设置 -->
    <div class="cl-card rounded-2xl p-6 space-y-4">
      <div class="flex items-center justify-between flex-wrap gap-2 border-b cl-border-soft pb-3">
        <div class="flex items-center space-x-2">
          <Bell class="w-4 h-4 cl-accent-text" />
          <h3 class="text-sm font-semibold cl-text">多渠道通知与个人时区设置</h3>
        </div>
        <span class="text-[11px] cl-text-muted">
          运行模式：{{ authStore.notificationsMode === 'mock' ? '模拟模式 (Mock)' : '真实推送 (Remote)' }}
        </span>
      </div>

      <p class="text-xs cl-text-muted leading-relaxed">
        {{
          authStore.notificationsMode === 'mock'
            ? '当前服务端处于模拟通知模式，测试推送将安全记录日志而不会向真实设备投递消息。'
            : '当前服务端处于远程推送模式，待办到期或测试推送将直达您选择的通知渠道；支持深链跳转定位笔记。'
        }}
      </p>

      <!-- 通知渠道选择器 -->
      <div class="space-y-2">
        <div class="flex items-center justify-between flex-wrap gap-2">
          <label class="block text-xs font-medium cl-text-secondary">选择通知渠道</label>
          <span class="text-[11px] cl-text-muted">
            {{
              channelSelection === 'inherit'
                ? `策略：跟随服务端默认 (${defaultChannelLabel})`
                : `策略：独立指定 (${effectiveChannelLabel})`
            }}
          </span>
        </div>

        <button
          type="button"
          @click="channelSelection = 'inherit'"
          class="w-full px-3.5 py-2.5 rounded-xl text-left border transition-all flex items-center justify-between gap-2"
          :class="
            channelSelection === 'inherit'
              ? 'cl-accent-soft border-brand-500 ring-2 ring-brand-500/15 shadow-sm'
              : 'cl-subtle cl-border-soft hover:border-brand-400/50'
          "
        >
          <div>
            <div class="text-xs font-semibold cl-text">
              🌐 跟随服务端默认（当前: {{ defaultChannelLabel }}）
            </div>
            <div class="text-[10px] cl-text-muted mt-0.5">
              随服务端全局配置自动决定默认推送渠道，不锁定单一渠道
            </div>
          </div>
          <span
            v-if="channelSelection === 'inherit'"
            class="shrink-0 text-[10px] font-semibold px-2 py-0.5 rounded-full bg-brand-600 text-white"
          >
            使用中
          </span>
        </button>

        <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
          <button
            v-for="ch in CHANNEL_OPTIONS"
            :key="ch.id"
            type="button"
            @click="channelSelection = ch.id"
            class="px-3 py-2.5 rounded-xl text-left border transition-all"
            :class="
              channelSelection === ch.id
                ? 'cl-accent-soft border-brand-500 ring-2 ring-brand-500/15 shadow-sm'
                : 'cl-subtle cl-border-soft hover:border-brand-400/50'
            "
          >
            <div class="text-xs font-semibold cl-text">{{ ch.icon }} {{ ch.label }}</div>
            <div class="text-[10px] cl-text-muted mt-0.5">{{ ch.sub }}</div>
          </button>
        </div>
      </div>

      <!-- 动态渠道参数输入 -->
      <div class="space-y-3">
        <div v-if="effectiveChannel === 'bark'">
          <label class="block text-xs font-medium cl-text-secondary mb-1">Bark Device Key / 推送标识</label>
          <input
            v-model="ntfyTopic"
            type="text"
            placeholder="请输入 Bark App 中的 Device Key"
            class="w-full px-3.5 py-2.5 cl-input rounded-xl text-sm outline-none font-mono"
          />
          <p class="text-[11px] cl-text-muted mt-1">支持 iOS Bark 推送，点击通知可直接唤醒应用定位对应笔记</p>
        </div>

        <div v-else-if="effectiveChannel === 'ntfy'">
          <label class="block text-xs font-medium cl-text-secondary mb-1">Ntfy 订阅频道 Topic</label>
          <input
            v-model="ntfyTopic"
            type="text"
            placeholder="例如 topic_chronolog_xxx"
            class="w-full px-3.5 py-2.5 cl-input rounded-xl text-sm outline-none font-mono"
          />
          <p class="text-[11px] cl-text-muted mt-1">请在手机或桌面端 Ntfy 客户端订阅此 Topic 名称</p>
        </div>

        <div v-else-if="effectiveChannel === 'webhook'">
          <label class="block text-xs font-medium cl-text-secondary mb-1">通用 Webhook URL</label>
          <input
            v-model="webhookUrl"
            type="url"
            placeholder="https://open.feishu.cn/open-apis/bot/v2/hook/..."
            class="w-full px-3.5 py-2.5 cl-input rounded-xl text-sm outline-none font-mono"
          />
          <p class="text-[11px] cl-text-muted mt-1">
            必须为合法的 http:// 或 https:// 地址，兼容飞书、钉钉、企业微信或自建服务
          </p>
        </div>

        <div v-else-if="effectiveChannel === 'email'">
          <label class="block text-xs font-medium cl-text-secondary mb-1">收件邮箱地址</label>
          <input
            v-model="notifyEmail"
            type="email"
            :placeholder="`留空则默认发送至登录邮箱 (${authStore.email})`"
            class="w-full px-3.5 py-2.5 cl-input rounded-xl text-sm outline-none font-mono"
          />
          <p class="text-[11px] cl-text-muted mt-1">需服务端已配置 SMTP 发信参数</p>
        </div>

        <!-- 个人时区选择 -->
        <div>
          <label class="block text-xs font-medium cl-text-secondary mb-1">个人所在时区 (影响日历归档、提醒时间与配额重置)</label>
          <select
            v-model="timezone"
            class="w-full px-3.5 py-2.5 cl-input rounded-xl text-sm outline-none"
          >
            <option v-for="tz in timezoneOptions" :key="tz.value" :value="tz.value">
              {{ tz.label }}
            </option>
          </select>
        </div>
      </div>

      <!-- 保存与测试通知反馈横幅 -->
      <div
        v-if="settingsFeedback"
        class="px-3.5 py-2.5 rounded-xl text-xs border"
        :class="
          settingsFeedback.type === 'ok'
            ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-700 dark:text-emerald-300'
            : 'bg-red-500/10 border-red-500/30 text-red-600 dark:text-red-300'
        "
      >
        {{ settingsFeedback.text }}
      </div>

      <div
        v-if="testNotifyFeedback"
        class="px-3.5 py-2.5 rounded-xl text-xs border flex items-center justify-between flex-wrap gap-2"
        :class="
          testNotifyFeedback.type === 'ok'
            ? 'bg-sky-500/10 border-sky-500/30 text-sky-700 dark:text-sky-300'
            : 'bg-red-500/10 border-red-500/30 text-red-600 dark:text-red-300'
        "
      >
        <span>{{ testNotifyFeedback.text }}</span>
      </div>

      <div class="flex items-center justify-between flex-wrap gap-2 pt-2 border-t cl-border-soft">
        <button
          type="button"
          @click="sendTestNotification"
          :disabled="testingNotify"
          class="px-4 py-2 rounded-xl text-xs font-medium cl-subtle cl-text-secondary border cl-border hover:border-brand-400 disabled:opacity-50 transition-all flex items-center space-x-1.5"
        >
          <span>🔔</span>
          <span>{{ testingNotify ? '正在发送测试...' : '发送测试通知' }}</span>
        </button>

        <button
          type="button"
          @click="saveSettings"
          :disabled="savingSettings"
          class="px-5 py-2 rounded-xl text-xs font-semibold bg-brand-600 hover:bg-brand-700 disabled:opacity-45 text-white shadow-sm transition-colors"
        >
          {{ savingSettings ? '保存中...' : '保存通知与时区设置' }}
        </button>
      </div>
    </div>

    <!-- A-E03 设备连接诊断与原生调试工具（原生端或开发测试可见） -->
    <div v-if="showNativeTools" class="cl-card rounded-2xl p-6 space-y-4">
      <div class="flex items-center justify-between flex-wrap gap-2 border-b cl-border-soft pb-3">
        <div class="flex items-center space-x-2">
          <Smartphone class="w-4 h-4 cl-accent-text" />
          <h3 class="text-sm font-semibold cl-text">📱 设备环境与服务端连接</h3>
        </div>
        <span class="px-2.5 py-0.5 rounded-full text-[11px] font-medium cl-subtle cl-text-secondary border cl-border-soft">
          {{ runtimeEnvLabel }}
        </span>
      </div>

      <div class="text-xs cl-text-muted space-y-1.5">
        <div>
          应用版本：<span class="font-mono font-medium cl-text-secondary">{{ appVersion }}</span>
        </div>
        <div class="flex items-center justify-between flex-wrap gap-2">
          <span class="break-all">
            当前接口地址：<span class="font-mono cl-text-secondary">{{ currentApiBaseUrl || '未配置' }}</span>
          </span>
          <button
            v-if="nativeApp"
            type="button"
            @click="toggleServerEditor"
            class="shrink-0 cl-accent-text hover:opacity-80 font-medium"
          >
            {{ showServerEditor ? '收起地址修改' : '修改服务端地址' }}
          </button>
        </div>
        <div v-if="nativeBridgeAvailable">
          系统通知权限：
          <span :class="nativeNotifGranted ? 'text-emerald-600 dark:text-emerald-300 font-semibold' : 'text-amber-600 dark:text-amber-300 font-semibold'">
            {{ nativeNotifGranted ? '已授权' : '未授权（点击下方诊断可主动申请）' }}
          </span>
        </div>
      </div>

      <!-- 原生端行内可展开服务端地址编辑器 -->
      <div v-if="nativeApp && showServerEditor" class="space-y-2 p-3.5 rounded-xl cl-subtle border cl-border-soft">
        <label for="settings-server-url" class="block text-xs font-medium cl-text-secondary">
          服务端接口地址
        </label>
        <input
          id="settings-server-url"
          v-model="serverUrlInput"
          type="url"
          placeholder="例如 https://chronolog.uufang.space"
          class="w-full px-3 py-2 cl-input rounded-lg text-xs outline-none font-mono"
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
        <p
          v-if="serverUrlFeedback"
          class="text-[11px]"
          :class="
            serverUrlFeedback.type === 'ok'
              ? 'text-emerald-600 dark:text-emerald-300'
              : 'text-red-600 dark:text-red-300'
          "
        >
          {{ serverUrlFeedback.text }}
        </p>
      </div>

      <!-- 服务端连通性检测 -->
      <div class="space-y-2.5">
        <button
          type="button"
          @click="checkServerHealth"
          :disabled="checkingHealth"
          class="px-4 py-2 rounded-xl text-xs font-medium cl-subtle cl-text-secondary border cl-border hover:border-brand-400 disabled:opacity-50 transition-all inline-flex items-center space-x-1.5"
        >
          <Activity class="w-3.5 h-3.5 cl-accent-text" />
          <span>{{ checkingHealth ? '正在检测连通性...' : '检测服务端连通性' }}</span>
        </button>

        <div
          v-if="healthResult"
          class="px-3.5 py-2.5 rounded-xl text-xs border bg-emerald-500/10 border-emerald-500/30 text-emerald-700 dark:text-emerald-300 space-y-1"
        >
          <div class="font-medium">
            连通正常 · 状态: {{ healthResult.status }} · 延迟: {{ healthResult.latencyMs }} ms
          </div>
          <div class="text-[11px] opacity-90 font-mono break-all">
            服务端时间: {{ healthResult.time || '-' }} · AI: {{ healthResult.aiMode || '-' }} · 通知: {{ healthResult.notificationsMode || '-' }}
          </div>
        </div>

        <div
          v-if="healthError"
          class="px-3.5 py-2.5 rounded-xl text-xs border bg-red-500/10 border-red-500/30 text-red-600 dark:text-red-300"
        >
          {{ healthError }}
        </div>
      </div>

      <!-- 开发者原生通知与深链诊断（默认折叠） -->
      <details class="rounded-xl cl-subtle border cl-border-soft p-3.5">
        <summary class="text-xs font-semibold cl-text-secondary cursor-pointer select-none">
          原生通知与深链诊断
        </summary>
        <div class="mt-3 space-y-3">
          <div>
            <label for="deeplink-target-input" class="block text-xs font-medium cl-text-secondary mb-1">
              指定深链定位笔记 ID（留空则自动匹配当前最新第一条笔记）
            </label>
            <input
              id="deeplink-target-input"
              v-model="deepLinkTargetInput"
              type="text"
              placeholder="留空自动获取第一条笔记 ID，或手动粘贴 note_id"
              class="w-full px-3.5 py-2 cl-input rounded-xl text-xs outline-none font-mono"
            />
          </div>

          <div
            v-if="nativeTestFeedback"
            class="px-3.5 py-2.5 rounded-xl text-xs border"
            :class="
              nativeTestFeedback.type === 'ok'
                ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-700 dark:text-emerald-300'
                : 'bg-amber-500/10 border-amber-500/30 text-amber-700 dark:text-amber-300'
            "
          >
            {{ nativeTestFeedback.text }}
          </div>

          <div class="flex items-center flex-wrap gap-2">
            <button
              type="button"
              @click="triggerNativeNotificationTest"
              :disabled="triggeringNativeTest"
              class="px-4 py-2 rounded-xl text-xs font-semibold bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white shadow-sm transition-colors"
            >
              {{ triggeringNativeTest ? '处理中...' : '📱 测试原生通知栏推送与深链定位' }}
            </button>

            <button
              type="button"
              @click="triggerDirectDeepLinkTest"
              class="px-3.5 py-2 rounded-xl text-xs font-medium cl-card-solid cl-text-secondary border cl-border hover:border-brand-400 transition-colors"
            >
              🔗 立即模拟深链跳转定位
            </button>

            <button
              v-if="nativeBridgeAvailable && !nativeNotifGranted"
              type="button"
              @click="requestPermissionNow"
              class="px-3.5 py-2 rounded-xl text-xs font-medium cl-card-solid cl-text-secondary border cl-border hover:border-amber-400 transition-colors"
            >
              🔔 申请通知权限
            </button>
          </div>
        </div>
      </details>
    </div>

    <!-- 管理员专属面板：系统维护 + 多账号与配额管理 + 提示词工程 -->
    <template v-if="authStore.isAdmin">
      <div class="cl-card rounded-2xl p-5 sm:p-6 space-y-3">
        <div class="flex items-center justify-between flex-wrap gap-3">
          <div class="space-y-0.5">
            <h3 class="text-sm font-semibold cl-text flex items-center space-x-2">
              <Database class="w-4 h-4 cl-accent-text" />
              <span>系统维护：索引重建</span>
            </h3>
            <p class="text-xs cl-text-muted">
              从 Markdown 源文件重新构建全站 SQLite FTS5 检索与日历索引（用于数据恢复或手工编辑文件后同步）。
            </p>
          </div>
          <button
            type="button"
            @click="handleRebuildIndex"
            :disabled="rebuildingIndex"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white shadow-sm transition-colors inline-flex items-center space-x-1.5 shrink-0"
          >
            <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': rebuildingIndex }" />
            <span>{{ rebuildingIndex ? '正在重建索引...' : '重建全量索引' }}</span>
          </button>
        </div>

        <div
          v-if="rebuildFeedback"
          class="px-3.5 py-2.5 rounded-xl text-xs border"
          :class="
            rebuildFeedback.type === 'ok'
              ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-700 dark:text-emerald-300'
              : 'bg-red-500/10 border-red-500/30 text-red-600 dark:text-red-300'
          "
        >
          {{ rebuildFeedback.text }}
        </div>
      </div>

      <AdminUsersPanel />
      <PromptTester />
    </template>

    <!-- 退出登录 -->
    <div class="pt-2 flex justify-end">
      <button
        @click="authStore.logout"
        class="px-5 py-2.5 rounded-xl border border-red-500/35 text-red-600 dark:text-red-300 hover:bg-red-500/10 text-sm font-medium transition-colors"
      >
        退出登录
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue';
import { User, Bell, Sparkles, Palette, Smartphone, Activity, Database, RefreshCw } from 'lucide-vue-next';
import { useAuthStore } from '../stores/auth';
import { useNotesStore } from '../stores/notes';
import { THEME_OPTIONS, useThemeStore } from '../stores/theme';
import api, {
  getAndroidBuildEnv,
  getApiErrorMessage,
  isNativePlatform,
  resolveApiBaseUrl,
  setNativeApiBaseUrl,
} from '../api/client';
import {
  getNativeAppVersion,
  hasNativeBridge,
  hasNativeNotificationPermission,
  requestNativeNotificationPermission,
  showNativeNotification,
} from '../utils/nativeBridge';
import PromptTester from '../components/PromptTester.vue';
import AdminUsersPanel from '../components/AdminUsersPanel.vue';

type NotifyChannelId = 'bark' | 'ntfy' | 'webhook' | 'email';
type ChannelSelection = 'inherit' | NotifyChannelId;

const CHANNEL_OPTIONS: Array<{ id: NotifyChannelId; icon: string; label: string; sub: string }> = [
  { id: 'bark', icon: '📱', label: 'Bark', sub: 'iOS 极速推送' },
  { id: 'ntfy', icon: '📡', label: 'Ntfy', sub: '多端订阅主题' },
  { id: 'webhook', icon: '🔗', label: 'Webhook', sub: '飞书/钉钉/自定义' },
  { id: 'email', icon: '✉️', label: 'Email', sub: 'SMTP 邮件提醒' },
];

const COMMON_TIMEZONES = [
  { value: 'Asia/Shanghai', label: 'Asia/Shanghai (北京时间 UTC+8)' },
  { value: 'Asia/Hong_Kong', label: 'Asia/Hong_Kong (香港时间 UTC+8)' },
  { value: 'Asia/Taipei', label: 'Asia/Taipei (台北时间 UTC+8)' },
  { value: 'Asia/Singapore', label: 'Asia/Singapore (新加坡 UTC+8)' },
  { value: 'Asia/Tokyo', label: 'Asia/Tokyo (东京时间 UTC+9)' },
  { value: 'UTC', label: 'UTC (世界协调时间 UTC+0)' },
  { value: 'Europe/London', label: 'Europe/London (伦敦)' },
  { value: 'Europe/Paris', label: 'Europe/Paris (巴黎)' },
  { value: 'America/New_York', label: 'America/New_York (纽约)' },
  { value: 'America/Los_Angeles', label: 'America/Los_Angeles (洛杉矶)' },
  { value: 'Australia/Sydney', label: 'Australia/Sydney (悉尼)' },
];

const authStore = useAuthStore();
const notesStore = useNotesStore();
const themeStore = useThemeStore();

const channelSelection = ref<ChannelSelection>(
  authStore.notifyChannelMode === 'inherit' ? 'inherit' : normalizeChannel(authStore.notifyChannel)
);
const ntfyTopic = ref('');
const webhookUrl = ref('');
const notifyEmail = ref('');
const timezone = ref('Asia/Shanghai');

const defaultChannelId = computed<NotifyChannelId>(() => {
  return normalizeChannel(authStore.defaultNotifyChannel || authStore.notifyChannel);
});

const defaultChannelLabel = computed(() => {
  return CHANNEL_OPTIONS.find((item) => item.id === defaultChannelId.value)?.label || defaultChannelId.value;
});

const effectiveChannel = computed<NotifyChannelId>(() => {
  return channelSelection.value === 'inherit' ? defaultChannelId.value : channelSelection.value;
});

const effectiveChannelLabel = computed(() => {
  return CHANNEL_OPTIONS.find((item) => item.id === effectiveChannel.value)?.label || effectiveChannel.value;
});

const savingSettings = ref(false);
const testingNotify = ref(false);
const settingsFeedback = ref<{ type: 'ok' | 'err'; text: string } | null>(null);
const testNotifyFeedback = ref<{ type: 'ok' | 'err'; text: string } | null>(null);

const nativeApp = isNativePlatform();
const nativeBridgeAvailable = ref(hasNativeBridge());
const nativeNotifGranted = ref(hasNativeNotificationPermission());
const currentApiBaseUrl = ref(resolveApiBaseUrl());
const appVersion = computed(() => getNativeAppVersion() || 'Web');
const showServerEditor = ref(false);
const serverUrlInput = ref(currentApiBaseUrl.value);
const serverUrlFeedback = ref<{ type: 'ok' | 'err'; text: string } | null>(null);
const checkingHealth = ref(false);
const healthResult = ref<{
  status: string;
  latencyMs: number;
  time: string;
  aiMode: string;
  notificationsMode: string;
} | null>(null);
const healthError = ref('');
const rebuildingIndex = ref(false);
const rebuildFeedback = ref<{ type: 'ok' | 'err'; text: string } | null>(null);
const deepLinkTargetInput = ref('');
const triggeringNativeTest = ref(false);
const nativeTestFeedback = ref<{ type: 'ok' | 'warn'; text: string } | null>(null);

const showNativeTools = computed(() => {
  return nativeApp || nativeBridgeAvailable.value || import.meta.env.DEV;
});

const runtimeEnvLabel = computed(() => {
  const env = getAndroidBuildEnv();
  if (env === 'release') return 'Android Release';
  if (env === 'debug') return 'Android Debug';
  return 'Web 开发测试';
});

const timezoneOptions = computed(() => {
  const list = [...COMMON_TIMEZONES];
  if (timezone.value && !list.some((item) => item.value === timezone.value)) {
    list.unshift({ value: timezone.value, label: `${timezone.value} (当前配置)` });
  }
  return list;
});

const quotaPercent = computed(() => {
  if (authStore.dailyAiQuota <= 0) return 0;
  return Math.min(100, Math.round((authStore.aiCallsToday / authStore.dailyAiQuota) * 100));
});

const quotaBarClass = computed(() => {
  if (quotaPercent.value >= 100) return 'bg-red-500';
  if (quotaPercent.value >= 75) return 'bg-amber-500';
  return 'bg-gradient-to-r from-emerald-500 to-teal-500';
});

function normalizeChannel(ch?: string): NotifyChannelId {
  if (ch === 'ntfy' || ch === 'webhook' || ch === 'email' || ch === 'bark') return ch;
  return 'bark';
}

onMounted(async () => {
  nativeBridgeAvailable.value = hasNativeBridge();
  nativeNotifGranted.value = hasNativeNotificationPermission();
  currentApiBaseUrl.value = resolveApiBaseUrl();

  await authStore.fetchMe();
  channelSelection.value =
    authStore.notifyChannelMode === 'inherit'
      ? 'inherit'
      : normalizeChannel(authStore.notifyChannel);
  ntfyTopic.value = authStore.ntfyTopic;
  webhookUrl.value = authStore.webhookUrl;
  notifyEmail.value = authStore.notifyEmail;
  timezone.value = authStore.timezone || 'Asia/Shanghai';
});

async function resolveTestNoteTarget(): Promise<{ noteId: string; preview: string }> {
  const manual = deepLinkTargetInput.value.trim();
  if (manual) {
    return { noteId: manual, preview: `目标笔记 ${manual}` };
  }
  if (notesStore.notes.length > 0) {
    const first = notesStore.notes[0];
    return {
      noteId: first.id,
      preview: (first.raw_content || first.polished_content || first.id).slice(0, 48),
    };
  }
  try {
    const res = await api.listNotes({ page: 1, limit: 1 });
    const first = res.data.items?.[0];
    if (first) {
      return {
        noteId: first.id,
        preview: (first.raw_content || first.polished_content || first.id).slice(0, 48),
      };
    }
  } catch {
    // ignore offline list error
  }
  return { noteId: '', preview: '暂未检测到历史笔记，请先在首页创建一条笔记或输入指定 note_id' };
}

function requestPermissionNow() {
  const granted = requestNativeNotificationPermission();
  nativeNotifGranted.value = granted || hasNativeNotificationPermission();
  nativeTestFeedback.value = nativeNotifGranted.value
    ? { type: 'ok', text: '系统通知权限已就绪，现在可以发送原生通知测试' }
    : { type: 'warn', text: '已向系统弹窗申请通知权限，请在系统提示中允许后重试' };
}

async function triggerNativeNotificationTest() {
  if (triggeringNativeTest.value) return;
  triggeringNativeTest.value = true;
  nativeTestFeedback.value = null;
  try {
    const { noteId, preview } = await resolveTestNoteTarget();
    if (!noteId) {
      nativeTestFeedback.value = { type: 'warn', text: preview };
      return;
    }

    const res = showNativeNotification(
      'ChronoLog 原生提醒测试',
      `点击直达定位笔记：${preview}`,
      noteId
    );
    nativeNotifGranted.value = hasNativeNotificationPermission();

    if (!res.supported) {
      nativeTestFeedback.value = {
        type: 'warn',
        text: `当前为非 Android 原生容器，未注入 ChronoLogNative 桥接；可点击「立即模拟深链跳转定位」验证笔记 ${noteId} 的页面定位。`,
      };
      return;
    }

    if (res.sent) {
      nativeTestFeedback.value = {
        type: 'ok',
        text: `已发送原生通知（目标笔记 ID: ${noteId}），请下拉通知栏点击测试深链跳转高亮！`,
      };
    } else {
      nativeTestFeedback.value = {
        type: 'warn',
        text: '尚未获得系统通知权限，已主动发起权限申请；请在授权弹窗允许后再次触发（或自动补发）。',
      };
    }
  } finally {
    triggeringNativeTest.value = false;
  }
}

async function triggerDirectDeepLinkTest() {
  const { noteId, preview } = await resolveTestNoteTarget();
  if (!noteId) {
    nativeTestFeedback.value = { type: 'warn', text: preview };
    return;
  }
  window.dispatchEvent(new CustomEvent('chronolog:deeplink', { detail: { noteId } }));
}

function toggleServerEditor() {
  showServerEditor.value = !showServerEditor.value;
  serverUrlInput.value = currentApiBaseUrl.value;
  serverUrlFeedback.value = null;
}

function saveServerUrl() {
  serverUrlFeedback.value = null;
  try {
    currentApiBaseUrl.value = setNativeApiBaseUrl(serverUrlInput.value);
    serverUrlInput.value = currentApiBaseUrl.value;
    healthResult.value = null;
    healthError.value = '';
    serverUrlFeedback.value = { type: 'ok', text: '已更新服务端地址' };
  } catch (err: unknown) {
    serverUrlFeedback.value = {
      type: 'err',
      text: err instanceof Error ? err.message : '服务端地址格式无效',
    };
  }
}

function resetServerUrl() {
  currentApiBaseUrl.value = setNativeApiBaseUrl('');
  serverUrlInput.value = currentApiBaseUrl.value;
  healthResult.value = null;
  healthError.value = '';
  serverUrlFeedback.value = { type: 'ok', text: '已恢复默认服务端地址' };
}

async function checkServerHealth() {
  if (checkingHealth.value) return;
  checkingHealth.value = true;
  healthResult.value = null;
  healthError.value = '';
  currentApiBaseUrl.value = resolveApiBaseUrl();
  const t0 = performance.now();
  try {
    const res = await api.checkHealth();
    const latencyMs = Math.max(1, Math.round(performance.now() - t0));
    healthResult.value = {
      status: res.data.status || 'ok',
      latencyMs,
      time: res.data.time || '',
      aiMode: res.data.ai_mode || '',
      notificationsMode: res.data.notifications_mode || '',
    };
  } catch (err: unknown) {
    healthError.value = getApiErrorMessage(err, '服务端连通性检测失败，请检查地址或网络');
  } finally {
    checkingHealth.value = false;
  }
}

async function handleRebuildIndex() {
  if (rebuildingIndex.value) return;
  rebuildingIndex.value = true;
  rebuildFeedback.value = null;
  try {
    const res = await api.rebuildIndex();
    const usersCount = res.data.users_rebuilt ?? 0;
    const notesCount = res.data.notes_rebuilt ?? 0;
    rebuildFeedback.value = {
      type: 'ok',
      text: `全量索引重建完成（状态: ${res.data.status || 'ok'}，已重建 ${usersCount} 个账号 / ${notesCount} 篇笔记）`,
    };
  } catch (err: unknown) {
    rebuildFeedback.value = {
      type: 'err',
      text: getApiErrorMessage(err, '触发全量索引重建失败，请稍后重试'),
    };
  } finally {
    rebuildingIndex.value = false;
  }
}

async function saveSettings() {
  if (savingSettings.value) return;
  settingsFeedback.value = null;

  const isInherit = channelSelection.value === 'inherit';
  const ch = effectiveChannel.value;
  const topic = ntfyTopic.value.trim();
  const webhook = webhookUrl.value.trim();
  const emailVal = notifyEmail.value.trim();

  if (!isInherit && (ch === 'bark' || ch === 'ntfy') && !topic) {
    settingsFeedback.value = { type: 'err', text: `${ch === 'bark' ? 'Bark Device Key' : 'Ntfy Topic'} 不能为空` };
    return;
  }
  if (((!isInherit && ch === 'webhook') || webhook !== '') && (!webhook || !/^https?:\/\//i.test(webhook))) {
    settingsFeedback.value = { type: 'err', text: 'Webhook URL 必须以 http:// 或 https:// 开头' };
    return;
  }

  savingSettings.value = true;
  try {
    const res = await api.updateSettings({
      notify_channel: isInherit ? 'inherit' : channelSelection.value,
      ntfy_topic: topic || undefined,
      webhook_url: webhook,
      notify_email: emailVal,
      timezone: timezone.value,
    });
    authStore.applySettings({
      ntfy_topic: res.data.ntfy_topic,
      notify_channel: res.data.notify_channel,
      notify_channel_mode: res.data.notify_channel_mode ?? (isInherit ? 'inherit' : 'custom'),
      default_notify_channel: res.data.default_notify_channel ?? authStore.defaultNotifyChannel,
      webhook_url: res.data.webhook_url,
      notify_email: res.data.notify_email,
      timezone: res.data.timezone,
    });
    channelSelection.value =
      authStore.notifyChannelMode === 'inherit'
        ? 'inherit'
        : normalizeChannel(authStore.notifyChannel);
    settingsFeedback.value = { type: 'ok', text: '通知渠道与个人时区设置已保存！' };
  } catch (err) {
    settingsFeedback.value = { type: 'err', text: getApiErrorMessage(err, '更新通知设置失败') };
  } finally {
    savingSettings.value = false;
  }
}

async function sendTestNotification() {
  if (testingNotify.value) return;
  testingNotify.value = true;
  testNotifyFeedback.value = null;

  try {
    const res = await api.testNotify({
      notify_channel: effectiveChannel.value,
      ntfy_topic: ntfyTopic.value.trim(),
      webhook_url: webhookUrl.value.trim(),
      notify_email: notifyEmail.value.trim(),
    });
    const modeLabel = res.data.mode === 'mock' ? 'Mock 模拟' : 'Remote 真实推送';
    testNotifyFeedback.value = {
      type: 'ok',
      text: `${res.data.message}（渠道: ${res.data.channel} · 模式: ${modeLabel}）`,
    };
  } catch (err) {
    testNotifyFeedback.value = {
      type: 'err',
      text: getApiErrorMessage(err, '发送测试通知失败，请检查渠道参数配置'),
    };
  } finally {
    testingNotify.value = false;
  }
}
</script>
