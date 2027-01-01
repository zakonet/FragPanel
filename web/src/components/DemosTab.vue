<script setup lang="ts">
import { computed, h, onMounted, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NDataTable,
  NEmpty,
  NIcon,
  NSpace,
  NSpin,
  NSwitch,
  NText,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { DownloadOutline, PlayOutline, RefreshOutline, StopCircleOutline, TrashOutline } from '@vicons/ionicons5'
import { roleAtLeast, type InstanceStatus } from '../api/client'
import { useUndoable } from '../utils/undo'
import { features2Api, type DemoFile } from '../api/features2'

const props = defineProps<{ instanceId: string; status: InstanceStatus }>()

const message = useMessage()
const undoable = useUndoable()

const demos = ref<DemoFile[]>([])
const autoRecord = ref(false)
const loading = ref(true)
const loadError = ref('')
const busy = ref('')
const canEdit = computed(() => roleAtLeast('operator'))

function formatSize(bytes: number): string {
  if (!bytes || Number.isNaN(bytes)) return '—'
  const units = ['B', 'KB', 'MB', 'GB']
  let value = bytes
  let unit = 0
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024
    unit += 1
  }
  return `${value.toFixed(unit === 0 ? 0 : 1)} ${units[unit]}`
}

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    const result = await features2Api.demos(props.instanceId)
    demos.value = result.demos
    autoRecord.value = result.autoRecord
    loadError.value = ''
  } catch (err) {
    if (!silent) {
      loadError.value = err instanceof Error ? err.message : '加载 Demo 列表失败'
    }
  } finally {
    loading.value = false
  }
}

async function act(key: string, fn: () => Promise<unknown>, okText: string) {
  busy.value = key
  try {
    await fn()
    message.success(okText)
    await load(true)
  } catch (err) {
    message.error(err instanceof Error ? err.message : '操作失败')
    await load(true)
  } finally {
    busy.value = ''
  }
}

async function onToggleAuto(value: boolean) {
  const previous = autoRecord.value
  autoRecord.value = value
  busy.value = 'auto'
  try {
    await features2Api.setDemoAutoRecord(props.instanceId, value)
    message.success(value ? '已开启自动录制' : '已关闭自动录制')
  } catch (err) {
    autoRecord.value = previous
    message.error(err instanceof Error ? err.message : '设置自动录制失败')
  } finally {
    busy.value = ''
  }
}

function onDelete(demo: DemoFile) {
  // The file is only deleted when the undo window expires.
  const index = demos.value.findIndex((entry) => entry.name === demo.name)
  demos.value = demos.value.filter((entry) => entry.name !== demo.name)
  undoable.schedule({
    label: `已删除 Demo「${demo.name}」`,
    execute: () => features2Api.deleteDemo(props.instanceId, demo.name).then(() => undefined),
    restore: () => {
      const next = [...demos.value]
      next.splice(Math.min(index, next.length), 0, demo)
      demos.value = next
    },
    onDone: () => load(true),
    failureText: '删除 Demo 失败，已恢复',
  })
}

const columns = computed<DataTableColumns<DemoFile>>(() => [
  {
    title: '文件名',
    key: 'name',
    minWidth: 220,
    render: (row) => h('span', { class: 'mono' }, row.name),
  },
  {
    title: '大小',
    key: 'size',
    width: 110,
    render: (row) => formatSize(row.size),
  },
  {
    title: '修改时间',
    key: 'modifiedAt',
    width: 180,
    render: (row) =>
      row.modifiedAt
        ? new Date(row.modifiedAt).toLocaleString('zh-CN')
        : '—',
  },
  {
    title: '操作',
    key: 'actions',
    width: 180,
    render: (row) =>
      h(NSpace, { size: 4 }, () => [
        h(
          NButton,
          {
            size: 'small',
            quaternary: true,
            type: 'primary',
            loading: busy.value === `download-${row.name}`,
            onClick: () =>
              act(
                `download-${row.name}`,
                () => features2Api.downloadDemo(props.instanceId, row.name),
                'Demo 开始下载',
              ),
          },
          {
            icon: () => h(NIcon, null, () => h(DownloadOutline)),
            default: () => '下载',
          },
        ),
        canEdit.value
          ? h(
              NButton,
              {
                size: 'small',
                quaternary: true,
                type: 'error',
                loading: busy.value === `delete-${row.name}`,
                onClick: () => onDelete(row),
              },
              {
                icon: () => h(NIcon, null, () => h(TrashOutline)),
                default: () => '删除',
              },
            )
          : null,
      ]),
  },
])

watch(() => props.instanceId, () => void load())
onMounted(load)
</script>

<template>
  <div>
    <n-space align="center" justify="space-between" :wrap="true" style="margin-bottom: 14px">
      <n-space align="center" :size="14" :wrap="true">
        <n-space align="center" :size="6">
          <n-switch
            :value="autoRecord"
            :disabled="!canEdit || busy === 'auto'"
            size="small"
            @update:value="onToggleAuto"
          />
          <n-text style="font-size: 13px">自动录制 Demo</n-text>
        </n-space>
        <n-text depth="3" style="font-size: 12.5px">
          {{ status === 'running' ? '实例运行中，可手动开始 / 停止录制。' : '实例未运行，录制需在运行中进行。' }}
          <template v-if="!canEdit">只读角色不能录制或删除。</template>
        </n-text>
      </n-space>
      <n-space align="center" :size="8">
        <n-button
          v-if="canEdit"
          size="small"
          type="primary"
          :disabled="status !== 'running'"
          :loading="busy === 'start'"
          @click="act('start', () => features2Api.startDemo(instanceId), '已开始录制 Demo')"
        >
          <template #icon>
            <n-icon><play-outline /></n-icon>
          </template>
          开始录制
        </n-button>
        <n-button
          v-if="canEdit"
          size="small"
          :disabled="status !== 'running'"
          :loading="busy === 'stop'"
          @click="act('stop', () => features2Api.stopDemo(instanceId), '已停止录制 Demo')"
        >
          <template #icon>
            <n-icon><stop-circle-outline /></n-icon>
          </template>
          停止录制
        </n-button>
        <n-button size="small" :loading="loading" @click="load()">
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          刷新
        </n-button>
      </n-space>
    </n-space>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
        <n-button size="small" quaternary type="primary" :loading="loading" @click="load()">
          重试
        </n-button>
      </n-alert>
      <n-empty
        v-else-if="demos.length === 0"
        description="还没有录制的 Demo。开启自动录制，或在比赛时手动开始录制。"
        style="padding: 32px 0"
      />
      <n-data-table
        v-else
        :columns="columns"
        :data="demos"
        :bordered="false"
        :single-line="false"
        size="small"
        :row-key="(row: DemoFile) => row.name"
        :scroll-x="680"
      />
    </n-spin>
  </div>
</template>
