<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NDescriptions,
  NDescriptionsItem,
  NIcon,
  NSkeleton,
  NSpin,
  NTag,
  NText,
} from 'naive-ui'
import { RefreshOutline } from '@vicons/ionicons5'
import { STATUS_LABELS, type InstanceStatus } from '../api/client'
import { featuresApi, type PublicStatus } from '../api/features'

const props = defineProps<{ token: string }>()

const status = ref<PublicStatus | null>(null)
const loading = ref(true)
const error = ref('')
/** A poll failure after a good load: keep showing the last data. */
const staleError = ref('')
let timer: number | undefined

const statusLabel = computed(() => {
  const value = status.value?.status as InstanceStatus | undefined
  return value && value in STATUS_LABELS ? STATUS_LABELS[value] : (value ?? '—')
})

const statusType = computed(() => {
  switch (status.value?.status) {
    case 'running':
      return 'success'
    case 'updating':
    case 'starting':
    case 'stopping':
      return 'warning'
    default:
      return 'default'
  }
})

const playersText = computed(() => {
  const value = status.value
  if (!value || value.players === null) return '—'
  return value.maxPlayers === null || value.maxPlayers <= 0
    ? `${value.players}`
    : `${value.players} / ${value.maxPlayers}`
})

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    status.value = await featuresApi.publicStatus(props.token)
    error.value = ''
    staleError.value = ''
  } catch (err) {
    const text =
      err instanceof Error && err.message ? err.message : '链接无效或已被撤销'
    // Never blank a working status page because one 15s poll hiccuped.
    if (status.value) staleError.value = text
    else error.value = text
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load()
  timer = window.setInterval(() => {
    if (!document.hidden) void load(true)
  }, 15000)
})

onBeforeUnmount(() => window.clearInterval(timer))
</script>

<template>
  <div class="public-status">
    <div v-if="loading && !status && !error" class="status-card" aria-hidden="true">
      <n-skeleton height="28px" width="55%" :sharp="false" />
      <n-skeleton height="18px" style="margin-top: 22px" :sharp="false" />
      <n-skeleton height="18px" style="margin-top: 14px" :sharp="false" />
      <n-skeleton height="18px" width="70%" style="margin-top: 14px" :sharp="false" />
    </div>
    <n-spin v-else :show="loading">
      <n-alert v-if="error && !status" type="error" :bordered="false" title="无法显示服务器状态">
        <div>{{ error }}</div>
        <n-text depth="3" style="font-size: 12.5px">
          如果链接是刚复制的，请确认复制完整；链接被撤销后需要管理员重新生成。
        </n-text>
        <div style="margin-top: 10px">
          <n-button size="small" :loading="loading" @click="load()">
            <template #icon>
              <n-icon><refresh-outline /></n-icon>
            </template>
            重试
          </n-button>
        </div>
      </n-alert>
      <n-card v-else-if="status" size="large" class="status-card">
        <template #header>
          <span class="status-name">{{ status.name }}</span>
        </template>
        <template #header-extra>
          <n-tag :type="statusType" :bordered="false">{{ statusLabel }}</n-tag>
        </template>
        <n-descriptions :column="1" label-placement="left">
          <n-descriptions-item label="当前地图">
            <span class="mono">{{ status.map ?? '—' }}</span>
          </n-descriptions-item>
          <n-descriptions-item label="玩家">
            {{ playersText }}
          </n-descriptions-item>
          <n-descriptions-item label="连接端口">
            <span class="mono">{{ status.port }}</span>
          </n-descriptions-item>
        </n-descriptions>
        <n-alert
          v-if="staleError"
          type="warning"
          :bordered="false"
          style="margin-top: 14px"
        >
          刷新失败（{{ staleError }}），以下为上次数据，正在自动重试。
        </n-alert>
        <div class="status-foot">
          <n-text depth="3" class="status-updated">
            更新于 {{ new Date(status.updatedAt).toLocaleString('zh-CN') }} ·
            每 15 秒自动刷新
          </n-text>
          <n-button size="tiny" quaternary :loading="loading" @click="load()">
            <template #icon>
              <n-icon><refresh-outline /></n-icon>
            </template>
            立即刷新
          </n-button>
        </div>
      </n-card>
    </n-spin>
  </div>
</template>

<style scoped>
.public-status {
  min-height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px 16px;
  box-sizing: border-box;
}

.status-card {
  width: min(440px, calc(100vw - 32px));
  max-width: 100%;
}

.status-name {
  font-size: 20px;
  font-weight: 600;
}

.status-updated {
  font-size: 12.5px;
}

.status-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  margin-top: 16px;
}

.status-name {
  overflow-wrap: anywhere;
}
</style>
