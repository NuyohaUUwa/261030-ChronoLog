<template>
  <div class="cl-card rounded-2xl p-5 sm:p-6 space-y-4">
    <div class="flex items-center justify-between flex-wrap gap-2 border-b cl-border-soft pb-3">
      <div class="flex items-center space-x-2">
        <Users class="w-4 h-4 text-purple-600 dark:text-purple-400" />
        <h3 class="font-semibold text-sm cl-text">管理后台：多账号与 AI 配额管理</h3>
        <span class="px-2 py-0.5 rounded-full text-[11px] cl-subtle cl-text-muted">
          共 {{ users.length }} 个账号
        </span>
      </div>

      <button
        type="button"
        @click="loadUsers"
        :disabled="loading"
        class="px-2.5 py-1 rounded-lg text-xs font-medium cl-subtle cl-text-secondary border cl-border-soft hover:opacity-85 disabled:opacity-50 transition-opacity flex items-center space-x-1"
      >
        <RotateCcw class="w-3.5 h-3.5" :class="{ 'animate-spin': loading }" />
        <span>刷新列表</span>
      </button>
    </div>

    <div
      v-if="feedback"
      class="px-3.5 py-2 rounded-xl text-xs border"
      :class="
        feedback.type === 'ok'
          ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-700 dark:text-emerald-300'
          : 'bg-red-500/10 border-red-500/30 text-red-600 dark:text-red-300'
      "
    >
      {{ feedback.text }}
    </div>

    <div v-if="loading && users.length === 0" class="py-8 text-center text-xs cl-text-muted">
      正在加载账号列表...
    </div>

    <div v-else class="space-y-3">
      <div
        v-for="u in users"
        :key="u.email"
        class="rounded-2xl p-4 cl-subtle border cl-border-soft space-y-3"
      >
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2">
          <div class="space-y-1 min-w-0">
            <div class="flex items-center flex-wrap gap-1.5">
              <span class="text-xs font-semibold cl-text font-mono truncate">{{ u.email }}</span>
              <span
                v-if="u.is_admin"
                class="px-2 py-0.5 rounded-full text-[10px] font-medium bg-purple-500/15 text-purple-700 dark:text-purple-300"
              >
                管理员
              </span>
              <span
                v-if="isSelf(u.email)"
                class="px-2 py-0.5 rounded-full text-[10px] font-medium cl-accent-soft cl-accent-text"
              >
                当前登录
              </span>
              <span
                v-if="u.is_disabled"
                class="px-2 py-0.5 rounded-full text-[10px] font-medium bg-red-500/15 text-red-600 dark:text-red-300"
              >
                已停用
              </span>
            </div>
            <div class="text-[11px] cl-text-muted flex items-center flex-wrap gap-x-3 gap-y-0.5">
              <span>笔记：{{ u.notes_count }} 篇</span>
              <span>
                通知渠道：{{
                  u.notify_channel_mode === 'inherit'
                    ? `跟随默认 (${u.notify_channel || u.default_notify_channel || 'bark'})`
                    : (u.notify_channel || 'bark')
                }}
              </span>
              <span>
                今日 AI 用量：
                <strong class="cl-text">{{ u.ai_calls_today }}</strong> / {{ formatQuotaLabel(u.daily_ai_quota) }}
              </span>
            </div>
          </div>

          <!-- 账号启停控制（防呆：禁止停用当前登录管理员自身） -->
          <div class="flex items-center space-x-2 shrink-0">
            <button
              type="button"
              @click="toggleDisabled(u)"
              :disabled="isSelf(u.email) || savingEmail === u.email"
              :title="
                isSelf(u.email)
                  ? '安全保护：禁止停用当前正在使用的管理员账号'
                  : u.is_disabled
                    ? '点击恢复启用该账号'
                    : '点击停用该账号'
              "
              class="px-3 py-1.5 rounded-xl text-xs font-medium border transition-all disabled:opacity-45 disabled:cursor-not-allowed"
              :class="
                isSelf(u.email)
                  ? 'cl-card-solid cl-text-muted cl-border-soft'
                  : u.is_disabled
                    ? 'bg-emerald-600 hover:bg-emerald-700 text-white border-transparent'
                    : 'bg-red-500/10 hover:bg-red-500/20 text-red-600 dark:text-red-300 border-red-500/30'
              "
            >
              {{ isSelf(u.email) ? '禁止停用自己' : u.is_disabled ? '恢复启用' : '停用账号' }}
            </button>
          </div>
        </div>

        <!-- 在线配额调整行 -->
        <div class="pt-2 border-t cl-border-soft flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2">
          <div class="flex items-center flex-wrap gap-1.5">
            <span class="text-[11px] cl-text-muted">每日 AI 配额:</span>
            <input
              v-model.number="quotaDrafts[u.email]"
              type="number"
              min="-1"
              class="w-24 px-2.5 py-1 rounded-lg cl-input text-xs font-mono outline-none"
            />
            <button
              type="button"
              @click="quotaDrafts[u.email] = -1"
              class="px-2 py-1 rounded-lg text-[10px] cl-card-solid cl-text-secondary border cl-border-soft hover:border-brand-400"
            >
              不限 (-1)
            </button>
            <button
              type="button"
              @click="quotaDrafts[u.email] = 0"
              class="px-2 py-1 rounded-lg text-[10px] cl-card-solid cl-text-secondary border cl-border-soft hover:border-amber-400"
            >
              禁用 (0)
            </button>
            <button
              type="button"
              @click="quotaDrafts[u.email] = 50"
              class="px-2 py-1 rounded-lg text-[10px] cl-card-solid cl-text-secondary border cl-border-soft hover:border-brand-400"
            >
              默认 (50)
            </button>
          </div>

          <button
            type="button"
            @click="saveQuota(u)"
            :disabled="savingEmail === u.email"
            class="self-start sm:self-auto px-3.5 py-1.5 rounded-xl text-xs font-medium bg-purple-600 hover:bg-purple-700 disabled:opacity-45 text-white shadow-sm transition-colors"
          >
            {{ savingEmail === u.email ? '保存中...' : '保存配额' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import { Users, RotateCcw } from 'lucide-vue-next';
import api, { getApiErrorMessage, SystemUserSummary } from '../api/client';
import { useAuthStore } from '../stores/auth';

const authStore = useAuthStore();
const users = ref<SystemUserSummary[]>([]);
const quotaDrafts = reactive<Record<string, number | string>>({});
const loading = ref(false);
const savingEmail = ref('');
const feedback = ref<{ type: 'ok' | 'err'; text: string } | null>(null);

onMounted(() => {
  loadUsers();
});

function isSelf(email: string): boolean {
  return email.toLowerCase() === authStore.email.toLowerCase();
}

function formatQuotaLabel(quota: number): string {
  if (quota < 0) return '无限 (-1)';
  if (quota === 0) return '已禁用 AI (0)';
  return `${quota} 次/日`;
}

async function loadUsers() {
  loading.value = true;
  feedback.value = null;
  try {
    const res = await api.getSystemUsers();
    users.value = res.data.users || [];
    for (const u of users.value) {
      quotaDrafts[u.email] = u.daily_ai_quota;
    }
  } catch (err) {
    feedback.value = { type: 'err', text: getApiErrorMessage(err, '加载账号列表失败') };
  } finally {
    loading.value = false;
  }
}

async function saveQuota(u: SystemUserSummary) {
  const raw = quotaDrafts[u.email];
  if (raw === '' || raw === null || raw === undefined || (typeof raw === 'string' && raw.trim() === '')) {
    feedback.value = { type: 'err', text: '请输入有效的每日 AI 配额整数（-1 不限，0 禁用，>0 每日上限）' };
    return;
  }
  const nextQuota = Number(raw);
  if (!Number.isFinite(nextQuota) || !Number.isInteger(nextQuota) || nextQuota < -1) {
    feedback.value = { type: 'err', text: '配额必须为大于等于 -1 的整数（-1 不限，0 禁用，>0 每日上限）' };
    return;
  }

  savingEmail.value = u.email;
  feedback.value = null;
  try {
    const res = await api.updateUserQuota({
      email: u.email,
      daily_ai_quota: nextQuota,
    });
    u.daily_ai_quota = res.data.daily_ai_quota;
    u.ai_calls_today = res.data.ai_calls_today;
    u.is_disabled = res.data.is_disabled;
    if (isSelf(u.email)) {
      await authStore.fetchMe();
    }
    feedback.value = { type: 'ok', text: `已更新 ${u.email} 的每日 AI 配额为 ${formatQuotaLabel(u.daily_ai_quota)}` };
  } catch (err) {
    feedback.value = { type: 'err', text: getApiErrorMessage(err, '更新账号配额失败') };
  } finally {
    savingEmail.value = '';
  }
}

async function toggleDisabled(u: SystemUserSummary) {
  if (isSelf(u.email)) {
    feedback.value = { type: 'err', text: '安全限制：禁止停用当前登录的管理员账号' };
    return;
  }

  savingEmail.value = u.email;
  feedback.value = null;
  try {
    const res = await api.updateUserQuota({
      email: u.email,
      is_disabled: !u.is_disabled,
    });
    u.is_disabled = res.data.is_disabled;
    feedback.value = {
      type: 'ok',
      text: u.is_disabled ? `已停用账号 ${u.email}` : `已恢复启用账号 ${u.email}`,
    };
  } catch (err) {
    feedback.value = { type: 'err', text: getApiErrorMessage(err, '切换账号状态失败') };
  } finally {
    savingEmail.value = '';
  }
}
</script>
