import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getVersion, donateSupport } from '@/api/system'
import {
  markAutoPromptVersion as persistMarkAutoPromptVersion,
  markSupported as persistMarkSupported,
  migrateSupportStorage,
} from './support-storage'

// 赞赏支持状态：界面只在首页侧栏左下角保留手动按钮，不主动弹窗、不渲染横幅。
// 只有“已支持”意图才永久标记已支持；暂不支持、关闭、手动打开都只抑制当前版本。
export const useSupportStore = defineStore('support', () => {
  const initial = migrateSupportStorage(localStorage)
  const show = ref(false)
  const sending = ref(false)
  const errorText = ref('')

  const appVersion = ref('')
  const serverStartedAt = ref('')
  const supportedVersion = ref(initial.supportedVersion)
  const supportedForever = ref(initial.supportedForever)
  const donateSupported = ref(false)
  const autoPromptVersion = ref(initial.autoPromptVersion)

  function markSupportedIntent() {
    supportedForever.value = true
    if (appVersion.value) supportedVersion.value = appVersion.value
    persistMarkSupported(localStorage, supportedVersion.value)
    refreshSupported()
  }

  function markAutoPromptVersion() {
    if (!appVersion.value) return
    autoPromptVersion.value = appVersion.value
    persistMarkAutoPromptVersion(localStorage, appVersion.value)
  }

  function refreshSupported() {
    // “已支持”状态按当前版本判断：同版本隐藏入口，升级后重新显示手动入口。
    donateSupported.value = !!appVersion.value && supportedVersion.value === appVersion.value
  }

  async function init(isAdmin: boolean) {
    if (!isAdmin) return
    try {
      const res = await getVersion()
      const data = (res as any)?.data ?? res
      appVersion.value = data?.version || ''
      serverStartedAt.value = data?.started_at || ''
    } catch {
      /* 版本接口失败不影响使用 */
    }

    refreshSupported()
  }

  function dismiss() {
    markAutoPromptVersion()
    show.value = false
    errorText.value = ''
  }

  async function confirmSupported(amount?: number): Promise<boolean> {
    // 统一口径：点按「已支持」先本地永久记为已支持，匿名计数只是附带上报；
    // 上报失败或统计关闭都不能把用户挡在弹窗里。
    markSupportedIntent()
    sending.value = true
    errorText.value = ''
    // 先关弹窗，再把匿名计数当后台附带动作，网络慢或失败都不挡住用户。
    show.value = false
    let ok = false
    try {
      const res = await donateSupport(amount)
      ok = (res as any)?.ok === true
    } catch {
      ok = false
    }
    sending.value = false
    if (!ok) console.warn('支持作者匿名计数发送失败，不影响本地已支持状态')
    return ok
  }

  function open() {
    markAutoPromptVersion()
    errorText.value = ''
    show.value = true
  }

  /** 离开首页时关闭弹窗，不写版本标记。 */
  function closeForRoute() {
    show.value = false
    errorText.value = ''
  }

  return {
    show,
    sending,
    errorText,
    donateSupported,
    appVersion,
    serverStartedAt,
    supportedVersion,
    supportedForever,
    autoPromptVersion,
    markSupportedIntent,
    init,
    closeForRoute,
    dismiss,
    confirmSupported,
    open,
  }
})