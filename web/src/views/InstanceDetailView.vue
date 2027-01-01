<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, nextTick, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  NAlert,
  NButton,
  NCard,
  NDescriptions,
  NDescriptionsItem,
  NIcon,
  NSpace,
  NSpin,
  NTag,
  NTabPane,
  NTabs,
  NText,
  useDialog,
  useMessage,
} from 'naive-ui'
import {
  ArrowBackOutline,
  ColorWandOutline,
  CopyOutline,
  CreateOutline,
  RefreshOutline,
  TrashOutline,
} from '@vicons/ionicons5'
import { api, type Instance } from '../api/client'
import StatusTag from '../components/StatusTag.vue'
import VacTag from '../components/VacTag.vue'
import { copyToClipboard } from '../utils/clipboard'
import {
  connectAddress,
  connectCommand,
  formatRelativeTime,
  formatUptime,
  isActive,
  isStale,
  mapText,
  modeText,
  phaseText,
  playersText as formatPlayers,
  roundText,
  scoreText,
  tickText,
  staleText,
  vacMismatch,
} from '../utils/instance'
import InstanceActions from '../components/InstanceActions.vue'
import LogPanel from '../components/LogPanel.vue'
import AutoRestartSection from '../components/AutoRestartSection.vue'

// Tab panels and modals are async chunks: opening an instance only pays for
// the header, basic info and the log tab; each other tab loads on first open
// (Naive tab panes mount lazily with the default display-directive).
const InstanceFormModal = defineAsyncComponent(() => import('../components/InstanceFormModal.vue'))
const RconPanel = defineAsyncComponent(() => import('../components/RconPanel.vue'))
const CommandAssistant = defineAsyncComponent(() => import('../components/CommandAssistant.vue'))
const FilesPanel = defineAsyncComponent(() => import('../components/FilesPanel.vue'))
const PluginsPanel = defineAsyncComponent(() => import('../components/PluginsPanel.vue'))
const SetupModal = defineAsyncComponent(() => import('../components/SetupModal.vue'))
const SchedulePanel = defineAsyncComponent(() => import('../components/SchedulePanel.vue'))
const WorkshopPanel = defineAsyncComponent(() => import('../components/WorkshopPanel.vue'))
const MarketplacePanel = defineAsyncComponent(() => import('../components/MarketplacePanel.vue'))
const SharePanel = defineAsyncComponent(() => import('../components/SharePanel.vue'))
const CloneBackupPanel = defineAsyncComponent(() => import('../components/CloneBackupPanel.vue'))
const PlayersTab = defineAsyncComponent(() => import('../components/PlayersTab.vue'))
const PresetsTab = defineAsyncComponent(() => import('../components/PresetsTab.vue'))
const RefereeTab = defineAsyncComponent(() => import('../components/RefereeTab.vue'))
const DemosTab = defineAsyncComponent(() => import('../components/DemosTab.vue'))
const MetricsTab = defineAsyncComponent(() => import('../components/MetricsTab.vue'))

const props = defineProps<{ id: string }>()

const router = useRouter()
const message = useMessage()
const dialog = useDialog()

const instance = ref<Instance | null>(null)
const loading = ref(true)
const loadError = ref('')
const refreshingStatus = ref(false)
const showEdit = ref(false)
const showSetup = ref(false)
const activeTab = ref('logs')
watch(activeTab, async () => {
  await nextTick()
  document
    .querySelector('.n-tabs-tab--active')
    ?.scrollIntoView({ block: 'nearest', inline: 'center', behavior: 'smooth' })
})
let timer: number | undefined
const narrowQuery = window.matchMedia('(max-width: 720px)')
const isNarrow = ref(narrowQuery.matches)
const onNarrowChange = (event: MediaQueryListEvent) => {
  isNarrow.value = event.matches
}
narrowQuery.addEventListener('change', onNarrowChange)

const playersText = computed(() =>
  instance.value ? formatPlayers(instance.value) : '—',
)

/** Ticks so uptime / "x 秒前" labels stay current between polls. */
const now = ref(Date.now())
let clockTimer: number | undefined

const uptimeText = computed(() =>
  instance.value && isActive(instance.value)
    ? formatUptime(instance.value.startedAt, now.value)
    : '—',
)

const statusUpdatedText = computed(() =>
  formatRelativeTime(instance.value?.statusUpdatedAt ?? null, now.value),
)

const statusUpdatedTitle = computed(() => {
  const at = instance.value?.statusUpdatedAt
  if (!at) return undefined
  const date = new Date(at)
  return Number.isNaN(date.getTime()) ? at : date.toLocaleString('zh-CN')
})

const rconHealth = computed(() => {
  const inst = instance.value
  if (!inst) return { label: '—', type: 'default' as const }
  if (inst.rconOk) return { label: '正常', type: 'success' as const }
  if (inst.status === 'starting')
    return { label: '等待响应', type: 'warning' as const }
  if (inst.status === 'running')
    return { label: '无响应', type: 'error' as const }
  return { label: '未连接', type: 'default' as const }
})

async function copyConnect() {
  const inst = instance.value
  if (!inst) return
  const command = connectCommand(inst.port)
  if (await copyToClipboard(command)) {
    message.success(`已复制连接命令：${command}`)
  } else {
    message.error(`复制失败，请手动输入：${command}`)
  }
}

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    instance.value = await api.getInstance(props.id)
    loadError.value = ''
  } catch (err) {
    if (!silent) {
      loadError.value = err instanceof Error ? err.message : '加载实例失败'
    }
  } finally {
    loading.value = false
  }
}

/** Refresh players/map through RCON (only meaningful while running). */
async function refreshStatus(silent = false) {
  if (silent && !instance.value) return
  if (!silent) refreshingStatus.value = true
  try {
    instance.value = await api.instanceStatus(props.id)
  } catch (err) {
    if (!silent) {
      message.error(err instanceof Error ? err.message : '刷新状态失败')
    }
  } finally {
    refreshingStatus.value = false
  }
}

function onUpdated(updated: Instance) {
  instance.value = updated
}

function onSaved(saved: Instance) {
  instance.value = saved
  message.success('实例设置已保存')
}

function onSetupSaved(saved: Instance) {
  instance.value = saved
  message.success('自动配置完成，server.cfg / autoexec.cfg 已生成，重启后生效')
}

function onDelete() {
  const inst = instance.value
  if (!inst) return
  dialog.error({
    title: '删除实例',
    content: `确定要删除「${inst.name}」吗？只会移除面板中的记录，不会删除 ${inst.dir} 下的游戏文件。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        await api.deleteInstance(inst.id)
        message.success(`实例「${inst.name}」已删除`)
        await router.push('/')
      } catch (err) {
        message.error(err instanceof Error ? err.message : '删除失败')
      }
    },
  })
}

watch(
  () => props.id,
  () => {
    instance.value = null
    void load()
  },
)

onMounted(() => {
  void load().then(() => refreshStatus(true))
  // Status endpoint also refreshes players/map via RCON while running.
  timer = window.setInterval(() => {
    if (!document.hidden) void refreshStatus(true)
  }, 10000)
  clockTimer = window.setInterval(() => {
    if (!document.hidden) now.value = Date.now()
  }, 15000)
})

onBeforeUnmount(() => {
  window.clearInterval(timer)
  window.clearInterval(clockTimer)
  narrowQuery.removeEventListener('change', onNarrowChange)
})
</script>

<template>
  <div>
    <n-button quaternary size="small" @click="router.push('/')">
      <template #icon>
        <n-icon><arrow-back-outline /></n-icon>
      </template>
      返回实例列表
    </n-button>

    <n-spin :show="loading" style="margin-top: 16px">
      <n-alert
        v-if="loadError"
        type="error"
        :bordered="false"
        title="加载实例失败"
      >
        <div>{{ loadError }}</div>
        <n-space :size="8" style="margin-top: 10px">
          <n-button size="small" :loading="loading" @click="load()">
            <template #icon>
              <n-icon><refresh-outline /></n-icon>
            </template>
            重试
          </n-button>
          <n-button size="small" quaternary @click="router.push('/')">
            返回实例列表
          </n-button>
        </n-space>
      </n-alert>

      <template v-else-if="instance">
        <div class="detail-head fp-enter">
          <n-space align="center" :size="12">
            <h2 class="detail-title">{{ instance.name }}</h2>
            <status-tag :status="instance.status" />
          </n-space>
          <n-space :size="8" :wrap="true">
            <instance-actions :instance="instance" @updated="onUpdated" />
            <n-button size="small" @click="showSetup = true">
              <template #icon>
                <n-icon><color-wand-outline /></n-icon>
              </template>
              自动配置
            </n-button>
            <n-button size="small" @click="showEdit = true">
              <template #icon>
                <n-icon><create-outline /></n-icon>
              </template>
              编辑
            </n-button>
            <n-button
              size="small"
              type="error"
              ghost
              :disabled="instance.status !== 'stopped'"
              :title="
                instance.status !== 'stopped'
                  ? '实例运行中不能删除，请先停止'
                  : undefined
              "
              @click="onDelete"
            >
              <template #icon>
                <n-icon><trash-outline /></n-icon>
              </template>
              删除
            </n-button>
          </n-space>
        </div>

        <n-card size="small" class="fp-enter" style="margin-bottom: 16px; --fp-delay: 40ms">
          <template #header>实时状态</template>
          <template #header-extra>
            <n-button
              size="small"
              quaternary
              :loading="refreshingStatus"
              @click="refreshStatus()"
            >
              <template #icon>
                <n-icon><refresh-outline /></n-icon>
              </template>
              刷新状态
            </n-button>
          </template>
          <n-alert
            v-if="instance.status === 'starting'"
            type="warning"
            :bordered="false"
            style="margin-bottom: 14px"
          >
            启动中/等待 RCON：服务器进程已启动，RCON 尚未响应，地图与玩家数据稍后出现。
          </n-alert>
          <n-alert
            v-else-if="isStale(instance)"
            type="warning"
            :bordered="false"
            style="margin-bottom: 14px"
          >
            {{ staleText(instance) }}（最后更新 {{ statusUpdatedText }}）。
          </n-alert>
          <div class="status-band">
            <div class="band-item">
              <n-text depth="3" class="band-label">状态</n-text>
              <status-tag :status="instance.status" />
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">模式</n-text>
              <span class="band-value">{{ modeText(instance) }}</span>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">比赛状态</n-text>
              <span class="band-value">{{ phaseText(instance) }}</span>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">比分</n-text>
              <span class="band-value">{{ scoreText(instance) }}</span>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">回合</n-text>
              <span class="band-value">{{ roundText(instance) }}</span>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">Tick</n-text>
              <span class="band-value">{{ tickText(instance) }}</span>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">地图</n-text>
              <span class="mono band-value" :title="instance.map ?? undefined">
                {{ mapText(instance) }}
              </span>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">玩家</n-text>
              <span class="band-value">{{ playersText }}</span>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">运行时长</n-text>
              <span class="band-value">{{ uptimeText }}</span>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">VAC</n-text>
              <span class="band-value">
                <vac-tag :instance="instance" />
                <n-text depth="3" style="font-size: 12.5px">
                  配置{{ instance.vac ? '开' : '关' }}
                  <template v-if="instance.vacActive !== null">
                    · 实际{{ instance.vacActive ? '已激活' : '未激活' }}
                  </template>
                </n-text>
              </span>
              <n-text
                v-if="vacMismatch(instance)"
                type="warning"
                style="font-size: 12.5px"
              >
                配置与实际不一致，重启实例后按配置生效。
              </n-text>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">服务器名</n-text>
              <span class="band-value" :title="instance.hostname ?? undefined">
                {{ instance.hostname ?? '—' }}
              </span>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">版本</n-text>
              <span class="mono band-value" :title="instance.serverVersion ?? undefined">
                {{ instance.serverVersion ?? '—' }}
              </span>
            </div>
            <div class="band-item band-item-wide">
              <n-text depth="3" class="band-label">连接地址</n-text>
              <span class="band-value band-connect">
                <span class="mono">{{ connectAddress(instance.port) }}</span>
                <n-button
                  size="tiny"
                  quaternary
                  type="primary"
                  title="复制 connect 连接命令"
                  @click="copyConnect"
                >
                  <template #icon>
                    <n-icon><copy-outline /></n-icon>
                  </template>
                  复制
                </n-button>
              </span>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">数据更新</n-text>
              <span class="band-value" :title="statusUpdatedTitle">
                {{ statusUpdatedText }}
              </span>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">RCON</n-text>
              <n-tag :type="rconHealth.type" size="small" :bordered="false">
                {{ rconHealth.label }}
              </n-tag>
            </div>
            <div class="band-item">
              <n-text depth="3" class="band-label">PID</n-text>
              <span class="mono band-value">{{ instance.pid || '—' }}</span>
            </div>
          </div>
        </n-card>

        <n-card size="small" class="fp-enter" style="margin-bottom: 20px; --fp-delay: 60ms">
          <template #header>基本信息（配置）</template>
          <n-descriptions :column="isNarrow ? 1 : 3" label-placement="left">
            <n-descriptions-item label="安装目录">
              <span class="mono">{{ instance.dir }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="端口">
              <span class="mono">{{ instance.port }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="VAC 配置">
              {{ instance.vac ? '开启' : '关闭（-insecure）' }}
            </n-descriptions-item>
            <n-descriptions-item label="RCON 密码">
              {{ instance.hasRconPassword ? '已设置' : '未设置' }}
            </n-descriptions-item>
            <n-descriptions-item label="GSLT">
              {{ instance.hasGslt ? '已设置' : '未设置' }}
            </n-descriptions-item>
            <n-descriptions-item label="SteamCMD">
              <span class="mono">{{ instance.steamcmdPath }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="可执行文件">
              <span class="mono">{{ instance.executable || '自动探测' }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="启动参数" :span="isNarrow ? 1 : 2">
              <span v-if="instance.args.length" class="mono args">
                {{ instance.args.join(' ') }}
              </span>
              <n-text v-else depth="3">默认参数</n-text>
            </n-descriptions-item>
          </n-descriptions>
          <template #footer>
            <auto-restart-section :instance-id="instance.id" />
          </template>
        </n-card>

        <n-card size="small" class="fp-enter" style="--fp-delay: 120ms">
          <n-tabs v-model:value="activeTab" type="line" animated>
            <n-tab-pane name="logs" tab="实时日志">
              <log-panel :instance-id="instance.id" />
            </n-tab-pane>
            <n-tab-pane name="players" tab="玩家">
              <players-tab
                :instance-id="instance.id"
                :status="instance.status"
              />
            </n-tab-pane>
            <n-tab-pane name="presets" tab="比赛模式">
              <presets-tab
                :instance-id="instance.id"
                :status="instance.status"
              />
            </n-tab-pane>
            <n-tab-pane name="referee" tab="裁判">
              <referee-tab
                :instance-id="instance.id"
                :status="instance.status"
              />
            </n-tab-pane>
            <n-tab-pane name="demos" tab="Demo">
              <demos-tab
                :instance-id="instance.id"
                :status="instance.status"
              />
            </n-tab-pane>
            <n-tab-pane name="metrics" tab="监控">
              <metrics-tab
                :instance-id="instance.id"
                :status="instance.status"
              />
            </n-tab-pane>
            <n-tab-pane name="commands" tab="命令助手">
              <command-assistant
                :instance-id="instance.id"
                :status="instance.status"
              />
            </n-tab-pane>
            <n-tab-pane name="rcon" tab="RCON 控制台">
              <rcon-panel :instance-id="instance.id" :status="instance.status" />
            </n-tab-pane>
            <n-tab-pane name="files" tab="配置文件">
              <files-panel :instance-id="instance.id" />
            </n-tab-pane>
            <n-tab-pane name="plugins" tab="插件">
              <plugins-panel :instance-id="instance.id" />
            </n-tab-pane>
            <n-tab-pane name="marketplace" tab="插件市场">
              <marketplace-panel :instance-id="instance.id" />
            </n-tab-pane>
            <n-tab-pane name="workshop" tab="地图工坊">
              <workshop-panel
                :instance-id="instance.id"
                :status="instance.status"
              />
            </n-tab-pane>
            <n-tab-pane name="schedules" tab="定时任务">
              <schedule-panel :instance-id="instance.id" />
            </n-tab-pane>
            <n-tab-pane name="share-backup" tab="分享与备份">
              <share-panel :instance-id="instance.id" />
              <div style="margin-top: 28px">
                <clone-backup-panel
                  :instance="instance"
                  @restored="onUpdated"
                />
              </div>
            </n-tab-pane>
          </n-tabs>
        </n-card>

        <instance-form-modal
          v-model:show="showEdit"
          :instance="instance"
          @saved="onSaved"
        />
        <setup-modal
          v-model:show="showSetup"
          :instance="instance"
          @saved="onSetupSaved"
        />
      </template>
    </n-spin>
  </div>
</template>

<style scoped>
.detail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 20px;
}

.detail-title {
  margin: 0;
  font-size: 22px;
  font-weight: 600;
  overflow-wrap: anywhere;
}

.args {
  word-break: break-all;
  font-size: 12.5px;
}

.status-band {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(160px, 100%), 1fr));
  gap: 14px 20px;
}

.band-item {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  min-width: 0;
}

.band-label {
  font-size: 12px;
}

.band-value {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
@media (max-width: 720px) {
  .detail-head {
    gap: 10px;
    margin-bottom: 14px;
  }
  .detail-title {
    font-size: 18px;
  }
  .status-band {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px 14px;
  }
  .band-value {
    white-space: normal;
    overflow-wrap: anywhere;
  }
}
.band-item-wide {
  grid-column: span 2;
}
.band-connect {
  flex-wrap: nowrap;
  white-space: nowrap;
}
.band-connect .n-button {
  flex: 0 0 auto;
}
@media (max-width: 340px) {
  .status-band {
    grid-template-columns: minmax(0, 1fr);
  }
}

</style>
