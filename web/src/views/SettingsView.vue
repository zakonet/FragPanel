<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NDescriptions,
  NDescriptionsItem,
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  NSelect,
  NSpace,
  NSpin,
  useMessage,
} from 'naive-ui'
import {
  ApiError,
  api,
  roleAtLeast,
  type PanelSettings,
  type SystemInfo,
} from '../api/client'
import SteamCmdCard from '../components/SteamCmdCard.vue'
import AuditSection from '../components/AuditSection.vue'
import NodesSection from '../components/NodesSection.vue'
import WebhookSection from '../components/WebhookSection.vue'

const message = useMessage()
const isAdmin = computed(() => roleAtLeast('admin'))

const loading = ref(true)
const loadError = ref('')
const settings = ref<PanelSettings | null>(null)
const system = ref<SystemInfo | null>(null)

const panelForm = reactive({
  panelName: '',
  sessionTtlHours: 168 as number | null,
  metricsRetentionDays: 3,
})
const retentionOptions = [
  { label: '1 天', value: 1 },
  { label: '3 天（默认）', value: 3 },
  { label: '7 天', value: 7 },
  { label: '30 天', value: 30 },
]
const savingPanel = ref(false)
const panelTried = ref(false)
const panelNameInvalid = computed(
  () => panelTried.value && !panelForm.panelName.trim(),
)
const sessionTtlInvalid = computed(
  () =>
    panelTried.value &&
    (!panelForm.sessionTtlHours ||
      panelForm.sessionTtlHours < 1 ||
      panelForm.sessionTtlHours > 8760),
)

const passwordForm = reactive({ current: '', next: '', confirm: '' })
const savingPassword = ref(false)
const passwordError = ref('')
const passwordTried = ref(false)
const currentInvalid = computed(() => passwordTried.value && !passwordForm.current)
const nextInvalid = computed(
  () => passwordTried.value && passwordForm.next.length < 6,
)
const confirmInvalid = computed(
  () =>
    passwordTried.value &&
    passwordForm.next.length >= 6 &&
    passwordForm.next !== passwordForm.confirm,
)

const uptimeText = computed(() => {
  const seconds = system.value?.uptimeSeconds
  if (seconds === undefined) return '—'
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  if (days > 0) return `${days} 天 ${hours} 小时`
  if (hours > 0) return `${hours} 小时 ${minutes} 分钟`
  return `${minutes} 分钟`
})

async function load() {
  loading.value = true
  try {
    loadError.value = ''
    // Panel settings are admin-only; other roles only get the
    // change-own-password card below.
    const [loadedSettings, loadedSystem] = await Promise.all([
      isAdmin.value ? api.settings() : Promise.resolve(null),
      api.system(),
    ])
    settings.value = loadedSettings
    system.value = loadedSystem
    if (loadedSettings) {
      panelForm.panelName = loadedSettings.panelName
      panelForm.sessionTtlHours = loadedSettings.sessionTtlHours
      panelForm.metricsRetentionDays = loadedSettings.metricsRetentionDays ?? 3
    }
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载设置失败'
  } finally {
    loading.value = false
  }
}

async function onSavePanel() {
  panelTried.value = true
  if (
    panelNameInvalid.value ||
    sessionTtlInvalid.value ||
    !panelForm.sessionTtlHours
  )
    return
  savingPanel.value = true
  try {
    settings.value = await api.updateSettings({
      panelName: panelForm.panelName.trim(),
      sessionTtlHours: panelForm.sessionTtlHours,
      metricsRetentionDays: panelForm.metricsRetentionDays,
    })
    message.success('面板设置已保存')
  } catch (err) {
    message.error(err instanceof Error ? err.message : '保存设置失败')
  } finally {
    savingPanel.value = false
  }
}

async function onChangePassword() {
  passwordError.value = ''
  passwordTried.value = true
  if (currentInvalid.value || nextInvalid.value || confirmInvalid.value) return
  savingPassword.value = true
  try {
    await api.changePassword(passwordForm.current, passwordForm.next)
    passwordForm.current = ''
    passwordForm.next = ''
    passwordForm.confirm = ''
    passwordTried.value = false
    message.success('密码已修改，其他登录会话已失效')
  } catch (err) {
    passwordError.value =
      err instanceof ApiError && err.status === 401
        ? '当前密码不正确'
        : err instanceof Error
          ? err.message
          : '修改密码失败'
  } finally {
    savingPassword.value = false
  }
}

onMounted(load)
</script>

<template>
  <div>
    <div class="page-head fp-enter">
      <h2 class="page-title">{{ isAdmin ? '管理后台设置' : '设置' }}</h2>
    </div>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
        <n-button size="small" quaternary type="primary" @click="load">重试</n-button>
      </n-alert>

      <div v-else class="settings-stack fp-stagger">
        <n-card v-if="isAdmin" size="small">
          <template #header>面板设置</template>
          <n-form
            :model="panelForm"
            label-placement="left"
            label-width="120"
            require-mark-placement="right-hanging"
            @submit.prevent="onSavePanel"
          >
            <n-form-item
              label="面板名称"
              path="panelName"
              :validation-status="panelNameInvalid ? 'error' : undefined"
              :feedback="panelNameInvalid ? '请输入面板名称' : undefined"
            >
              <n-input
                v-model:value="panelForm.panelName"
                placeholder="显示在顶栏的名称"
                style="width: 320px; max-width: 100%"
                @keyup.enter="onSavePanel"
              />
            </n-form-item>
            <n-form-item
              label="会话有效期"
              path="sessionTtlHours"
              :validation-status="sessionTtlInvalid ? 'error' : undefined"
              :feedback="sessionTtlInvalid ? '需在 1–8760 小时之间' : undefined"
            >
              <n-space align="center" :size="8">
                <n-input-number
                  v-model:value="panelForm.sessionTtlHours"
                  :min="1"
                  :max="8760"
                  style="width: 160px"
                />
                <span>小时</span>
              </n-space>
            </n-form-item>
            <n-form-item label="监控保留" path="metricsRetentionDays">
              <n-space align="center" :size="8">
                <n-select
                  v-model:value="panelForm.metricsRetentionDays"
                  :options="retentionOptions"
                  style="width: 160px"
                />
                <span>实例监控历史采样保留时长</span>
              </n-space>
            </n-form-item>
          </n-form>
          <n-space justify="end">
            <n-button type="primary" :loading="savingPanel" @click="onSavePanel">
              保存设置
            </n-button>
          </n-space>
          <template #footer>
            会话有效期对之后的新登录生效，已登录的会话不受影响。
          </template>
        </n-card>

        <n-card size="small">
          <template #header>修改我的密码</template>
          <n-alert
            v-if="passwordError"
            type="error"
            :bordered="false"
            style="margin-bottom: 16px"
          >
            {{ passwordError }}
          </n-alert>
          <n-form
            :model="passwordForm"
            label-placement="left"
            label-width="120"
            require-mark-placement="right-hanging"
            @submit.prevent="onChangePassword"
          >
            <n-form-item
              label="当前密码"
              path="current"
              :validation-status="currentInvalid ? 'error' : undefined"
              :feedback="currentInvalid ? '请输入当前密码' : undefined"
            >
              <n-input
                v-model:value="passwordForm.current"
                type="password"
                show-password-on="click"
                autocomplete="current-password"
                style="width: 320px; max-width: 100%"
              />
            </n-form-item>
            <n-form-item
              label="新密码"
              path="next"
              :validation-status="nextInvalid ? 'error' : undefined"
              :feedback="nextInvalid ? '新密码至少 6 位' : undefined"
            >
              <n-input
                v-model:value="passwordForm.next"
                type="password"
                show-password-on="click"
                autocomplete="new-password"
                placeholder="至少 6 位"
                style="width: 320px; max-width: 100%"
              />
            </n-form-item>
            <n-form-item
              label="确认新密码"
              path="confirm"
              :validation-status="confirmInvalid ? 'error' : undefined"
              :feedback="confirmInvalid ? '两次输入的新密码不一致' : undefined"
            >
              <n-input
                v-model:value="passwordForm.confirm"
                type="password"
                show-password-on="click"
                autocomplete="new-password"
                style="width: 320px; max-width: 100%"
                @keyup.enter="onChangePassword"
              />
            </n-form-item>
          </n-form>
          <n-space justify="end">
            <n-button
              type="primary"
              :loading="savingPassword"
              @click="onChangePassword"
            >
              修改密码
            </n-button>
          </n-space>
        </n-card>

        <nodes-section v-if="isAdmin" />

        <webhook-section v-if="isAdmin" />

        <audit-section v-if="isAdmin" />

        <steam-cmd-card v-if="isAdmin" />

        <n-card v-if="isAdmin" size="small">
          <template #header>系统信息</template>
          <n-descriptions :column="3" label-placement="left" responsive="screen">
            <n-descriptions-item label="面板版本">
              <span class="mono">{{ settings?.version ?? system?.version ?? '—' }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="数据目录">
              <span class="mono">{{ settings?.dataDir ?? '—' }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="运行时长">{{ uptimeText }}</n-descriptions-item>
            <n-descriptions-item label="实例总数">
              {{ system?.instances ?? '—' }}
            </n-descriptions-item>
            <n-descriptions-item label="运行中">
              {{ system?.running ?? '—' }}
            </n-descriptions-item>
          </n-descriptions>
        </n-card>
      </div>
    </n-spin>
  </div>
</template>

<style scoped>
.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.page-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
}

.settings-stack {
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-width: 860px;
}
</style>
