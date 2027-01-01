<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  NAlert,
  NButton,
  NForm,
  NFormItem,
  NIcon,
  NInput,
  NInputNumber,
  NModal,
  NSpace,
  NSwitch,
  NText,
  useDialog,
  useMessage,
} from 'naive-ui'
import {
  CopyOutline,
  DownloadOutline,
  FolderOpenOutline,
} from '@vicons/ionicons5'
import { roleAtLeast, type Instance } from '../api/client'
import { featuresApi, type InstanceBackup } from '../api/features'

const props = defineProps<{ instance: Instance }>()
const emit = defineEmits<{ restored: [instance: Instance] }>()

const router = useRouter()
const message = useMessage()
const dialog = useDialog()

const isAdmin = computed(() => roleAtLeast('admin'))

// --- Clone ---------------------------------------------------------------
const showClone = ref(false)
const cloning = ref(false)
const cloneForm = reactive({
  name: '',
  dir: '',
  port: null as number | null,
  copyConfigFiles: true,
  copyPlugins: false,
})

function openClone() {
  cloneForm.name = `${props.instance.name} 副本`
  cloneForm.dir = `${props.instance.dir}-copy`
  cloneForm.port = null
  cloneForm.copyConfigFiles = true
  cloneForm.copyPlugins = false
  showClone.value = true
}

async function clone() {
  cloning.value = true
  try {
    const created = await featuresApi.cloneInstance(props.instance.id, {
      name: cloneForm.name.trim() || undefined,
      dir: cloneForm.dir.trim() || undefined,
      port: cloneForm.port ?? undefined,
      copyConfigFiles: cloneForm.copyConfigFiles,
      copyPlugins: cloneForm.copyPlugins,
    })
    message.success(`已克隆为「${created.name}」（端口 ${created.port}）`)
    showClone.value = false
    await router.push(`/instances/${created.id}`)
  } catch (err) {
    message.error(err instanceof Error ? err.message : '克隆失败')
  } finally {
    cloning.value = false
  }
}

// --- Backup / restore ------------------------------------------------------
const downloading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)
const restoreMode = ref<'import' | 'restore'>('import')

async function download() {
  downloading.value = true
  try {
    await featuresApi.downloadBackup(props.instance.id, props.instance.name)
    message.success('备份已下载。文件包含 RCON 密码和 GSLT，请妥善保管')
  } catch (err) {
    message.error(err instanceof Error ? err.message : '下载备份失败')
  } finally {
    downloading.value = false
  }
}

function pickFile(mode: 'import' | 'restore') {
  restoreMode.value = mode
  fileInput.value?.click()
}

async function onFileChosen(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  let backup: InstanceBackup
  try {
    backup = JSON.parse(await file.text()) as InstanceBackup
    if (backup.version !== 1 || !backup.instance) throw new Error('格式不正确')
  } catch {
    message.error('不是有效的 FragPanel 备份文件')
    return
  }
  if (restoreMode.value === 'import') {
    dialog.info({
      title: '从备份新建实例',
      content: `将用备份「${backup.instance.name}」新建一个实例（目录加 -restored 后缀，端口自动找空闲）。游戏文件不在备份里，新实例需要重新下载或指向已有目录。`,
      positiveText: '新建',
      negativeText: '取消',
      onPositiveClick: async () => {
        try {
          const created = await featuresApi.importBackup({ backup })
          message.success(`已新建实例「${created.name}」`)
          await router.push(`/instances/${created.id}`)
        } catch (err) {
          message.error(err instanceof Error ? err.message : '导入失败')
        }
      },
    })
  } else {
    dialog.warning({
      title: '恢复到当前实例',
      content: `将把备份的配置和 cfg 文件覆盖到「${props.instance.name}」（保留当前安装目录）。实例必须处于停止状态。`,
      positiveText: '恢复',
      negativeText: '取消',
      onPositiveClick: async () => {
        try {
          const restored = await featuresApi.restoreBackup(
            props.instance.id,
            backup,
          )
          emit('restored', restored)
          message.success('已恢复，启动后生效')
        } catch (err) {
          message.error(err instanceof Error ? err.message : '恢复失败')
        }
      },
    })
  }
}
</script>

<template>
  <div>
    <n-alert v-if="!isAdmin" type="info" :bordered="false">
      克隆与备份恢复需要管理员权限。
    </n-alert>
    <template v-else>
      <n-text depth="3" style="font-size: 13px; display: block; margin-bottom: 12px">
        克隆会复制实例配置（GSLT 会清空，需为新实例单独申请），可选复制 cfg
        配置文件和插件；游戏本体不会复制，新实例首次启动前需要下载。
        备份包含实例配置、cfg 文件、定时任务和工坊订阅。
      </n-text>
      <n-space :size="8" :wrap="true">
        <n-button size="small" type="primary" @click="openClone">
          <template #icon>
            <n-icon><copy-outline /></n-icon>
          </template>
          克隆实例
        </n-button>
        <n-button size="small" :loading="downloading" @click="download">
          <template #icon>
            <n-icon><download-outline /></n-icon>
          </template>
          下载配置备份
        </n-button>
        <n-button size="small" @click="pickFile('import')">
          <template #icon>
            <n-icon><folder-open-outline /></n-icon>
          </template>
          从备份新建实例
        </n-button>
        <n-button
          size="small"
          :disabled="instance.status !== 'stopped'"
          @click="pickFile('restore')"
        >
          <template #icon>
            <n-icon><folder-open-outline /></n-icon>
          </template>
          恢复备份到本实例
        </n-button>
      </n-space>
      <input
        ref="fileInput"
        type="file"
        accept="application/json,.json"
        style="display: none"
        @change="onFileChosen"
      />
    </template>

    <n-modal
      v-model:show="showClone"
      preset="card"
      title="克隆实例"
      style="width: 520px; max-width: calc(100vw - 32px)"
      :mask-closable="!cloning"
    >
      <n-form label-placement="left" label-width="110">
        <n-form-item label="新实例名称">
          <n-input v-model:value="cloneForm.name" />
        </n-form-item>
        <n-form-item label="安装目录">
          <n-input v-model:value="cloneForm.dir" />
        </n-form-item>
        <n-form-item label="端口">
          <n-input-number
            v-model:value="cloneForm.port"
            :min="1"
            :max="65535"
            placeholder="留空自动找空闲端口"
            style="width: 100%"
          />
        </n-form-item>
        <n-form-item label="复制 cfg 配置">
          <n-switch v-model:value="cloneForm.copyConfigFiles" />
        </n-form-item>
        <n-form-item label="复制插件">
          <n-switch v-model:value="cloneForm.copyPlugins" />
        </n-form-item>
      </n-form>
      <n-text depth="3" style="font-size: 12.5px">
        GSLT 不会复制（同一令牌不能两台服务器共用），克隆后在新实例里填新的。
      </n-text>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showClone = false">取消</n-button>
          <n-button type="primary" :loading="cloning" :disabled="cloning" @click="clone">
            克隆
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>
