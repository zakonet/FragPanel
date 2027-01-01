<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NIcon,
  NSpace,
  NSpin,
  NTag,
  NText,
  useMessage,
} from 'naive-ui'
import { CloudDownloadOutline, RefreshOutline } from '@vicons/ionicons5'
import {
  JOB_STATE_LABELS,
  api,
  isJobBusy,
  type SteamCmdStatus,
} from '../api/client'

const emit = defineEmits<{ status: [status: SteamCmdStatus | null] }>()

const message = useMessage()

const status = ref<SteamCmdStatus | null>(null)
const loading = ref(true)
const loadError = ref('')
const starting = ref(false)
let timer: number | undefined

const busy = computed(() => (status.value ? isJobBusy(status.value.state) : false))

const tagType = computed(() => {
  if (!status.value) return 'default'
  if (busy.value) return 'warning'
  if (status.value.state === 'error') return 'error'
  if (!status.value.installed) return 'default'
  return status.value.missing32BitLibs ? 'warning' : 'success'
})

const tagText = computed(() => {
  if (!status.value) return '未知'
  if (busy.value) return JOB_STATE_LABELS[status.value.state]
  if (!status.value.installed) return '未安装'
  return status.value.missing32BitLibs ? '已安装 · 缺 32 位库' : '已安装'
})

function apply(next: SteamCmdStatus) {
  const wasBusy = status.value ? isJobBusy(status.value.state) : false
  status.value = next
  emit('status', next)
  if (wasBusy && next.state === 'done') {
    message.success('SteamCMD 安装完成')
  } else if (wasBusy && next.state === 'error') {
    message.error(next.message || 'SteamCMD 安装失败')
  }
  schedule()
}

function schedule() {
  window.clearInterval(timer)
  if (busy.value) {
    timer = window.setInterval(() => void poll(), 1500)
  }
}

async function poll() {
  try {
    apply(await api.steamcmd())
  } catch {
    // Keep polling through transient failures while a job is running.
  }
}

async function load() {
  loading.value = true
  try {
    loadError.value = ''
    apply(await api.steamcmd())
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '读取 SteamCMD 状态失败'
    emit('status', null)
  } finally {
    loading.value = false
  }
}

async function onInstall() {
  starting.value = true
  try {
    apply(await api.installSteamCmd())
    message.info('开始下载 SteamCMD，进度会在这里更新')
  } catch (err) {
    message.error(err instanceof Error ? err.message : '启动 SteamCMD 安装失败')
  } finally {
    starting.value = false
  }
}

onMounted(load)
onBeforeUnmount(() => window.clearInterval(timer))
</script>

<template>
  <n-card size="small">
    <template #header>
      <n-space align="center" :size="10">
        <span>SteamCMD</span>
        <n-tag :type="tagType" size="small" round :bordered="false">
          {{ tagText }}
        </n-tag>
      </n-space>
    </template>
    <template #header-extra>
      <n-button size="small" quaternary :loading="loading" @click="load">
        <template #icon>
          <n-icon><refresh-outline /></n-icon>
        </template>
        刷新
      </n-button>
    </template>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
        <n-button size="small" quaternary type="primary" :loading="loading" @click="load">
          重试
        </n-button>
      </n-alert>
      <template v-else-if="status">
        <n-alert
          v-if="status.missing32BitLibs"
          type="warning"
          :bordered="false"
          style="margin-bottom: 12px"
        >
          缺少 32 位运行库，SteamCMD 现在跑不起来（会报 cannot execute / exit
          127）。请在服务器上执行：
          <div class="mono hint">{{ status.hint }}</div>
          装完点右上角「刷新」即可。
        </n-alert>
        <n-alert
          v-if="status.state === 'error' && status.message"
          type="error"
          :bordered="false"
          style="margin-bottom: 12px"
        >
          安装失败：{{ status.message }}
        </n-alert>

        <div v-if="status.installed" class="row">
          <n-text depth="3">路径</n-text>
          <span class="mono path" :title="status.path">{{ status.path }}</span>
        </div>
        <n-text v-else depth="2" style="display: block; margin-bottom: 12px">
          还没有可用的 SteamCMD。安装后即可一键下载和更新 CS2 服务端文件，
          实例未单独指定 SteamCMD 路径时会自动使用这一份。
        </n-text>

        <div v-if="busy" class="fp-progress" style="margin-top: 12px" />
        <n-space align="center" :size="12" style="margin-top: 12px">
          <n-button
            :type="status.installed ? 'default' : 'primary'"
            :loading="starting || busy"
            :disabled="busy"
            @click="onInstall"
          >
            <template #icon>
              <n-icon><cloud-download-outline /></n-icon>
            </template>
            {{
              busy
                ? `正在${JOB_STATE_LABELS[status.state].replace('中', '')}…`
                : status.installed
                  ? '重新安装'
                  : '一键安装 SteamCMD'
            }}
          </n-button>
          <n-text v-if="busy" depth="3" style="font-size: 13px">
            {{ JOB_STATE_LABELS[status.state] }}，请稍候，不要关闭面板服务。
          </n-text>
          <n-text
            v-else-if="status.state === 'done' && status.message"
            depth="3"
            style="font-size: 13px"
          >
            {{ status.message }}
          </n-text>
        </n-space>
      </template>
    </n-spin>
  </n-card>
</template>

<style scoped>
.row {
  display: flex;
  gap: 12px;
  font-size: 13px;
}

.row > :first-child {
  flex: 0 0 36px;
}

.hint {
  margin-top: 6px;
  font-size: 12px;
  word-break: break-all;
}

.path {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
