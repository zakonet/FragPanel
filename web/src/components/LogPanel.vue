<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  NButton,
  NIcon,
  NInput,
  NProgress,
  NSpace,
  NSwitch,
  NText,
  useMessage,
} from 'naive-ui'
import { SearchOutline } from '@vicons/ionicons5'
import { featuresApi } from '../api/features'
import { copyToClipboard } from '../utils/clipboard'
import { distanceToBottom, pinToBottom } from '../utils/scroll'
import {
  classifyLine,
  downloadTextFile,
  exportFilename,
  foldLines,
  formatBytes,
  formatClock,
  formatEta,
  highlightSegments,
  linesToText,
  stripAnsi,
  type ConsoleRow,
} from '../utils/console'

const props = defineProps<{ instanceId: string }>()

interface LogLine {
  ts: number
  line: string
  // Lines arriving live (not the initial replay burst) fade in.
  fresh?: boolean
}

const MAX_LINES = 2000

const message = useMessage()

const lines = ref<LogLine[]>([])
const autoScroll = ref(true)
const connected = ref(false)
// 'connecting' first attempt, 'reconnecting' after a drop (with attempt #).
const connectionState = ref<'connecting' | 'connected' | 'reconnecting'>('connecting')
const reconnectAttempt = ref(0)
const reconnectInSeconds = ref(0)
const container = ref<HTMLElement | null>(null)
const query = ref('')
const searching = ref(false)
// Non-null while showing server-side search results instead of the live tail.
const searchResults = ref<LogLine[] | null>(null)
/** Query the current server results belong to; editing it invalidates them. */
const searchedQuery = ref('')
const atBottom = ref(true)
const paused = ref(false)
// Merge SteamCMD progress spam into one progress-bar row and fold
// consecutive duplicate lines. Search results are always shown raw.
const fold = ref(true)
const expandedKeys = ref<Set<string>>(new Set())

function toggleExpanded(key: string) {
  const next = new Set(expandedKeys.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  expandedKeys.value = next
}
let pendingLines: LogLine[] = []
let flushQueued = false

function flushPending() {
  flushQueued = false
  if (!pendingLines.length) return
  lines.value.push(...pendingLines)
  pendingLines = []
  if (lines.value.length > MAX_LINES) {
    lines.value.splice(0, lines.value.length - MAX_LINES)
  }
  if (autoScroll.value && !paused.value) void scrollToBottom()
}

function queueLine(data: LogLine) {
  pendingLines.push(data)
  if (!flushQueued) {
    flushQueued = true
    // Batch bursts (SteamCMD output) into one render per frame.
    requestAnimationFrame(flushPending)
  }
}

// True while scrollToBottom() is pinning the view. Intermediate scroll
// events from that pin (the view passes non-bottom positions while
// content-visibility lines settle at their real height) must not be
// read as the user scrolling up, or the tail pauses itself and the
// 回到底部 button can never land.
let programmaticScroll = false
let scrollGeneration = 0

function onScroll() {
  const el = container.value
  if (!el) return
  atBottom.value = distanceToBottom(el) < 40
  if (programmaticScroll) return
  // Scrolling up to read history pauses the tail; back at bottom resumes.
  paused.value = !atBottom.value
}

// A real user gesture during a pin wins: stop pinning and let the
// resulting scroll events pause the tail as usual.
function onUserScrollIntent() {
  if (!programmaticScroll) return
  scrollGeneration += 1
  programmaticScroll = false
}

async function copyVisible() {
  const text = linesToText(visibleLines.value)
  if (!text) return
  const ok = await copyToClipboard(text)
  if (ok) message.success('已复制可见日志')
  else message.error('复制失败，请手动选择')
}

function exportLogs() {
  const source = searchResults.value ?? lines.value
  if (!source.length) return
  downloadTextFile(
    exportFilename(`fragpanel-${props.instanceId}`),
    linesToText(source) + '\n',
  )
  message.success(`已导出 ${source.length} 行日志`)
}

const visibleLines = computed<LogLine[]>(() => {
  if (searchResults.value) return searchResults.value
  const needle = query.value.trim().toLowerCase()
  if (!needle) return lines.value
  return lines.value.filter((entry) =>
    stripAnsi(entry.line).toLowerCase().includes(needle),
  )
})

const rows = computed<ConsoleRow[]>(() =>
  foldLines(
    visibleLines.value,
    fold.value && !query.value.trim() && !searchResults.value,
  ),
)

// The in-flight progress run, pinned above the log so it stays visible
// even when the user has scrolled up to read history.
const activeProgress = computed(() => {
  const last = rows.value[rows.value.length - 1]
  return last?.kind === 'progress' && last.latest.percent < 100 ? last : null
})

function progressDetail(row: Extract<ConsoleRow, { kind: 'progress' }>): string {
  const parts: string[] = []
  if (row.latest.doneBytes !== undefined && row.latest.totalBytes !== undefined) {
    parts.push(
      `${formatBytes(row.latest.doneBytes)} / ${formatBytes(row.latest.totalBytes)}`,
    )
  }
  if (row.speed) parts.push(`${formatBytes(row.speed)}/s`)
  const eta = formatEta(row.etaSeconds)
  if (eta) parts.push(`剩余${eta}`)
  if (row.entries.length > 1) parts.push(`已合并 ${row.entries.length} 行`)
  return parts.join(' · ')
}

const matchText = computed(() => {
  if (searchResults.value) {
    return `服务器搜索结果 ${searchResults.value.length} 行`
  }
  if (!query.value.trim()) return ''
  return `匹配 ${visibleLines.value.length} / ${lines.value.length} 行`
})

async function searchOnServer() {
  const needle = query.value.trim()
  if (!needle) {
    searchResults.value = null
    return
  }
  searching.value = true
  try {
    const result = await featuresApi.searchLogs(props.instanceId, needle)
    // The user may have edited the query while this was in flight.
    if (query.value.trim() !== needle) return
    searchResults.value = result.lines
    searchedQuery.value = needle
  } catch (err) {
    message.error(err instanceof Error ? err.message : '搜索失败')
  } finally {
    searching.value = false
  }
}

function clearSearch() {
  query.value = ''
  searchResults.value = null
  searchedQuery.value = ''
}

// Editing the query after a server search must not keep showing the old
// result set as if it matched the new text.
watch(query, (value) => {
  if (searchResults.value && value.trim() !== searchedQuery.value) {
    searchResults.value = null
    searchedQuery.value = ''
  }
})

let source: EventSource | null = null
let replaying = true
let replayTimer: number | undefined
let reconnectTimer: number | undefined
let countdownTimer: number | undefined
let stopped = false
// Keys of lines already shown, so the server's replay burst after a
// reconnect does not duplicate the tail. Only consulted while replaying.
let knownKeys = new Set<string>()
const lineKey = (entry: LogLine) => `${entry.ts}\u0000${entry.line}`

const formatTime = formatClock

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
      // Settle the flags from the final position (scroll events from
      // the pin itself were ignored above).
      onScroll()
    }
  }
}

function goToBottom() {
  paused.value = false
  void scrollToBottom()
}

function connect() {
  window.clearTimeout(reconnectTimer)
  window.clearInterval(countdownTimer)
  source?.close()
  connectionState.value = reconnectAttempt.value > 0 ? 'reconnecting' : 'connecting'
  // The server replays recent lines on connect; don't animate that burst,
  // and drop replayed lines we already have (reconnect case).
  replaying = true
  knownKeys = new Set(lines.value.map(lineKey))
  window.clearTimeout(replayTimer)
  replayTimer = window.setTimeout(() => {
    replaying = false
    knownKeys.clear()
  }, 800)
  source = new EventSource(
    `/api/instances/${encodeURIComponent(props.instanceId)}/logs`,
  )
  source.onopen = () => {
    connected.value = true
    connectionState.value = 'connected'
    reconnectAttempt.value = 0
  }
  source.onmessage = (event) => {
    try {
      const data = JSON.parse(event.data as string) as LogLine
      if (replaying && knownKeys.has(lineKey(data))) return
      data.fresh = !replaying
      queueLine(data)
    } catch {
      // Ignore malformed events (keepalives arrive as comments, not data).
    }
  }
  source.onerror = () => {
    // Take over reconnection ourselves: EventSource's built-in retry has a
    // fixed, opaque interval and never gives up or reports progress.
    connected.value = false
    source?.close()
    source = null
    if (stopped) return
    reconnectAttempt.value += 1
    connectionState.value = 'reconnecting'
    // Exponential backoff 1s -> 30s cap, +/-25% jitter.
    const base = Math.min(1000 * 2 ** (reconnectAttempt.value - 1), 30000)
    const delay = Math.round(base * (0.75 + Math.random() * 0.5))
    reconnectInSeconds.value = Math.ceil(delay / 1000)
    window.clearInterval(countdownTimer)
    countdownTimer = window.setInterval(() => {
      reconnectInSeconds.value = Math.max(0, reconnectInSeconds.value - 1)
    }, 1000)
    window.clearTimeout(reconnectTimer)
    reconnectTimer = window.setTimeout(connect, delay)
  }
}

function reconnectNow() {
  reconnectAttempt.value = 0
  connect()
}

function disconnect() {
  stopped = true
  window.clearTimeout(reconnectTimer)
  window.clearInterval(countdownTimer)
  source?.close()
  source = null
  connected.value = false
}

function clear() {
  lines.value = []
  expandedKeys.value = new Set()
  clearSearch()
}

watch(autoScroll, (on) => {
  if (on) void scrollToBottom()
})

watch(
  () => props.instanceId,
  () => {
    lines.value = []
    clearSearch()
    stopped = false
    reconnectAttempt.value = 0
    connect()
  },
)

onMounted(() => {
  stopped = false
  connect()
})
onBeforeUnmount(() => {
  scrollGeneration += 1
  programmaticScroll = false
  window.clearTimeout(replayTimer)
  disconnect()
})
</script>

<template>
  <div>
    <div class="log-toolbar">
      <n-space align="center" :size="16">
        <n-space align="center" :size="6">
          <span
            class="dot"
            :class="{ on: connected, warn: connectionState === 'reconnecting' }"
          />
          <n-text depth="3" style="font-size: 13px">
            <template v-if="connected">已连接</template>
            <template v-else-if="connectionState === 'reconnecting'">
              连接已断开，{{ reconnectInSeconds }} 秒后重连（第
              {{ reconnectAttempt }} 次）
            </template>
            <template v-else>连接中…</template>
          </n-text>
          <n-button
            v-if="connectionState === 'reconnecting'"
            size="tiny"
            quaternary
            type="primary"
            @click="reconnectNow"
          >
            立即重连
          </n-button>
        </n-space>
        <n-space align="center" :size="6">
          <n-switch v-model:value="autoScroll" size="small" />
          <n-text depth="3" style="font-size: 13px">自动滚动</n-text>
        </n-space>
        <n-space align="center" :size="6">
          <n-switch v-model:value="fold" size="small" />
          <n-text depth="3" style="font-size: 13px">合并进度</n-text>
        </n-space>
      </n-space>
      <n-space align="center" :size="8">
        <n-input
          v-model:value="query"
          size="small"
          clearable
          data-fp-search
          placeholder="搜索日志（输入即过滤，回车查服务器）"
          style="width: 300px; max-width: 60vw"
          @keyup.enter="searchOnServer"
          @keyup.esc="clearSearch"
          @clear="clearSearch"
        >
          <template #prefix>
            <n-icon><search-outline /></n-icon>
          </template>
        </n-input>
        <n-button
          size="small"
          :loading="searching"
          :disabled="!query.trim()"
          @click="searchOnServer"
        >
          服务器搜索
        </n-button>
        <n-text v-if="matchText" depth="3" style="font-size: 12.5px">
          {{ matchText }}
        </n-text>
        <n-button size="small" quaternary :disabled="!visibleLines.length" @click="copyVisible">
          复制
        </n-button>
        <n-button
          size="small"
          quaternary
          :disabled="!(searchResults ?? lines).length"
          @click="exportLogs"
        >
          导出日志
        </n-button>
        <n-button size="small" quaternary @click="clear">清空显示</n-button>
      </n-space>
    </div>
    <div v-if="activeProgress" class="log-progress-pin">
      <div class="log-progress-head">
        <span>{{ activeProgress.latest.label }}</span>
        <span class="log-progress-pct">
          {{ activeProgress.latest.percent.toFixed(1) }}%
        </span>
        <span v-if="progressDetail(activeProgress)" class="log-progress-detail">
          {{ progressDetail(activeProgress) }}
        </span>
      </div>
      <n-progress
        type="line"
        :percentage="activeProgress.latest.percent"
        :show-indicator="false"
        :height="6"
        processing
      />
    </div>
    <div class="log-wrap">
    <div
      ref="container"
      class="log-view mono"
      @scroll.passive="onScroll"
      @wheel.passive="onUserScrollIntent"
      @touchmove.passive="onUserScrollIntent"
    >
      <div v-if="visibleLines.length === 0" class="log-empty">
        {{
          query.trim()
            ? '没有匹配的日志行。'
            : '暂无日志。启动或更新实例后，输出会实时显示在这里。'
        }}
      </div>
      <template v-for="row in rows" :key="row.key">
        <div
          v-if="row.kind === 'line'"
          class="log-line"
          :class="[`lvl-${classifyLine(row.text)}`, { fresh: row.entry.fresh }]"
        >
          <span class="log-ts">{{ formatTime(row.entry.ts) }}</span>
          <span><template v-for="(seg, j) in highlightSegments(row.text, query)" :key="j"><mark v-if="seg.hit" class="log-hit">{{ seg.text }}</mark><template v-else>{{ seg.text }}</template></template></span>
        </div>
        <div v-else-if="row.kind === 'dup'" class="log-line log-folded" :class="`lvl-${classifyLine(row.text)}`">
          <span class="log-ts">{{ formatTime(row.entries[0].ts) }}</span>
          <span>{{ row.text }}</span>
          <button
            class="log-fold-badge"
            type="button"
            :title="expandedKeys.has(row.key) ? '收起' : '展开重复行'"
            @click="toggleExpanded(row.key)"
          >
            ×{{ row.entries.length }}
          </button>
          <div v-if="expandedKeys.has(row.key)" class="log-expanded">
            <div v-for="(entry, i) in row.entries" :key="i">
              <span class="log-ts">{{ formatTime(entry.ts) }}</span>{{ stripAnsi(entry.line) }}
            </div>
          </div>
        </div>
        <div v-else class="log-line log-progress-row">
          <span class="log-ts">{{ formatTime(row.lastTs) }}</span>
          <span class="log-progress-label">{{ row.latest.label }}</span>
          <span class="log-progress-bar">
            <n-progress
              type="line"
              :percentage="row.latest.percent"
              :show-indicator="false"
              :height="6"
              :processing="row.latest.percent < 100"
            />
          </span>
          <span class="log-progress-pct">{{ row.latest.percent.toFixed(1) }}%</span>
          <span v-if="progressDetail(row)" class="log-progress-detail">
            {{ progressDetail(row) }}
          </span>
          <button
            v-if="row.entries.length > 1"
            class="log-fold-badge"
            type="button"
            :title="expandedKeys.has(row.key) ? '收起' : '展开原始进度行'"
            @click="toggleExpanded(row.key)"
          >
            {{ expandedKeys.has(row.key) ? '收起' : '原始行' }}
          </button>
          <div v-if="expandedKeys.has(row.key)" class="log-expanded">
            <div v-for="(entry, i) in row.entries" :key="i">
              <span class="log-ts">{{ formatTime(entry.ts) }}</span>{{ stripAnsi(entry.line) }}
            </div>
          </div>
        </div>
      </template>
    </div>
    <n-button
      v-if="!atBottom"
      class="log-bottom-btn"
      size="small"
      type="primary"
      @click="goToBottom"
    >
      回到底部{{ paused ? '（已暂停滚动）' : '' }}
    </n-button>
    </div>
  </div>
</template>

<style scoped>
.log-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #c2c2c2;
  transition: background-color var(--fp-motion-base) var(--fp-ease-in-out);
}

.dot.on {
  background: #18a058;
  animation: fp-dot-pulse 2s var(--fp-ease-out) infinite;
}

.dot.warn {
  background: #f0a020;
  animation: fp-dot-pulse-warn 1.2s var(--fp-ease-out) infinite;
}

@media (max-width: 720px) {
  .log-toolbar {
    flex-direction: column;
    align-items: stretch;
    gap: 8px;
  }
  .log-view {
    height: 58vh;
    height: 58dvh;
  }
  .log-toolbar .n-input {
    width: 100% !important;
    max-width: 100% !important;
  }
}

.log-wrap {
  position: relative;
}

.log-bottom-btn {
  position: absolute;
  right: 12px;
  bottom: 12px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.35);
}

.log-view {
  height: 480px;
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
}

.log-line {
  white-space: pre-wrap;
  word-break: break-all;
  padding: 0 4px;
  margin: 0 -4px;
  border-radius: 3px;
  /* Skip off-screen lines: keeps 2000-line tails smooth on phones. */
  content-visibility: auto;
  contain-intrinsic-size: auto 20px;
}

.log-line.lvl-error {
  color: #ff9d9d;
  background: rgba(208, 48, 80, 0.12);
}
.log-line.lvl-warn {
  color: #ffd479;
}
.log-line.lvl-success {
  color: #7ee2a8;
  background: rgba(24, 160, 88, 0.14);
  font-weight: 600;
}
.log-line.lvl-chat {
  color: #9be7c4;
}
.log-line.lvl-system {
  color: #8ab4f8;
}
.log-line.lvl-noise {
  /* Known-harmless CS2 startup noise: muted so real errors stand out. */
  color: #767e8a;
}

.log-hit {
  background: #f0a020;
  color: #16181d;
  border-radius: 2px;
  padding: 0 1px;
}

@media (max-width: 720px) {
  .log-view {
    font-size: 11.5px;
    line-height: 1.5;
    padding: 10px;
  }
  .log-ts {
    margin-right: 6px;
  }
}

.log-line.fresh {
  animation: fp-line-in 600ms var(--fp-ease-out) both;
}

.log-ts {
  color: #7a828e;
  margin-right: 10px;
  user-select: none;
}

.log-empty {
  color: #7a828e;
  font-family: inherit;
}

.log-progress-pin {
  margin-bottom: 8px;
  padding: 8px 12px;
  border: 1px solid rgba(128, 128, 128, 0.25);
  border-radius: 6px;
  background: #16181d;
  color: #d6dae0;
  font-size: 12.5px;
}

.log-progress-head {
  display: flex;
  align-items: baseline;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 6px;
}

.log-progress-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  content-visibility: visible;
}

.log-progress-label {
  color: #8ab4f8;
  white-space: nowrap;
}

.log-progress-bar {
  flex: 1 1 140px;
  min-width: 100px;
  max-width: 360px;
}

.log-progress-pct {
  color: #7ee2a8;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.log-progress-detail {
  color: #9aa3ae;
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
}

.log-fold-badge {
  margin-left: 8px;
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
  vertical-align: baseline;
}

.log-expanded {
  flex-basis: 100%;
  margin: 4px 0 4px 18px;
  padding-left: 10px;
  border-left: 2px solid rgba(128, 128, 128, 0.3);
  color: #9aa3ae;
  font-size: 11.5px;
  max-height: 240px;
  overflow-y: auto;
  overscroll-behavior: contain;
}
@media (max-height: 500px) and (orientation: landscape) {
  .log-view {
    height: 62vh;
    height: 62dvh;
  }
}
@media (max-width: 720px) {
  .log-view {
    height: 58vh;
    height: 58dvh;
  }
}
</style>
