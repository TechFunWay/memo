<template>
  <n-config-provider :theme="theme" :theme-overrides="themeOverrides">
    <n-message-provider>
      <n-dialog-provider>
        <router-view />

        <SupportModal v-if="authStore.isSuperAdmin" />
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<script setup lang="ts">
import { computed, watch, onMounted } from 'vue'
import { NConfigProvider, NMessageProvider, NDialogProvider } from 'naive-ui'
import { useRoute } from 'vue-router'
import { darkTheme } from 'naive-ui'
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
const lightQinglanOverrides = {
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
  Input: { borderRadius: '12px', color: '#f6f8fc', colorFocus: '#ffffff', border: '1px solid #e2e8f1', borderFocus: '1px solid #2f6bff', boxShadowFocus: '0 0 0 4px rgba(47, 107, 255, 0.13)', heightMedium: '42px' },
  Card: { borderRadius: '20px', color: '#ffffff', borderColor: '#e2e8f1' },
  Pagination: { itemBorderRadius: '10px' },
}
const darkQinglanOverrides = {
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
  Input: { borderRadius: '12px', color: '#131d2d', colorFocus: '#0f1623', border: '1px solid #263246', borderFocus: '1px solid #7ba5ff', boxShadowFocus: '0 0 0 4px rgba(73, 126, 255, 0.16)', heightMedium: '42px' },
  Card: { borderRadius: '20px', color: '#0f1623', borderColor: '#263246' },
  Pagination: { itemBorderRadius: '10px' },
}
const lightPaperOverrides = {
  common: {
    primaryColor: '#b7462a',
    primaryColorHover: '#9c3a22',
    primaryColorPressed: '#85301c',
    primaryColorSuppl: '#d9775a',
    infoColor: '#b7462a',
    successColor: '#2f6b57',
    warningColor: '#b7812e',
    errorColor: '#b23b3b',
    bodyColor: '#ece5d8',
    cardColor: '#fffdf8',
    modalColor: '#fffdf8',
    popoverColor: '#fffdf8',
    borderColor: '#e6dccb',
    dividerColor: '#e6dccb',
    hoverColor: '#f5eee2',
    pressedColor: '#ede3d2',
    textColorBase: '#211c16',
    textColor1: '#211c16',
    textColor2: '#5f5547',
    textColor3: '#978b7a',
    borderRadius: '12px',
    borderRadiusSmall: '9px',
    fontFamily,
  },
  Button: { borderRadiusMedium: '12px', borderRadiusSmall: '10px', fontWeight: '650', heightMedium: '40px' },
  Input: { borderRadius: '12px', color: '#f5eee2', colorFocus: '#fffdf8', border: '1px solid #e6dccb', borderFocus: '1px solid #b7462a', boxShadowFocus: '0 0 0 4px rgba(183, 70, 42, 0.12)', heightMedium: '42px' },
  Card: { borderRadius: '20px', color: '#fffdf8', borderColor: '#e6dccb' },
  Pagination: { itemBorderRadius: '10px' },
}
const darkPaperOverrides = {
  common: {
    primaryColor: '#e07a57',
    primaryColorHover: '#eb8f70',
    primaryColorPressed: '#d46a47',
    primaryColorSuppl: '#e07a57',
    infoColor: '#e07a57',
    successColor: '#7bb59d',
    warningColor: '#e0ae62',
    errorColor: '#ef7c72',
    bodyColor: '#15120e',
    cardColor: '#1f1a14',
    modalColor: '#1f1a14',
    popoverColor: '#262017',
    borderColor: '#352c21',
    dividerColor: '#352c21',
    hoverColor: '#272017',
    pressedColor: '#30271c',
    textColorBase: '#f5eee3',
    textColor1: '#f5eee3',
    textColor2: '#cdc0ad',
    textColor3: '#938472',
    borderRadius: '12px',
    borderRadiusSmall: '9px',
    fontFamily,
  },
  Button: { borderRadiusMedium: '12px', borderRadiusSmall: '10px', fontWeight: '650', heightMedium: '40px' },
  Input: { borderRadius: '12px', color: '#272017', colorFocus: '#1f1a14', border: '1px solid #352c21', borderFocus: '1px solid #e07a57', boxShadowFocus: '0 0 0 4px rgba(224, 122, 87, 0.16)', heightMedium: '42px' },
  Card: { borderRadius: '20px', color: '#1f1a14', borderColor: '#352c21' },
  Pagination: { itemBorderRadius: '10px' },
}
const themeOverrides = computed(() => {
  if (themeStore.palette === 'paper') {
    return (themeStore.darkMode ? darkPaperOverrides : lightPaperOverrides) as any
  }
  return (themeStore.darkMode ? darkQinglanOverrides : lightQinglanOverrides) as any
})

watch(
  [() => themeStore.darkMode, () => themeStore.palette],
  ([dark, palette]) => {
    document.documentElement.classList.toggle('dark', dark)
    document.documentElement.dataset.theme = palette
    const paper = palette === 'paper'
    const color = dark
      ? (paper ? '#15120e' : '#080d16')
      : (paper ? '#ece5d8' : '#eef2f9')
    document.querySelector('meta[name="theme-color"]')?.setAttribute('content', color)
  },
  { immediate: true },
)

// 支持作者仅对首次注册的超级管理员开放，入口统一放在首页侧栏左下角，所有页面不再渲染横幅与悬浮按钮。
const isHomePage = computed(() => route.name === 'Home' || route.path === '/')
const showSupportUI = computed(
  () => isHomePage.value && authStore.isAuthenticated && authStore.isSuperAdmin,
)

// 登录后（含刷新时已持有会话）初始化一次版本与已支持状态；离开首页关闭弹窗（不主动弹窗）。
let supportInited = false
watch(showSupportUI, (visible) => {
  if (visible) {
    if (!supportInited) {
      supportInited = true
      void support.init(authStore.isSuperAdmin)
    }
  } else if (supportInited) {
    support.closeForRoute()
  }
})

onMounted(() => {
  authStore.checkAuth()
})
</script>
