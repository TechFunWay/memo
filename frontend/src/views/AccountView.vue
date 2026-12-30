<template>
  <div class="account-page" @focusin="handleFocusIn">
    <header class="account-topbar">
      <button type="button" class="memo-icon-btn" aria-label="返回备忘录" title="返回备忘录" @click="router.push('/')">
        <ArrowBackOutline />
      </button>
      <div class="account-title">
        <span class="account-eyebrow">账号与安全</span>
        <h1>{{ pageTitle }}</h1>
      </div>
    </header>

    <main class="account-body">
      <nav class="account-tabs" aria-label="账号设置">
        <button
          v-for="item in tabs"
          :key="item.key"
          type="button"
          class="account-tab"
          :class="{ active: section === item.key }"
          @click="goSection(item.key)"
        >
          <component :is="item.icon" />
          <span>{{ item.label }}</span>
        </button>
      </nav>

      <section v-if="section === 'profile'" class="account-card">
        <div class="account-card-head">
          <h2>个人资料</h2>
          <p>修改后立即生效，昵称会显示在首页右上角。</p>
        </div>
        <n-form :model="profileForm" class="account-form" label-placement="top">
          <n-form-item label="用户名">
            <n-input :value="authStore.user?.username || ''" disabled />
          </n-form-item>
          <n-form-item label="昵称">
            <n-input v-model:value="profileForm.nickname" placeholder="留空则显示用户名" maxlength="50" clearable />
          </n-form-item>
          <n-form-item label="邮箱">
            <n-input v-model:value="profileForm.email" placeholder="选填" maxlength="120" clearable @keyup.enter="submitProfile" />
          </n-form-item>
        </n-form>
        <div class="account-actions">
          <n-button type="primary" :loading="profileSaving" @click="submitProfile">保存资料</n-button>
        </div>
      </section>

      <section v-else-if="section === 'password'" class="account-card">
        <div class="account-card-head">
          <h2>修改密码</h2>
          <p>请输入旧密码并设置不少于 6 位的新密码。</p>
        </div>
        <n-form :model="changePasswordForm" class="account-form" label-placement="top">
          <n-form-item label="旧密码">
            <n-input v-model:value="changePasswordForm.oldPassword" type="password" placeholder="请输入旧密码" show-password-on="click" />
          </n-form-item>
          <n-form-item label="新密码">
            <n-input v-model:value="changePasswordForm.newPassword" type="password" placeholder="请输入新密码（至少 6 位）" show-password-on="click" />
          </n-form-item>
          <n-form-item label="确认新密码">
            <n-input v-model:value="changePasswordForm.confirmPassword" type="password" placeholder="请再次输入新密码" show-password-on="click" @keyup.enter="submitChangePassword" />
          </n-form-item>
        </n-form>
        <div class="account-actions">
          <n-button type="primary" :loading="changingPassword" @click="submitChangePassword">确认修改</n-button>
        </div>
      </section>

      <section v-else class="account-card">
        <div class="account-card-head">
          <h2>安全设置</h2>
          <p>设置三个安全问题用于找回密码，请完整填写。</p>
        </div>
        <SecurityQuestionsForm v-model:questions="securityForm.questions" v-model:answers="securityForm.answers" @enter="submitSecurityQuestion" />
        <div class="account-actions">
          <n-button type="primary" :loading="securityLoading" @click="submitSecurityQuestion">保存安全问题</n-button>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch, type Component } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NButton, NForm, NFormItem, NInput, useMessage } from 'naive-ui'
import { ArrowBackOutline, PersonOutline, KeyOutline, ShieldCheckmarkOutline } from '@vicons/ionicons5'
import { setSecurityQuestions } from '@/api/auth'
import { useAuthStore } from '@/stores/auth'
import SecurityQuestionsForm from '@/components/SecurityQuestionsForm.vue'

type SectionKey = 'profile' | 'password' | 'security'

const router = useRouter()
const route = useRoute()
const message = useMessage()
const authStore = useAuthStore()

const tabs: { key: SectionKey; label: string; icon: Component }[] = [
  { key: 'profile', label: '个人中心', icon: PersonOutline },
  { key: 'password', label: '修改密码', icon: KeyOutline },
  { key: 'security', label: '安全设置', icon: ShieldCheckmarkOutline },
]

const section = computed<SectionKey>(() => {
  const value = route.meta.section as SectionKey | undefined
  return value && ['profile', 'password', 'security'].includes(value) ? value : 'profile'
})
const pageTitle = computed(() => tabs.find((t) => t.key === section.value)?.label || '个人中心')

const profileSaving = ref(false)
const profileForm = ref({ nickname: '', email: '' })

const changingPassword = ref(false)
const changePasswordForm = ref({ oldPassword: '', newPassword: '', confirmPassword: '' })

const securityLoading = ref(false)
const securityForm = ref<{ questions: string[]; answers: string[] }>({ questions: ['', '', ''], answers: ['', '', ''] })

function fillProfile() {
  profileForm.value = {
    nickname: authStore.user?.nickname || '',
    email: authStore.user?.email || '',
  }
}

fillProfile()
watch(() => authStore.user, fillProfile, { deep: true })

function goSection(key: SectionKey) {
  if (section.value !== key) router.push(`/account/${key}`)
}

// 手机键盘弹起后，把当前输入框滚到可视区中间，避免被键盘遮挡
function handleFocusIn(event: FocusEvent) {
  const target = event.target as HTMLElement | null
  if (!target || !['INPUT', 'TEXTAREA'].includes(target.tagName)) return
  window.setTimeout(() => {
    try {
      target.scrollIntoView({ block: 'center', behavior: 'smooth' })
    } catch {
      target.scrollIntoView()
    }
  }, 280)
}

async function submitProfile() {
  if (profileSaving.value) return
  const nickname = profileForm.value.nickname.trim()
  const email = profileForm.value.email.trim()
  if (nickname.length > 50) { message.warning('昵称不能超过 50 个字'); return }
  if (email.length > 120) { message.warning('邮箱不能超过 120 个字符'); return }
  profileSaving.value = true
  try {
    await authStore.updateProfile(nickname, email)
    message.success('个人资料已保存')
  } catch (e: any) {
    message.error(e.response?.data?.error || '保存失败')
  } finally {
    profileSaving.value = false
  }
}

async function submitChangePassword() {
  const { oldPassword, newPassword, confirmPassword } = changePasswordForm.value
  if (!oldPassword) { message.warning('请输入旧密码'); return }
  if (!newPassword) { message.warning('请输入新密码'); return }
  if (newPassword.length < 6) { message.warning('密码至少 6 位'); return }
  if (newPassword !== confirmPassword) { message.warning('两次输入的密码不一致'); return }
  changingPassword.value = true
  try {
    await authStore.changePassword(oldPassword, newPassword)
    message.success('密码修改成功')
    changePasswordForm.value = { oldPassword: '', newPassword: '', confirmPassword: '' }
  } catch (e: any) {
    message.error(e.response?.data?.error || '修改失败')
  } finally {
    changingPassword.value = false
  }
}

async function submitSecurityQuestion() {
  const { questions, answers } = securityForm.value
  if (questions.some((q) => !q || !q.trim()) || answers.some((a) => !a || !a.trim())) {
    message.warning('请完整填写三个安全问题及答案')
    return
  }
  const qs = questions.map((q) => q.trim())
  if (new Set(qs).size !== qs.length) {
    message.warning('三个安全问题不能重复')
    return
  }
  securityLoading.value = true
  try {
    await setSecurityQuestions(questions, answers)
    message.success('安全设置已保存')
    securityForm.value = { questions: ['', '', ''], answers: ['', '', ''] }
  } catch (e: any) {
    message.error(e.response?.data?.error || '保存失败')
  } finally {
    securityLoading.value = false
  }
}

onMounted(fillProfile)
</script>
