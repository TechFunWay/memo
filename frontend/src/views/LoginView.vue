<template>
  <div class="auth-page">
    <div class="auth-shell">
      <div class="auth-card">
        <section class="auth-story">
          <div class="auth-story-top">
            <span class="brand-tile" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3.5h9l4 4V20a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 5 20V5a1.5 1.5 0 0 1 1-1.5Z"/><path d="M15 3.5V8h4M8.5 12h7M8.5 16h5"/></svg>
            </span>
            <strong>备忘录</strong>
          </div>
          <div>
            <h2>把想法留在今天，<br />让明天轻装上场。</h2>
            <p>随手记下灵感、待办和生活的片段。打开即写，自动保存，随时找回刚刚闪过的念头。</p>
          </div>
          <div class="auth-points">
            <div class="auth-point">
              <span aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M4 20l4.5-1L20 7.5 16.5 4 5 15.5 4 20Z"/><path d="M13.5 7l3.5 3.5"/></svg></span>
              轻轻一点，马上开始记录
            </div>
            <div class="auth-point">
              <span aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M18 10h1a3 3 0 0 1 0 6h-2"/><path d="M6 10V8a4 4 0 0 1 4-4h2a4 4 0 0 1 4 4v6a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4v-4"/></svg></span>
              自动保存，专注书写本身
            </div>
            <div class="auth-point">
              <span aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l7 3v6c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6l7-3Z"/><path d="M9 12l2 2 4-4"/></svg></span>
              数据留在自己的设备上
            </div>
          </div>
        </section>

        <section class="auth-form-panel">
          <div class="auth-mobile-brand">
            <span class="brand-tile" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3.5h9l4 4V20a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 5 20V5a1.5 1.5 0 0 1 1-1.5Z"/><path d="M15 3.5V8h4M8.5 12h7M8.5 16h5"/></svg>
            </span>
            <span>备忘录</span>
          </div>
          <div class="auth-heading">
            <h1>欢迎回来</h1>
            <p>登录后继续记录今天的小事。</p>
          </div>

          <div v-if="loadingInit" class="auth-loading">
            <n-spin size="medium" />
          </div>

          <div v-else-if="suspectDataLoss" class="auth-alert">
            <p>检测到数据异常：系统历史上已有账号，但当前数据库是空的。原数据文件可能暂时未被挂载（常见于 NAS 重启时数据目录加载失败），重启 NAS 后再打开通常可恢复。</p>
            <p style="margin-top:8px">在数据找回之前，请先不要创建新账号。</p>
            <div style="display:flex;gap:8px;margin-top:12px;flex-wrap:wrap">
              <n-button size="small" type="primary" :loading="rechecking" @click="recheckUsers">重新检测</n-button>
              <button type="button" class="auth-text-btn muted" @click="$router.replace('/register')">仍要创建新账号</button>
            </div>
          </div>

          <form v-else class="auth-form" @submit.prevent="handleLogin">
            <div class="auth-field">
              <label for="memo-login-username">用户名</label>
              <n-input id="memo-login-username" v-model:value="form.username" placeholder="请输入用户名" size="large" clearable />
            </div>
            <div class="auth-field">
              <label for="memo-login-password">密码</label>
              <n-input id="memo-login-password" v-model:value="form.password" type="password" placeholder="请输入密码" size="large" show-password-on="click" />
            </div>
            <div class="auth-options">
              <n-checkbox v-model:checked="rememberAccount">记住账号</n-checkbox>
              <n-checkbox v-model:checked="keepLogin">保持登录 7 天</n-checkbox>
            </div>
            <button type="submit" class="auth-submit" :disabled="loading">
              <span>{{ loading ? '正在登录…' : '登录' }}</span>
              <svg v-if="!loading" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M13 6l6 6-6 6"/></svg>
            </button>
            <button v-if="fnosEnabled" type="button" class="auth-secondary" :disabled="loading" @click="handleFnOSLogin">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M7 17h10a4 4 0 0 0 .7-7.9A6 6 0 0 0 6.1 8.2 4.5 4.5 0 0 0 7 17Z"/></svg>
              <span>使用飞牛 NAS 登录</span>
            </button>
            <div class="auth-links">
              <button type="button" class="auth-text-btn muted" @click="$router.push('/forgot-password')">忘记密码？</button>
              <button type="button" class="auth-text-btn" @click="$router.push('/register')">没有账号？立即注册</button>
            </div>
          </form>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { NInput, NButton, NCheckbox, NSpin, NAlert, useMessage } from 'naive-ui'
import { useAuthStore } from '@/stores/auth'
import { checkHasUsers, fnosLogin } from '@/api/auth'

const router = useRouter()
const message = useMessage()
const authStore = useAuthStore()

const loading = ref(false)
const loadingInit = ref(true)
const suspectDataLoss = ref(false)
const rechecking = ref(false)
const rememberAccount = ref(false)
const keepLogin = ref(true)
const fnosEnabled = import.meta.env.VITE_FNOS_APP === 'true'

const form = reactive({
  username: '',
  password: '',
})

onMounted(async () => {
  // fnOS 入口由统一网关注入 NAS 身份：优先自动登录，未绑定时进入绑定流程。
  if (fnosEnabled) {
    loading.value = true
    try {
      await loginWithFnOS()
      return
    } catch (error: any) {
      message.error(error.response?.data?.error || '飞牛 NAS 自动登录失败，可重试或使用应用账号登录')
    } finally {
      loading.value = false
      loadingInit.value = false
    }
  }

  // 首次使用（系统无用户）→ 跳转注册页创建管理员；
  // 疑似数据丢失（曾有账号但现在是空库）→ 停留登录页告警，避免误导用户新建账号
  try {
    const res = await checkHasUsers()
    if (!res.has_users) {
      if (res.suspect_data_loss) {
        suspectDataLoss.value = true
        return
      }
      router.replace('/register')
      return
    }
  } catch {
    // 检查失败时按正常登录处理
  } finally {
    loadingInit.value = false
  }

  // 恢复记住的账号
  const savedUsername = localStorage.getItem('remembered_username')
  if (savedUsername) {
    form.username = savedUsername
    rememberAccount.value = true
  }
  keepLogin.value = localStorage.getItem('keep_login') !== 'false'
})

const recheckUsers = async () => {
  rechecking.value = true
  try {
    const res = await checkHasUsers()
    if (res.has_users) {
      suspectDataLoss.value = false
      message.success('数据已恢复，请用原来的账号登录')
    } else {
      message.warning('数据库仍为空。建议先重启 NAS 再试；若仍未恢复，请联系开发者找回数据')
    }
  } catch {
    message.error('检测失败，请稍后重试')
  } finally {
    rechecking.value = false
  }
}

const handleLogin = async () => {
  if (!form.username) { message.warning('请输入用户名'); return }
  if (!form.password) { message.warning('请输入密码'); return }

  loading.value = true
  try {
    await authStore.login(form.username, form.password, keepLogin.value)

    if (rememberAccount.value) {
      localStorage.setItem('remembered_username', form.username)
    } else {
      localStorage.removeItem('remembered_username')
    }
    localStorage.setItem('keep_login', keepLogin.value ? 'true' : 'false')

    router.push('/')
  } catch (error: any) {
    message.error(error.response?.data?.error || '登录失败')
  } finally {
    loading.value = false
  }
}

const handleFnOSLogin = async () => {
  loading.value = true
  try {
    await loginWithFnOS()
  } catch (error: any) {
    message.error(error.response?.data?.error || '飞牛 NAS 登录失败')
  } finally {
    loading.value = false
  }
}

const loginWithFnOS = async () => {
  const result = await fnosLogin()
  if (result.binding_required) {
    await router.replace({ path: '/register', query: { fnos: 'bind', fnos_username: result.fnos_username || '' } })
    return
  }
  authStore.token = result.token
  authStore.user = result.user
  authStore.isAuthenticated = true
  localStorage.setItem('token', result.token)
  await router.replace('/')
}
</script>
