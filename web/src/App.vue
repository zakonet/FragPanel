<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import {
  NAlert,
  NButton,
  NConfigProvider,
  NDialogProvider,
  NGlobalStyle,
  NIcon,
  NLayout,
  NLayoutContent,
  NLayoutHeader,
  NMessageProvider,
  NModal,
  NPopconfirm,
  NSpace,
  NText,
  dateZhCN,
  zhCN,
} from 'naive-ui'
import {
  ClipboardOutline,
  ContrastOutline,
  LogOutOutline,
  MoonOutline,
  PeopleOutline,
  ServerOutline,
  SettingsOutline,
  SunnyOutline,
} from '@vicons/ionicons5'
import {
  ROLE_LABELS,
  api,
  authState,
  connectionState,
  panelState,
  roleAtLeast,
  type SystemInfo,
} from './api/client'
import UpdateBanner from './components/UpdateBanner.vue'
import {
  THEME_PREFERENCE_LABELS,
  cycleThemePreference,
  themePreference,
  usePanelTheme,
} from './utils/theme'

// 'auto' follows the OS; the header button cycles auto -> dark -> light and
// the choice persists in localStorage (see utils/theme.ts).
const { theme, isDark } = usePanelTheme()
const themeIcon = computed(() =>
  themePreference.value === 'auto'
    ? ContrastOutline
    : isDark.value
      ? MoonOutline
      : SunnyOutline,
)

// Align Naive UI's built-in transitions (modal/dialog/message/tabs/switch)
// with the panel motion system in style.css.
const themeOverrides = {
  common: {
    cubicBezierEaseInOut: 'cubic-bezier(0.4, 0, 0.2, 1)',
    cubicBezierEaseOut: 'cubic-bezier(0.22, 0.61, 0.21, 1)',
    cubicBezierEaseIn: 'cubic-bezier(0.4, 0, 1, 1)',
  },
}

const route = useRoute()
const router = useRouter()
const showChrome = computed(
  () =>
    authState.authenticated &&
    route.name !== 'login' &&
    route.name !== 'public-status',
)

const system = ref<SystemInfo | null>(null)
let systemTimer: number | undefined

async function loadSystem() {
  try {
    system.value = await api.system()
  } catch {
    system.value = null
  }
}

watch(
  showChrome,
  (show) => {
    window.clearInterval(systemTimer)
    if (show) {
      void loadSystem()
      systemTimer = window.setInterval(() => {
        if (!document.hidden) void loadSystem()
      }, 10000)
    }
  },
  { immediate: true },
)

watch(
  () => panelState.name,
  (name) => {
    document.title = `${name} — CS2 服务器管理`
  },
  { immediate: true },
)

onBeforeUnmount(() => window.clearInterval(systemTimer))

// --- Keyboard shortcuts -------------------------------------------------
// `/` focus search, `g` then i/c/u/s navigate, `?` help, Esc closes help.
// Never fires while typing in an input/textarea/select/contentEditable.
const showShortcuts = ref(false)
const navigating = ref(false)
let pendingG = 0
const GO_TARGETS: Record<string, string> = {
  i: '/',
  c: '/checklist',
  u: '/users',
  s: '/settings',
}

function isTypingTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  return (
    target.tagName === 'INPUT' ||
    target.tagName === 'TEXTAREA' ||
    target.tagName === 'SELECT' ||
    target.isContentEditable
  )
}

async function focusSearch() {
  const find = () =>
    document.querySelector<HTMLInputElement>('[data-fp-search] input, input[data-fp-search]')
  let input = find()
  if (!input && route.name !== 'instances') {
    await router.push('/')
    await nextTick()
    input = find()
  }
  input?.focus()
  input?.select()
}

function onKeydown(event: KeyboardEvent) {
  if (event.metaKey || event.ctrlKey || event.altKey) return
  if (event.key === 'Escape') {
    if (showShortcuts.value) showShortcuts.value = false
    return
  }
  if (isTypingTarget(event.target) || !showChrome.value) return
  if (event.key === '/') {
    event.preventDefault()
    void focusSearch()
  } else if (event.key === '?') {
    event.preventDefault()
    showShortcuts.value = true
  } else if (event.key === 'g') {
    pendingG = Date.now()
  } else if (pendingG && Date.now() - pendingG < 800 && GO_TARGETS[event.key]) {
    pendingG = 0
    void router.push(GO_TARGETS[event.key])
  } else {
    pendingG = 0
  }
}

// Thin progress bar while a lazy route chunk loads.
const removeBeforeGuard = router.beforeEach(() => {
  navigating.value = true
})
const removeAfterGuard = router.afterEach(() => {
  navigating.value = false
})
router.onError(() => {
  navigating.value = false
})

onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  removeBeforeGuard()
  removeAfterGuard()
})

async function onLogout() {
  await api.logout()
  await router.push({ name: 'login' })
}
</script>

<template>
  <n-config-provider
    :theme="theme"
    :theme-overrides="themeOverrides"
    :locale="zhCN"
    :date-locale="dateZhCN"
  >
    <n-global-style />
    <n-message-provider>
      <n-dialog-provider>
        <n-layout style="height: 100%">
          <div v-if="navigating" class="route-progress" aria-hidden="true" />
          <n-layout-header v-if="showChrome" bordered class="app-header">
            <span class="brand-wrap">
              <router-link to="/" class="brand">{{ panelState.name }}</router-link>
              <n-text v-if="system?.version" depth="3" class="brand-version">
                v{{ system.version }}
              </n-text>
            </span>
            <n-space align="center" :size="8">
              <n-text v-if="system" depth="3" class="system-info">
                实例 {{ system.instances }} · 运行中 {{ system.running }}
              </n-text>
              <n-button
                size="small"
                quaternary
                class="header-nav"
                :type="route.name === 'checklist' ? 'primary' : 'default'"
                @click="router.push('/checklist')"
              >
                <template #icon>
                  <n-icon><clipboard-outline /></n-icon>
                </template>
                <span class="nav-label">部署检查</span>
              </n-button>
              <n-button
                v-if="roleAtLeast('admin')"
                size="small"
                quaternary
                class="header-nav"
                :type="route.name === 'users' ? 'primary' : 'default'"
                @click="router.push('/users')"
              >
                <template #icon>
                  <n-icon><people-outline /></n-icon>
                </template>
                <span class="nav-label">用户</span>
              </n-button>
              <n-button
                size="small"
                quaternary
                class="header-nav"
                :type="route.name === 'settings' ? 'primary' : 'default'"
                @click="router.push('/settings')"
              >
                <template #icon>
                  <n-icon><settings-outline /></n-icon>
                </template>
                <span class="nav-label">设置</span>
              </n-button>
              <n-text v-if="authState.username" depth="3" class="system-info">
                {{ authState.username
                }}<template v-if="authState.role">
                  · {{ ROLE_LABELS[authState.role] }}</template
                >
              </n-text>
              <n-button
                size="small"
                quaternary
                :title="`主题：${THEME_PREFERENCE_LABELS[themePreference]}（点击切换）`"
                @click="cycleThemePreference"
              >
                <template #icon>
                  <n-icon><component :is="themeIcon" /></n-icon>
                </template>
                <span class="nav-label">{{ THEME_PREFERENCE_LABELS[themePreference] }}</span>
              </n-button>
              <n-popconfirm
                positive-text="退出"
                negative-text="取消"
                @positive-click="onLogout"
              >
                <template #trigger>
                  <n-button size="small" quaternary title="退出登录">
                    <template #icon>
                      <n-icon><log-out-outline /></n-icon>
                    </template>
                    <span class="nav-label">退出登录</span>
                  </n-button>
                </template>
                确定要退出登录吗？
              </n-popconfirm>
            </n-space>
          </n-layout-header>
          <n-layout-content
            class="app-content"
            :content-style="showChrome ? undefined : 'height: 100%;'"
            :content-class="showChrome ? 'app-content-inner' : undefined"
          >
            <n-alert
              v-if="showChrome && connectionState.offline"
              type="warning"
              :bordered="false"
              style="margin-bottom: 16px"
            >
              与面板服务器的连接已中断，正在自动重试；页面数据可能不是最新的。
            </n-alert>
            <update-banner v-if="showChrome" />
            <router-view v-slot="{ Component, route: viewRoute }">
              <transition name="fp-page" mode="out-in">
                <component :is="Component" :key="viewRoute.fullPath" />
              </transition>
            </router-view>
          </n-layout-content>
          <n-modal
            v-model:show="showShortcuts"
            preset="card"
            title="键盘快捷键"
            style="width: 420px; max-width: calc(100vw - 32px)"
          >
            <table class="shortcut-table">
              <tbody>
                <tr><td><kbd>/</kbd></td><td>聚焦实例搜索</td></tr>
                <tr><td><kbd>g</kbd> <kbd>i</kbd></td><td>实例列表</td></tr>
                <tr><td><kbd>g</kbd> <kbd>c</kbd></td><td>部署检查</td></tr>
                <tr><td><kbd>g</kbd> <kbd>u</kbd></td><td>用户（管理员）</td></tr>
                <tr><td><kbd>g</kbd> <kbd>s</kbd></td><td>设置</td></tr>
                <tr><td><kbd>?</kbd></td><td>打开本帮助</td></tr>
                <tr><td><kbd>Esc</kbd></td><td>关闭弹窗</td></tr>
              </tbody>
            </table>
            <n-text depth="3" style="font-size: 12.5px">
              在输入框中打字时快捷键不会触发。
            </n-text>
          </n-modal>

          <nav v-if="showChrome" class="bottom-nav" :class="{ dark: isDark }" aria-label="主导航">
            <button
              type="button"
              class="bottom-nav-item"
              :class="{ active: route.name === 'instances' || route.name === 'instance-detail' }"
              @click="router.push('/')"
            >
              <n-icon size="22"><server-outline /></n-icon>
              <span>实例</span>
            </button>
            <button
              type="button"
              class="bottom-nav-item"
              :class="{ active: route.name === 'checklist' }"
              @click="router.push('/checklist')"
            >
              <n-icon size="22"><clipboard-outline /></n-icon>
              <span>部署检查</span>
            </button>
            <button
              v-if="roleAtLeast('admin')"
              type="button"
              class="bottom-nav-item"
              :class="{ active: route.name === 'users' }"
              @click="router.push('/users')"
            >
              <n-icon size="22"><people-outline /></n-icon>
              <span>用户</span>
            </button>
            <button
              type="button"
              class="bottom-nav-item"
              :class="{ active: route.name === 'settings' }"
              @click="router.push('/settings')"
            >
              <n-icon size="22"><settings-outline /></n-icon>
              <span>设置</span>
            </button>
          </nav>
        </n-layout>
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<style scoped>
.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  height: 56px;
  animation: fp-fade var(--fp-motion-slow) var(--fp-ease-out) both;
}

.brand-wrap {
  display: inline-flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
}

.brand-version {
  font-size: 12.5px;
  white-space: nowrap;
}

.brand {
  font-size: 17px;
  font-weight: 600;
  color: inherit;
  text-decoration: none;
  letter-spacing: 0.2px;
  transition: opacity var(--fp-motion-fast) var(--fp-ease-in-out);
}

.brand:hover {
  opacity: 0.75;
}

.brand:active {
  opacity: 0.55;
}

.system-info {
  font-size: 13px;
  white-space: nowrap;
}

@media (max-width: 560px) {
  .system-info {
    display: none;
  }
}

/* Bottom navigation: phones only, thumb-reachable, safe-area aware. */
.bottom-nav {
  display: none;
}
@media (max-width: 720px) {
  .bottom-nav {
    position: fixed;
    left: 0;
    right: 0;
    bottom: 0;
    z-index: 1000;
    display: flex;
    padding: 4px max(8px, env(safe-area-inset-right, 0px))
      calc(4px + env(safe-area-inset-bottom, 0px))
      max(8px, env(safe-area-inset-left, 0px));
    background: rgba(255, 255, 255, 0.92);
    border-top: 1px solid rgba(128, 128, 128, 0.22);
    backdrop-filter: saturate(1.4) blur(12px);
    -webkit-backdrop-filter: saturate(1.4) blur(12px);
  }
  .bottom-nav.dark {
    background: rgba(24, 24, 28, 0.92);
  }
  .bottom-nav-item {
    flex: 1 1 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 2px;
    min-height: 52px;
    padding: 4px 2px;
    border: 0;
    border-radius: 10px;
    background: transparent;
    color: inherit;
    font-size: 11.5px;
    line-height: 1.2;
    cursor: pointer;
    touch-action: manipulation;
    opacity: 0.62;
    transition: opacity var(--fp-motion-fast) var(--fp-ease-in-out),
      background-color var(--fp-motion-fast) var(--fp-ease-in-out);
  }
  .bottom-nav-item.active {
    opacity: 1;
    color: #18a058;
    font-weight: 600;
  }
  .bottom-nav-item:active {
    background: rgba(128, 128, 128, 0.14);
  }
  /* Header keeps brand/theme/logout; page nav moves to the bottom bar. */
  .header-nav {
    display: none !important;
  }
}

/* Narrow screens: icon-only nav, brand truncates instead of pushing out. */
@media (max-width: 720px) {
  .app-header {
    padding: calc(env(safe-area-inset-top, 0px)) max(10px, env(safe-area-inset-right, 0px)) 0
      max(10px, env(safe-area-inset-left, 0px));
    height: calc(52px + env(safe-area-inset-top, 0px));
  }
  .nav-label {
    display: none;
  }
  .brand {
    max-width: 34vw;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .brand-version {
    display: none;
  }
}

.route-progress {
  position: fixed;
  inset: 0 0 auto 0;
  height: 2px;
  z-index: 3000;
  background: #18a058;
  transform-origin: left;
  animation: fp-route-progress 1.2s var(--fp-ease-out) infinite;
}
@keyframes fp-route-progress {
  0% { transform: scaleX(0); opacity: 1; }
  70% { transform: scaleX(0.85); opacity: 1; }
  100% { transform: scaleX(1); opacity: 0.4; }
}

.shortcut-table {
  width: 100%;
  border-collapse: collapse;
  margin-bottom: 12px;
  font-size: 13.5px;
}
.shortcut-table td {
  padding: 6px 4px;
}
.shortcut-table td:first-child {
  width: 110px;
  white-space: nowrap;
}
.shortcut-table kbd {
  font-family: ui-monospace, Menlo, Consolas, monospace;
  font-size: 12px;
  padding: 1px 6px;
  border: 1px solid rgba(128, 128, 128, 0.4);
  border-bottom-width: 2px;
  border-radius: 4px;
}
@media (max-height: 500px) and (orientation: landscape) and (max-width: 960px) {
  .app-header { height: calc(44px + env(safe-area-inset-top, 0px)); }
  .bottom-nav-item { min-height: 44px; flex-direction: row; gap: 6px; font-size: 12.5px; }
}
</style>
