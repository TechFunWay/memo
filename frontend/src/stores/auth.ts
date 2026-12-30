import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import router from '@/router'
import { login as apiLogin, logout as apiLogout, changePassword as apiChangePassword, getCurrentUser, updateProfile as apiUpdateProfile } from '@/api/auth'

export interface User {
  id: number
  username: string
  nickname: string
  email: string
  avatar: string
  is_admin: boolean
  is_active: boolean
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(localStorage.getItem('token') || '')
  const user = ref<User | null>(null)
  const isAuthenticated = ref(!!token.value)
  // 首次注册的超级管理员（首个管理员账号 id=1）才显示支持作者
  const isSuperAdmin = computed(() => user.value?.is_admin === true && Number(user.value?.id) === 1)

  async function login(username: string, password: string, keepLogin = false) {
    const result = await apiLogin(username, password, keepLogin)
    token.value = result.token
    user.value = result.user
    isAuthenticated.value = true
    localStorage.setItem('token', result.token)
  }

  async function logout() {
    await apiLogout()
    token.value = ''
    user.value = null
    isAuthenticated.value = false
    localStorage.removeItem('token')
    router.push('/login')
  }

  async function checkAuth() {
    if (!token.value) {
      isAuthenticated.value = false
      user.value = null
      return
    }
    try {
      const userData = await getCurrentUser()
      user.value = userData
      isAuthenticated.value = true
    } catch {
      token.value = ''
      user.value = null
      isAuthenticated.value = false
      localStorage.removeItem('token')
    }
  }

  async function changePassword(oldPassword: string, newPassword: string) {
    return apiChangePassword(oldPassword, newPassword)
  }

  async function updateProfile(nickname: string, email: string) {
    const updated = await apiUpdateProfile(nickname, email)
    user.value = { ...(user.value || {}), ...updated } as User
    return updated
  }

  return {
    token,
    user,
    isAuthenticated,
    isSuperAdmin,
    login,
    logout,
    checkAuth,
    changePassword,
    updateProfile,
  }
})
