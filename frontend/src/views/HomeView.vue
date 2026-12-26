<template>
  <div class="memo-app">
    <a class="skip-link" href="#memo-main">跳到备忘录列表</a>

    <div v-if="sidebarOpen && isMobile" class="sidebar-scrim" @click="sidebarOpen = false" />
    <aside
      id="memo-sidebar"
      class="memo-sidebar"
      :class="{ 'is-open': sidebarOpen }"
      :style="!isMobile ? { width: sidebarOpen ? sidebarWidth + 'px' : '70px' } : undefined"
      aria-label="备忘录导航"
    >
      <div class="sidebar-brand">
        <span class="brand-tile" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3.5h9l4 4V20a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 5 20V5a1.5 1.5 0 0 1 1-1.5Z"/><path d="M15 3.5V8h4M8.5 12h7M8.5 16h5"/></svg>
        </span>
        <div v-if="sidebarOpen || isMobile" class="brand-copy">
          <strong>备忘录</strong>
          <span>把每件小事安放好</span>
        </div>
        <button v-if="isMobile" type="button" class="memo-icon-btn sidebar-close" aria-label="关闭导航" @click="sidebarOpen = false">
          <CloseOutline />
        </button>
      </div>

      <button v-if="sidebarOpen || isMobile" type="button" class="new-memo-btn" @click="goToEditor('new')">
        <AddOutline />
        <span>新建备忘录</span>
      </button>
      <button v-else type="button" class="new-memo-rail" aria-label="新建备忘录" title="新建备忘录" @click="goToEditor('new')">
        <AddOutline />
      </button>

      <nav class="sidebar-scroll" aria-label="笔记分类">
        <p v-if="sidebarOpen || isMobile" class="nav-caption">空间</p>
        <div class="nav-list">
          <button
            v-for="item in primaryMenu"
            :key="item.key"
            type="button"
            class="side-nav-item"
            :class="{ active: activeMenuKey === item.key }"
            :aria-label="item.label"
            :title="item.label"
            @click="handleMenuSelect(item.key)"
          >
            <span class="side-nav-icon"><component :is="item.icon" /></span>
            <span v-if="sidebarOpen || isMobile" class="side-nav-label">{{ item.label }}</span>
            <span v-if="sidebarOpen || isMobile" class="nav-count">{{ item.key === 'all' ? memoStore.memos.length : menuCount(item.key) }}</span>
          </button>
        </div>

        <div v-if="sidebarOpen || isMobile" class="folder-heading">
          <span>文件夹</span>
          <button type="button" class="folder-add" aria-label="新建文件夹" title="新建文件夹" @click="showCreateFolderModal = true">
            <AddOutline />
          </button>
        </div>
        <div v-if="sidebarOpen || isMobile" class="folder-list nav-list">
          <div
            v-for="f in folderStore.folders"
            :key="f.id"
            class="folder-row"
            :class="{ active: activeMenuKey === 'folder_' + f.id }"
          >
            <button type="button" class="folder-open" :aria-label="`打开文件夹 ${f.name}`" @click="handleMenuSelect('folder_' + f.id)">
              <FolderOutline />
              <span class="side-nav-label">{{ f.name }}</span>
              <span class="nav-count">{{ folderCount(f.id) }}</span>
            </button>
            <span class="folder-actions">
              <button type="button" :aria-label="`重命名文件夹 ${f.name}`" title="重命名" @click.stop="openRenameFolder(f.id, f.name)"><CreateOutline /></button>
              <button type="button" :aria-label="`删除文件夹 ${f.name}`" title="删除" @click.stop="confirmDeleteFolder(f.id, f.name)"><TrashOutline /></button>
            </span>
          </div>
          <p v-if="folderStore.folders.length === 0" class="folder-empty">还没有文件夹，点右上角加号创建</p>
        </div>
        <div v-else class="rail-list">
          <button v-for="f in folderStore.folders" :key="f.id" type="button" :title="f.name" :aria-label="`打开文件夹 ${f.name}`" @click="handleMenuSelect('folder_' + f.id)">
            <FolderOutline />
          </button>
        </div>
      </nav>

      <div class="sidebar-foot">
        <button type="button" class="side-nav-item" :aria-label="darkMode ? '切换为浅色外观' : '切换为深色外观'" :title="darkMode ? '浅色外观' : '深色外观'" @click="toggleDarkMode">
          <span class="side-nav-icon"><SunnyOutline v-if="darkMode" /><MoonOutline v-else /></span>
          <span v-if="sidebarOpen || isMobile" class="side-nav-label">{{ darkMode ? '浅色外观' : '深色外观' }}</span>
        </button>
        <button v-if="isAdmin && isMobile" type="button" class="side-nav-item" aria-label="支持作者" @click="supportStore.open()">
          <span class="side-nav-icon"><HeartOutline /></span>
          <span v-if="sidebarOpen || isMobile" class="side-nav-label">支持作者</span>
        </button>
        <div v-if="sidebarOpen || isMobile" class="profile-chip">
          <span class="profile-avatar">{{ userInitial }}</span>
          <div>
            <strong>{{ authStore.user?.nickname || authStore.user?.username || '我的账号' }}</strong>
            <small>{{ isAdmin ? '管理员' : '个人空间' }}</small>
          </div>
        </div>
      </div>
    </aside>

    <div
      v-if="sidebarOpen && !isMobile"
      class="sidebar-resizer"
      :class="{ 'is-resizing': isSidebarResizing }"
      role="separator"
      aria-orientation="vertical"
      aria-label="调整侧边栏宽度"
      :aria-valuemin="SIDEBAR_MIN_WIDTH"
      :aria-valuemax="SIDEBAR_MAX_WIDTH"
      :aria-valuenow="Math.round(sidebarWidth)"
      :aria-valuetext="`${Math.round(sidebarWidth)} 像素`"
      title="拖动调整侧边栏宽度，双击恢复默认宽度"
      tabindex="0"
      @pointerdown="startSidebarResize"
      @pointercancel="stopSidebarResize"
      @dblclick="resetSidebarWidth"
      @keydown="handleSidebarResizeKeydown"
    >
      <span class="sidebar-resizer-handle" aria-hidden="true" />
    </div>

    <main id="memo-main" class="memo-main">
      <header class="memo-header">
        <div class="header-left">
          <button type="button" class="memo-icon-btn" :aria-label="isMobile ? '打开导航' : (sidebarOpen ? '收起侧边栏' : '展开侧边栏')" @click="toggleSidebar">
            <MenuOutline />
          </button>
          <div class="heading-block">
            <span class="heading-eyebrow">{{ filterEyebrow }}</span>
            <h1>{{ filterTitle }}</h1>
          </div>
        </div>
        <div class="header-actions">
          <button type="button" class="memo-icon-btn header-theme-btn" :aria-label="darkMode ? '切换为浅色外观' : '切换为深色外观'" @click="toggleDarkMode">
            <SunnyOutline v-if="darkMode" /><MoonOutline v-else />
          </button>
          <button type="button" class="header-new-btn" @click="goToEditor('new')">
            <AddOutline />
            <span>新建备忘录</span>
          </button>
          <n-dropdown :options="userMenuOptions" trigger="click">
            <button type="button" class="avatar-button" aria-label="打开账号菜单">{{ userInitial }}</button>
          </n-dropdown>
        </div>
      </header>

      <section class="library-toolbar" aria-label="搜索与统计">
        <div class="search-shell">
          <SearchOutline class="search-svg" />
          <n-input
            v-model:value="searchQuery"
            placeholder="搜索标题或正文…"
            clearable
            size="large"
            aria-label="搜索备忘录"
            @update:value="handleSearch"
          />
        </div>
        <div class="toolbar-meta">
          <span class="count-pill">{{ filteredMemos.length }} 条</span>
          <span class="sort-note">{{ filteredMemos.length ? '按最近修改排序' : '' }}</span>
        </div>
      </section>

      <section class="memo-scroll" aria-label="备忘录列表">
        <n-spin :show="memoStore.loading">
          <div v-if="filteredMemos.length === 0" class="memo-empty">
            <div class="empty-art" aria-hidden="true"><DocumentTextOutline /></div>
            <h3>{{ emptyTitle }}</h3>
            <p>{{ emptyDescription }}</p>
            <button v-if="!searchQuery" type="button" class="auth-submit" style="width:auto; padding:0 18px" @click="goToEditor('new')">
              <AddOutline />
              <span>新建备忘录</span>
            </button>
          </div>
          <div v-else class="memo-grid">
            <article
              v-for="memo in pagedMemos"
              :key="memo.id"
              class="memo-card"
              :class="{ pinned: memo.is_pinned }"
              role="button"
              tabindex="0"
              :aria-label="`打开备忘录：${memo.title || '无标题'}`"
              @click="goToEditor(memo.id)"
              @keydown.enter.self="goToEditor(memo.id)"
            >
              <div class="memo-card-top">
                <span v-if="memo.is_pinned" class="pin-badge"><PinOutline />置顶</span>
                <span v-else class="memo-dot" aria-hidden="true" />
                <span v-if="getFolderName(memo.folder_id)" class="folder-chip"><FolderOutline />{{ getFolderName(memo.folder_id) }}</span>
                <button
                  type="button"
                  class="memo-icon-btn"
                  :class="{ 'is-active': memo.is_favorite }"
                  :aria-label="memo.is_favorite ? '取消收藏' : '收藏备忘录'"
                  :title="memo.is_favorite ? '取消收藏' : '收藏'"
                  @click.stop="toggleFavorite(memo)"
                >
                  <Star v-if="memo.is_favorite" /><StarOutline v-else />
                </button>
              </div>
              <h3 class="memo-title">{{ memo.title || '无标题' }}</h3>
              <p class="memo-preview">{{ stripHtml(memo.content || '') || '还没有写下内容' }}</p>
              <footer class="memo-card-foot">
                <span class="memo-time" :title="`创建 ${formatDateTime(memo.created_at)} · 更新 ${formatDateTime(memo.updated_at)}`">
                  <TimeOutline />{{ formatFriendlyTime(memo.updated_at) }}
                </span>
                <div class="memo-card-actions">
                  <button
                    type="button"
                    class="memo-icon-btn"
                    :class="{ 'is-active': memo.is_pinned }"
                    :aria-label="memo.is_pinned ? '取消置顶' : '置顶备忘录'"
                    :title="memo.is_pinned ? '取消置顶' : '置顶'"
                    @click.stop="togglePin(memo)"
                  >
                    <PinOutline />
                  </button>
                  <button type="button" class="memo-icon-btn danger" aria-label="删除备忘录" title="删除" @click.stop="handleDelete(memo.id)">
                    <TrashOutline />
                  </button>
                </div>
              </footer>
            </article>
          </div>
        </n-spin>

        <div v-if="filteredMemos.length > pageSize" class="memo-pagination">
          <n-pagination
            v-model:page="currentPage"
            :page-size="pageSize"
            :item-count="filteredMemos.length"
            :page-slot="isMobile ? 5 : 7"
          />
        </div>
      </section>

      <button v-if="isMobile" type="button" class="memo-fab" aria-label="新建备忘录" title="新建备忘录" @click="goToEditor('new')">
        <AddOutline />
      </button>
    </main>

    <n-modal v-model:show="showChangePasswordModal" preset="card" title="修改密码" class="w-[90vw] max-w-[400px]">
      <n-form :model="changePasswordForm" class="modal-form-stack">
        <n-form-item label="旧密码">
          <n-input v-model:value="changePasswordForm.oldPassword" type="password" placeholder="请输入旧密码" show-password-on="click" />
        </n-form-item>
        <n-form-item label="新密码">
          <n-input v-model:value="changePasswordForm.newPassword" type="password" placeholder="请输入新密码" show-password-on="click" />
        </n-form-item>
        <n-form-item label="确认新密码">
          <n-input v-model:value="changePasswordForm.confirmPassword" type="password" placeholder="请再次输入新密码" show-password-on="click" @keyup.enter="submitChangePassword" />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showChangePasswordModal = false">取消</n-button>
          <n-button type="primary" :loading="changingPassword" @click="submitChangePassword">确认修改</n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal v-model:show="showCreateFolderModal" preset="card" title="新建文件夹" class="w-[90vw] max-w-[400px]">
      <n-form :model="folderForm" class="modal-form-stack">
        <n-form-item label="文件夹名称">
          <n-input v-model:value="folderForm.name" placeholder="给文件夹起个名字" @keyup.enter="saveFolder" />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showCreateFolderModal = false">取消</n-button>
          <n-button type="primary" :loading="folderSaving" @click="saveFolder">创建</n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal v-model:show="showRenameFolderModal" preset="card" title="重命名文件夹" class="w-[90vw] max-w-[400px]">
      <n-form :model="renameFolderForm" class="modal-form-stack">
        <n-form-item label="文件夹名称">
          <n-input v-model:value="renameFolderForm.name" placeholder="请输入新名称" @keyup.enter="submitRenameFolder" />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showRenameFolderModal = false">取消</n-button>
          <n-button type="primary" :loading="folderRenaming" @click="submitRenameFolder">保存</n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal v-model:show="showSecurityModal" preset="card" title="安全设置" class="w-[90vw] max-w-[440px]">
      <p class="modal-form-hint" style="margin-bottom:12px">设置三个安全问题用于找回密码，请完整填写。</p>
      <SecurityQuestionsForm v-model:questions="securityForm.questions" v-model:answers="securityForm.answers" @enter="submitSecurityQuestion" />
      <template #footer>
        <n-space justify="end">
          <n-button @click="showSecurityModal = false">暂时跳过</n-button>
          <n-button type="primary" :loading="securityLoading" @click="submitSecurityQuestion">保存</n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NInput, NDropdown, NModal, NForm, NFormItem, NSpace, NSpin, NPagination, useMessage, useDialog } from 'naive-ui'
import {
  MenuOutline,
  SunnyOutline,
  MoonOutline,
  AddOutline,
  SearchOutline,
  StarOutline,
  Star,
  TrashOutline,
  FolderOutline,
  CreateOutline,
  CloseOutline,
  PinOutline,
  DocumentTextOutline,
  TimeOutline,
  HeartOutline,
} from '@vicons/ionicons5'
import { useThemeStore } from '@/stores/theme'
import { useAuthStore } from '@/stores/auth'
import { useMemoStore } from '@/stores/memo'
import { useFolderStore } from '@/stores/folder'
import { useSupportStore } from '@/stores/support'
import type { Memo } from '@/api/memo'
import { getVersion } from '@/api/system'
import { setSecurityQuestions, checkSecurityQuestion } from '@/api/auth'
import SecurityQuestionsForm from '@/components/SecurityQuestionsForm.vue'

const appVersion = ref('v1.1.1')

const router = useRouter()
const message = useMessage()
const dialog = useDialog()
const themeStore = useThemeStore()
const authStore = useAuthStore()
const memoStore = useMemoStore()
const folderStore = useFolderStore()
const supportStore = useSupportStore()

const searchQuery = ref('')
const darkMode = computed(() => themeStore.darkMode)
const activeMenuKey = ref<string>('all')
const isMobile = ref(window.innerWidth < 900)
const sidebarOpen = ref(!isMobile.value)
const SIDEBAR_WIDTH_STORAGE_KEY = 'memo-sidebar-width'
const SIDEBAR_DEFAULT_WIDTH = 240
const SIDEBAR_MIN_WIDTH = 200
const SIDEBAR_MAX_WIDTH = 360
const sidebarWidth = ref(SIDEBAR_DEFAULT_WIDTH)
const isSidebarResizing = ref(false)

let sidebarResizeStartX = 0
let sidebarResizeStartWidth = SIDEBAR_DEFAULT_WIDTH
let previousBodyUserSelect = ''
let previousBodyCursor = ''

const currentPage = ref(1)
const pageSize = 12

const showCreateFolderModal = ref(false)
const folderSaving = ref(false)
const folderForm = ref({ name: '' })

const showRenameFolderModal = ref(false)
const folderRenaming = ref(false)
const renameFolderForm = ref({ id: 0, name: '' })

const showChangePasswordModal = ref(false)
const changingPassword = ref(false)
const changePasswordForm = ref({ oldPassword: '', newPassword: '', confirmPassword: '' })

const showSecurityModal = ref(false)
const securityLoading = ref(false)
const securityForm = ref<{ questions: string[]; answers: string[] }>({ questions: ['', '', ''], answers: ['', '', ''] })

function checkMobile() {
  const next = window.innerWidth < 900
  if (next !== isMobile.value) {
    isMobile.value = next
    sidebarOpen.value = !next
  }
}

function clampSidebarWidth(width: number) {
  return Math.min(SIDEBAR_MAX_WIDTH, Math.max(SIDEBAR_MIN_WIDTH, width))
}

function loadSidebarWidth() {
  try {
    const rawWidth = localStorage.getItem(SIDEBAR_WIDTH_STORAGE_KEY)
    if (rawWidth === null || rawWidth === '') return
    const storedWidth = Number(rawWidth)
    if (Number.isFinite(storedWidth)) {
      sidebarWidth.value = clampSidebarWidth(storedWidth)
    }
  } catch {
    // 隐私模式下 localStorage 不可用时使用默认宽度
  }
}

function persistSidebarWidth() {
  try {
    localStorage.setItem(SIDEBAR_WIDTH_STORAGE_KEY, String(Math.round(sidebarWidth.value)))
  } catch {
    // 不影响侧边栏当前会话的缩放
  }
}

checkMobile()
loadSidebarWidth()
window.addEventListener('resize', checkMobile)
onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
  stopSidebarResize()
})

const toggleSidebar = () => {
  sidebarOpen.value = !sidebarOpen.value
}

function startSidebarResize(event: PointerEvent) {
  if (isMobile.value || !sidebarOpen.value) return

  event.preventDefault()
  sidebarResizeStartX = event.clientX
  sidebarResizeStartWidth = sidebarWidth.value
  isSidebarResizing.value = true

  previousBodyUserSelect = document.body.style.userSelect
  previousBodyCursor = document.body.style.cursor
  document.body.style.userSelect = 'none'
  document.body.style.cursor = 'col-resize'

  window.addEventListener('pointermove', handleSidebarResize)
  window.addEventListener('pointerup', stopSidebarResize)
  window.addEventListener('pointercancel', stopSidebarResize)
}

function handleSidebarResize(event: PointerEvent) {
  if (!isSidebarResizing.value) return
  sidebarWidth.value = clampSidebarWidth(sidebarResizeStartWidth + event.clientX - sidebarResizeStartX)
}

function stopSidebarResize() {
  if (!isSidebarResizing.value) return

  isSidebarResizing.value = false
  persistSidebarWidth()
  document.body.style.userSelect = previousBodyUserSelect
  document.body.style.cursor = previousBodyCursor

  window.removeEventListener('pointermove', handleSidebarResize)
  window.removeEventListener('pointerup', stopSidebarResize)
  window.removeEventListener('pointercancel', stopSidebarResize)
}

function resetSidebarWidth() {
  sidebarWidth.value = SIDEBAR_DEFAULT_WIDTH
  persistSidebarWidth()
}

function handleSidebarResizeKeydown(event: KeyboardEvent) {
  let nextWidth: number | null = null

  if (event.key === 'ArrowLeft') {
    nextWidth = sidebarWidth.value - 16
  } else if (event.key === 'ArrowRight') {
    nextWidth = sidebarWidth.value + 16
  } else if (event.key === 'Home') {
    nextWidth = SIDEBAR_MIN_WIDTH
  } else if (event.key === 'End') {
    nextWidth = SIDEBAR_MAX_WIDTH
  }

  if (nextWidth !== null) {
    event.preventDefault()
    sidebarWidth.value = clampSidebarWidth(nextWidth)
    persistSidebarWidth()
  }
}

const toggleDarkMode = () => {
  themeStore.toggleDarkMode()
}

function goToEditor(id: number | string) {
  router.push(`/editor/${id}`)
}

const primaryMenu = [
  { label: '全部备忘录', key: 'all', icon: DocumentTextOutline },
  { label: '收藏夹', key: 'favorite', icon: StarOutline },
  { label: '置顶', key: 'pinned', icon: PinOutline },
]

const favoriteCount = computed(() => memoStore.memos.filter((m) => m.is_favorite).length)
const pinnedCount = computed(() => memoStore.memos.filter((m) => m.is_pinned).length)

function menuCount(key: string) {
  if (key === 'favorite') return favoriteCount.value
  if (key === 'pinned') return pinnedCount.value
  if (key === 'all') return memoStore.memos.length
  if (key.startsWith('folder_')) {
    const id = parseInt(key.replace('folder_', ''), 10)
    return memoStore.memos.filter((m) => m.folder_id === id).length
  }
  return 0
}

const activeFolder = computed(() => {
  if (!activeMenuKey.value.startsWith('folder_')) return null
  const id = parseInt(activeMenuKey.value.replace('folder_', ''), 10)
  return folderStore.folders.find((f) => f.id === id) || null
})
const filterTitle = computed(() => {
  if (activeFolder.value) return activeFolder.value.name
  if (activeMenuKey.value === 'favorite') return '收藏夹'
  if (activeMenuKey.value === 'pinned') return '置顶备忘录'
  return '全部备忘录'
})
const filterEyebrow = computed(() => {
  if (activeFolder.value) return '文件夹'
  if (searchQuery.value.trim()) return '搜索结果'
  return '我的空间'
})
const emptyTitle = computed(() => {
  if (searchQuery.value.trim()) return '没有找到相关内容'
  if (activeMenuKey.value === 'favorite') return '还没有收藏的备忘录'
  if (activeMenuKey.value === 'pinned') return '还没有置顶的备忘录'
  if (activeFolder.value) return '这个文件夹还是空的'
  return '开始记录第一件事'
})
const emptyDescription = computed(() => {
  if (searchQuery.value.trim()) return '换一个关键词试试，或者清空搜索查看全部。'
  if (activeFolder.value) return '在文件夹里写下一条新备忘录，或从其他文件夹移入。'
  return '把灵感、待办和稍纵即逝的念头，轻轻放在这里。'
})
const userInitial = computed(() => {
  const name = authStore.user?.nickname || authStore.user?.username || '我'
  return name.charAt(0).toUpperCase()
})
const isAdmin = computed(() => authStore.user?.is_admin === true)
function folderCount(folderId: number) {
  return memoStore.memos.filter((m) => m.folder_id === folderId).length
}

const filteredMemos = computed(() => {
  let result = memoStore.memos
  if (activeMenuKey.value === 'favorite') {
    result = result.filter((m) => m.is_favorite)
  } else if (activeMenuKey.value === 'pinned') {
    result = result.filter((m) => m.is_pinned)
  } else if (activeMenuKey.value?.startsWith('folder_')) {
    const folderId = parseInt(activeMenuKey.value.replace('folder_', ''), 10)
    result = result.filter((m) => m.folder_id === folderId)
  }
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.trim().toLowerCase()
    result = result.filter((m) => {
      const title = (m.title || '').toLowerCase()
      const text = stripHtml(m.content || '').toLowerCase()
      return title.includes(q) || text.includes(q)
    })
  }
  return result
})

// 分页：仅展示当前页
const pagedMemos = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return filteredMemos.value.slice(start, start + pageSize)
})

// 切换筛选/搜索时回到第一页
watch([searchQuery, activeMenuKey], () => {
  currentPage.value = 1
})

// 数据变化后若当前页超出范围则收敛
watch(() => filteredMemos.value.length, (len) => {
  const maxPage = Math.max(1, Math.ceil(len / pageSize))
  if (currentPage.value > maxPage) currentPage.value = maxPage
})

function handleMenuSelect(key: string) {
  activeMenuKey.value = key
  if (isMobile.value) {
    sidebarOpen.value = false
  }
}

function handleSearch() {
  // filteredMemos is computed, no action needed
}

async function toggleFavorite(memo: Memo) {
  await memoStore.updateMemo(memo.id, { is_favorite: !memo.is_favorite })
  message.success(memo.is_favorite ? '已取消收藏' : '已收藏')
}

async function togglePin(memo: Memo) {
  await memoStore.updateMemo(memo.id, { is_pinned: !memo.is_pinned })
  message.success(memo.is_pinned ? '已取消置顶' : '已置顶')
}

async function handleDelete(id: number) {
  dialog.warning({
    title: '确认删除',
    content: '删除后无法恢复，确定要删除这条备忘录吗？',
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      await memoStore.deleteMemo(id)
      message.success('已删除')
    },
  })
}

async function saveFolder() {
  if (!folderForm.value.name) {
    message.warning('请输入文件夹名称')
    return
  }
  folderSaving.value = true
  try {
    await folderStore.createFolder({ name: folderForm.value.name })
    message.success('创建成功')
    showCreateFolderModal.value = false
    folderForm.value = { name: '' }
  } finally {
    folderSaving.value = false
  }
}

function openRenameFolder(id: number, name: string) {
  renameFolderForm.value = { id, name }
  showRenameFolderModal.value = true
}

async function submitRenameFolder() {
  if (!renameFolderForm.value.name) {
    message.warning('请输入文件夹名称')
    return
  }
  folderRenaming.value = true
  try {
    await folderStore.updateFolder(renameFolderForm.value.id, { name: renameFolderForm.value.name })
    message.success('重命名成功')
    showRenameFolderModal.value = false
  } finally {
    folderRenaming.value = false
  }
}

function confirmDeleteFolder(id: number, name: string) {
  const memoCount = memoStore.memos.filter((m) => m.folder_id === id).length
  dialog.warning({
    title: '确认删除',
    content: `文件夹「${name}」内有 ${memoCount} 条备忘录，删除后这些备忘录将变为未分类。确定删除吗？`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        await folderStore.deleteFolder(id)
        await memoStore.fetchMemos()
        message.success('已删除')
        if (activeMenuKey.value === `folder_${id}`) {
          activeMenuKey.value = 'all'
        }
      } catch {
        message.error('删除失败')
      }
    },
  })
}

function getFolderName(folderId: number | null): string {
  if (folderId == null) return ''
  const folder = folderStore.folders.find((f) => f.id === folderId)
  return folder?.name || ''
}

function stripHtml(html: string): string {
  const div = document.createElement('div')
  div.innerHTML = html
  return div.textContent || div.innerText || ''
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
    showSecurityModal.value = false
    securityForm.value = { questions: ['', '', ''], answers: ['', '', ''] }
  } catch (e: any) {
    message.error(e.response?.data?.error || '保存失败')
  } finally {
    securityLoading.value = false
  }
}


async function submitChangePassword() {
  const { oldPassword, newPassword, confirmPassword } = changePasswordForm.value
  if (!oldPassword) {
    message.warning('请输入旧密码')
    return
  }
  if (!newPassword) {
    message.warning('请输入新密码')
    return
  }
  if (newPassword !== confirmPassword) {
    message.warning('两次输入的密码不一致')
    return
  }
  changingPassword.value = true
  try {
    await authStore.changePassword(oldPassword, newPassword)
    message.success('密码修改成功')
    showChangePasswordModal.value = false
    changePasswordForm.value = { oldPassword: '', newPassword: '', confirmPassword: '' }
  } catch (e: any) {
    message.error(e.response?.data?.error || '修改失败')
  } finally {
    changingPassword.value = false
  }
}

const userMenuOptions = computed(() => {
  const opts: any[] = []
  if (authStore.user?.is_admin) {
    opts.push({
      label: '管理员',
      key: 'admin',
      props: {
        onClick: () => {
          router.push('/admin')
        },
      },
    })
  }
  opts.push({
    label: '修改密码',
    key: 'changePassword',
    props: {
      onClick: () => {
        showChangePasswordModal.value = true
      },
    },
  })
  opts.push({
    label: '安全设置',
    key: 'security',
    props: {
      onClick: () => {
        showSecurityModal.value = true
      },
    },
  })
  opts.push({
    label: '退出登录',
    key: 'logout',
    props: {
      onClick: () => {
        authStore.logout()
      },
    },
  })
  return opts
})

// 直接展示后端存储的北京时间，不做时区换算（避免二次偏移）
function formatDateTime(s?: string) {
  if (!s) return ''
  const m = s.replace('T', ' ').match(/(\d{4})-(\d{2})-(\d{2})[ ]?(\d{2}):(\d{2})/)
  if (!m) return s
  return `${m[1]}-${m[2]}-${m[3]} ${m[4]}:${m[5]}`
}

// 卡片时间保持简洁：今天 / 昨天 / 月日，悬停 title 仍可看完整时间。
function formatFriendlyTime(s?: string) {
  if (!s) return ''
  const m = s.replace('T', ' ').match(/(\d{4})-(\d{2})-(\d{2})[ ]?(\d{2}):(\d{2})/)
  if (!m) return s
  const beijing = new Date(Date.now() + 8 * 3600 * 1000)
  const today = beijing.toISOString().slice(0, 10)
  const yesterday = new Date(beijing.getTime() - 86400000).toISOString().slice(0, 10)
  const date = `${m[1]}-${m[2]}-${m[3]}`
  if (date === today) return `今天 ${m[4]}:${m[5]}`
  if (date === yesterday) return `昨天 ${m[4]}:${m[5]}`
  if (m[1] === today.slice(0, 4)) return `${Number(m[2])}月${Number(m[3])}日`
  return `${m[1]}年${Number(m[2])}月${Number(m[3])}日`
}

onMounted(async () => {
  await Promise.all([memoStore.fetchMemos(), folderStore.fetchFolders()])
  try {
    const res = await getVersion()
    appVersion.value = res.version || 'v1.1.1'
  } catch {
    // ignore version fetch errors
  }

  // 检查是否已设置安全问题，未设置则提示
  try {
    const res = await checkSecurityQuestion()
    if (!res.has_security_question) {
      showSecurityModal.value = true
    }
  } catch {
    // ignore check errors
  }
})
</script>