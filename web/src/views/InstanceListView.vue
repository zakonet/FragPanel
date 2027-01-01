<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  NAlert,
  NButton,
  NCard,
  NEmpty,
  NGi,
  NGrid,
  NIcon,
  NInput,
  NSkeleton,
  NSpace,
  NSpin,
  NTag,
  NText,
  useMessage,
} from 'naive-ui'
import {
  AddOutline,
  CopyOutline,
  FlashOutline,
  RefreshOutline,
  SearchOutline,
} from '@vicons/ionicons5'
import { api, type Instance } from '../api/client'
import StatusTag from '../components/StatusTag.vue'
import VacTag from '../components/VacTag.vue'
import InstanceActions from '../components/InstanceActions.vue'
import { copyToClipboard } from '../utils/clipboard'
import {
  connectAddress,
  connectCommand,
  formatUptime,
  isActive,
  isStale,
  mapText,
  modeText,
  phaseText,
  playersText,
  roundText,
  scoreText,
  tickText,
  staleText,
} from '../utils/instance'
// Creation wizards load on demand, not with the list.
const InstanceFormModal = defineAsyncComponent(
  () => import('../components/InstanceFormModal.vue'),
)
const QuickCreateModal = defineAsyncComponent(
  () => import('../components/QuickCreateModal.vue'),
)

const router = useRouter()
const message = useMessage()

const instances = ref<Instance[]>([])
const loading = ref(true)
const loadError = ref('')
const loadedOnce = ref(false)
const showCreate = ref(false)
const showQuickCreate = ref(false)
const query = ref('')
/** Ticks once a minute so uptime labels stay current between polls. */
const now = ref(Date.now())

const filtered = computed(() => {
  const needle = query.value.trim().toLowerCase()
  if (!needle) return instances.value
  return instances.value.filter((inst) =>
    [inst.name, inst.hostname ?? '', inst.dir, inst.map ?? '', String(inst.port)]
      .join(' ')
      .toLowerCase()
      .includes(needle),
  )
})

const summary = computed(() => {
  const list = instances.value
  const running = list.filter((i) => i.status === 'running').length
  const starting = list.filter((i) => i.status === 'starting').length
  const players = list.reduce((sum, i) => sum + (i.players ?? 0), 0)
  const humans = list.reduce((sum, i) => sum + (i.humans ?? 0), 0)
  const bots = list.reduce((sum, i) => sum + (i.bots ?? 0), 0)
  const splitKnown = list.some((i) => i.humans !== null && i.bots !== null)
  return { total: list.length, running, starting, players, humans, bots, splitKnown }
})

let timer: number | undefined
let clockTimer: number | undefined

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    instances.value = await api.listInstances()
    loadError.value = ''
    loadedOnce.value = true
  } catch (err) {
    // A failed first load is an error state, not an empty panel: keep it
    // distinct from "no instances yet" so we never show the create guide
    // for what is actually an outage. Silent poll failures keep the last
    // data; the shell banner covers repeated failures.
    if (!loadedOnce.value) {
      loadError.value = err instanceof Error ? err.message : '加载实例列表失败'
    } else if (!silent) {
      message.error(err instanceof Error ? err.message : '加载实例列表失败')
    }
  } finally {
    loading.value = false
  }
}

function onUpdated(updated: Instance) {
  const index = instances.value.findIndex((i) => i.id === updated.id)
  if (index >= 0) instances.value[index] = updated
}

function onCreated(created: Instance) {
  instances.value.push(created)
  loadedOnce.value = true
  message.success(`实例「${created.name}」已创建`)
}

function onQuickCreated(created: Instance) {
  message.success(
    created.status === 'updating'
      ? `实例「${created.name}」已创建，正在安装 CS2，进度见日志`
      : `实例「${created.name}」已创建并完成配置`,
  )
  void router.push(`/instances/${created.id}`)
}

async function copyConnect(inst: Instance) {
  const command = connectCommand(inst.port)
  if (await copyToClipboard(command)) {
    message.success(`已复制连接命令：${command}`)
  } else {
    message.error(`复制失败，请手动输入：${command}`)
  }
}

function openDetail(inst: Instance) {
  void router.push(`/instances/${inst.id}`)
}

onMounted(() => {
  void load()
  timer = window.setInterval(() => {
    if (!document.hidden) void load(true)
  }, 5000)
  clockTimer = window.setInterval(() => {
    if (!document.hidden) now.value = Date.now()
  }, 30000)
})

onBeforeUnmount(() => {
  window.clearInterval(timer)
  window.clearInterval(clockTimer)
})
</script>

<template>
  <div>
    <div class="page-head fp-enter">
      <h2 class="page-title">服务器实例</h2>
      <n-space :size="8" :wrap="true" class="page-actions">
        <n-input
          v-model:value="query"
          data-fp-search
          clearable
          placeholder="搜索实例（ / ）"
          class="search-input" style="width: 200px"
          @keyup.esc="query = ''"
        >
          <template #prefix>
            <n-icon><search-outline /></n-icon>
          </template>
        </n-input>
        <n-button :loading="loading" @click="load()">
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          刷新
        </n-button>
        <n-button @click="showCreate = true">
          <template #icon>
            <n-icon><add-outline /></n-icon>
          </template>
          新建实例
        </n-button>
        <n-button type="primary" @click="showQuickCreate = true">
          <template #icon>
            <n-icon><flash-outline /></n-icon>
          </template>
          快速创建
        </n-button>
      </n-space>
    </div>

    <div v-if="loadedOnce && instances.length > 0" class="summary-bar fp-enter">
      <span>共 <strong>{{ summary.total }}</strong> 个实例</span>
      <span class="summary-sep" aria-hidden="true">·</span>
      <span>
        运行中 <strong>{{ summary.running }}</strong>
        <template v-if="summary.starting > 0">
          （启动中 {{ summary.starting }}）
        </template>
      </span>
      <span class="summary-sep" aria-hidden="true">·</span>
      <span>
        总玩家 <strong>{{ summary.players }}</strong>
        <template v-if="summary.splitKnown">
          （真人 {{ summary.humans }} · BOT {{ summary.bots }}）
        </template>
      </span>
    </div>

    <div v-if="loading && !loadedOnce" class="skeleton-grid" aria-hidden="true">
      <n-skeleton v-for="i in 3" :key="i" height="168px" :sharp="false" />
    </div>
    <n-alert
      v-else-if="loadError && !loadedOnce"
      type="error"
      :bordered="false"
      title="加载实例列表失败"
    >
      <div>{{ loadError }}</div>
      <n-button size="small" style="margin-top: 10px" :loading="loading" @click="load()">
        <template #icon>
          <n-icon><refresh-outline /></n-icon>
        </template>
        重试
      </n-button>
    </n-alert>
    <n-spin v-else :show="false">
      <n-empty
        v-if="filtered.length === 0 && instances.length === 0"
        description="还没有实例。用「快速创建」向导几步配好一台 CS2 服务器，或手动新建。"
        style="padding: 64px 0"
      >
        <template #extra>
          <n-space :size="8">
            <n-button @click="showCreate = true">新建实例</n-button>
            <n-button type="primary" @click="showQuickCreate = true">
              快速创建
            </n-button>
          </n-space>
        </template>
      </n-empty>
      <n-empty
        v-else-if="filtered.length === 0"
        :description="`没有匹配「${query}」的实例。`"
        style="padding: 64px 0"
      >
        <template #extra>
          <n-button type="primary" @click="query = ''">清除搜索</n-button>
        </template>
      </n-empty>

      <n-grid v-else cols="1 720:2 1080:3" :x-gap="16" :y-gap="16">
        <n-gi
          v-for="(inst, index) in filtered"
          :key="inst.id"
          class="fp-enter"
          :style="{ '--fp-delay': `${Math.min(index, 8) * 45}ms` }"
        >
          <n-card
            size="small"
            hoverable
            class="instance-card"
            tabindex="0"
            role="button"
            :aria-label="`打开实例 ${inst.name} 的详情`"
            @click="openDetail(inst)"
            @keydown.enter="openDetail(inst)"
            @keydown.space.prevent="openDetail(inst)"
          >
            <template #header>
              <div class="card-head">
                <span class="instance-name" :title="inst.name">{{ inst.name }}</span>
                <status-tag :status="inst.status" />
                <vac-tag :instance="inst" />
                <n-tag v-if="inst.sharedDir" size="small" type="info" :bordered="false">
                  共用游戏文件
                </n-tag>
              </div>
            </template>
            <div class="meta">
              <div v-if="inst.hostname" class="meta-row">
                <n-text depth="3">服务器名</n-text>
                <span class="meta-value" :title="inst.hostname">
                  {{ inst.hostname }}
                </span>
              </div>
              <!-- One card, everything: mode/phase/map/players/
                   score/round/uptime/tick at a glance. -->
              <div class="info-grid">
                <div class="info-cell">
                  <n-text depth="3" class="info-label">模式</n-text>
                  <span class="info-value">{{ modeText(inst) }}</span>
                </div>
                <div class="info-cell">
                  <n-text depth="3" class="info-label">比赛状态</n-text>
                  <span class="info-value">{{ phaseText(inst) }}</span>
                </div>
                <div class="info-cell">
                  <n-text depth="3" class="info-label">地图</n-text>
                  <span class="mono info-value" :title="inst.map ?? undefined">
                    {{ mapText(inst) }}
                  </span>
                </div>
                <div class="info-cell">
                  <n-text depth="3" class="info-label">玩家</n-text>
                  <span class="info-value">{{ playersText(inst) }}</span>
                </div>
                <div class="info-cell">
                  <n-text depth="3" class="info-label">比分</n-text>
                  <span class="info-value">{{ scoreText(inst) }}</span>
                </div>
                <div class="info-cell">
                  <n-text depth="3" class="info-label">回合</n-text>
                  <span class="info-value">{{ roundText(inst) }}</span>
                </div>
                <div class="info-cell">
                  <n-text depth="3" class="info-label">运行时长</n-text>
                  <span class="info-value">
                    {{ isActive(inst) ? formatUptime(inst.startedAt, now) : '—' }}
                  </span>
                </div>
                <div class="info-cell">
                  <n-text depth="3" class="info-label">Tick</n-text>
                  <span class="info-value">{{ tickText(inst) }}</span>
                </div>
              </div>
              <div class="meta-row">
                <n-text depth="3">连接</n-text>
                <span class="mono meta-value">{{ connectAddress(inst.port) }}</span>
                <n-button
                  size="tiny"
                  quaternary
                  type="primary"
                  title="复制 connect 连接命令"
                  @click.stop="copyConnect(inst)"
                >
                  <template #icon>
                    <n-icon><copy-outline /></n-icon>
                  </template>
                  复制
                </n-button>
                <n-tag
                  v-if="isStale(inst)"
                  type="warning"
                  size="small"
                  :bordered="false"
                >
                  数据可能已过期
                </n-tag>
              </div>
              <n-text
                v-if="inst.status === 'starting'"
                type="warning"
                style="font-size: 12.5px"
              >
                服务器进程已启动，正在等待 RCON 响应…
              </n-text>
              <n-text
                v-else-if="isStale(inst)"
                type="warning"
                style="font-size: 12.5px"
              >
                {{ staleText(inst) }}
              </n-text>
              <div class="meta-row meta-dir">
                <n-text depth="3">目录</n-text>
                <n-text depth="3" class="mono meta-value" :title="inst.dir">
                  {{ inst.dir }}
                </n-text>
              </div>
            </div>
            <template #footer>
              <div class="card-foot" @click.stop>
<instance-actions :instance="inst" @updated="onUpdated" />
              </div>
            </template>
          </n-card>
        </n-gi>
      </n-grid>
    </n-spin>

    <instance-form-modal
      v-model:show="showCreate"
      :instance="null"
      @saved="onCreated"
    />
    <quick-create-modal v-model:show="showQuickCreate" @created="onQuickCreated" />
  </div>
</template>

<style scoped>
.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 16px;
}

.summary-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: baseline;
  font-size: 13.5px;
  margin-bottom: 16px;
}

.summary-sep {
  opacity: 0.45;
}

.skeleton-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(320px, 100%), 1fr));
  gap: 16px;
}

@media (max-width: 720px) {
  .page-head {
    align-items: stretch;
  }
  .page-actions {
    width: 100%;
  }
  .page-actions .search-input {
    flex: 1 1 100%;
    width: 100% !important;
  }
  .page-actions .n-button {
    flex: 1 1 0;
  }
  .summary-bar {
    gap: 4px 8px;
    font-size: 13px;
  }
  .meta-row {
    gap: 8px;
  }
  .meta-row > :first-child {
    flex-basis: 48px;
  }
  .card-foot {
    flex-wrap: nowrap;
  }
  .card-foot > :first-child {
    flex: 1 1 auto;
    min-width: 0;
  }
}

.page-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
}

.instance-card {
  cursor: pointer;
  height: 100%;
}

.instance-card:focus-visible {
  outline: 2px solid #18a058;
  outline-offset: 2px;
}

.card-head {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  flex-wrap: wrap;
}

.instance-name {
  font-size: 15px;
  font-weight: 600;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.meta {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
}

.meta-row {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.meta-row > :first-child {
  flex: 0 0 52px;
}

.meta-value {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

.info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px 16px;
}

.info-cell {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.info-label {
  font-size: 11.5px;
}

.info-value {
  font-size: 13.5px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.meta-dir {
  font-size: 12px;
  margin-top: 2px;
}

.card-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: nowrap;
}
.card-foot > :first-child {
  flex: 1 1 auto;
  min-width: 0;
}
.card-foot :deep(.n-space) {
  max-width: 100%;
  flex-wrap: nowrap !important;
}
.card-foot :deep(.n-button) {
  padding-left: 10px;
  padding-right: 10px;
}
.card-foot > .n-button {
  flex: 0 0 auto;
}
@media (max-width: 720px) {
  /* Five equal buttons on one row instead of 详情 wrapping alone. */
  .card-foot {
    gap: 6px;
  }
  .card-foot :deep(.n-space) {
    display: flex;
    gap: 6px;
    flex-wrap: nowrap !important;
    width: 100%;
  }
  .card-foot :deep(.n-space > div) {
    flex: 1 1 0;
    min-width: 0;
    margin: 0 !important;
  }
  .card-foot .n-button {
    width: 100%;
    padding-left: 2px;
    padding-right: 2px;
    font-size: 13px;
  }
  .card-foot > .n-button {
    flex: 1 1 0;
    width: auto;
  }
}
</style>
