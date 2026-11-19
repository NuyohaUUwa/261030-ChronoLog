<template>
  <div class="cl-card rounded-2xl p-5 sm:p-6 space-y-4">
    <div class="flex items-center justify-between flex-wrap gap-2 border-b cl-border-soft pb-3">
      <div class="flex items-center space-x-2">
        <Sliders class="w-4 h-4 text-purple-600 dark:text-purple-400" />
        <h3 class="font-semibold text-sm cl-text">管理后台：大模型与提示词工程</h3>
      </div>
      <div class="flex items-center space-x-1">
        <button
          @click="activeTab = 'config'"
          class="px-2.5 py-1 rounded-lg text-xs font-medium transition-colors"
          :class="activeTab === 'config' ? 'bg-purple-500/15 text-purple-700 dark:text-purple-300' : 'cl-text-muted hover:cl-subtle'"
        >
          AI 模型与 API
        </button>
        <button
          @click="activeTab = 'editor'"
          class="px-2.5 py-1 rounded-lg text-xs font-medium transition-colors"
          :class="activeTab === 'editor' ? 'bg-purple-500/15 text-purple-700 dark:text-purple-300' : 'cl-text-muted hover:cl-subtle'"
        >
          YAML 提示词
        </button>
        <button
          @click="activeTab = 'tester'"
          class="px-2.5 py-1 rounded-lg text-xs font-medium transition-colors"
          :class="activeTab === 'tester' ? 'bg-purple-500/15 text-purple-700 dark:text-purple-300' : 'cl-text-muted hover:cl-subtle'"
        >
          效果实测
        </button>
      </div>
    </div>

    <div
      v-if="panelNotice"
      class="px-3.5 py-2 rounded-xl text-xs border"
      :class="
        panelNotice.type === 'ok'
          ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-700 dark:text-emerald-300'
          : 'bg-red-500/10 border-red-500/30 text-red-600 dark:text-red-300'
      "
    >
      {{ panelNotice.text }}
    </div>

    <!-- Tab 1: AI 模型与 API 密钥配置 -->
    <div v-if="activeTab === 'config'" class="space-y-4">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label class="block text-xs font-medium cl-text-secondary mb-1">运行模式 (Mode)</label>
          <div class="flex items-center space-x-3 mt-1.5">
            <label class="flex items-center space-x-1.5 text-xs cl-text-secondary cursor-pointer">
              <input type="radio" value="remote" v-model="aiForm.mode" class="text-purple-600 focus:ring-purple-500" />
              <span>Remote (真实远程模型)</span>
            </label>
            <label class="flex items-center space-x-1.5 text-xs cl-text-secondary cursor-pointer">
              <input type="radio" value="mock" v-model="aiForm.mode" class="text-purple-600 focus:ring-purple-500" />
              <span>Mock (本地模拟模式)</span>
            </label>
          </div>
        </div>

        <div>
          <label class="block text-xs font-medium cl-text-secondary mb-1">模型标识 (Model)</label>
          <input
            v-model="aiForm.model"
            type="text"
            placeholder="例如 deepseek-flash"
            class="w-full px-3 py-2 cl-input rounded-xl text-xs font-mono outline-none"
          />
        </div>

        <div class="md:col-span-2">
          <label class="block text-xs font-medium cl-text-secondary mb-1">API 端点 (Base URL)</label>
          <input
            v-model="aiForm.base_url"
            type="text"
            placeholder="例如 https://api.deepseek.com"
            class="w-full px-3 py-2 cl-input rounded-xl text-xs font-mono outline-none"
          />
          <p class="text-[11px] cl-text-muted mt-1">兼容 OpenAI 规范端点，系统将自动拼接 /chat/completions</p>
        </div>

        <div class="md:col-span-2">
          <label class="block text-xs font-medium cl-text-secondary mb-1">API 密钥 (API Key)</label>
          <input
            v-model="aiForm.api_key"
            type="password"
            :placeholder="aiForm.has_api_key ? `已配置 (${aiForm.api_key_masked})，留空保持现有密钥` : '请输入 API Key，如 sk-...'"
            class="w-full px-3 py-2 cl-input rounded-xl text-xs font-mono outline-none"
          />
        </div>

        <div>
          <label class="block text-xs font-medium cl-text-secondary mb-1">超时时长 (秒)</label>
          <input
            v-model.number="aiForm.timeout_seconds"
            type="number"
            min="5"
            max="300"
            class="w-full px-3 py-2 cl-input rounded-xl text-xs font-mono outline-none"
          />
        </div>
      </div>

      <!-- 连通性测试反馈 -->
      <div
        v-if="testConnResult"
        class="p-3 rounded-xl text-xs flex items-center justify-between border"
        :class="
          testConnResult.status === 'ok'
            ? 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 border-emerald-500/30'
            : 'bg-red-500/10 text-red-600 dark:text-red-300 border-red-500/30'
        "
      >
        <span>
          {{
            testConnResult.status === 'ok'
              ? `连通成功 (耗时 ${testConnResult.latency_ms}ms): ${testConnResult.reply}`
              : `连通失败: ${testConnResult.reply}`
          }}
        </span>
      </div>

      <div class="flex items-center justify-between pt-2 border-t cl-border-soft">
        <button
          @click="testConnection"
          :disabled="testingConn"
          class="px-3.5 py-1.5 rounded-xl text-xs font-medium cl-subtle cl-text-secondary border cl-border-soft hover:opacity-85 flex items-center space-x-1.5 transition-opacity"
        >
          <Activity class="w-3.5 h-3.5 cl-text-muted" />
          <span>{{ testingConn ? '正在测试连通性...' : '测试接口连通性' }}</span>
        </button>

        <button
          @click="saveAIConfig"
          :disabled="savingConfig"
          class="px-4 py-1.5 rounded-xl text-xs font-medium bg-purple-600 hover:bg-purple-700 disabled:opacity-40 text-white flex items-center space-x-1.5 transition-colors shadow-sm"
        >
          <Save class="w-3.5 h-3.5" />
          <span>{{ savingConfig ? '正在保存...' : '保存并热生效' }}</span>
        </button>
      </div>
    </div>

    <!-- Tab 2: YAML 显式配置编辑器 -->
    <div v-else-if="activeTab === 'editor'" class="space-y-3">
      <textarea
        v-model="promptYaml"
        rows="14"
        class="w-full font-mono text-xs p-3 rounded-xl bg-slate-900 text-slate-100 border border-slate-700 outline-none focus:ring-2 focus:ring-purple-500/50 leading-relaxed"
        placeholder="正在加载提示词配置..."
      ></textarea>
      <div class="flex items-center justify-between">
        <span class="text-xs cl-text-muted">修改后将热生效，无需重启后端服务</span>
        <button
          @click="savePrompt"
          :disabled="saving"
          class="px-4 py-1.5 rounded-xl text-xs font-medium bg-purple-600 hover:bg-purple-700 disabled:opacity-40 text-white flex items-center space-x-1.5 transition-colors shadow-sm"
        >
          <Save class="w-3.5 h-3.5" />
          <span>{{ saving ? '保存中...' : '保存并生效' }}</span>
        </button>
      </div>
    </div>

    <!-- Tab 3: 在线测试调优面板 -->
    <div v-else class="space-y-3">
      <div>
        <label class="block text-xs font-medium cl-text-secondary mb-1">测试随笔输入</label>
        <textarea
          v-model="testInput"
          rows="3"
          class="w-full text-xs p-3 rounded-xl cl-input outline-none"
          placeholder="例如：今天把李总的项目方案写完了，明天下午三点得把终稿发给法务"
        ></textarea>
      </div>

      <div class="flex justify-end">
        <button
          @click="runTest"
          :disabled="testing || !testInput.trim()"
          class="px-4 py-1.5 rounded-xl text-xs font-medium bg-purple-600 hover:bg-purple-700 disabled:opacity-40 text-white flex items-center space-x-1.5 transition-colors shadow-sm"
        >
          <Play class="w-3.5 h-3.5" />
          <span>{{ testing ? '调用中...' : '运行大模型推理' }}</span>
        </button>
      </div>

      <div v-if="testResult" class="space-y-2 pt-2 border-t cl-border-soft">
        <div class="text-xs font-semibold cl-text">推理返回结果 (结构化 JSON)：</div>
        <pre class="bg-slate-900 text-emerald-400 p-3 rounded-xl text-xs font-mono overflow-x-auto">{{ JSON.stringify(testResult, null, 2) }}</pre>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { Sliders, Save, Play, Activity } from 'lucide-vue-next';
import api, { getApiErrorMessage } from '../api/client';
import { useAuthStore } from '../stores/auth';

const authStore = useAuthStore();
const activeTab = ref<'config' | 'editor' | 'tester'>('config');

const aiForm = ref({
  mode: 'remote',
  base_url: 'https://api.deepseek.com',
  model: 'deepseek-flash',
  api_key: '',
  timeout_seconds: 60,
  has_api_key: false,
  api_key_masked: '',
});
const savingConfig = ref(false);
const testingConn = ref(false);
const testConnResult = ref<{ status: string; latency_ms: number; reply: string } | null>(null);
const panelNotice = ref<{ type: 'ok' | 'err'; text: string } | null>(null);

const promptYaml = ref('');
const saving = ref(false);
const testInput = ref('今天把李总的项目方案写完了，改了三遍PPT，明天下午三点得发法务审核');
const testing = ref(false);
const testResult = ref<unknown>(null);

onMounted(async () => {
  try {
    const [promptRes, aiRes] = await Promise.all([
      api.getPrompts(),
      api.getAIConfig().catch(() => null),
    ]);
    promptYaml.value = promptRes.data.yaml;
    if (aiRes?.data) {
      aiForm.value.mode = aiRes.data.mode;
      aiForm.value.base_url = aiRes.data.base_url;
      aiForm.value.model = aiRes.data.model;
      aiForm.value.timeout_seconds = aiRes.data.timeout_seconds || 60;
      aiForm.value.has_api_key = aiRes.data.has_api_key;
      aiForm.value.api_key_masked = aiRes.data.api_key_masked;
    }
  } catch (err) {
    console.error('加载管理后台配置失败:', err);
  }
});

async function saveAIConfig() {
  savingConfig.value = true;
  testConnResult.value = null;
  panelNotice.value = null;
  try {
    const res = await api.updateAIConfig({
      mode: aiForm.value.mode,
      base_url: aiForm.value.base_url,
      api_key: aiForm.value.api_key.trim() || undefined,
      model: aiForm.value.model,
      timeout_seconds: aiForm.value.timeout_seconds,
    });
    aiForm.value.has_api_key = res.data.has_api_key;
    aiForm.value.api_key_masked = res.data.api_key_masked;
    aiForm.value.api_key = '';
    authStore.aiMode = res.data.mode;
    localStorage.setItem('ai_mode', res.data.mode);
    panelNotice.value = { type: 'ok', text: 'AI 服务配置保存成功并已热生效！' };
  } catch (err: unknown) {
    panelNotice.value = { type: 'err', text: getApiErrorMessage(err, '保存配置失败') };
  } finally {
    savingConfig.value = false;
  }
}

async function testConnection() {
  testingConn.value = true;
  testConnResult.value = null;
  try {
    const res = await api.testAIConfig({
      mode: aiForm.value.mode,
      base_url: aiForm.value.base_url,
      api_key: aiForm.value.api_key.trim() || undefined,
      model: aiForm.value.model,
    });
    testConnResult.value = res.data;
  } catch (err: unknown) {
    testConnResult.value = {
      status: 'error',
      latency_ms: 0,
      reply: getApiErrorMessage(err, '测试连通性失败'),
    };
  } finally {
    testingConn.value = false;
  }
}

async function savePrompt() {
  if (!promptYaml.value.trim() || saving.value) return;
  saving.value = true;
  panelNotice.value = null;
  try {
    await api.updatePrompts(promptYaml.value);
    panelNotice.value = { type: 'ok', text: '提示词配置保存成功并已热生效！' };
  } catch (err: unknown) {
    panelNotice.value = { type: 'err', text: getApiErrorMessage(err, '保存失败') };
  } finally {
    saving.value = false;
  }
}

async function runTest() {
  if (!testInput.value.trim() || testing.value) return;
  testing.value = true;
  testResult.value = null;
  panelNotice.value = null;
  try {
    const res = await api.testPrompt(testInput.value);
    testResult.value = res.data;
  } catch (err: unknown) {
    panelNotice.value = { type: 'err', text: getApiErrorMessage(err, '测试失败') };
  } finally {
    testing.value = false;
  }
}
</script>
