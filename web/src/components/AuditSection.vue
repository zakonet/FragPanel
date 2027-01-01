<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { NAlert, NButton, NCard, NEmpty, NSpace, NSpin, NTag, NText } from 'naive-ui'
import { api, type AuditEntry } from '../api/client'

const loading = ref(true)
const loadError = ref('')
const entries = ref<AuditEntry[]>([])

async function load() {
  loading.value = true
  try {
    entries.value = await api.audit(50)
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载审计日志失败'
  } finally {
    loading.value = false
  }
}

function timeText(value: string): string {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString()
}

onMounted(() => void load())
</script>

<template>
  <n-card size="small">
    <template #header>操作审计日志</template>
    <template #header-extra>
      <n-button size="small" quaternary :loading="loading" @click="load">刷新</n-button>
    </template>
    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
        <n-button size="small" quaternary type="primary" :loading="loading" @click="load">
          重试
        </n-button>
      </n-alert>
      <n-empty
        v-else-if="entries.length === 0"
        description="暂无审计记录。登录、启停实例等操作发生后会记录在这里。"
        style="padding: 24px 0"
      />
      <div v-else class="audit-list">
        <div v-for="(entry, index) in entries" :key="index" class="audit-row">
          <n-text depth="3" class="audit-time">{{ timeText(entry.time) }}</n-text>
          <n-space align="center" :size="6" class="audit-main">
            <n-tag size="small" :type="entry.result === 'ok' ? 'success' : 'error'" :bordered="false">
              {{ entry.action }}
            </n-tag>
            <span>{{ entry.actor }}<template v-if="entry.target"> → {{ entry.target }}</template></span>
            <n-text v-if="entry.detail" depth="3">{{ entry.detail }}</n-text>
            <n-text depth="3">{{ entry.ip }}</n-text>
          </n-space>
        </div>
      </div>
    </n-spin>
    <template #footer>
      记录登录、实例启停、命令与裁判操作、用户和设置变更；密码与令牌不会写入日志。
    </template>
  </n-card>
</template>

<style scoped>
.audit-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 420px;
  overflow-y: auto;
}
.audit-row {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: baseline;
}
.audit-time {
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.audit-main {
  min-width: 0;
  overflow-wrap: anywhere;
}
</style>
