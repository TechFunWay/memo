<template>
  <div class="auth-page auth-page-register">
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
            <h2>一本轻巧的<br />随身备忘录。</h2>
            <p>把待办、灵感和生活片段收进同一个安静的空间。数据存储在你自己的设备里，随时可备份、可迁移。</p>
          </div>
          <div class="auth-points">
            <div class="auth-point">
              <span aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l7 3v6c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6l7-3Z"/><path d="M9 12l2 2 4-4"/></svg></span>
              独立的个人空间
            </div>
            <div class="auth-point">
              <span aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M4 7a2 2 0 0 1 2-2h4l2 2h6a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V7Z"/></svg></span>
              文件夹、收藏与置顶，井井有条
            </div>
            <div class="auth-point">
              <span aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M6 4h12v16l-6-3.5L6 20V4Z"/></svg></span>
              自动保存每一次修改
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
            <h1>{{ isFnOSBinding ? '绑定飞牛 NAS 账号' : (isFirstUse ? '创建管理员' : '创建账号') }}</h1>
            <p v-if="isFnOSBinding">当前飞牛用户 {{ fnosUsername || '已登录用户' }} 尚未绑定应用账号。</p>
            <p v-else-if="isFirstUse && !suspectLoss">首次使用，第一个注册的用户将成为管理员。</p>
            <p v-else-if="!isFirstUse">注册后即可开始记录你的备忘录。</p>
          </div>

          <div v-if="isFirstUse && suspectLoss" class="auth-alert" style="margin-bottom:14px">
            <p>检测到系统历史上已有账号，但当前数据库是空的。如果之前使用过备忘录，请先不要创建新账号——原数据文件可能暂时未被挂载，重启 NAS 后回到登录页通常可恢复；仍未恢复请联系开发者找回数据。</p>
            <div style="display:flex;align-items:center;gap:8px;margin-top:10px;flex-wrap:wrap">
              <n-button size="tiny" type="primary" :loading="rechecking" @click="recheckUsers">重新检测</n-button>
              <n-checkbox v-model:checked="confirmFresh"><span style="font-size:11px">原数据我已确认不需要，坚持重新开始</span></n-checkbox>
            </div>
          </div>

          <form class="auth-form" @submit.prevent="handleRegister">
            <div class="auth-field">
              <label for="memo-register-username">用户名</label>
              <n-input id="memo-register-username" v-model:value="form.username" placeholder="请输入用户名" size="large" clearable />
            </div>
            <div class="auth-field">
              <label for="memo-register-password">密码</label>
              <n-input id="memo-register-password" v-model:value="form.password" type="password" placeholder="密码（至少 6 位）" size="large" show-password-on="click" />
            </div>
            <template v-if="!isFnOSBinding || fnosMode === 'register'">
              <div class="auth-field">
                <label for="memo-register-confirm">确认密码</label>
                <n-input id="memo-register-confirm" v-model:value="form.confirmPassword" type="password" placeholder="请再次输入密码" size="large" show-password-on="click" />
              </div>
              <div class="auth-field-row">
                <div class="auth-field">
                  <label for="memo-register-nickname">昵称</label>
                  <n-input id="memo-register-nickname" v-model:value="form.nickname" placeholder="可选，默认与用户名相同" size="large" clearable />
                </div>
                <div class="auth-field">
                  <label for="memo-register-email">邮箱</label>
                  <n-input id="memo-register-email" v-model:value="form.email" placeholder="可选" size="large" clearable />
                </div>
              </div>
            </template>

            <template v-if="!isFnOSBinding">
              <div class="auth-divider"><span>安全问题（可选，用于找回密码）</span></div>
              <p class="modal-form-hint" style="margin-top:-6px">全部留空即可跳过；如需设置，请完整填写三个不同的问题与答案。</p>
              <SecurityQuestionsForm v-model:questions="form.securityQuestions" v-model:answers="form.securityAnswers" />
            </template>

            <button type="submit" class="auth-submit" :disabled="!canSubmit || configLoading || loading">
              <span>{{ loading ? '正在提交…' : submitLabel }}</span>
              <svg v-if="!loading" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M13 6l6 6-6 6"/></svg>
            </button>
            <button v-if="isFnOSBinding" type="button" class="auth-fn-link" @click="fnosMode = fnosMode === 'register' ? 'bind' : 'register'">
              {{ fnosMode === 'register' ? '已有应用账号？验证并绑定' : '没有应用账号？创建并绑定' }}
            </button>
            <div v-if="!isFirstUse" class="auth-links" style="justify-content:center">
              <button type="button" class="auth-text-btn muted" @click="$router.push('/login')">已有账号？返回登录</button>
            </div>
          </form>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { NInput, NButton, NCheckbox, NDivider, NAlert, useMessage } from 'naive-ui'
import { register, checkHasUsers, bindFnOSAccount } from '@/api/auth'
import { getPublicConfig } from '@/api/config'
import { useAuthStore } from '@/stores/auth'
import SecurityQuestionsForm from '@/components/SecurityQuestionsForm.vue'

const router = useRouter()
const route = useRoute()
const message = useMessage()
const authStore = useAuthStore()

const loading = ref(false)
const allowRegister = ref(true)
const configLoading = ref(true)
const isFirstUse = ref(false)
const suspectLoss = ref(false)
const confirmFresh = ref(false)
const rechecking = ref(false)
const fnosMode = ref<'register' | 'bind'>('register')
const isFnOSBinding = computed(() => import.meta.env.VITE_FNOS_APP === 'true' && route.query.fnos === 'bind')
const fnosUsername = computed(() => typeof route.query.fnos_username === 'string' ? route.query.fnos_username : '')
const canSubmit = computed(() =>
  (allowRegister.value || (isFnOSBinding.value && fnosMode.value === 'bind')) &&
  (!suspectLoss.value || confirmFresh.value)
)

const submitLabel = computed(() => {
  if (!(allowRegister.value || (isFnOSBinding.value && fnosMode.value === 'bind'))) return '系统暂不允许注册'
  if (suspectLoss.value && !confirmFresh.value) return '请先确认上方的数据提示'
  return isFnOSBinding.value
    ? (fnosMode.value === 'register' ? '创建并绑定' : '验证并绑定')
    : (isFirstUse.value ? '创建管理员' : '注册')
})

const form = reactive({
  username: '',
  password: '',
  confirmPassword: '',
  nickname: '',
  email: '',
  securityQuestions: ['', '', ''] as string[],
  securityAnswers: ['', '', ''] as string[],
})

// 校验三个安全问题是否完整（全部填写且问题不重复）
function validateSecurity(questions: string[], answers: string[]): { complete: boolean; touched: boolean; error?: string } {
  const touched = questions.some((q) => q) || answers.some((a) => a)
  const allFilled = questions.every((q) => q && q.trim()) && answers.every((a) => a && a.trim())
  if (!allFilled) {
    return { complete: false, touched, error: touched ? '请完整填写三个安全问题及答案，或全部留空' : undefined }
  }
  const qs = questions.map((q) => q.trim())
  if (new Set(qs).size !== qs.length) {
    return { complete: false, touched, error: '三个安全问题不能重复' }
  }
  return { complete: true, touched }
}

const handleRegister = async () => {
  if (!canSubmit.value) return
  if (!form.username) { message.warning('请输入用户名'); return }
  if (!form.password) { message.warning('请输入密码'); return }
  if (form.password.length < 6) { message.warning('密码至少6位'); return }
  if ((!isFnOSBinding.value || fnosMode.value === 'register') && form.password !== form.confirmPassword) { message.warning('两次输入的密码不一致'); return }

  const sec = isFnOSBinding.value ? { complete: false, touched: false } : validateSecurity(form.securityQuestions, form.securityAnswers)
  if (sec.touched && !sec.complete) { message.warning(sec.error!); return }

  const nickname = form.nickname.trim() || form.username.trim()

  loading.value = true
  try {
    if (isFnOSBinding.value) {
      const res = await bindFnOSAccount(fnosMode.value, form.username, form.password)
      authStore.token = res.token
      authStore.user = res.user
      authStore.isAuthenticated = true
      localStorage.setItem('token', res.token)
      message.success('飞牛 NAS 账号绑定成功')
      router.push('/')
      return
    }
    const res = await register(
      form.username,
      form.password,
      nickname,
      form.email,
      sec.complete ? form.securityQuestions : [],
      sec.complete ? form.securityAnswers : [],
    )

    if (isFirstUse.value) {
      // 首个用户即管理员：直接登录并进入首页（未设置安全问题时由首页弹窗提示）
      authStore.token = res.token
      authStore.user = res.user
      authStore.isAuthenticated = true
      localStorage.setItem('token', res.token)
      message.success('管理员创建成功')
      router.push('/')
    } else {
      // 普通注册：去登录页（登录后到首页会提示设置安全问题）
      message.success('注册成功，请登录')
      router.push('/login')
    }
  } catch (error: any) {
    message.error(error.response?.data?.error || '注册失败')
  } finally {
    loading.value = false
  }
}

// 疑似数据丢失时手动重新检测：检测到已有账号则引导回登录页
const recheckUsers = async () => {
  rechecking.value = true
  try {
    const res = await checkHasUsers()
    if (res.has_users) {
      suspectLoss.value = false
      isFirstUse.value = false
      message.success('检测到已有账号，请用原来的账号登录')
      router.replace('/login')
    } else {
      message.warning('数据库仍为空。建议先重启 NAS 再试；若仍未恢复，请联系开发者找回数据')
    }
  } catch {
    message.error('检测失败，请稍后重试')
  } finally {
    rechecking.value = false
  }
}

onMounted(async () => {
  if (isFnOSBinding.value && !form.username) {
    form.username = fnosUsername.value
  }
  try {
    // 首次使用（系统无用户）：允许注册以创建管理员，不受"允许注册"开关限制
    const usersRes = await checkHasUsers()
    isFirstUse.value = !usersRes.has_users
    suspectLoss.value = !usersRes.has_users && !!usersRes.suspect_data_loss
  } catch {
    isFirstUse.value = false
  }

  if (isFirstUse.value) {
    allowRegister.value = true
    configLoading.value = false
    return
  }

  try {
    const res = await getPublicConfig()
    allowRegister.value = res.configs?.allow_register === '1'
  } catch {
    allowRegister.value = true
  } finally {
    configLoading.value = false
  }
})
</script
