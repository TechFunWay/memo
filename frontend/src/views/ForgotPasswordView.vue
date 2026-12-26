<template>
  <div class="auth-page">
    <div class="auth-shell auth-shell-narrow">
      <div class="auth-card auth-card-single">
        <section class="auth-form-panel">
          <div class="auth-mobile-brand">
            <span class="brand-tile" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3.5h9l4 4V20a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 5 20V5a1.5 1.5 0 0 1 1-1.5Z"/><path d="M15 3.5V8h4M8.5 12h7M8.5 16h5"/></svg>
            </span>
            <span>备忘录</span>
          </div>
          <div class="auth-heading">
            <h1>找回密码</h1>
            <p v-if="step === 1">输入用户名，通过安全问题验证身份。</p>
            <p v-else-if="step === 2">回答设置过的三个安全问题，并设置新密码。</p>
            <p v-else>密码已经重置，可以用新密码登录了。</p>
          </div>

          <form v-if="step === 1" class="auth-form" @submit.prevent="handleGetQuestion">
            <div class="auth-field">
              <label for="memo-forgot-username">用户名</label>
              <n-input id="memo-forgot-username" v-model:value="form.username" placeholder="输入用户名" size="large" clearable />
            </div>
            <button type="submit" class="auth-submit" :disabled="loading">
              <span>{{ loading ? '正在查找…' : '下一步' }}</span>
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M13 6l6 6-6 6"/></svg>
            </button>
            <div class="auth-links" style="justify-content:center">
              <button type="button" class="auth-text-btn muted" @click="$router.push('/login')">返回登录</button>
            </div>
          </form>

          <form v-else-if="step === 2" class="auth-form" @submit.prevent="handleResetPassword">
            <div v-for="(q, i) in securityQuestions" :key="i" class="auth-field">
              <label :for="`memo-forgot-answer-${i}`">{{ i + 1 }}. {{ q }}</label>
              <n-input :id="`memo-forgot-answer-${i}`" v-model:value="form.answers[i]" :placeholder="`问题 ${i + 1} 的答案`" size="large" clearable />
            </div>
            <div class="auth-divider"><span>设置新密码</span></div>
            <div class="auth-field">
              <label for="memo-forgot-password">新密码</label>
              <n-input id="memo-forgot-password" v-model:value="form.newPassword" type="password" placeholder="至少 6 位" size="large" show-password-on="click" />
            </div>
            <div class="auth-field">
              <label for="memo-forgot-confirm">确认新密码</label>
              <n-input id="memo-forgot-confirm" v-model:value="form.confirmPassword" type="password" placeholder="再次输入新密码" size="large" show-password-on="click" />
            </div>
            <button type="submit" class="auth-submit" :disabled="loading">
              <span>{{ loading ? '正在重置…' : '重置密码' }}</span>
              <svg v-if="!loading" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M13 6l6 6-6 6"/></svg>
            </button>
            <div class="auth-links" style="justify-content:center">
              <button type="button" class="auth-text-btn muted" @click="step = 1">返回上一步</button>
            </div>
          </form>

          <div v-else class="auth-success">
            <div class="empty-art" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>
            </div>
            <h3>密码已重置</h3>
            <p>现在可以回到登录页，用新密码进入备忘录。</p>
            <button type="button" class="auth-submit" @click="$router.push('/login')">返回登录</button>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { NInput, NButton, NDivider, useMessage } from 'naive-ui'
import { getSecurityQuestions, verifySecurityAnswers } from '@/api/auth'

const message = useMessage()

const loading = ref(false)
const step = ref(1)
const securityQuestions = ref<string[]>([])

const form = reactive({
  username: '',
  answers: ['', '', ''] as string[],
  newPassword: '',
  confirmPassword: '',
})

async function handleGetQuestion() {
  if (!form.username) { message.warning('请输入用户名'); return }

  loading.value = true
  try {
    const res = await getSecurityQuestions(form.username)
    securityQuestions.value = res.questions
    form.answers = ['', '', '']
    step.value = 2
  } catch (error: any) {
    message.error(error.response?.data?.error || '该用户未设置安全问题')
  } finally {
    loading.value = false
  }
}

async function handleResetPassword() {
  if (form.answers.some((a) => !a || !a.trim())) { message.warning('请回答全部三个安全问题'); return }
  if (!form.newPassword) { message.warning('请输入新密码'); return }
  if (form.newPassword !== form.confirmPassword) { message.warning('两次密码不一致'); return }
  if (form.newPassword.length < 6) { message.warning('密码至少6位'); return }

  loading.value = true
  try {
    await verifySecurityAnswers(form.username, form.answers, form.newPassword)
    step.value = 3
    message.success('密码重置成功')
  } catch (error: any) {
    message.error(error.response?.data?.error || '重置失败')
  } finally {
    loading.value = false
  }
}
</script>
