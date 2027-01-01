<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  NAlert,
  NButton,
  NEmpty,
  NIcon,
  NInput,
  NList,
  NListItem,
  NSpace,
  NSpin,
  NText,
  useDialog,
  useMessage,
} from 'naive-ui'
import { RefreshOutline, SaveOutline } from '@vicons/ionicons5'
import { api, type ConfigFile } from '../api/client'

const props = defineProps<{ instanceId: string }>()

const message = useMessage()
const dialog = useDialog()

const files = ref<ConfigFile[]>([])
const loadingList = ref(true)
const loadingContent = ref(false)
const saving = ref(false)
const listError = ref('')
const selectedPath = ref<string | null>(null)
const content = ref('')
const savedContent = ref('')

const dirty = computed(
  () => selectedPath.value !== null && content.value !== savedContent.value,
)

function formatSize(size: number): string {
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
  return `${(size / 1024 / 1024).toFixed(1)} MB`
}

async function loadList() {
  loadingList.value = true
  try {
    files.value = await api.listFiles(props.instanceId)
    listError.value = ''
  } catch (err) {
    // Distinct from "no config files": an outage must not read as empty.
    listError.value = err instanceof Error ? err.message : '加载文件列表失败'
  } finally {
    loadingList.value = false
  }
}

async function openFile(path: string) {
  loadingContent.value = true
  try {
    const body = await api.getFile(props.instanceId, path)
    selectedPath.value = body.path
    content.value = body.content
    savedContent.value = body.content
  } catch (err) {
    message.error(err instanceof Error ? err.message : '读取文件失败')
  } finally {
    loadingContent.value = false
  }
}

function onSelect(path: string) {
  if (path === selectedPath.value) return
  if (!dirty.value) {
    void openFile(path)
    return
  }
  dialog.warning({
    title: '放弃未保存的修改',
    content: `「${selectedPath.value}」有未保存的修改，切换文件将丢失这些修改。`,
    positiveText: '放弃修改',
    negativeText: '继续编辑',
    onPositiveClick: () => openFile(path),
  })
}

function onReload() {
  if (!selectedPath.value) return
  if (!dirty.value) {
    void openFile(selectedPath.value)
    return
  }
  dialog.warning({
    title: '放弃未保存的修改',
    content: `「${selectedPath.value}」有未保存的修改，重新读取将丢失这些修改。`,
    positiveText: '放弃修改',
    negativeText: '继续编辑',
    onPositiveClick: () => openFile(selectedPath.value as string),
  })
}

async function onSave() {
  if (!selectedPath.value || !dirty.value || saving.value) return
  saving.value = true
  try {
    await api.putFile(props.instanceId, selectedPath.value, content.value)
    savedContent.value = content.value
    message.success(`已保存 ${selectedPath.value}`)
    void loadList()
  } catch (err) {
    message.error(err instanceof Error ? err.message : '保存失败')
  } finally {
    saving.value = false
  }
}

// Ctrl/Cmd+S saves instead of the browser's save-page dialog — the reflex
// every config editor trains.
function onKeydown(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 's') {
    if (!selectedPath.value) return
    event.preventDefault()
    void onSave()
  }
}

onMounted(() => {
  void loadList()
  window.addEventListener('keydown', onKeydown)
})
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <div class="files-layout">
    <div class="files-side">
      <div class="files-side-head">
        <n-text strong>配置文件</n-text>
        <n-button size="small" quaternary :loading="loadingList" @click="loadList">
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          刷新
        </n-button>
      </div>
      <n-spin :show="loadingList">
        <n-alert v-if="listError" type="error" :bordered="false">
          {{ listError }}
          <n-button
            size="small"
            quaternary
            type="primary"
            :loading="loadingList"
            @click="loadList"
          >
            重试
          </n-button>
        </n-alert>
        <n-empty
          v-else-if="!loadingList && files.length === 0"
          description="没有找到 .cfg / .txt / .json 配置文件。先更新安装游戏文件，或确认安装目录正确。"
          size="small"
          style="padding: 32px 8px"
        />
        <n-list v-else hoverable clickable bordered class="fp-stagger">
          <n-list-item
            v-for="file in files"
            :key="file.path"
            :class="{ selected: file.path === selectedPath }"
            @click="onSelect(file.path)"
          >
            <div class="file-row">
              <span class="mono file-path" :title="file.path">{{ file.path }}</span>
              <n-text depth="3" style="font-size: 12px; white-space: nowrap">
                {{ formatSize(file.size) }}
              </n-text>
            </div>
          </n-list-item>
        </n-list>
      </n-spin>
    </div>

    <div class="files-main">
      <div class="files-main-head">
        <span v-if="selectedPath" class="mono file-title">
          {{ selectedPath }}
          <n-text v-if="dirty" type="warning" style="font-size: 12px">
            未保存
          </n-text>
        </span>
        <n-text v-else depth="3">从左侧选择一个文件开始编辑</n-text>
        <n-space :size="8">
          <n-button
            size="small"
            :disabled="!selectedPath || loadingContent"
            :title="dirty ? '重新读取会丢弃未保存的修改' : undefined"
            @click="onReload"
          >
            重新读取
          </n-button>
          <n-button
            size="small"
            type="primary"
            :disabled="!dirty"
            :loading="saving"
            title="保存（Ctrl / Cmd + S）"
            @click="onSave"
          >
            <template #icon>
              <n-icon><save-outline /></n-icon>
            </template>
            保存
          </n-button>
        </n-space>
      </div>
      <n-spin :show="loadingContent">
        <n-input
          v-model:value="content"
          type="textarea"
          class="mono editor"
          :disabled="!selectedPath"
          :autosize="false"
          placeholder="选择配置文件后，内容会显示在这里"
          spellcheck="false"
        />
      </n-spin>
      <n-text depth="3" style="font-size: 12px">
        保存后通常需要重启服务器或执行 exec 对应配置才生效。编辑时按
        Ctrl / Cmd + S 可快速保存。
      </n-text>
    </div>
  </div>
</template>

<style scoped>
.files-layout {
  display: flex;
  gap: 20px;
  align-items: flex-start;
}

.files-side {
  flex: 0 0 320px;
  min-width: 0;
}

.files-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.files-side-head,
.files-main-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 10px;
  min-height: 28px;
}

.file-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.file-path {
  font-size: 12.5px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-title {
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

:deep(.n-list-item.selected) {
  background: rgba(24, 160, 88, 0.08);
}

.editor :deep(textarea) {
  height: 460px;
  font-size: 13px;
  line-height: 1.6;
  white-space: pre;
  overflow: auto;
}

@media (max-width: 820px) {
  .files-layout {
    flex-direction: column;
  }

  .files-side {
    flex: none;
    width: 100%;
  }
}
</style>
