import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getVersion, donateSupport } from '@/api/system'
import {
  markAutoPromptVersion as persistMarkAutoPromptVersion,
  markBannerDismissed as persistMarkBannerDismissed,
  markSupported as persistMarkSupported,
  migrateSupportStorage,
  shouldAutoPrompt,
  shouldShowBanner,
  type SupportSnapshot,
} from './support-storage'

// 赞赏支持状态：未支持过的用户每个版本首次打开自动弹一次，同版本不重复。
// 只有“已支持”意图才永久停止自动弹；暂不支持、关闭、手动打开都只抑制当前版本。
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
  const bannerVisible = ref(false)
  const bannerDismissedVersion = ref(initial.bannerDismissedVersion)
  const autoPromptVersion = ref(initial.autoPromptVersion)
  let autoPromptAttempts = 0
  let autoPromptTimer: ReturnType<typeof setTimeout> | null = null
  let canPrompt: () => boolean = () => true

  function snapshot(): SupportSnapshot {
    return {
      supportedVersion: supportedVersion.value,
      supportedForever: supportedForever.value,
      autoPromptVersion: autoPromptVersion.value,
      bannerDismissedVersion: bannerDismissedVersion.value,
    }
  }

  function markSupportedIntent() {
    supportedForever.value = true
    if (appVersion.value) supportedVersion.value = appVersion.value
    persistMarkSupported(localStorage, supportedVersion.value)
    refreshSupported()
    bannerVisible.value = false
  }

  function markAutoPromptVersion() {
    if (!appVersion.value) return
    autoPromptVersion.value = appVersion.value
    persistMarkAutoPromptVersion(localStorage, appVersion.value)
  }

  function refreshSupported() {
    // 横幅与“已支持”状态按当前版本判断：升级后旧支持记录不再隐藏横幅。
    donateSupported.value = !!appVersion.value && supportedVersion.value === appVersion.value
  }

  async function init(isAdmin: boolean, allowed?: () => boolean) {
    if (!isAdmin) return
    canPrompt = allowed || (() => true)
    try {
      const res = await getVersion()
      const data = (res as any)?.data ?? res
      appVersion.value = data?.version || ''
      serverStartedAt.value = data?.started_at || ''
    } catch {
      /* 版本接口失败不影响使用 */
    }

    refreshSupported()
    bannerVisible.value = shouldShowBanner(snapshot(), appVersion.value)
    autoPromptAttempts = 0
    schedulePrompt()
  }

  function clearPromptTimer() {
    if (autoPromptTimer) {
      clearTimeout(autoPromptTimer)
      autoPromptTimer = null
    }
  }

  /** 仅在当前路由允许（首页）时安排自动提示；离开首页会取消尚未触发的定时器。 */
  function schedulePrompt(delay = 1500) {
    clearPromptTimer()
    autoPromptTimer = setTimeout(() => {
      autoPromptTimer = null
      scheduleAutoPrompt()
    }, delay)
  }

  function hasOtherOpenModal() {
    if (typeof document === 'undefined') return false
    return [...document.querySelectorAll('.el-dialog, .n-modal-container, [role="dialog"]')].some(el => {
      const rect = el.getBoundingClientRect()
      const style = getComputedStyle(el)
      return rect.width > 0 && rect.height > 0 && style.display !== 'none' && style.visibility !== 'hidden'
    })
  }

  function scheduleAutoPrompt() {
    if (!canPrompt() || show.value || !shouldAutoPrompt(snapshot(), appVersion.value)) return
    if (hasOtherOpenModal()) {
      if (autoPromptAttempts < 3) {
        autoPromptAttempts += 1
        schedulePrompt(1000)
      }
      return
    }
    // 自动提示只记录版本，不写永久支持标记。
    markAutoPromptVersion()
    show.value = true
  }

  function dismissBanner() {
    markAutoPromptVersion()
    if (appVersion.value) {
      bannerDismissedVersion.value = appVersion.value
      persistMarkBannerDismissed(localStorage, appVersion.value)
    }
    bannerVisible.value = false
  }

  function dismiss() {
    markAutoPromptVersion()
    show.value = false
    errorText.value = ''
  }

  async function confirmSupported(amount?: number): Promise<boolean> {
    // 父仓库最终口径：点按「已支持」先本地永久记为已支持，匿名计数只是附带上报；
    // 上报失败或统计关闭都不能把用户挡在弹窗里。
    markSupportedIntent()
    sending.value = true
    errorText.value = ''
    // 先关弹窗、隐藏横幅，再把匿名计数当后台附带动作，网络慢或失败都不挡住用户。
    show.value = false
    bannerVisible.value = false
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
    if (appVersion.value) {
      bannerDismissedVersion.value = appVersion.value
      persistMarkBannerDismissed(localStorage, appVersion.value)
    }
    bannerVisible.value = false
    errorText.value = ''
    show.value = true
  }

  /** 离开首页时关闭弹窗并取消尚未触发的自动提示，不写版本标记。 */
  function closeForRoute() {
    clearPromptTimer()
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
    bannerVisible,
    bannerDismissedVersion,
    autoPromptVersion,
    markSupportedIntent,
    init,
    schedulePrompt,
    closeForRoute,
    dismiss,
    dismissBanner,
    confirmSupported,
    open,
  }
})