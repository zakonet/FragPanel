<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NEmpty,
  NIcon,
  NSpace,
  NSpin,
  NTag,
  NText,
  useMessage,
} from 'naive-ui'
import { OpenOutline, RefreshOutline } from '@vicons/ionicons5'
import { roleAtLeast } from '../api/client'
import { featuresApi, type MarketplaceItem } from '../api/features'

const props = defineProps<{ instanceId: string }>()

const message = useMessage()

const items = ref<MarketplaceItem[]>([])
const loading = ref(true)
const loadError = ref('')
const installingKey = ref('')
const isAdmin = computed(() => roleAtLeast('admin'))
const updateCount = computed(
  () => items.value.filter((item) => item.updateAvailable).length,
)

async function load() {
  loading.value = true
  try {
    items.value = await featuresApi.marketplace(props.instanceId)
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载插件市场失败'
  } finally {
    loading.value = false
  }
}

async function install(item: MarketplaceItem) {
  installingKey.value = item.key
  try {
    await featuresApi.installMarketplace(props.instanceId, item.key)
    message.success(
      `${item.name} 安装任务已开始，进度见「插件」页签，完成后重启实例生效`,
    )
    await load()
  } catch (err) {
    message.error(err instanceof Error ? err.message : '安装失败')
  } finally {
    installingKey.value = ''
  }
}

watch(() => props.instanceId, load)
onMounted(load)
</script>

<template>
  <div>
    <div class="panel-head">
      <n-text depth="3" style="font-size: 13px">
        一键安装常用插件框架，并提醒可用更新。
        <template v-if="updateCount > 0">
          当前有 {{ updateCount }} 个更新可用。
        </template>
      </n-text>
      <n-button size="small" quaternary :loading="loading" @click="load">
        <template #icon>
          <n-icon><refresh-outline /></n-icon>
        </template>
        检查更新
      </n-button>
    </div>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
        <n-button size="small" quaternary type="primary" :loading="loading" @click="load">
          重试
        </n-button>
      </n-alert>
      <n-empty
        v-else-if="items.length === 0"
        description="市场暂无条目。"
        style="padding: 32px 0"
      />
      <div v-else class="market-list">
        <div v-for="item in items" :key="item.key" class="market-row">
          <div class="market-main">
            <n-space align="center" :size="8">
              <span class="market-name">{{ item.name }}</span>
              <n-tag v-if="item.installed" size="small" type="success" :bordered="false">
                已安装
              </n-tag>
              <n-tag
                v-if="item.updateAvailable"
                size="small"
                type="warning"
                :bordered="false"
              >
                有更新
              </n-tag>
              <a
                v-if="item.homepage"
                :href="item.homepage"
                target="_blank"
                rel="noopener noreferrer"
                class="market-home"
              >
                <n-icon size="14"><open-outline /></n-icon>
              </a>
            </n-space>
            <n-text depth="3" class="market-desc">{{ item.description }}</n-text>
            <n-text depth="3" class="market-meta">
              <template v-if="item.installedVersion">
                已装版本 <span class="mono">{{ item.installedVersion }}</span> ·
              </template>
              <template v-if="item.latestVersion">
                最新版本 <span class="mono">{{ item.latestVersion }}</span>
              </template>
              <template v-if="item.error">检查更新失败：{{ item.error }}</template>
            </n-text>
          </div>
          <n-button
            v-if="isAdmin && !item.key.startsWith('plugin:')"
            size="small"
            :type="item.updateAvailable ? 'primary' : 'default'"
            :loading="installingKey === item.key"
            @click="install(item)"
          >
            {{ item.installed ? (item.updateAvailable ? '更新' : '重新安装') : '安装' }}
          </n-button>
        </div>
      </div>
    </n-spin>
  </div>
</template>

<style scoped>
.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}

.market-list {
  display: flex;
  flex-direction: column;
}

.market-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 4px;
  border-bottom: 1px solid rgba(128, 128, 128, 0.18);
}

.market-row:last-child {
  border-bottom: none;
}

.market-main {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.market-name {
  font-weight: 600;
}

.market-desc {
  font-size: 13px;
}

.market-meta {
  font-size: 12.5px;
}

.market-home {
  display: inline-flex;
  color: inherit;
  opacity: 0.6;
}

.market-home:hover {
  opacity: 1;
}
</style>
