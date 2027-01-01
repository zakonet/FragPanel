<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NIcon,
  NInput,
  NSpace,
  NSpin,
  NTag,
  NText,
  useDialog,
  useMessage,
} from 'naive-ui'
import { CopyOutline, LinkOutline, TrashOutline } from '@vicons/ionicons5'
import { roleAtLeast } from '../api/client'
import { copyToClipboard } from '../utils/clipboard'
import { featuresApi } from '../api/features'

const props = defineProps<{ instanceId: string }>()

const message = useMessage()
const dialog = useDialog()

const loading = ref(true)
const enabled = ref(false)
const createdAt = ref('')
const shareUrl = ref('')
const busy = ref(false)
const loadError = ref('')
const canEdit = computed(() => roleAtLeast('operator'))

async function load() {
  loading.value = true
  try {
    const info = await featuresApi.shareInfo(props.instanceId)
    enabled.value = info.enabled
    createdAt.value = info.createdAt ?? ''
    loadError.value = ''
  } catch (err) {
    // A failed load is not "sharing is off" — saying so could make an
    // admin regenerate (and invalidate) a link that was fine.
    loadError.value = err instanceof Error ? err.message : '加载分享状态失败'
  } finally {
    loading.value = false
  }
}

function onCreate() {
  if (!enabled.value) {
    void create()
    return
  }
  dialog.warning({
    title: '重新生成分享链接',
    content: '生成新链接后，旧链接立即失效，之前分享出去的地址将无法再打开。',
    positiveText: '重新生成',
    negativeText: '取消',
    onPositiveClick: () => create(),
  })
}

async function create() {
  busy.value = true
  try {
    const created = await featuresApi.createShare(props.instanceId)
    enabled.value = true
    createdAt.value = created.createdAt
    shareUrl.value = `${window.location.origin}${created.path}`
    message.success('分享链接已生成，旧链接（如有）已失效')
  } catch (err) {
    message.error(err instanceof Error ? err.message : '生成失败')
  } finally {
    busy.value = false
  }
}

async function copyUrl() {
  // copyToClipboard falls back on plain-HTTP LAN panels, where the
  // Clipboard API is unavailable.
  if (await copyToClipboard(shareUrl.value)) message.success('链接已复制')
  else message.warning('复制失败，请手动选中链接复制')
}

function onRevoke() {
  dialog.warning({
    title: '撤销分享链接',
    content: '撤销后，任何人都无法再通过分享链接查看服务器状态。',
    positiveText: '撤销',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        await featuresApi.deleteShare(props.instanceId)
        enabled.value = false
        shareUrl.value = ''
        createdAt.value = ''
        message.success('已撤销')
      } catch (err) {
        message.error(err instanceof Error ? err.message : '撤销失败')
      }
    },
  })
}

watch(() => props.instanceId, () => {
  shareUrl.value = ''
  void load()
})
onMounted(load)
</script>

<template>
  <div>
    <n-text depth="3" style="font-size: 13px; display: block; margin-bottom: 12px">
      生成一个公开链接，任何人打开都能看到服务器名称、状态、地图和玩家数，
      无需登录；不会暴露目录、RCON 密码等敏感信息。
    </n-text>
    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
        <n-button size="small" quaternary type="primary" :loading="loading" @click="load">
          重试
        </n-button>
      </n-alert>
      <n-space v-else align="center" :size="10" :wrap="true">
        <n-tag :type="enabled ? 'success' : 'default'" size="small" :bordered="false">
          {{ enabled ? '分享已开启' : '分享未开启' }}
        </n-tag>
        <n-text v-if="enabled && createdAt" depth="3" style="font-size: 12.5px">
          生成于 {{ new Date(createdAt).toLocaleString('zh-CN') }}
        </n-text>
        <n-button v-if="canEdit" size="small" type="primary" :loading="busy" @click="onCreate">
          <template #icon>
            <n-icon><link-outline /></n-icon>
          </template>
          {{ enabled ? '重新生成链接' : '生成分享链接' }}
        </n-button>
        <n-button
          v-if="canEdit && enabled"
          size="small"
          quaternary
          type="error"
          @click="onRevoke"
        >
          <template #icon>
            <n-icon><trash-outline /></n-icon>
          </template>
          撤销
        </n-button>
      </n-space>
      <n-space v-if="shareUrl && !loadError" align="center" :size="8" style="margin-top: 12px" :wrap="true">
        <n-input
          :value="shareUrl"
          readonly
          style="width: 420px; max-width: 100%"
          @focus="(event: FocusEvent) => (event.target as HTMLInputElement).select()"
        />
        <n-button size="small" @click="copyUrl">
          <template #icon>
            <n-icon><copy-outline /></n-icon>
          </template>
          复制
        </n-button>
      </n-space>
      <n-text
        v-else-if="enabled && !loadError"
        depth="3"
        style="font-size: 12.5px; display: block; margin-top: 10px"
      >
        链接只在生成时显示一次；忘了链接就重新生成，旧链接会随之失效。
      </n-text>
    </n-spin>
  </div>
</template>
