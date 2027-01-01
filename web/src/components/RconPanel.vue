<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { NAlert, NButton, NInput, NSpace, NSwitch, NText, useMessage } from 'naive-ui'
import { api, type InstanceStatus } from '../api/client'
import { copyToClipboard } from '../utils/clipboard'
import { distanceToBottom, pinToBottom } from '../utils/scroll'
import {
  classifyLine,
  downloadTextFile,
  exportFilename,
  formatClock,
  stripAnsi,
} from '../utils/console'

const props = defineProps<{ instanceId: string; status: InstanceStatus }>()

interface Entry {
  command: string
  output: string
  error: boolean
  ts: number
}

const message = useMessage()
const autoScroll = ref(true)

function outputLines(entry: Entry): string[] {
  return entry.output ? entry.output.split('\n').map(stripAnsi) : []
}

async function copyEntry(entry: Entry) {
  const ok = await copyToClipboard(`> ${entry.command}\n${stripAnsi(entry.output)}`)
  if (ok) message.success('已复制')
  else message.error('复制失败，请手动选择')
}

async function copyAll() {
  const text = entries.value
    .map((e) => `[${formatClock(e.ts)}] > ${e.command}\n${stripAnsi(e.output)}`)
    .join('\n\n')
  if (!text) return
  const ok = await copyToClipboard(text)
  if (ok) message.success('已复制全部控制台输出')
  else message.error('复制失败，请手动选择')
}

function exportAll() {
  if (!entries.value.length) return
  const text = entries.value
    .map((e) => `[${formatClock(e.ts)}] > ${e.command}\n${stripAnsi(e.output)}`)
    .join('\n\n')
  downloadTextFile(exportFilename(`fragpanel-${props.instanceId}-rcon`), text + '\n')
  message.success('已导出控制台输出')
}

const entries = ref<Entry[]>([])
const command = ref('')
const sending = ref(false)
const container = ref<HTMLElement | null>(null)

// Command history, newest last; historyIndex walks it with ↑ / ↓.
const history = ref<string[]>([])
let historyIndex = -1
let draft = ''

const atBottom = ref(true)
const paused = ref(false)
// See LogPanel: pinning passes non-bottom positions while
// content-visibility lines settle; those scroll events must not
// pause the tail, and a single scrollTop jump lands short.
let programmaticScroll = false
let scrollGeneration = 0

function onScroll() {
  const el = container.value
  if (!el) return
  atBottom.value = distanceToBottom(el) < 40
  if (programmaticScroll) return
  paused.value = !atBottom.value
}

function onUserScrollIntent() {
  if (!programmaticScroll) return
  scrollGeneration += 1
  programmaticScroll = false
}

async function scrollToBottom() {
  const generation = ++scrollGeneration
  programmaticScroll = true
  try {
    await nextTick()
    const el = container.value
    if (!el || generation !== scrollGeneration) return
    await pinToBottom(el, () => generation !== scrollGeneration)
  } finally {
    if (generation === scrollGeneration) {
      programmaticScroll = false
      onScroll()
    }
  }
}

function goToBottom() {
  paused.value = false
  void scrollToBottom()
}

watch(autoScroll, (on) => {
  if (on) goToBottom()
})

async function send(raw?: string) {
  const cmd = (raw ?? command.value).trim()
  if (!cmd || sending.value) return
  sending.value = true
  if (history.value[history.value.length - 1] !== cmd) {
    history.value.push(cmd)
  }
  historyIndex = -1
  draft = ''
  command.value = ''
  try {
    const output = await api.rcon(props.instanceId, cmd)
    entries.value.push({ command: cmd, output, error: false, ts: Date.now() })
  } catch (err) {
    entries.value.push({
      command: cmd,
      output: err instanceof Error ? err.message : 'RCON 请求失败',
      error: true,
      ts: Date.now(),
    })
  } finally {
    sending.value = false
    if (entries.value.length > 200) {
      entries.value.splice(0, entries.value.length - 200)
    }
    if (autoScroll.value) goToBottom()
  }
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowUp') {
    if (history.value.length === 0) return
    event.preventDefault()
    if (historyIndex === -1) {
      draft = command.value
      historyIndex = history.value.length - 1
    } else if (historyIndex > 0) {
      historyIndex -= 1
    }
    command.value = history.value[historyIndex]
  } else if (event.key === 'ArrowDown') {
    if (historyIndex === -1) return
    event.preventDefault()
    if (historyIndex < history.value.length - 1) {
      historyIndex += 1
      command.value = history.value[historyIndex]
    } else {
      historyIndex = -1
      command.value = draft
    }
  }
}
</script>

<template>
  <div>
    <n-alert
      v-if="status !== 'running'"
      type="info"
      :bordered="false"
      style="margin-bottom: 12px"
    >
      实例未在运行，RCON 控制台不可用。启动服务器后再发送命令。
    </n-alert>
    <n-space align="center" :size="8" style="margin-bottom: 10px">
      <n-space align="center" :size="6">
        <n-switch v-model:value="autoScroll" size="small" />
        <n-text depth="3" style="font-size: 13px">自动滚动</n-text>
      </n-space>
      <n-button size="small" quaternary :disabled="!entries.length" @click="copyAll">
        复制全部
      </n-button>
      <n-button size="small" quaternary :disabled="!entries.length" @click="exportAll">
        导出
      </n-button>
      <n-button size="small" quaternary :disabled="!entries.length" @click="entries = []">
        清空
      </n-button>
    </n-space>
    <div class="rcon-wrap">
    <div
      ref="container"
      class="rcon-view mono"
      @scroll.passive="onScroll"
      @wheel.passive="onUserScrollIntent"
      @touchmove.passive="onUserScrollIntent"
    >
      <div v-if="entries.length === 0" class="rcon-empty">
        在下方输入 RCON 命令，例如 status。↑ / ↓ 可翻历史命令。
      </div>
      <div v-for="(entry, i) in entries" :key="i" class="rcon-entry">
        <div class="rcon-command">
          <span class="rcon-ts">{{ formatClock(entry.ts) }}</span>
          &gt; {{ entry.command }}
          <button class="rcon-copy" type="button" @click="copyEntry(entry)">复制</button>
        </div>
        <template v-if="entry.output">
          <div
            v-for="(line, j) in outputLines(entry)"
            :key="j"
            class="rcon-line"
            :class="entry.error ? 'lvl-error' : `lvl-${classifyLine(line)}`"
          >
            {{ line || ' ' }}
          </div>
        </template>
        <div v-else class="rcon-empty">（无输出）</div>
      </div>
    </div>
    <n-button
      v-if="!atBottom"
      class="rcon-bottom-btn"
      size="small"
      type="primary"
      @click="goToBottom"
    >
      回到底部{{ paused ? '（已暂停滚动）' : '' }}
    </n-button>
    </div>
    <n-space :size="8" style="margin-top: 12px" :wrap="false">
      <n-input
        v-model:value="command"
        class="mono"
        placeholder="RCON 命令，回车发送"
        :disabled="status !== 'running'"
        @keyup.enter="send()"
        @keydown="onKeydown"
      />
      <n-button
        :disabled="status !== 'running' || !command.trim()"
        :loading="sending"
        @click="send()"
      >
        发送
      </n-button>
      <n-button
        :disabled="status !== 'running'"
        :loading="sending"
        @click="send('status')"
      >
        status
      </n-button>
    </n-space>
  </div>
</template>

<style scoped>
.rcon-wrap {
  position: relative;
}

.rcon-bottom-btn {
  position: absolute;
  right: 12px;
  bottom: 12px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.35);
}

.rcon-view {
  height: 420px;
  overscroll-behavior: contain;
  -webkit-overflow-scrolling: touch;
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

.rcon-entry {
  margin-bottom: 10px;
  padding: 2px 4px;
  margin-left: -4px;
  margin-right: -4px;
  border-radius: 3px;
  animation: fp-line-in 600ms var(--fp-ease-out) both;
}

.rcon-command {
  color: #8ab4f8;
}

.rcon-ts {
  color: #7a828e;
  margin-right: 8px;
  user-select: none;
}

.rcon-copy {
  margin-left: 10px;
  padding: 0 6px;
  border: 1px solid rgba(128, 128, 128, 0.35);
  border-radius: 4px;
  background: transparent;
  color: #9aa3ae;
  font-size: 11px;
  line-height: 18px;
  min-height: 28px;
  padding-top: 2px;
  padding-bottom: 2px;
  cursor: pointer;
  touch-action: manipulation;
}

.rcon-line {
  content-visibility: auto;
  contain-intrinsic-size: auto 20px;
}
.rcon-line.lvl-error {
  color: #ff9d9d;
}
.rcon-line.lvl-warn {
  color: #ffd479;
}
.rcon-line.lvl-success {
  color: #7ee2a8;
  font-weight: 600;
}
.rcon-line.lvl-chat {
  color: #9be7c4;
}
.rcon-line.lvl-system {
  color: #8ab4f8;
}
.rcon-line.lvl-noise {
  /* Known-harmless CS2 startup noise: muted so real errors stand out. */
  color: #767e8a;
}

@media (max-width: 720px) {
  .rcon-view {
    height: 52vh;
    height: 52dvh;
    font-size: 11.5px;
    line-height: 1.5;
    padding: 10px;
  }
}

.rcon-empty {
  color: #7a828e;
}
@media (max-height: 500px) and (orientation: landscape) {
  .rcon-view {
    height: 58vh;
    height: 58dvh;
  }
}
</style>
