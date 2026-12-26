<template>
  <n-config-provider :theme="theme" :theme-overrides="themeOverrides">
    <n-message-provider>
      <n-dialog-provider>
        <router-view />

        <div
          v-if="showSupportBanner"
          class="support-banner"
          role="note"
        >
          <span class="support-banner-copy">
            <HeartOutline />
            <span>
              <button type="button" class="support-banner-link" @click="support.open()">支持作者</button><span class="support-banner-note support-note-desktop">（不支持也不影响使用）</span><span class="support-banner-note support-note-mobile">，不支持也不影响使用</span>
            </span>
          </span>
          <span class="support-banner-actions">
            <button type="button" class="memo-icon-btn" title="关闭" aria-label="关闭支持提示" @click="support.dismissBanner()">
              <CloseOutline />
            </button>
          </span>
        </div>

        <button
          v-if="showSupportFab"
          type="button"
          class="support-fab"
          aria-label="支持作者"
          title="支持作者"
          @click="support.open()"
        >
          <HeartOutline />
        </button>

        <SupportModal />
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<script setup lang="ts">
import { computed, watch, onMounted } from 'vue'
import { NConfigProvider, NMessageProvider, NDialogProvider } from 'naive-ui'
import { useRoute } from 'vue-router'
import { darkTheme } from 'naive-ui'
import { HeartOutline, CloseOutline } from '@vicons/ionicons5'
import { useThemeStore } from '@/stores/theme'
import { useAuthStore } from '@/stores/auth'
import { useSupportStore } from '@/stores/support'
import SupportModal from '@/components/SupportModal.vue'

const route = useRoute()
const themeStore = useThemeStore()
const authStore = useAuthStore()
const support = useSupportStore()
const theme = computed(() => (themeStore.darkMode ? darkTheme : null))

const fontFamily = '"MiSans", "HarmonyOS Sans SC", "PingFang SC", "SF Pro Text", -apple-system, BlinkMacSystemFont, system-ui, sans-serif'
const lightOverrides = {
  common: {
    primaryColor: '#2f6bff',
    primaryColorHover: '#255cd9',
    primaryColorPressed: '#1f55d8',
    primaryColorSuppl: '#6b94ff',
    infoColor: '#2f6bff',
    successColor: '#12a39a',
    warningColor: '#e69228',
    errorColor: '#e5484d',
    bodyColor: '#eef2f9',
    cardColor: '#ffffff',
    modalColor: '#ffffff',
    popoverColor: '#ffffff',
    borderColor: '#e2e8f1',
    dividerColor: '#e2e8f1',
    hoverColor: '#f6f8fc',
    pressedColor: '#eaf0f8',
    textColorBase: '#111a2b',
    textColor1: '#111a2b',
    textColor2: '#58657a',
    textColor3: '#8a95a8',
    borderRadius: '12px',
    borderRadiusSmall: '9px',
    fontFamily,
  },
  Button: { borderRadiusMedium: '12px', borderRadiusSmall: '10px', fontWeight: '650', heightMedium: '40px' },
  Input: { borderRadius: '14px', color: '#f6f8fc', colorFocus: '#ffffff', border: '1px solid #e2e8f1', borderFocus: '1px solid #2f6bff', boxShadowFocus: '0 0 0 4px rgba(47, 107, 255, 0.13)', heightMedium: '42px' },
  Card: { borderRadius: '24px', color: '#ffffff', borderColor: '#e2e8f1' },
  Pagination: { itemBorderRadius: '10px' },
}
const darkOverrides = {
  common: {
    primaryColor: '#7ba5ff',
    primaryColorHover: '#90b3ff',
    primaryColorPressed: '#6b94ff',
    primaryColorSuppl: '#7ba5ff',
    infoColor: '#7ba5ff',
    successColor: '#63d9cf',
    warningColor: '#f2ae55',
    errorColor: '#ff7b7f',
    bodyColor: '#080d16',
    cardColor: '#0f1623',
    modalColor: '#0f1623',
    popoverColor: '#131d2d',
    borderColor: '#263246',
    dividerColor: '#263246',
    hoverColor: '#131d2d',
    pressedColor: '#192536',
    textColorBase: '#f3f6fb',
    textColor1: '#f3f6fb',
    textColor2: '#a8b3c6',
    textColor3: '#728097',
    borderRadius: '12px',
    borderRadiusSmall: '9px',
    fontFamily,
  },
  Button: { borderRadiusMedium: '12px', borderRadiusSmall: '10px', fontWeight: '650', heightMedium: '40px' },
  Input: { borderRadius: '14px', color: '#131d2d', colorFocus: '#0f1623', border: '1px solid #263246', borderFocus: '1px solid #7ba5ff', boxShadowFocus: '0 0 0 4px rgba(123, 165, 255, 0.16)', heightMedium: '42px' },
  Card: { borderRadius: '24px', color: '#0f1623', borderColor: '#263246' },
  Pagination: { itemBorderRadius: '10px' },
}
const themeOverrides = computed(() => (themeStore.darkMode ? darkOverrides : lightOverrides) as any)

watch(
  () => themeStore.darkMode,
  (dark) => {
    document.documentElement.classList.toggle('dark', dark)
    document.querySelector('meta[name="theme-color"]')?.setAttribute('content', dark ? '#080d16' : '#eef2f9')
  },
  { immediate: true },
)

// 支持作者仅对超级管理员且仅在首页显示：横幅、悬浮入口和自动弹窗都不进入编辑页/管理员页。
const isHomePage = computed(() => route.name === 'Home' || route.path === '/')
const showSupportUI = computed(
  () => isHomePage.value && authStore.isAuthenticated && authStore.user?.is_admin === true,
)
const showSupportBanner = computed(() => showSupportUI.value && support.bannerVisible && !support.donateSupported)
const showSupportFab = computed(() => showSupportUI.value && !showSupportBanner.value)

// 登录后（含刷新时已持有会话）初始化一次：拉取版本并调度弹窗/横幅；离开首页立即关闭并取消定时器。
let supportInited = false
watch(showSupportUI, (visible) => {
  if (visible) {
    if (!supportInited) {
      supportInited = true
      void support.init(true, () => showSupportUI.value)
    } else {
      support.schedulePrompt()
    }
  } else if (supportInited) {
    support.closeForRoute()
  }
})

onMounted(() => {
  authStore.checkAuth()
})
</script>