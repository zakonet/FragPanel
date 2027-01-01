<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NEmpty,
  NIcon,
  NInput,
  NModal,
  NSpace,
  NSpin,
  NTag,
  NText,
  useMessage,
} from 'naive-ui'
import { OpenOutline, RefreshOutline, SearchOutline, StarOutline } from '@vicons/ionicons5'
import { roleAtLeast } from '../api/client'
import {
  featuresApi,
  type MarketplaceItem,
  type PluginDetail,
  type RecommendedPlugin,
  type SearchPlugin,
} from '../api/features'

const props = defineProps<{ instanceId: string }>()
const message = useMessage()

const items = ref<MarketplaceItem[]>([])
const loading = ref(true)
const loadError = ref('')
const installingKey = ref('')
const isAdmin = computed(() => roleAtLeast('admin'))
const updateCount = computed(() => items.value.filter((i) => i.updateAvailable).length)

const query = ref('')
const searching = ref(false)
const searchError = ref('')
const results = ref<SearchPlugin[]>([])
const recommended = ref<RecommendedPlugin[]>([])
const searched = ref(false)

const detail = ref<PluginDetail | null>(null)
const detailLoading = ref(false)
const showDetail = ref(false)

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

async function search() {
  searching.value = true
  searchError.value = ''
  try {
    const body = await featuresApi.searchMarketplace(props.instanceId, query.value.trim())
    results.value = body.items ?? []
    recommended.value = body.recommended ?? []
    searched.value = true
  } catch (err) {
    searchError.value = err instanceof Error ? err.message : '搜索失败'
  } finally {
    searching.value = false
  }
}

async function install(item: MarketplaceItem) {
  installingKey.value = item.key
  try {
    await featuresApi.installMarketplace(props.instanceId, item.key)
    message.success(`${item.name} 安装任务已开始，进度见「插件」页签，完成后重启实例生效`)
    await load()
  } catch (err) {
    message.error(err instanceof Error ? err.message : '安装失败')
  } finally {
    installingKey.value = ''
  }
}

async function installRepo(repo: string, name: string) {
  installingKey.value = repo
  try {
    await featuresApi.installMarketplaceRepo(props.instanceId, repo)
    message.success(`${name} 安装任务已开始（含依赖），进度见「插件」页签，完成后重启实例生效`)
  } catch (err) {
    message.error(err instanceof Error ? err.message : '安装失败')
  } finally {
    installingKey.value = ''
  }
}

async function openDetail(repo: string) {
  showDetail.value = true
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await featuresApi.marketplaceDetail(props.instanceId, repo)
  } catch (err) {
    message.error(err instanceof Error ? err.message : '获取详情失败')
    showDetail.value = false
  } finally {
    detailLoading.value = false
  }
}

watch(() => props.instanceId, () => { load(); search() })
onMounted(() => { load(); search() })
</script>

<template>
  <div>
    <div class="panel-head">
      <n-text depth="3" style="font-size: 13px">
        先装框架，再搜插件一键安装。
        <template v-if="updateCount > 0">当前有 {{ updateCount }} 个更新可用。</template>
      </n-text>
      <n-button size="small" quaternary :loading="loading" @click="load">
        <template #icon><n-icon><refresh-outline /></n-icon></template>
        检查更新
      </n-button>
    </div>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
        <n-button size="small" quaternary type="primary" @click="load">重试</n-button>
      </n-alert>
      <div v-else class="market-list">
        <div v-for="item in items" :key="item.key" class="market-row">
          <div class="market-main">
            <n-space align="center" :size="8">
              <span class="market-name">{{ item.name }}</span>
              <n-tag v-if="item.installed" size="small" type="success" :bordered="false">已安装</n-tag>
              <n-tag v-if="item.updateAvailable" size="small" type="warning" :bordered="false">有更新</n-tag>
              <a v-if="item.homepage" :href="item.homepage" target="_blank" rel="noopener noreferrer" class="market-home">
                <n-icon size="14"><open-outline /></n-icon>
              </a>
            </n-space>
            <n-text depth="3" class="market-desc">{{ item.description }}</n-text>
            <n-text depth="3" class="market-meta">
              <template v-if="item.installedVersion">已装 <span class="mono">{{ item.installedVersion }}</span> · </template>
              <template v-if="item.latestVersion">最新 <span class="mono">{{ item.latestVersion }}</span></template>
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

    <div class="search-bar">
      <n-input
        v-model:value="query"
        placeholder="搜索 CounterStrikeSharp 插件，如 admin / retakes / match"
        clearable
        @keyup.enter="search"
      >
        <template #prefix><n-icon><search-outline /></n-icon></template>
      </n-input>
      <n-button type="primary" :loading="searching" @click="search">搜索</n-button>
    </div>
    <n-text depth="3" class="hint">
      {{ query.trim() ? '搜索结果（GitHub topic:counterstrikesharp，按 star 排序）' : '推荐榜（GitHub star 排序）· 下方精选含依赖自动安装' }}
    </n-text>

    <n-alert v-if="searchError" type="error" :bordered="false" style="margin-top: 10px">
      {{ searchError }}
      <n-button size="small" quaternary type="primary" @click="search">重试</n-button>
    </n-alert>

    <template v-if="!query.trim() && recommended.length">
      <div class="market-list">
        <div v-for="p in recommended" :key="p.repo" class="market-row">
          <div class="market-main">
            <n-space align="center" :size="8">
              <span class="market-name">{{ p.name }}</span>
              <n-tag size="small" type="info" :bordered="false">精选推荐</n-tag>
              <n-text depth="3" class="mono market-meta">{{ p.repo }}</n-text>
            </n-space>
            <n-text depth="3" class="market-desc">{{ p.description }}</n-text>
            <n-text v-if="p.note" depth="3" class="market-meta">{{ p.note }}</n-text>
          </div>
          <n-space :size="8">
            <n-button size="small" quaternary @click="openDetail(p.repo)">详情</n-button>
            <n-button
              v-if="isAdmin"
              size="small"
              type="primary"
              :loading="installingKey === p.repo"
              @click="installRepo(p.repo, p.name)"
            >安装</n-button>
          </n-space>
        </div>
      </div>
    </template>

    <n-spin :show="searching">
      <n-empty
        v-if="searched && !searching && results.length === 0 && !searchError"
        description="没搜到插件，换个关键词试试。"
        style="padding: 32px 0"
      />
      <div v-else class="market-list">
        <div v-for="p in results" :key="p.repo" class="market-row">
          <div class="market-main">
            <n-space align="center" :size="8">
              <span class="market-name">{{ p.name }}</span>
              <n-tag v-if="p.installed" size="small" type="success" :bordered="false">已安装</n-tag>
              <n-tag v-if="p.recommended" size="small" type="info" :bordered="false">精选</n-tag>
              <n-text depth="3" class="market-meta star">
                <n-icon size="13"><star-outline /></n-icon> {{ p.stars }}
              </n-text>
              <a :href="p.homepage" target="_blank" rel="noopener noreferrer" class="market-home">
                <n-icon size="14"><open-outline /></n-icon>
              </a>
            </n-space>
            <n-text depth="3" class="market-desc">{{ p.description || '（无介绍）' }}</n-text>
            <n-text depth="3" class="market-meta mono">{{ p.repo }}</n-text>
          </div>
          <n-space :size="8">
            <n-button size="small" quaternary @click="openDetail(p.repo)">详情</n-button>
            <n-button
              v-if="isAdmin"
              size="small"
              :type="p.installed ? 'default' : 'primary'"
              :loading="installingKey === p.repo"
              @click="installRepo(p.repo, p.name)"
            >{{ p.installed ? '更新/重装' : '安装' }}</n-button>
          </n-space>
        </div>
      </div>
    </n-spin>

    <n-modal v-model:show="showDetail" preset="card" title="插件详情" style="max-width: 640px">
      <n-spin :show="detailLoading">
        <div v-if="detail" class="detail">
          <n-space align="center" :size="8">
            <span class="market-name">{{ detail.repo }}</span>
            <n-tag size="small" :bordered="false">{{ detail.version }}</n-tag>
            <a :href="detail.homepage" target="_blank" rel="noopener noreferrer" class="market-home">
              <n-icon size="14"><open-outline /></n-icon>
            </a>
          </n-space>
          <n-text depth="3" class="market-meta">
            安装包：{{ detail.assets.map((a) => a.name).join('、') || '无' }}
          </n-text>
          <pre v-if="detail.notes" class="notes">{{ detail.notes }}</pre>
          <n-button
            v-if="isAdmin"
            type="primary"
            :loading="installingKey === detail.repo"
            @click="installRepo(detail.repo, detail.repo)"
          >一键安装 {{ detail.version }}</n-button>
        </div>
      </n-spin>
    </n-modal>
  </div>
</template>

<style scoped>
.panel-head { display: flex; align-items: center; justify-content: space-between; gap: 16px; flex-wrap: wrap; margin-bottom: 14px; }
.search-bar { display: flex; gap: 10px; margin: 18px 0 8px; }
.hint { font-size: 12.5px; }
.market-list { display: flex; flex-direction: column; }
.market-row { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 14px 4px; border-bottom: 1px solid rgba(128,128,128,.18); }
.market-row:last-child { border-bottom: none; }
.market-main { display: flex; flex-direction: column; gap: 4px; min-width: 0; }
.market-name { font-weight: 600; }
.market-desc { font-size: 13px; }
.market-meta { font-size: 12.5px; }
.market-home { display: inline-flex; color: inherit; opacity: .6; }
.market-home:hover { opacity: 1; }
.star { display: inline-flex; align-items: center; gap: 3px; }
.detail { display: flex; flex-direction: column; gap: 12px; }
.notes { white-space: pre-wrap; word-break: break-word; font-size: 12.5px; max-height: 300px; overflow: auto; margin: 0; }
@media (max-width: 720px) {
  .market-row { align-items: flex-start; }
}
</style>
