<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import {
  NButton,
  NConfigProvider,
  NDialogProvider,
  NGlobalStyle,
  NIcon,
  NLayout,
  NLayoutContent,
  NLayoutHeader,
  NMessageProvider,
  NSpace,
  NText,
  darkTheme,
  dateZhCN,
  useOsTheme,
  zhCN,
} from 'naive-ui'
import {
  ClipboardOutline,
  LogOutOutline,
  SettingsOutline,
} from '@vicons/ionicons5'
import { api, authState, panelState, type SystemInfo } from './api/client'

const osTheme = useOsTheme()
const theme = computed(() => (osTheme.value === 'dark' ? darkTheme : null))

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
  () => authState.authenticated && route.name !== 'login',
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
      systemTimer = window.setInterval(loadSystem, 10000)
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
          <n-layout-header v-if="showChrome" bordered class="app-header">
            <router-link to="/" class="brand">{{ panelState.name }}</router-link>
            <n-space align="center" :size="8">
              <n-text v-if="system" depth="3" class="system-info">
                v{{ system.version }} · 实例 {{ system.instances }} ·
                运行中 {{ system.running }}
              </n-text>
              <n-button
                size="small"
                quaternary
                :type="route.name === 'checklist' ? 'primary' : 'default'"
                @click="router.push('/checklist')"
              >
                <template #icon>
                  <n-icon><clipboard-outline /></n-icon>
                </template>
                部署检查
              </n-button>
              <n-button
                size="small"
                quaternary
                :type="route.name === 'settings' ? 'primary' : 'default'"
                @click="router.push('/settings')"
              >
                <template #icon>
                  <n-icon><settings-outline /></n-icon>
                </template>
                设置
              </n-button>
              <n-button size="small" quaternary @click="onLogout">
                <template #icon>
                  <n-icon><log-out-outline /></n-icon>
                </template>
                退出登录
              </n-button>
            </n-space>
          </n-layout-header>
          <n-layout-content
            class="app-content"
            :content-style="
              showChrome
                ? 'max-width: 1200px; margin: 0 auto; padding: 24px 20px 48px;'
                : 'height: 100%;'
            "
          >
            <router-view v-slot="{ Component, route: viewRoute }">
              <transition name="fp-page" mode="out-in">
                <component :is="Component" :key="viewRoute.fullPath" />
              </transition>
            </router-view>
          </n-layout-content>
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
</style>
