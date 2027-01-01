<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import {
  NAlert,
  NButton,
  NInput,
  NInputNumber,
  NSelect,
  NText,
  useDialog,
  useMessage,
} from 'naive-ui'
import {
  MAP_OPTIONS,
  api,
  roleAtLeast,
  type CommandAction,
  type CommandParams,
  type InstanceStatus,
} from '../api/client'
import { stripAnsi } from '../utils/console'
import { pinToBottom } from '../utils/scroll'

const props = defineProps<{ instanceId: string; status: InstanceStatus }>()

const message = useMessage()
const dialog = useDialog()

interface Entry {
  label: string
  command: string
  output: string
  error: boolean
}

const entries = ref<Entry[]>([])
const busy = ref<CommandAction | null>(null)
const container = ref<HTMLElement | null>(null)

const running = computed(() => props.status === 'running')
const canOperate = computed(() => roleAtLeast('operator'))
const disabled = computed(() => !running.value || !canOperate.value)

const sayMessage = ref('')
const mapName = ref<string | null>(null)
const kickPlayer = ref('')
const banPlayer = ref('')
const banMinutes = ref<number | null>(30)
const configName = ref('')
const hostname = ref('')
const serverPassword = ref('')
const maxRounds = ref<number | null>(24)

async function scrollToBottom() {
  await nextTick()
  const el = container.value
  if (el) await pinToBottom(el)
}

async function run(
  action: CommandAction,
  label: string,
  params: CommandParams = {},
  onSuccess?: () => void,
) {
  if (disabled.value || busy.value) return
  busy.value = action
  try {
    const result = await api.command(props.instanceId, action, params)
    entries.value.push({
      label,
      command: result.command,
      output: result.output ?? '',
      error: false,
    })
    onSuccess?.()
    message.success(`已执行：${label}`)
  } catch (err) {
    const text = err instanceof Error ? err.message : '命令执行失败'
    entries.value.push({ label, command: '', output: text, error: true })
    message.error(`${label}失败：${text}`)
  } finally {
    busy.value = null
    void scrollToBottom()
  }
}

/** Require a non-empty text param, warning instead of sending a blank one. */
function requireText(value: string, what: string): string | null {
  const trimmed = value.trim()
  if (!trimmed) {
    message.warning(`请先填写${what}`)
    return null
  }
  return trimmed
}

function onSay() {
  const text = requireText(sayMessage.value, '喊话内容')
  if (text) {
    void run('say', '全体喊话', { message: text }, () => {
      sayMessage.value = ''
    })
  }
}

function onChangeMap() {
  const map = requireText(mapName.value ?? '', '地图名')
  if (map) void run('change_map', `换图 ${map}`, { map })
}

function onKick() {
  const player = requireText(kickPlayer.value, '要踢出的玩家名')
  if (!player) return
  dialog.warning({
    title: '踢出玩家',
    content: `确定要把「${player}」踢出服务器吗？`,
    positiveText: '踢出',
    negativeText: '取消',
    onPositiveClick: () =>
      run('kick', `踢出 ${player}`, { player }, () => {
        kickPlayer.value = ''
      }),
  })
}

function onBan() {
  const player = requireText(banPlayer.value, '要封禁的玩家名')
  if (!player) return
  if (!banMinutes.value || banMinutes.value < 1) {
    message.warning('请填写封禁分钟数（至少 1 分钟）')
    return
  }
  const minutes = banMinutes.value
  dialog.warning({
    title: '封禁玩家',
    content: `确定要封禁「${player}」${minutes} 分钟吗？封禁期间该玩家无法进入服务器。`,
    positiveText: '封禁',
    negativeText: '取消',
    onPositiveClick: () =>
      run('ban', `封禁 ${player} ${minutes} 分钟`, { player, minutes }, () => {
        banPlayer.value = ''
      }),
  })
}

function onExecConfig() {
  const config = requireText(configName.value, '配置名')
  if (config) {
    void run('exec_config', `执行配置 ${config}`, { config }, () => {
      configName.value = ''
    })
  }
}

function onHostname() {
  const name = requireText(hostname.value, '服务器名')
  if (name) {
    void run('hostname', '改服务器名', { name }, () => {
      hostname.value = ''
    })
  }
}

function onPassword() {
  // Empty password is meaningful here: it clears the server password.
  const password = serverPassword.value
  void run(
    'password',
    password ? '改服务器密码' : '清除服务器密码',
    { password },
    () => {
      serverPassword.value = ''
    },
  )
}

function onMaxRounds() {
  if (!maxRounds.value || maxRounds.value < 1) {
    message.warning('请填写最大回合数（至少 1）')
    return
  }
  void run('max_rounds', `最大回合数 ${maxRounds.value}`, {
    rounds: maxRounds.value,
  })
}

const quickActions: { action: CommandAction; label: string }[] = [
  { action: 'status', label: '查看状态' },
  { action: 'restart_round', label: '重启回合' },
  { action: 'pause', label: '暂停比赛' },
  { action: 'unpause', label: '恢复比赛' },
  { action: 'warmup_start', label: '开始热身' },
  { action: 'warmup_end', label: '结束热身' },
]
</script>

<template>
  <div>
    <n-alert
      v-if="!running"
      type="info"
      :bordered="false"
      style="margin-bottom: 16px"
    >
      实例未在运行，命令助手不可用。启动服务器后再发送命令。
    </n-alert>
    <n-alert
      v-else-if="!canOperate"
      type="warning"
      :bordered="false"
      style="margin-bottom: 16px"
    >
      当前账号为只读（viewer），不能发送命令。如需操作，请联系管理员提升权限。
    </n-alert>

    <div class="cmd-section">
      <div class="cmd-section-title">快捷操作</div>
      <div class="cmd-quick">
        <n-button
          v-for="item in quickActions"
          :key="item.action"
          :disabled="disabled"
          :loading="busy === item.action"
          @click="run(item.action, item.label)"
        >
          {{ item.label }}
        </n-button>
      </div>
    </div>

    <div class="cmd-section">
      <div class="cmd-section-title">比赛</div>
      <div class="cmd-rows">
        <div class="cmd-row">
          <span class="cmd-label">全体喊话</span>
          <n-input
            v-model:value="sayMessage"
            placeholder="发送给所有玩家的消息"
            :disabled="disabled"
            @keyup.enter="onSay"
          />
          <n-button
            :disabled="disabled"
            :loading="busy === 'say'"
            @click="onSay"
          >
            发送
          </n-button>
        </div>
        <div class="cmd-row">
          <span class="cmd-label">换图</span>
          <n-select
            v-model:value="mapName"
            :options="MAP_OPTIONS"
            filterable
            tag
            clearable
            placeholder="选择常用地图，或输入自定义地图名"
            :disabled="disabled"
          />
          <n-button
            :disabled="disabled"
            :loading="busy === 'change_map'"
            @click="onChangeMap"
          >
            换图
          </n-button>
        </div>
        <div class="cmd-row">
          <span class="cmd-label">最大回合数</span>
          <n-input-number
            v-model:value="maxRounds"
            :min="1"
            :max="100"
            placeholder="如 24"
            :disabled="disabled"
            style="width: 100%"
          />
          <n-button
            :disabled="disabled"
            :loading="busy === 'max_rounds'"
            @click="onMaxRounds"
          >
            设置
          </n-button>
        </div>
      </div>
    </div>

    <div class="cmd-section">
      <div class="cmd-section-title">玩家管理</div>
      <div class="cmd-rows">
        <div class="cmd-row">
          <span class="cmd-label">踢人</span>
          <n-input
            v-model:value="kickPlayer"
            placeholder="玩家名（与游戏内昵称一致）"
            :disabled="disabled"
          />
          <n-button
            type="error"
            ghost
            :disabled="disabled"
            :loading="busy === 'kick'"
            @click="onKick"
          >
            踢出
          </n-button>
        </div>
        <div class="cmd-row cmd-row-ban">
          <span class="cmd-label">封禁</span>
          <n-input
            v-model:value="banPlayer"
            placeholder="玩家名"
            :disabled="disabled"
          />
          <n-input-number
            v-model:value="banMinutes"
            :min="1"
            :max="525600"
            placeholder="分钟"
            :disabled="disabled"
          >
            <template #suffix>分钟</template>
          </n-input-number>
          <n-button
            type="error"
            ghost
            :disabled="disabled"
            :loading="busy === 'ban'"
            @click="onBan"
          >
            封禁
          </n-button>
        </div>
      </div>
    </div>

    <div class="cmd-section">
      <div class="cmd-section-title">服务器设置</div>
      <div class="cmd-rows">
        <div class="cmd-row">
          <span class="cmd-label">执行配置</span>
          <n-input
            v-model:value="configName"
            class="mono"
            placeholder="配置名，如 server.cfg"
            :disabled="disabled"
            @keyup.enter="onExecConfig"
          />
          <n-button
            :disabled="disabled"
            :loading="busy === 'exec_config'"
            @click="onExecConfig"
          >
            执行
          </n-button>
        </div>
        <div class="cmd-row">
          <span class="cmd-label">服务器名</span>
          <n-input
            v-model:value="hostname"
            placeholder="新的服务器名称"
            :disabled="disabled"
            @keyup.enter="onHostname"
          />
          <n-button
            :disabled="disabled"
            :loading="busy === 'hostname'"
            @click="onHostname"
          >
            修改
          </n-button>
        </div>
        <div class="cmd-row">
          <span class="cmd-label">服务器密码</span>
          <n-input
            v-model:value="serverPassword"
            type="password"
            show-password-on="click"
            placeholder="新密码，留空则清除密码"
            :disabled="disabled"
            @keyup.enter="onPassword"
          />
          <n-button
            :disabled="disabled"
            :loading="busy === 'password'"
            @click="onPassword"
          >
            设置
          </n-button>
        </div>
      </div>
      <n-text depth="3" class="cmd-note">
        以上修改立即生效，但重启服务器后会恢复为配置文件中的值；要长期保留，请同步修改配置文件。
      </n-text>
    </div>

    <div class="cmd-section">
      <div class="cmd-section-title">执行结果</div>
      <div ref="container" class="cmd-view mono">
        <div v-if="entries.length === 0" class="cmd-empty">
          还没有执行过命令。点击上方按钮后，这里会显示实际发送的命令和服务器输出。
        </div>
        <div v-for="(entry, i) in entries" :key="i" class="cmd-entry">
          <div class="cmd-command">
            &gt; {{ entry.command || entry.label }}
          </div>
          <div v-if="entry.output" :class="{ 'cmd-error': entry.error }">
            {{ stripAnsi(entry.output) }}
          </div>
          <div v-else class="cmd-empty">（无输出）</div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.cmd-section {
  margin-bottom: 20px;
}

.cmd-section:last-child {
  margin-bottom: 0;
}

.cmd-section-title {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 10px;
}

.cmd-quick {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.cmd-rows {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.cmd-row {
  display: grid;
  grid-template-columns: 96px minmax(0, 1fr) auto;
  align-items: center;
  gap: 10px;
}

.cmd-row-ban {
  grid-template-columns: 96px minmax(0, 1fr) 150px auto;
}

.cmd-label {
  font-size: 13px;
  white-space: nowrap;
}

.cmd-note {
  display: block;
  margin-top: 10px;
  font-size: 12.5px;
}

.cmd-view {
  height: 240px;
  overflow-y: auto;
  padding: 12px 14px;
  border: 1px solid rgba(128, 128, 128, 0.25);
  border-radius: 6px;
  background: #16181d;
  color: #d6dae0;
  font-size: 12.5px;
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-all;
}

.cmd-entry {
  margin-bottom: 10px;
  padding: 2px 4px;
  margin-left: -4px;
  margin-right: -4px;
  border-radius: 3px;
  animation: fp-line-in 600ms var(--fp-ease-out) both;
}

.cmd-command {
  color: #8ab4f8;
}

.cmd-error {
  color: #e88080;
}

.cmd-empty {
  color: #7a828e;
}

@media (max-width: 640px) {
  .cmd-row,
  .cmd-row-ban {
    grid-template-columns: minmax(0, 1fr) auto;
  }

  .cmd-label {
    grid-column: 1 / -1;
  }

  .cmd-row-ban .n-input-number {
    grid-column: 1;
  }
}
</style>
