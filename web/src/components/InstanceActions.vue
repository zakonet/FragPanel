<script setup lang="ts">
import { ref } from 'vue'
import { NButton, NIcon, NSpace, useDialog, useMessage } from 'naive-ui'
import {
  DownloadOutline,
  PlayOutline,
  RefreshOutline,
  StopOutline,
} from '@vicons/ionicons5'
import { api, type Instance } from '../api/client'

const props = defineProps<{ instance: Instance }>()
const emit = defineEmits<{ updated: [instance: Instance] }>()

const message = useMessage()
const dialog = useDialog()
const busy = ref<string | null>(null)

type Action = 'start' | 'stop' | 'restart' | 'update'

const RUNNERS: Record<Action, (id: string) => Promise<Instance>> = {
  start: api.startInstance,
  stop: api.stopInstance,
  restart: api.restartInstance,
  update: api.updateGame,
}

const DONE_MESSAGES: Record<Action, string> = {
  start: '正在启动',
  stop: '正在停止',
  restart: '正在重启',
  update: '开始更新，进度见实例日志',
}

async function run(action: Action) {
  busy.value = action
  try {
    const updated = await RUNNERS[action](props.instance.id)
    emit('updated', updated)
    message.success(`「${props.instance.name}」${DONE_MESSAGES[action]}`)
  } catch (err) {
    message.error(err instanceof Error ? err.message : '操作失败')
  } finally {
    busy.value = null
  }
}

function confirm(action: Action, title: string, content: string) {
  dialog.warning({
    title,
    content,
    positiveText: '确定',
    negativeText: '取消',
    onPositiveClick: () => run(action),
  })
}

function onStop() {
  confirm(
    'stop',
    '停止服务器',
    `确定要停止「${props.instance.name}」吗？在线玩家会被断开。`,
  )
}

function onRestart() {
  confirm(
    'restart',
    '重启服务器',
    `确定要重启「${props.instance.name}」吗？在线玩家会被断开，比赛进度将丢失。`,
  )
}

function onUpdate() {
  confirm(
    'update',
    '更新游戏文件',
    `将通过 SteamCMD 更新「${props.instance.name}」的游戏文件（app 730，含完整性校验），耗时取决于网络与磁盘。更新期间实例不可启动。`,
  )
}
</script>

<template>
  <n-space :size="8" :wrap="false">
    <n-button
      size="small"
      type="primary"
      :disabled="instance.status !== 'stopped' || busy !== null"
      :title="instance.status !== 'stopped' ? '实例不在停止状态，不能启动' : undefined"
      :loading="busy === 'start'"
      @click="run('start')"
    >
      <template #icon>
        <n-icon><play-outline /></n-icon>
      </template>
      启动
    </n-button>
    <n-button
      size="small"
      :disabled="
        (instance.status !== 'running' && instance.status !== 'starting') ||
        busy !== null
      "
      :loading="busy === 'stop'"
      @click="onStop"
    >
      <template #icon>
        <n-icon><stop-outline /></n-icon>
      </template>
      停止
    </n-button>
    <n-button
      size="small"
      :disabled="instance.status !== 'running' || busy !== null"
      :title="instance.status !== 'running' ? '实例未运行，不能重启' : undefined"
      :loading="busy === 'restart'"
      @click="onRestart"
    >
      <template #icon>
        <n-icon><refresh-outline /></n-icon>
      </template>
      重启
    </n-button>
    <n-button
      size="small"
      :disabled="instance.status !== 'stopped' || busy !== null"
      :title="instance.status !== 'stopped' ? '更新前请先停止实例' : undefined"
      :loading="busy === 'update'"
      @click="onUpdate"
    >
      <template #icon>
        <n-icon><download-outline /></n-icon>
      </template>
      更新
    </n-button>
  </n-space>
</template>
