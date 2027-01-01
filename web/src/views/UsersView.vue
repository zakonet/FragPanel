<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NEmpty,
  NForm,
  NFormItem,
  NIcon,
  NInput,
  NList,
  NListItem,
  NModal,
  NSelect,
  NSpace,
  NSpin,
  NTag,
  NText,
  useDialog,
  useMessage,
  type FormInst,
  type FormRules,
} from 'naive-ui'
import { AddOutline, RefreshOutline } from '@vicons/ionicons5'
import {
  ROLE_LABELS,
  ROLE_OPTIONS,
  api,
  authState,
  type PanelUser,
  type Role,
} from '../api/client'

const message = useMessage()
const dialog = useDialog()

const users = ref<PanelUser[]>([])
const loading = ref(true)
const loadError = ref('')
const busyUsername = ref('')

const adminCount = computed(
  () => users.value.filter((user) => user.role === 'admin').length,
)

const ROLE_TAG_TYPE: Record<Role, 'error' | 'warning' | 'default'> = {
  admin: 'error',
  operator: 'warning',
  viewer: 'default',
}

const ROLE_HINTS: Record<Role, string> = {
  admin: '全部权限，含用户管理与面板设置',
  operator: '启停实例、RCON、编辑配置、插件启停',
  viewer: '只读查看，可改自己的密码',
}

async function load() {
  loading.value = true
  try {
    users.value = await api.listUsers()
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载用户失败'
  } finally {
    loading.value = false
  }
}

function isSelf(user: PanelUser): boolean {
  return user.username === authState.username
}

function isLastAdmin(user: PanelUser): boolean {
  return user.role === 'admin' && adminCount.value <= 1
}

// ---- create / edit modal ----
const showModal = ref(false)
const editing = ref<PanelUser | null>(null)
const saving = ref(false)
const formError = ref('')
const formRef = ref<FormInst | null>(null)
const form = reactive({
  username: '',
  password: '',
  confirm: '',
  role: 'viewer' as Role,
})

const modalTitle = computed(() =>
  editing.value ? `编辑用户 ${editing.value.username}` : '新建用户',
)

function passwordBytes(value: string): number {
  return new TextEncoder().encode(value).length
}

const rules: FormRules = {
  username: [
    {
      required: true,
      pattern: /^[A-Za-z0-9_.-]{1,32}$/,
      message: '1–32 位字母、数字、_、. 或 -',
      trigger: ['input', 'blur'],
    },
  ],
  password: [
    {
      validator: (_rule, value: string) => {
        if (editing.value && !value) return true
        const bytes = passwordBytes(value ?? '')
        return bytes >= 6 && bytes <= 72
      },
      message: '密码需为 6–72 字节',
      trigger: ['input', 'blur'],
    },
  ],
  confirm: [
    {
      validator: (_rule, value: string) => value === form.password,
      message: '两次输入的密码不一致',
      trigger: ['input', 'blur'],
    },
  ],
}

function openCreate() {
  editing.value = null
  form.username = ''
  form.password = ''
  form.confirm = ''
  form.role = 'viewer'
  formError.value = ''
  showModal.value = true
}

function openEdit(user: PanelUser) {
  editing.value = user
  form.username = user.username
  form.password = ''
  form.confirm = ''
  form.role = user.role
  formError.value = ''
  showModal.value = true
}

async function onSave() {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  saving.value = true
  formError.value = ''
  try {
    if (editing.value) {
      const input: { role?: Role; password?: string } = {}
      if (form.role !== editing.value.role) input.role = form.role
      if (form.password) input.password = form.password
      if (input.role === undefined && input.password === undefined) {
        formError.value = '没有要保存的修改'
        return
      }
      const updated = await api.updateUser(editing.value.username, input)
      if (isSelf(updated)) authState.role = updated.role
      message.success(
        input.password
          ? `已保存 ${updated.username}，其其他登录会话已失效`
          : `已保存 ${updated.username}`,
      )
    } else {
      const created = await api.createUser({
        username: form.username.trim(),
        password: form.password,
        role: form.role,
      })
      message.success(`用户 ${created.username} 已创建，可直接用该用户名登录`)
    }
    showModal.value = false
    await load()
  } catch (err) {
    formError.value = err instanceof Error ? err.message : '保存失败'
  } finally {
    saving.value = false
  }
}

function onDelete(user: PanelUser) {
  dialog.warning({
    title: `删除用户 ${user.username}？`,
    content: '该账号会被立即删除，其登录会话同时失效，此操作不可撤销。',
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      busyUsername.value = user.username
      try {
        await api.deleteUser(user.username)
        message.success(`用户 ${user.username} 已删除`)
        await load()
      } catch (err) {
        message.error(err instanceof Error ? err.message : '删除失败')
      } finally {
        busyUsername.value = ''
      }
    },
  })
}

onMounted(() => void load())
</script>

<template>
  <div>
    <div class="page-head fp-enter">
      <div>
        <h2 class="page-title">用户管理</h2>
        <n-text depth="3">
          管理员可新建账号并分配角色；最后一个管理员不能被降级或删除。
        </n-text>
      </div>
      <n-space :size="8">
        <n-button size="small" :disabled="loading" @click="load">
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          刷新
        </n-button>
        <n-button size="small" type="primary" @click="openCreate">
          <template #icon>
            <n-icon><add-outline /></n-icon>
          </template>
          新建用户
        </n-button>
      </n-space>
    </div>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
        <n-button size="small" quaternary type="primary" @click="load">
          重试
        </n-button>
      </n-alert>

      <n-card v-else size="small" class="fp-enter">
        <n-empty
          v-if="!loading && users.length === 0"
          description="暂无用户。新建账号后，对方即可用该用户名登录面板。"
          style="padding: 32px 0"
        >
          <template #extra>
            <n-button type="primary" size="small" @click="openCreate">
              新建用户
            </n-button>
          </template>
        </n-empty>
        <n-list v-else class="fp-stagger">
          <n-list-item v-for="user in users" :key="user.username">
            <div class="user-row">
              <div class="user-main">
                <span class="user-name mono">{{ user.username }}</span>
                <n-tag size="small" :type="ROLE_TAG_TYPE[user.role]">
                  {{ ROLE_LABELS[user.role] }}
                </n-tag>
                <n-tag v-if="isSelf(user)" size="small" type="info">
                  当前账号
                </n-tag>
                <n-text depth="3" class="user-hint">
                  {{ ROLE_HINTS[user.role] }}
                </n-text>
              </div>
              <n-space :size="8" :wrap="false">
                <n-button size="small" @click="openEdit(user)">
                  编辑 / 重置密码
                </n-button>
                <n-button
                  size="small"
                  type="error"
                  ghost
                  :disabled="isSelf(user) || isLastAdmin(user)"
                  :loading="busyUsername === user.username"
                  :title="
                    isSelf(user)
                      ? '不能删除当前账号'
                      : isLastAdmin(user)
                        ? '不能删除最后一个管理员'
                        : undefined
                  "
                  @click="onDelete(user)"
                >
                  删除
                </n-button>
              </n-space>
            </div>
          </n-list-item>
        </n-list>
      </n-card>
    </n-spin>

    <n-modal
      v-model:show="showModal"
      preset="card"
      :title="modalTitle"
      style="width: 480px; max-width: calc(100vw - 32px)"
      :mask-closable="!saving"
    >
      <n-alert
        v-if="formError"
        type="error"
        :bordered="false"
        style="margin-bottom: 16px"
      >
        {{ formError }}
      </n-alert>
      <n-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-placement="left"
        label-width="96"
        require-mark-placement="right-hanging"
      >
        <n-form-item label="用户名" path="username">
          <n-input
            v-model:value="form.username"
            class="mono"
            :disabled="editing !== null"
            placeholder="1–32 位字母、数字、_、. 或 -"
          />
        </n-form-item>
        <n-form-item label="角色" path="role">
          <n-select v-model:value="form.role" :options="ROLE_OPTIONS" />
        </n-form-item>
        <n-form-item
          :label="editing ? '重置密码' : '密码'"
          path="password"
        >
          <n-input
            v-model:value="form.password"
            type="password"
            show-password-on="click"
            :placeholder="editing ? '留空不修改' : '6–72 字节'"
          />
        </n-form-item>
        <n-form-item label="确认密码" path="confirm">
          <n-input
            v-model:value="form.confirm"
            type="password"
            show-password-on="click"
            :placeholder="editing ? '留空不修改' : '再次输入密码'"
            @keyup.enter="onSave"
          />
        </n-form-item>
      </n-form>
      <n-text v-if="editing" depth="3" class="modal-note">
        重置密码后该用户在其他设备上的登录会失效；改自己的角色或密码时当前会话保留。
      </n-text>
      <template #footer>
        <n-space justify="end">
          <n-button :disabled="saving" @click="showModal = false">
            取消
          </n-button>
          <n-button type="primary" :loading="saving" @click="onSave">
            {{ editing ? '保存' : '创建' }}
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<style scoped>
.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 20px;
}

.page-title {
  margin: 0 0 4px;
  font-size: 20px;
  font-weight: 600;
}

.user-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.user-main {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  min-width: 0;
}

.user-name {
  font-weight: 600;
}

.user-hint {
  font-size: 13px;
}

.modal-note {
  display: block;
  font-size: 13px;
  line-height: 1.6;
}
</style>
