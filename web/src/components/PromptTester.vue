<template>
  <section aria-label="大模型与提示词工程" class="cl-card rounded-outer p-5 sm:p-6 space-y-4">
    <div class="flex items-center justify-between flex-wrap gap-2 border-b cl-border-soft pb-3">
      <div class="flex items-center gap-2 min-w-0">
        <Sliders class="w-4 h-4 cl-accent-text shrink-0" aria-hidden="true" />
        <h2 class="font-semibold text-sm cl-text">管理后台：大模型与提示词工程</h2>
      </div>

      <div
        role="tablist"
        aria-label="大模型与提示词管理选项卡"
        class="inline-flex items-center flex-wrap gap-1 rounded-inner cl-subtle p-1 border cl-border-soft"
      >
        <button
          v-for="(tab, idx) in TABS"
          :key="tab.id"
          :id="`prompt-tab-${tab.id}`"
          :ref="(el) => setTabRef(el, idx)"
          type="button"
          role="tab"
          :aria-selected="activeTab === tab.id"
          :aria-controls="`prompt-panel-${tab.id}`"
          :tabindex="activeTab === tab.id ? 0 : -1"
          @click="activeTab = tab.id"
          @keydown="onTabKeydown($event, idx)"
          class="cl-touch-target sm:min-h-[32px] px-2.5 py-1.5 rounded-control text-xs font-medium transition-colors"
          :class="
            activeTab === tab.id
              ? 'cl-card-solid cl-accent-text shadow-sm'
              : 'cl-text-muted hover:cl-text'
          "
        >
          {{ tab.label }}
        </button>
      </div>
    </div>

    <div
      v-if="panelNotice"
      role="status"
      class="px-3.5 py-2.5 rounded-inner text-xs border"
      :class="panelNotice.type === 'ok' ? 'cl-alert-success' : 'cl-alert-danger'"
    >
      {{ panelNotice.text }}
    </div>

    <!-- Tab 1: AI 模型与 API 密钥配置 -->
    <div
      v-if="activeTab === 'config'"
      id="prompt-panel-config"
      role="tabpanel"
      aria-labelledby="prompt-tab-config"
      class="space-y-4"
    >
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <span id="ai-mode-label" class="block text-xs font-medium cl-text-secondary mb-1">
            运行模式 (Mode)
          </span>
          <div
            role="radiogroup"
            aria-labelledby="ai-mode-label"
            class="flex items-center flex-wrap gap-4 mt-2"
          >
            <label
              for="ai-mode-remote"
              class="flex items-center gap-1.5 text-xs cl-text-secondary cursor-pointer min-h-[36px]"
            >
              <input
                id="ai-mode-remote"
                type="radio"
                value="remote"
                v-model="aiForm.mode"
                class="accent-[color:var(--cl-accent)]"
              />
              <span>Remote (真实远程模型)</span>
            </label>
            <label
              for="ai-mode-mock"
              class="flex items-center gap-1.5 text-xs cl-text-secondary cursor-pointer min-h-[36px]"
            >
              <input
                id="ai-mode-mock"
                type="radio"
                value="mock"
                v-model="aiForm.mode"
                class="accent-[color:var(--cl-accent)]"
              />
              <span>Mock (本地模拟模式)</span>
            </label>
          </div>
        </div>

        <div>
          <label for="ai-model-input" class="block text-xs font-medium cl-text-secondary mb-1">
            模型标识 (Model)
          </label>
          <input
            id="ai-model-input"
            v-model="aiForm.model"
            type="text"
            placeholder="例如 deepseek-flash"
            class="w-full px-3 py-2 cl-input rounded-control text-xs font-mono outline-none"
          />
        </div>

        <div class="md:col-span-2">
          <label for="ai-base-url-input" class="block text-xs font-medium cl-text-secondary mb-1">
            API 端点 (Base URL)
          </label>
          <input
            id="ai-base-url-input"
            v-model="aiForm.base_url"
            type="text"
            placeholder="例如 https://api.deepseek.com"
            class="w-full px-3 py-2 cl-input rounded-control text-xs font-mono outline-none"
          />
          <p class="text-[11px] cl-text-muted mt-1">兼容 OpenAI 规范端点，系统将自动拼接 /chat/completions</p>
        </div>

        <div class="md:col-span-2">
          <label for="ai-api-key-input" class="block text-xs font-medium cl-text-secondary mb-1">
            API 密钥 (API Key)
          </label>
          <input
            id="ai-api-key-input"
            v-model="aiForm.api_key"
            type="password"
            :placeholder="aiForm.has_api_key ? `已配置 (${aiForm.api_key_masked})，留空保持现有密钥` : '请输入 API Key，如 sk-...'"
            class="w-full px-3 py-2 cl-input rounded-control text-xs font-mono outline-none"
          />
        </div>

        <div>
          <label for="ai-timeout-input" class="block text-xs font-medium cl-text-secondary mb-1">
            超时时长 (秒)
          </label>
          <input
            id="ai-timeout-input"
            v-model.number="aiForm.timeout_seconds"
            type="number"
            min="5"
            max="300"
            class="w-full px-3 py-2 cl-input rounded-control text-xs font-mono cl-tabular outline-none"
          />
        </div>
      </div>

      <!-- 连通性测试反馈 -->
      <div
        v-if="testConnResult"
        role="status"
        class="p-3 rounded-inner text-xs flex items-center justify-between border cl-tabular"
        :class="testConnResult.status === 'ok' ? 'cl-alert-success' : 'cl-alert-danger'"
      >
        <span class="break-words">
          {{
            testConnResult.status === 'ok'
              ? `连通成功 (耗时 ${testConnResult.latency_ms}ms): ${testConnResult.reply}`
              : `连通失败: ${testConnResult.reply}`
          }}
        </span>
      </div>

      <div class="flex items-center justify-between flex-wrap gap-2 pt-2 border-t cl-border-soft">
        <button
          type="button"
          @click="testConnection"
          :disabled="testingConn"
          class="cl-btn-secondary cl-touch-target px-3.5 py-2 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
        >
          <Activity class="w-3.5 h-3.5 cl-accent-text" aria-hidden="true" />
          <span>{{ testingConn ? '正在测试连通性...' : '测试接口连通性' }}</span>
        </button>

        <button
          type="button"
          @click="saveAIConfig"
          :disabled="savingConfig"
          class="cl-btn-primary cl-touch-target px-4 py-2 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
        >
          <Save class="w-3.5 h-3.5" aria-hidden="true" />
          <span>{{ savingConfig ? '正在保存...' : '保存并热生效' }}</span>
        </button>
      </div>
    </div>

    <!-- Tab 2: YAML 显式配置编辑器 -->
    <div
      v-else-if="activeTab === 'editor'"
      id="prompt-panel-editor"
      role="tabpanel"
      aria-labelledby="prompt-tab-editor"
      class="space-y-3"
    >
      <div>
        <label for="prompt-yaml-editor" class="block text-xs font-medium cl-text-secondary mb-1">
          YAML 提示词配置
        </label>
        <textarea
          id="prompt-yaml-editor"
          v-model="promptYaml"
          rows="14"
          class="w-full font-mono text-xs p-3 rounded-inner cl-input outline-none leading-relaxed"
          placeholder="正在加载提示词配置..."
        ></textarea>
      </div>
      <div class="flex items-center justify-between flex-wrap gap-2">
        <span class="text-xs cl-text-muted">修改后将热生效，无需重启后端服务</span>
        <button
          type="button"
          @click="savePrompt"
          :disabled="saving"
          class="cl-btn-primary cl-touch-target px-4 py-2 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
        >
          <Save class="w-3.5 h-3.5" aria-hidden="true" />
          <span>{{ saving ? '保存中...' : '保存并生效' }}</span>
        </button>
      </div>
    </div>

    <!-- Tab 3: 在线测试调优面板 -->
    <div
      v-else
      id="prompt-panel-tester"
      role="tabpanel"
      aria-labelledby="prompt-tab-tester"
      class="space-y-3"
    >
      <div>
        <label for="prompt-test-input" class="block text-xs font-medium cl-text-secondary mb-1">
          测试随笔输入
        </label>
        <textarea
          id="prompt-test-input"
          v-model="testInput"
          rows="3"
          class="w-full text-xs p-3 rounded-inner cl-input outline-none"
          placeholder="例如：今天把李总的项目方案写完了，明天下午三点得把终稿发给法务"
        ></textarea>
      </div>

      <div class="flex justify-end">
        <button
          type="button"
          @click="runTest"
          :disabled="testing || !testInput.trim()"
          class="cl-btn-primary cl-touch-target px-4 py-2 rounded-control text-xs font-medium inline-flex items-center gap-1.5"
        >
          <Play class="w-3.5 h-3.5" aria-hidden="true" />
          <span>{{ testing ? '调用中...' : '运行大模型推理' }}</span>
        </button>
      </div>

      <div v-if="testResult" class="space-y-2 pt-2 border-t cl-border-soft">
        <div class="text-xs font-semibold cl-text">推理返回结果 (结构化 JSON)：</div>
        <pre class="cl-subtle cl-text border cl-border p-3 rounded-inner text-xs font-mono overflow-x-auto leading-relaxed">{{ JSON.stringify(testResult, null, 2) }}</pre>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ComponentPublicInstance, onMounted, ref } from 'vue';
import { Activity, Play, Save, Sliders } from 'lucide-vue-next';
import api, { getApiErrorMessage } from '../api/client';
import { useAuthStore } from '../stores/auth';

type TabId = 'config' | 'editor' | 'tester';

const TABS: Array<{ id: TabId; label: string }> = [
  { id: 'config', label: 'AI 模型与 API' },
  { id: 'editor', label: 'YAML 提示词' },
  { id: 'tester', label: '效果实测' },
];

const authStore = useAuthStore();
const activeTab = ref<TabId>('config');
const tabRefs = ref<Array<HTMLButtonElement | null>>([]);

function setTabRef(el: Element | ComponentPublicInstance | null, idx: number) {
  tabRefs.value[idx] = el instanceof HTMLButtonElement ? el : null;
}

function onTabKeydown(event: KeyboardEvent, idx: number) {
  let nextIdx = -1;
  if (event.key === 'ArrowRight') {
    nextIdx = (idx + 1) % TABS.length;
  } else if (event.key === 'ArrowLeft') {
    nextIdx = (idx - 1 + TABS.length) % TABS.length;
  } else if (event.key === 'Home') {
    nextIdx = 0;
  } else if (event.key === 'End') {
    nextIdx = TABS.length - 1;
  }
  if (nextIdx !== -1) {
    event.preventDefault();
    activeTab.value = TABS[nextIdx].id;
    tabRefs.value[nextIdx]?.focus();
  }
}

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
