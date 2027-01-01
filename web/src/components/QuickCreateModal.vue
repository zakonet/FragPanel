<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NCheckbox,
  NDescriptions,
  NDescriptionsItem,
  NForm,
  NFormItem,
  NIcon,
  NInput,
  NInputNumber,
  NModal,
  NSpace,
  NStep,
  NSteps,
  NText,
  useMessage,
} from 'naive-ui'
import { OpenOutline } from '@vicons/ionicons5'
import {
  api,
  isJobBusy,
  type Instance,
  type SteamCmdStatus,
} from '../api/client'
import SetupFields from './SetupFields.vue'
import SteamCmdCard from './SteamCmdCard.vue'
import {
  defaultSetupForm,
  modeLabel,
  toSetupInput,
  type SetupFormModel,
} from './setupModel'

const props = defineProps<{ show: boolean }>()
const emit = defineEmits<{
  'update:show': [show: boolean]
  created: [instance: Instance]
}>()

const message = useMessage()

const step = ref(1)
const submitting = ref(false)
const error = ref('')
const install = ref(true)
const steamcmd = ref<SteamCmdStatus | null>(null)
const steamcmdKnown = ref(false)

const basic = reactive({ name: '', dir: '', port: 27015 as number | null })
const setup = reactive<SetupFormModel>(defaultSetupForm())

watch(
  () => props.show,
  (show) => {
    if (!show) return
    step.value = 1
    error.value = ''
    install.value = true
    basic.name = ''
    basic.dir = ''
    basic.port = 27015
    Object.assign(setup, defaultSetupForm())
    steamcmd.value = null
    steamcmdKnown.value = false
    void loadSteamCmd()
  },
)

async function loadSteamCmd() {
  try {
    steamcmd.value = await api.steamcmd()
    steamcmdKnown.value = true
  } catch {
    steamcmdKnown.value = false
  }
}

function onSteamCmdStatus(status: SteamCmdStatus | null) {
  if (status) {
    steamcmd.value = status
    steamcmdKnown.value = true
  }
}

/** Installing CS2 needs SteamCMD; block submit until it is ready. */
const steamcmdBlocking = computed(
  () =>
    install.value &&
    steamcmdKnown.value &&
    (!steamcmd.value?.installed ||
      steamcmd.value.missing32BitLibs ||
      isJobBusy(steamcmd.value.state)),
)

function validateStep(current: number): string {
  if (current === 1) {
    if (!basic.name.trim()) return '请输入实例名称'
    if (!basic.dir.trim()) return '请输入安装目录'
    if (!basic.port || basic.port < 1 || basic.port > 65535) {
      return '端口需在 1–65535 之间'
    }
  }
  if (current === 2) {
    if (!setup.hostname.trim()) return '请输入服务器名称'
    if (!setup.maxPlayers || setup.maxPlayers < 1 || setup.maxPlayers > 64) {
      return '最大人数需在 1–64 之间'
    }
    if (!setup.rconPassword) return '请设置 RCON 密码'
  }
  return ''
}

function onNext() {
  const problem = validateStep(step.value)
  if (problem) {
    message.warning(problem)
    return
  }
  if (step.value === 1 && !setup.hostname) {
    setup.hostname = basic.name.trim()
  }
  if (step.value === 3) void loadSteamCmd()
  step.value += 1
}

async function onSubmit() {
  for (const current of [1, 2]) {
    const problem = validateStep(current)
    if (problem) {
      step.value = current
      message.warning(problem)
      return
    }
  }
  submitting.value = true
  error.value = ''
  try {
    const setupInput = toSetupInput(setup)
    const created = await api.quickCreate({
      name: basic.name.trim(),
      dir: basic.dir.trim(),
      port: basic.port ?? 27015,
      executable: '',
      args: [],
      steamcmdPath: 'steamcmd',
      ...setupInput,
      install: install.value,
    })
    emit('created', created)
    emit('update:show', false)
  } catch (err) {
    error.value = err instanceof Error ? err.message : '创建失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    title="快速创建服务器"
    style="width: 640px; max-width: calc(100vw - 32px)"
    :mask-closable="!submitting"
    @update:show="emit('update:show', $event)"
  >
    <n-steps :current="step" size="small" style="margin-bottom: 24px">
      <n-step title="基本信息" />
      <n-step title="服务器设置" />
      <n-step title="GSLT" />
      <n-step title="确认" />
    </n-steps>

    <n-alert v-if="error" type="error" :bordered="false" style="margin-bottom: 16px">
      {{ error }}
    </n-alert>

    <n-form
      :key="step"
      class="fp-fade-enter"
      :model="step === 1 ? basic : setup"
      label-placement="left"
      label-width="110"
      require-mark-placement="right-hanging"
    >
      <template v-if="step === 1">
        <n-form-item label="名称" path="name">
          <n-input v-model:value="basic.name" placeholder="例如 match-1" />
        </n-form-item>
        <n-form-item label="安装目录" path="dir">
          <n-input
            v-model:value="basic.dir"
            class="mono"
            placeholder="/var/lib/fragpanel/match-1"
          />
        </n-form-item>
        <n-form-item label="端口" path="port">
          <n-input-number
            v-model:value="basic.port"
            :min="1"
            :max="65535"
            style="width: 180px"
          />
        </n-form-item>
        <n-text depth="3" style="font-size: 13px">
          目录不存在时会自动创建。已有实例装好 CS2 时，新实例自动共用游戏文件、秒开不重复下载（配置与插件仍独立）；第一个实例才需要下载数十 GB。
        </n-text>
      </template>

      <setup-fields v-else-if="step === 2" :model="setup" :show-gslt="false" />

      <template v-else-if="step === 3">
        <n-text depth="2" style="display: block; margin-bottom: 12px; line-height: 1.7">
          GSLT（游戏服务器登录令牌）让服务器能出现在公开列表中，并与你的
          Steam 账号绑定。在 Steam 官方页面创建令牌时，App ID 填
          <span class="mono">730</span>（CS2），备注随意，生成后把令牌粘贴到下面。
          没有令牌也可以先跳过，之后在实例编辑或自动配置里补上。
        </n-text>
        <n-button
          tag="a"
          href="https://steamcommunity.com/dev/managegameservers"
          target="_blank"
          rel="noopener noreferrer"
          style="margin-bottom: 16px"
        >
          <template #icon>
            <n-icon><open-outline /></n-icon>
          </template>
          打开 Steam 令牌管理页
        </n-button>
        <n-form-item label="GSLT" path="gslt">
          <n-input
            v-model:value="setup.gslt"
            class="mono"
            placeholder="可留空跳过"
          />
        </n-form-item>
      </template>

      <template v-else>
        <n-descriptions :column="2" label-placement="left" responsive="screen">
          <n-descriptions-item label="实例名称">{{ basic.name }}</n-descriptions-item>
          <n-descriptions-item label="端口">
            <span class="mono">{{ basic.port }}</span>
          </n-descriptions-item>
          <n-descriptions-item label="安装目录" :span="2">
            <span class="mono">{{ basic.dir }}</span>
          </n-descriptions-item>
          <n-descriptions-item label="服务器名称">
            {{ setup.hostname }}
          </n-descriptions-item>
          <n-descriptions-item label="地图 / 模式">
            <span class="mono">{{ setup.map }}</span>
            · {{ modeLabel(setup.mode) }} · {{ setup.maxPlayers }} 人
          </n-descriptions-item>
          <n-descriptions-item label="服务器密码">
            {{ setup.serverPassword ? '已设置' : '无（公开）' }}
          </n-descriptions-item>
          <n-descriptions-item label="GSLT">
            {{ setup.gslt.trim() ? '已填写' : '未填写' }}
          </n-descriptions-item>
          <n-descriptions-item label="VAC">
            {{ setup.vac ? '开启' : '关闭（-insecure）' }}
          </n-descriptions-item>
        </n-descriptions>

        <n-checkbox v-model:checked="install" style="margin: 16px 0 12px">
          创建后立即一键安装 CS2（通过 SteamCMD 下载服务端文件）
        </n-checkbox>

        <template v-if="install">
          <n-alert
            v-if="
              steamcmdKnown &&
              steamcmd?.installed &&
              !steamcmd.missing32BitLibs &&
              !isJobBusy(steamcmd.state)
            "
            type="success"
            :bordered="false"
          >
            SteamCMD 已就绪（<span class="mono">{{ steamcmd.path }}</span>），
            创建后将自动开始下载，进度见实例日志。
          </n-alert>
          <template v-else>
            <n-alert type="warning" :bordered="false" style="margin-bottom: 12px">
              {{
                steamcmdKnown
                  ? steamcmd?.missing32BitLibs
                    ? '服务器缺少 32 位运行库，SteamCMD 跑不起来，按下方提示安装后刷新。'
                    : '安装 CS2 需要先装好 SteamCMD，装好后即可继续创建。'
                  : '未能确认 SteamCMD 状态；如尚未安装，请先在下方或设置页安装。'
              }}
            </n-alert>
            <steam-cmd-card @status="onSteamCmdStatus" />
          </template>
        </template>
        <n-text v-else depth="3" style="display: block; font-size: 13px">
          只创建实例并生成配置文件，之后可在实例详情里点「更新」安装游戏文件。
        </n-text>
      </template>
    </n-form>

    <template #footer>
      <div class="wizard-foot">
        <n-button :disabled="submitting" @click="emit('update:show', false)">
          取消
        </n-button>
        <n-space :size="8">
          <n-button v-if="step > 1" :disabled="submitting" @click="step -= 1">
            上一步
          </n-button>
          <n-button v-if="step < 4" type="primary" @click="onNext">
            {{ step === 3 && !setup.gslt.trim() ? '跳过' : '下一步' }}
          </n-button>
          <n-button
            v-else
            type="primary"
            :loading="submitting"
            :disabled="steamcmdBlocking"
            @click="onSubmit"
          >
            {{ install ? '创建并安装' : '创建' }}
          </n-button>
        </n-space>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.wizard-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
</style>
