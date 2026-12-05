<template>
  <section aria-label="多账号与 AI 配额管理" class="cl-card rounded-outer p-5 sm:p-6 space-y-4">
    <div class="flex items-center justify-between flex-wrap gap-2 border-b cl-border-soft pb-3">
      <div class="flex items-center gap-2 min-w-0">
        <Users class="w-4 h-4 cl-accent-text shrink-0" aria-hidden="true" />
        <h2 class="font-semibold text-sm cl-text">管理后台：多账号与 AI 配额管理</h2>
        <span class="px-2 py-0.5 rounded-pill text-[11px] cl-subtle cl-text-muted cl-tabular shrink-0">
          共 {{ users.length }} 个账号
        </span>
      </div>

      <button
        type="button"
        @click="loadUsers"
        :disabled="loading"
        class="cl-btn-secondary cl-touch-target px-3 py-1.5 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
      >
        <RotateCcw class="w-3.5 h-3.5" :class="{ 'animate-spin': loading }" aria-hidden="true" />
        <span>刷新列表</span>
      </button>
    </div>

    <!-- 搜索框 -->
    <div v-if="users.length > 0" class="relative">
      <label for="admin-user-search" class="sr-only">搜索用户账号</label>
      <Search
        class="w-3.5 h-3.5 cl-text-muted absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
        aria-hidden="true"
      />
      <input
        id="admin-user-search"
        v-model="userSearch"
        type="search"
        placeholder="按邮箱筛选用户账号..."
        class="w-full min-h-[44px] md:min-h-0 md:h-9 pl-9 pr-11 md:pr-9 cl-input rounded-control text-xs outline-none"
      />
      <button
        v-if="userSearch"
        type="button"
        @click="userSearch = ''"
        aria-label="清除用户搜索"
        class="cl-btn-ghost cl-touch-target md:w-7 md:h-7 absolute right-0.5 md:right-1 top-1/2 -translate-y-1/2 rounded-control flex items-center justify-center cl-text-muted hover:cl-text"
      >
        <X class="w-3.5 h-3.5" aria-hidden="true" />
      </button>
    </div>

    <div
      v-if="feedback"
      role="status"
      class="px-3.5 py-2.5 rounded-inner text-xs border"
      :class="feedback.type === 'ok' ? 'cl-alert-success' : 'cl-alert-danger'"
    >
      {{ feedback.text }}
    </div>

    <StatePanel
      v-if="loading && users.length === 0"
      variant="loading"
      skeleton-kind="list"
      :skeleton-count="3"
      title="正在加载账号列表..."
    />

    <StatePanel
      v-else-if="loadError && users.length === 0"
      variant="error"
      title="加载账号列表失败"
      :description="loadError"
      action-label="重试加载"
      @action="loadUsers"
    />

    <StatePanel
      v-else-if="users.length === 0"
      variant="empty"
      title="暂无用户账号"
      description="目前系统内没有可管理的用户账号"
      action-label="刷新列表"
      @action="loadUsers"
    />

    <StatePanel
      v-else-if="filteredUsers.length === 0"
      variant="empty"
      title="未找到匹配的用户账号"
      description="请尝试其他邮箱关键词或清除筛选"
      action-label="清除搜索"
      @action="userSearch = ''"
    />

    <div v-else class="space-y-3">
      <div
        v-for="(u, idx) in visibleUsers"
        :key="u.email"
        class="rounded-inner p-4 cl-subtle border cl-border-soft space-y-3"
      >
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2">
          <div class="space-y-1 min-w-0">
            <div class="flex items-center flex-wrap gap-1.5">
              <span class="text-xs font-semibold cl-text font-mono truncate">{{ u.email }}</span>
              <span
                v-if="u.is_admin"
                class="px-2 py-0.5 rounded-pill text-[10px] font-medium cl-accent-soft cl-accent-text"
              >
                管理员
              </span>
              <span
                v-if="isSelf(u.email)"
                class="px-2 py-0.5 rounded-pill text-[10px] font-medium cl-card-solid cl-text-secondary border cl-border-soft"
              >
                当前登录
              </span>
              <span
                v-if="u.is_disabled"
                class="cl-alert-danger border px-2 py-0.5 rounded-pill text-[10px] font-medium"
              >
                已停用
              </span>
            </div>
            <div class="text-[11px] cl-text-muted flex items-center flex-wrap gap-x-3 gap-y-0.5 cl-tabular">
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
          <div class="flex items-center gap-2 shrink-0">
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
              class="cl-touch-target px-3 py-1.5 rounded-control text-xs font-medium"
              :class="
                isSelf(u.email)
                  ? 'cl-btn-secondary'
                  : u.is_disabled
                    ? 'cl-btn-primary'
                    : 'cl-btn-danger'
              "
            >
              {{ isSelf(u.email) ? '禁止停用自己' : u.is_disabled ? '恢复启用' : '停用账号' }}
            </button>
          </div>
        </div>

        <!-- 在线配额调整行 -->
        <div class="pt-2.5 border-t cl-border-soft flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2.5">
          <div class="flex items-center flex-wrap gap-1.5">
            <label :for="`quota-input-${idx}`" class="text-[11px] cl-text-muted">
              每日 AI 配额:
            </label>
            <input
              :id="`quota-input-${idx}`"
              v-model.number="quotaDrafts[u.email]"
              type="number"
              min="-1"
              :aria-label="`${u.email} 的每日 AI 配额`"
              class="w-24 min-h-[44px] md:min-h-0 px-2.5 py-1.5 rounded-control cl-input text-xs font-mono cl-tabular outline-none"
            />
            <button
              type="button"
              @click="quotaDrafts[u.email] = -1"
              class="cl-btn-secondary cl-touch-target sm:min-h-0 px-2.5 py-1 rounded-control text-[11px]"
            >
              不限 (-1)
            </button>
            <button
              type="button"
              @click="quotaDrafts[u.email] = 0"
              class="cl-btn-secondary cl-touch-target sm:min-h-0 px-2.5 py-1 rounded-control text-[11px]"
            >
              禁用 (0)
            </button>
            <button
              type="button"
              @click="quotaDrafts[u.email] = 50"
              class="cl-btn-secondary cl-touch-target sm:min-h-0 px-2.5 py-1 rounded-control text-[11px]"
            >
              默认 (50)
            </button>
          </div>

          <button
            type="button"
            @click="saveQuota(u)"
            :disabled="savingEmail === u.email"
            class="cl-btn-primary cl-touch-target self-start sm:self-auto px-3.5 py-1.5 rounded-control text-xs font-medium"
          >
            {{ savingEmail === u.email ? '保存中...' : '保存配额' }}
          </button>
        </div>
      </div>

      <div v-if="visibleUsers.length < filteredUsers.length" class="pt-1 text-center">
        <button
          type="button"
          @click="showMoreUsers"
          class="cl-btn-secondary cl-touch-target px-4 py-2 rounded-control text-xs font-medium cl-tabular"
        >
          显示更多用户（{{ visibleUsers.length }} / {{ filteredUsers.length }}）
        </button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { RotateCcw, Search, Users, X } from 'lucide-vue-next';
import api, { getApiErrorMessage, SystemUserSummary } from '../api/client';
import { useAuthStore } from '../stores/auth';
import StatePanel from './ui/StatePanel.vue';

const PAGE_SIZE = 20;

const authStore = useAuthStore();
const users = ref<SystemUserSummary[]>([]);
const quotaDrafts = reactive<Record<string, number | string>>({});
const loading = ref(false);
const loadError = ref('');
const savingEmail = ref('');
const feedback = ref<{ type: 'ok' | 'err'; text: string } | null>(null);
const userSearch = ref('');
const visibleCount = ref(PAGE_SIZE);

const filteredUsers = computed(() => {
  const q = userSearch.value.trim().toLowerCase();
  if (!q) return users.value;
  return users.value.filter((u) => u.email.toLowerCase().includes(q));
});

const visibleUsers = computed(() => {
  return filteredUsers.value.slice(0, visibleCount.value);
});

watch(userSearch, () => {
  visibleCount.value = PAGE_SIZE;
});

function showMoreUsers() {
  visibleCount.value += PAGE_SIZE;
}

onMounted(() => {
  void loadUsers();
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
  loadError.value = '';
  feedback.value = null;
  try {
    const res = await api.getSystemUsers();
    users.value = res.data.users || [];
    for (const u of users.value) {
      quotaDrafts[u.email] = u.daily_ai_quota;
    }
  } catch (err) {
    const msg = getApiErrorMessage(err, '加载账号列表失败，请稍后重试');
    loadError.value = msg;
    if (users.value.length > 0) {
      feedback.value = { type: 'err', text: msg };
    }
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
