<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NEmpty,
  NForm,
  NFormItem,
  NIcon,
  NInput,
  NSelect,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
  NText,
  useMessage,
} from 'naive-ui'
import { AddOutline, TrashOutline } from '@vicons/ionicons5'
import { roleAtLeast, type InstanceStatus } from '../api/client'
import { useUndoable } from '../utils/undo'
import { featuresApi, type WorkshopItem, type WorkshopKind } from '../api/features'

const props = defineProps<{ instanceId: string; status: InstanceStatus }>()

const message = useMessage()
const undoable = useUndoable()

const items = ref<WorkshopItem[]>([])
const loading = ref(true)
const loadError = ref('')
const adding = ref(false)
const idError = ref('')
const canEdit = computed(() => roleAtLeast('operator'))

const form = reactive({
  workshopId: '',
  kind: 'map' as WorkshopKind,
  name: '',
  apply: true,
})

/** One-click workshop maps kept handy on the panel. */
const recommended = [
  {
    workshopId: '3837302572',
    name: 'Duel Arena | 1v1 Aim Map',
    description: '1v1 单挑图：AI 机器人、2v2、爬梯、擂台王、锦标赛',
  },
]

const kindOptions = [
  { label: '单张地图', value: 'map' },
  { label: '地图合集', value: 'collection' },
]

/** Accepts a bare ID or a Steam Workshop URL containing ?id=... */
function parseWorkshopId(raw: string): string {
  const trimmed = raw.trim()
  const match = trimmed.match(/[?&]id=(\d+)/)
  if (match) return match[1]
  return trimmed
}

async function load() {
  loading.value = true
  try {
    items.value = await featuresApi.listWorkshop(props.instanceId)
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载工坊订阅失败'
  } finally {
    loading.value = false
  }
}

async function addRecommended(entry: (typeof recommended)[number]) {
  form.workshopId = entry.workshopId
  form.kind = 'map'
  form.name = entry.name
  form.apply = true
  await add()
}

async function add() {
  const workshopId = parseWorkshopId(form.workshopId)
  if (!/^\d{1,20}$/.test(workshopId)) {
    idError.value = '请输入工坊 ID（纯数字）或工坊页面链接'
    return
  }
  idError.value = ''
  adding.value = true
  try {
    const result = await featuresApi.addWorkshop(props.instanceId, {
      workshopId,
      kind: form.kind,
      name: form.name.trim(),
      apply: form.apply,
    })
    items.value = result.items
    message.success(result.message || '已添加')
    form.workshopId = ''
    form.name = ''
  } catch (err) {
    message.error(err instanceof Error ? err.message : '添加失败')
  } finally {
    adding.value = false
  }
}

function onRemove(item: WorkshopItem) {
  // Delayed removal (downloaded map files are kept either way): undo toast
  // instead of a confirm dialog.
  const index = items.value.findIndex((entry) => entry.workshopId === item.workshopId)
  items.value = items.value.filter((entry) => entry.workshopId !== item.workshopId)
  undoable.schedule({
    label: `已移除工坊订阅「${item.name || item.workshopId}」`,
    execute: async () => {
      items.value = await featuresApi.removeWorkshop(props.instanceId, item.workshopId)
    },
    restore: () => {
      const next = [...items.value]
      next.splice(Math.min(index, next.length), 0, item)
      items.value = next
    },
    failureText: '移除失败，已恢复',
  })
}

watch(() => props.instanceId, load)
onMounted(load)
</script>

<template>
  <div>
    <n-text depth="3" style="font-size: 13px; display: block; margin-bottom: 14px">
      填 Steam 创意工坊地图 ID 或页面链接即可订阅。
      {{
        status === 'running'
          ? '实例运行中，添加后会立即通过 RCON 加载（首次需要下载地图），并写进启动参数，重启后自动恢复这张图。'
          : '实例未运行，添加后会写进启动参数，下次启动时自动加载，重启也会恢复。'
      }}
    </n-text>

    <n-form
      v-if="canEdit"
      inline
      label-placement="left"
      class="workshop-form"
      @submit.prevent="add"
    >
      <n-form-item
        label="工坊 ID / 链接"
        :validation-status="idError ? 'error' : undefined"
        :feedback="idError || undefined"
      >
        <n-input
          v-model:value="form.workshopId"
          clearable
          placeholder="例如 3070244462 或工坊链接"
          style="width: 280px; max-width: 80vw"
          @update:value="idError = ''"
          @keyup.enter="add"
        />
      </n-form-item>
      <n-form-item label="类型">
        <n-select
          v-model:value="form.kind"
          :options="kindOptions"
          style="width: 130px"
        />
      </n-form-item>
      <n-form-item label="备注名">
        <n-input
          v-model:value="form.name"
          placeholder="可选"
          style="width: 160px"
          @keyup.enter="add"
        />
      </n-form-item>
      <n-form-item label="立即应用">
        <n-switch v-model:value="form.apply" />
      </n-form-item>
      <n-form-item>
        <n-button type="primary" :loading="adding" @click="add">
          <template #icon>
            <n-icon><add-outline /></n-icon>
          </template>
          添加订阅
        </n-button>
      </n-form-item>
    </n-form>

    <div v-if="canEdit" class="recommended">
      <n-text depth="3" style="font-size: 13px">常用地图</n-text>
      <div v-for="entry in recommended" :key="entry.workshopId" class="workshop-row">
        <n-space align="center" :size="8">
          <span class="workshop-name">{{ entry.name }}</span>
          <n-text depth="3" style="font-size: 12.5px">{{ entry.description }}</n-text>
        </n-space>
        <n-button
          size="small"
          :loading="adding"
          :disabled="items.some((item) => item.workshopId === entry.workshopId)"
          @click="addRecommended(entry)"
        >
          {{
            items.some((item) => item.workshopId === entry.workshopId)
              ? '已添加'
              : '添加并加载'
          }}
        </n-button>
      </div>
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
        description="还没有订阅工坊地图。把工坊地图 ID 或页面链接填到上方即可添加。"
        style="padding: 32px 0"
      />
      <div v-else class="workshop-list">
        <div v-for="item in items" :key="item.workshopId" class="workshop-row">
          <n-space align="center" :size="8">
            <span class="workshop-name">{{ item.name || '未命名地图' }}</span>
            <n-tag size="small" :bordered="false">
              {{ item.kind === 'collection' ? '合集' : '地图' }}
            </n-tag>
            <a
              class="mono workshop-id"
              :href="`https://steamcommunity.com/sharedfiles/filedetails/?id=${item.workshopId}`"
              target="_blank"
              rel="noopener noreferrer"
            >
              {{ item.workshopId }}
            </a>
          </n-space>
          <n-button
            v-if="canEdit"
            size="small"
            quaternary
            type="error"
            @click="onRemove(item)"
          >
            <template #icon>
              <n-icon><trash-outline /></n-icon>
            </template>
            移除
          </n-button>
        </div>
      </div>
    </n-spin>
  </div>
</template>

<style scoped>
.workshop-form {
  flex-wrap: wrap;
  margin-bottom: 8px;
}

.workshop-list {
  display: flex;
  flex-direction: column;
}

.workshop-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 4px;
  border-bottom: 1px solid rgba(128, 128, 128, 0.18);
}

.workshop-row:last-child {
  border-bottom: none;
}

.workshop-name {
  font-weight: 600;
}

.workshop-id {
  font-size: 12.5px;
  opacity: 0.8;
}
</style>
