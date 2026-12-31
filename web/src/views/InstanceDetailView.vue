<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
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
  NTabPane,
  NTabs,
  NText,
  useDialog,
  useMessage,
} from 'naive-ui'
import {
  ArrowBackOutline,
  ColorWandOutline,
  CreateOutline,
  RefreshOutline,
  TrashOutline,
} from '@vicons/ionicons5'
import { api, type Instance } from '../api/client'
import StatusTag from '../components/StatusTag.vue'
import InstanceActions from '../components/InstanceActions.vue'
import InstanceFormModal from '../components/InstanceFormModal.vue'
import LogPanel from '../components/LogPanel.vue'
import RconPanel from '../components/RconPanel.vue'
import CommandAssistant from '../components/CommandAssistant.vue'
import FilesPanel from '../components/FilesPanel.vue'
import PluginsPanel from '../components/PluginsPanel.vue'
import SetupModal from '../components/SetupModal.vue'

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
let timer: number | undefined

const playersText = computed(() => {
  const inst = instance.value
  if (!inst || inst.players === null) return '—'
  return inst.maxPlayers === null
    ? `${inst.players}`
    : `${inst.players} / ${inst.maxPlayers}`
})

const startedAtText = computed(() => {
  const at = instance.value?.startedAt
  if (!at) return '—'
  const date = new Date(at)
  return Number.isNaN(date.getTime()) ? at : date.toLocaleString('zh-CN')
})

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
  timer = window.setInterval(() => void refreshStatus(true), 10000)
})

onBeforeUnmount(() => window.clearInterval(timer))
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
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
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
              @click="onDelete"
            >
              <template #icon>
                <n-icon><trash-outline /></n-icon>
              </template>
              删除
            </n-button>
          </n-space>
        </div>

        <n-card size="small" class="fp-enter" style="margin-bottom: 20px; --fp-delay: 60ms">
          <template #header>基本信息</template>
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
              刷新玩家状态
            </n-button>
          </template>
          <n-descriptions :column="3" label-placement="left" responsive="screen">
            <n-descriptions-item label="安装目录">
              <span class="mono">{{ instance.dir }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="端口">
              <span class="mono">{{ instance.port }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="PID">
              <span class="mono">{{ instance.pid || '—' }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="启动时间">
              {{ startedAtText }}
            </n-descriptions-item>
            <n-descriptions-item label="玩家">
              {{ playersText }}
            </n-descriptions-item>
            <n-descriptions-item label="当前地图">
              <span class="mono">{{ instance.map ?? '—' }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="RCON 密码">
              {{ instance.hasRconPassword ? '已设置' : '未设置' }}
            </n-descriptions-item>
            <n-descriptions-item label="GSLT">
              {{ instance.gslt ? '已设置' : '未设置' }}
            </n-descriptions-item>
            <n-descriptions-item label="SteamCMD">
              <span class="mono">{{ instance.steamcmdPath }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="可执行文件">
              <span class="mono">{{ instance.executable || '自动探测' }}</span>
            </n-descriptions-item>
            <n-descriptions-item label="启动参数" :span="2">
              <span v-if="instance.args.length" class="mono args">
                {{ instance.args.join(' ') }}
              </span>
              <n-text v-else depth="3">默认参数</n-text>
            </n-descriptions-item>
          </n-descriptions>
        </n-card>

        <n-card size="small" class="fp-enter" style="--fp-delay: 120ms">
          <n-tabs v-model:value="activeTab" type="line" animated>
            <n-tab-pane name="logs" tab="实时日志">
              <log-panel :instance-id="instance.id" />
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
}

.args {
  word-break: break-all;
  font-size: 12.5px;
}
</style>
