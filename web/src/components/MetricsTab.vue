<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NDescriptions,
  NDescriptionsItem,
  NEmpty,
  NGrid,
  NGridItem,
  NSelect,
  NIcon,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
  NText,
} from 'naive-ui'
import { RefreshOutline } from '@vicons/ionicons5'
import type { InstanceStatus } from '../api/client'
import {
  features2Api,
  type MetricSample,
  type MetricsRange,
  type SystemMetrics,
} from '../api/features2'

const props = defineProps<{ instanceId: string; status: InstanceStatus }>()

const samples = ref<MetricSample[]>([])
const running = ref(false)
const system = ref<SystemMetrics | null>(null)
const loading = ref(true)
const loadError = ref('')
const autoRefresh = ref(true)
const range = ref<MetricsRange>('live')
const retentionDays = ref<number | undefined>(undefined)
const rangeOptions = [
  { label: '实时', value: 'live' },
  { label: '近 1 小时', value: '1h' },
  { label: '近 6 小时', value: '6h' },
  { label: '近 24 小时', value: '24h' },
  { label: '近 3 天', value: '3d' },
  { label: '近 7 天', value: '7d' },
  { label: '近 30 天', value: '30d' },
]
let timer: number | undefined

const CHART_W = 600
const CHART_H = 120
const PAD = 8

interface Chart {
  key: string
  title: string
  color: string
  points: string
  area: string
  latest: string
  peak: string
  empty: boolean
}

function buildChart(
  key: string,
  title: string,
  color: string,
  values: (number | null)[],
  format: (value: number) => string,
): Chart {
  const nums = values.filter(
    (v): v is number => v !== null && v !== undefined && !Number.isNaN(v),
  )
  if (nums.length === 0) {
    return { key, title, color, points: '', area: '', latest: '—', peak: '—', empty: true }
  }
  const max = Math.max(...nums)
  const min = Math.min(...nums, 0)
  const span = max - min || 1
  const stepX = nums.length > 1 ? (CHART_W - PAD * 2) / (nums.length - 1) : 0
  const coords = nums.map((value, index) => {
    const x = nums.length > 1 ? PAD + index * stepX : CHART_W / 2
    const y = CHART_H - PAD - ((value - min) / span) * (CHART_H - PAD * 2)
    return [x, y] as const
  })
  const points = coords.map(([x, y]) => `${x.toFixed(1)},${y.toFixed(1)}`).join(' ')
  const area =
    coords.length > 1
      ? `${PAD},${CHART_H - PAD} ${points} ${CHART_W - PAD},${CHART_H - PAD}`
      : ''
  return {
    key,
    title,
    color,
    points,
    area,
    latest: format(nums[nums.length - 1]),
    peak: format(max),
    empty: false,
  }
}

const charts = computed<Chart[]>(() => [
  buildChart(
    'cpu',
    'CPU 占用',
    '#18a058',
    samples.value.map((s) => s.cpuPercent),
    (v) => `${v.toFixed(1)}%`,
  ),
  buildChart(
    'memory',
    '内存占用',
    '#2080f0',
    samples.value.map((s) =>
      s.memoryBytes === null || s.memoryBytes === undefined
        ? null
        : s.memoryBytes / 1024 / 1024,
    ),
    (v) => (v >= 1024 ? `${(v / 1024).toFixed(2)} GB` : `${v.toFixed(0)} MB`),
  ),
  buildChart(
    'tick',
    'Tickrate',
    '#f0a020',
    samples.value.map((s) => s.tickRate),
    (v) => v.toFixed(1),
  ),
])

const timeRangeText = computed(() => {
  if (samples.value.length === 0) return ''
  const fmt = (at: string | number) => {
    const date = new Date(at)
    if (Number.isNaN(date.getTime())) return String(at)
    return range.value === 'live' || range.value === '1h'
      ? date.toLocaleTimeString('zh-CN', { hour12: false })
      : date.toLocaleString('zh-CN', {
          month: 'numeric',
          day: 'numeric',
          hour: '2-digit',
          minute: '2-digit',
          hour12: false,
        })
  }
  return `${fmt(samples.value[0].at)} – ${fmt(samples.value[samples.value.length - 1].at)} · 共 ${samples.value.length} 个采样点`
})

function formatBytes(bytes: number | null | undefined): string {
  if (bytes === null || bytes === undefined || Number.isNaN(bytes)) return '—'
  const mb = bytes / 1024 / 1024
  return mb >= 1024 ? `${(mb / 1024).toFixed(2)} GB` : `${mb.toFixed(0)} MB`
}

const systemItems = computed(() => {
  const sys = system.value
  if (!sys) return []
  const items: { label: string; value: string }[] = []
  if (sys.cpuPercent !== null && sys.cpuPercent !== undefined) {
    items.push({ label: '主机 CPU', value: `${Number(sys.cpuPercent).toFixed(1)}%` })
  }
  const used = sys.memoryUsedBytes ?? sys.memoryBytes
  if (used !== null && used !== undefined) {
    items.push({
      label: '主机内存',
      value:
        sys.memoryTotalBytes !== null && sys.memoryTotalBytes !== undefined
          ? `${formatBytes(used)} / ${formatBytes(sys.memoryTotalBytes)}`
          : formatBytes(used),
    })
  }
  if (sys.uptimeSeconds !== null && sys.uptimeSeconds !== undefined) {
    const hours = Math.floor(Number(sys.uptimeSeconds) / 3600)
    const minutes = Math.floor((Number(sys.uptimeSeconds) % 3600) / 60)
    items.push({ label: '主机运行时长', value: `${hours} 小时 ${minutes} 分钟` })
  }
  return items
})

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    const [metrics, sys] = await Promise.all([
      features2Api.instanceMetrics(props.instanceId, range.value),
      features2Api.systemMetrics().catch(() => null),
    ])
    samples.value = metrics.samples
    running.value = metrics.running
    retentionDays.value = metrics.retentionDays
    system.value = sys
    loadError.value = ''
  } catch (err) {
    if (!silent) {
      loadError.value = err instanceof Error ? err.message : '加载监控数据失败'
    }
    // Silent polling stays quiet; manual refresh surfaces the error.
  } finally {
    loading.value = false
  }
}

watch(() => props.instanceId, () => void load())
watch(range, () => void load())

onMounted(() => {
  void load()
  timer = window.setInterval(() => {
    if (autoRefresh.value && !document.hidden) void load(true)
  }, 5000)
})
onBeforeUnmount(() => window.clearInterval(timer))
</script>

<template>
  <div>
    <n-space align="center" justify="space-between" :wrap="true" style="margin-bottom: 14px">
      <n-space align="center" :size="10">
        <n-tag :type="running ? 'success' : 'default'" size="small" :bordered="false">
          {{ running ? '采样中' : '实例未运行' }}
        </n-tag>
        <n-text v-if="timeRangeText" depth="3" style="font-size: 12.5px">
          {{ timeRangeText }}
        </n-text>
        <n-text v-if="retentionDays" depth="3" style="font-size: 12.5px">
          历史保留 {{ retentionDays }} 天（设置中可改）
        </n-text>
      </n-space>
      <n-space align="center" :size="10">
        <n-select
          v-model:value="range"
          :options="rangeOptions"
          size="small"
          style="width: 110px"
        />
        <n-space align="center" :size="6">
          <n-switch v-model:value="autoRefresh" size="small" />
          <n-text depth="3" style="font-size: 12.5px">自动刷新（5 秒）</n-text>
        </n-space>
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
      <template v-else>
        <n-empty
          v-if="samples.length === 0"
          :description="
            status === 'running'
              ? '暂时还没有采样数据，稍等几秒再刷新。'
              : '实例未运行，启动后这里会显示 CPU、内存与 Tickrate 曲线。'
          "
          style="padding: 32px 0"
        />
        <n-grid v-else :x-gap="14" :y-gap="14" cols="1 l:3" responsive="screen">
          <n-grid-item v-for="chart in charts" :key="chart.key">
            <div class="chart-box">
              <n-space justify="space-between" align="center">
                <n-text strong style="font-size: 13px">{{ chart.title }}</n-text>
                <n-text depth="3" style="font-size: 12.5px">
                  当前 {{ chart.latest }} · 峰值 {{ chart.peak }}
                </n-text>
              </n-space>
              <n-empty
                v-if="chart.empty"
                description="无数据"
                size="small"
                style="padding: 18px 0"
              />
              <svg
                v-else
                class="chart-svg"
                :viewBox="`0 0 ${CHART_W} ${CHART_H}`"
                preserveAspectRatio="none"
                role="img"
                :aria-label="`${chart.title}折线图，当前 ${chart.latest}`"
              >
                <polygon
                  v-if="chart.area"
                  :points="chart.area"
                  :fill="chart.color"
                  opacity="0.14"
                />
                <polyline
                  :points="chart.points"
                  fill="none"
                  :stroke="chart.color"
                  stroke-width="2"
                  stroke-linejoin="round"
                  stroke-linecap="round"
                  vector-effect="non-scaling-stroke"
                />
              </svg>
            </div>
          </n-grid-item>
        </n-grid>

        <div v-if="systemItems.length" style="margin-top: 24px">
          <n-text strong style="display: block; margin-bottom: 10px">主机资源</n-text>
          <n-descriptions :column="3" label-placement="left" responsive="screen">
            <n-descriptions-item
              v-for="item in systemItems"
              :key="item.label"
              :label="item.label"
            >
              {{ item.value }}
            </n-descriptions-item>
          </n-descriptions>
        </div>
      </template>
    </n-spin>
  </div>
</template>

<style scoped>
.chart-box {
  border: 1px solid rgba(128, 128, 128, 0.18);
  border-radius: 8px;
  padding: 12px 14px;
}

.chart-svg {
  display: block;
  width: 100%;
  height: 110px;
  margin-top: 8px;
}
</style>
