<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NEmpty,
  NIcon,
  NList,
  NListItem,
  NProgress,
  NSpin,
  NText,
  useMessage,
} from 'naive-ui'
import {
  CheckmarkCircle,
  CloseCircle,
  CopyOutline,
  RefreshOutline,
  Warning,
} from '@vicons/ionicons5'
import { api, type ChecklistItem, type ChecklistStatus } from '../api/client'

const message = useMessage()

const items = ref<ChecklistItem[]>([])
const loading = ref(true)
const refreshing = ref(false)
const loadError = ref('')

const okCount = computed(
  () => items.value.filter((item) => item.status === 'ok').length,
)
const warnCount = computed(
  () => items.value.filter((item) => item.status === 'warn').length,
)
const failCount = computed(
  () => items.value.filter((item) => item.status === 'fail').length,
)
const passPercent = computed(() =>
  items.value.length === 0
    ? 0
    : Math.round((okCount.value / items.value.length) * 100),
)
const progressStatus = computed(() =>
  failCount.value > 0 ? 'error' : warnCount.value > 0 ? 'warning' : 'success',
)

const STATUS_ICON: Record<ChecklistStatus, typeof CheckmarkCircle> = {
  ok: CheckmarkCircle,
  warn: Warning,
  fail: CloseCircle,
}

const STATUS_COLOR: Record<ChecklistStatus, string> = {
  ok: '#18a058',
  warn: '#f0a020',
  fail: '#d03050',
}

async function load(silent = false) {
  if (silent) {
    refreshing.value = true
  } else {
    loading.value = true
  }
  try {
    items.value = await api.checklist()
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载检查清单失败'
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

onMounted(() => void load())

interface HintPart {
  text: string
  code: boolean
}

/**
 * Split a hint into plain text and copyable command parts. Backtick-quoted
 * segments count as commands; a hint that is itself a shell command (starts
 * with a known tool or contains a pipe/chain) is treated as one command.
 */
function hintParts(hint: string): HintPart[] {
  if (hint.includes('`')) {
    return hint
      .split(/`([^`]+)`/)
      .map((text, i) => ({ text, code: i % 2 === 1 }))
      .filter((part) => part.text !== '')
  }
  const trimmed = hint.trim()
  const looksLikeCommand =
    /^(sudo\s+)?(apt|apt-get|dpkg|systemctl|service|chmod|chown|mkdir|cd|export|ulimit|sysctl|ufw|iptables|firewall-cmd|steamcmd|\.\/|\/)/.test(
      trimmed,
    ) || /\s(&&|\|\||\|)\s/.test(trimmed)
  return [{ text: hint, code: looksLikeCommand }]
}

async function copyText(text: string) {
  try {
    // Clipboard API needs a secure context; panels are often plain HTTP on
    // the LAN, so fall back to a temporary textarea + execCommand.
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      const textarea = document.createElement('textarea')
      textarea.value = text
      textarea.style.position = 'fixed'
      textarea.style.opacity = '0'
      document.body.appendChild(textarea)
      textarea.select()
      const ok = document.execCommand('copy')
      document.body.removeChild(textarea)
      if (!ok) throw new Error('copy failed')
    }
    message.success('已复制')
  } catch {
    message.error('复制失败，请手动选中复制')
  }
}
</script>

<template>
  <div>
    <div class="checklist-head fp-enter">
      <div>
        <h2 class="checklist-title">部署检查</h2>
        <n-text depth="3">
          检查这台机器是否满足运行 CS2 服务器的条件；有问题的项目会给出处理办法。
        </n-text>
      </div>
      <n-button
        size="small"
        :loading="refreshing"
        :disabled="loading"
        @click="load(true)"
      >
        <template #icon>
          <n-icon><refresh-outline /></n-icon>
        </template>
        重新检查
      </n-button>
    </div>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        <div class="checklist-error">
          <span>{{ loadError }}</span>
          <n-button size="small" @click="load()">重试</n-button>
        </div>
      </n-alert>

      <template v-else-if="!loading">
        <n-card
          v-if="items.length > 0"
          size="small"
          class="fp-enter"
          style="margin-bottom: 16px; --fp-delay: 60ms"
        >
          <div class="checklist-summary">
            <span class="summary-count">
              {{ okCount }}/{{ items.length }} 通过
            </span>
            <n-text v-if="warnCount > 0" type="warning">
              {{ warnCount }} 项警告
            </n-text>
            <n-text v-if="failCount > 0" type="error">
              {{ failCount }} 项未通过
            </n-text>
            <n-text v-if="warnCount === 0 && failCount === 0" type="success">
              全部通过，可以开始部署
            </n-text>
          </div>
          <n-progress
            type="line"
            :percentage="passPercent"
            :status="progressStatus"
            :show-indicator="false"
            :height="6"
            style="margin-top: 10px"
          />
        </n-card>

        <n-empty
          v-if="items.length === 0"
          description="暂无检查项目"
          style="padding: 48px 0"
        />

        <n-list v-else bordered class="fp-stagger checklist-list">
          <n-list-item v-for="item in items" :key="item.id">
            <div class="checklist-item">
              <n-icon
                :size="22"
                :color="STATUS_COLOR[item.status]"
                class="checklist-icon"
              >
                <component :is="STATUS_ICON[item.status]" />
              </n-icon>
              <div class="checklist-body">
                <div class="checklist-label">{{ item.label }}</div>
                <n-text v-if="item.detail" depth="3" class="checklist-detail">
                  {{ item.detail }}
                </n-text>
                <div v-if="item.hint" class="checklist-hint">
                  <template
                    v-for="(part, i) in hintParts(item.hint)"
                    :key="i"
                  >
                    <span v-if="part.code" class="hint-command">
                      <code class="mono">{{ part.text }}</code>
                      <n-button
                        size="tiny"
                        quaternary
                        title="复制命令"
                        @click="copyText(part.text)"
                      >
                        <template #icon>
                          <n-icon><copy-outline /></n-icon>
                        </template>
                        复制
                      </n-button>
                    </span>
                    <span v-else>{{ part.text }}</span>
                  </template>
                </div>
              </div>
            </div>
          </n-list-item>
        </n-list>
      </template>
    </n-spin>
  </div>
</template>

<style scoped>
.checklist-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 20px;
}

.checklist-title {
  margin: 0 0 4px;
  font-size: 22px;
  font-weight: 600;
}

.checklist-error {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.checklist-summary {
  display: flex;
  align-items: baseline;
  gap: 14px;
  flex-wrap: wrap;
}

.summary-count {
  font-size: 16px;
  font-weight: 600;
}

.checklist-item {
  display: flex;
  gap: 12px;
  align-items: flex-start;
}

.checklist-icon {
  flex-shrink: 0;
  margin-top: 1px;
}

.checklist-body {
  min-width: 0;
}

.checklist-label {
  font-weight: 500;
  line-height: 1.5;
}

.checklist-detail {
  display: block;
  font-size: 13px;
  line-height: 1.6;
  word-break: break-word;
}

.checklist-hint {
  margin-top: 6px;
  font-size: 13px;
  line-height: 1.7;
  word-break: break-word;
}

.hint-command {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  vertical-align: middle;
}

.hint-command code {
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(128, 128, 128, 0.16);
  font-size: 12.5px;
  word-break: break-all;
}
</style>
