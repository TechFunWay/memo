<template>
  <div class="editor-page">
    <header class="editor-topbar">
      <div class="editor-topbar-left">
        <button type="button" class="memo-icon-btn" aria-label="返回备忘录列表" title="返回" @click="goBack">
          <ArrowBackOutline />
        </button>
        <h1 class="editor-topbar-title">{{ isEdit ? '编辑备忘录' : '新建备忘录' }}</h1>
        <span class="save-state" :class="{ 'is-saving': saving, 'is-dirty': dirty && !saving }" aria-live="polite">{{ saveStateLabel }}</span>
      </div>
      <div class="editor-topbar-right">
        <n-button class="editor-save-btn" type="primary" :loading="saving" @click="saveMemo">
          <template #icon><SaveOutline /></template>
          保存
        </n-button>
      </div>
    </header>

    <main class="editor-paper">
      <div class="editor-paper-head">
        <span class="editor-kicker">{{ isEdit ? '笔记 · 编辑' : '笔记 · 新建' }}</span>
        <input
          v-model="title"
          class="editor-title-input"
          type="text"
          placeholder="给这篇备忘录起个标题"
          aria-label="备忘录标题"
          autocomplete="off"
          @input="handleMetaChange"
        />
        <div class="editor-meta-row">
          <div class="editor-folder-row">
            <span class="editor-folder-label">归入</span>
            <n-select
              v-model:value="folderId"
              :options="folderOptions"
              placeholder="未分类"
              clearable
              size="small"
              aria-label="选择文件夹"
              class="editor-folder-select"
              @update:value="handleMetaChange"
            />
          </div>
        </div>
      </div>

      <div class="editor-format-bar" role="toolbar" aria-label="文字格式">
        <button type="button" class="format-btn" title="粗体（Ctrl+B）" aria-label="粗体" :disabled="saving" @click="execCmd('bold')">
          <span style="font-size:16px;font-weight:800">B</span>
        </button>
        <button type="button" class="format-btn" title="斜体（Ctrl+I）" aria-label="斜体" :disabled="saving" @click="execCmd('italic')">
          <span style="font-size:16px;font-style:italic;font-family:Georgia,serif">I</span>
        </button>
        <button type="button" class="format-btn" title="下划线（Ctrl+U）" aria-label="下划线" :disabled="saving" @click="execCmd('underline')">
          <span style="font-size:16px;text-decoration:underline;text-underline-offset:2px">U</span>
        </button>
        <button type="button" class="format-btn" title="删除线" aria-label="删除线" :disabled="saving" @click="execCmd('strikeThrough')">
          <span style="font-size:16px;text-decoration:line-through">S</span>
        </button>
        <span class="format-divider" aria-hidden="true" />
        <button type="button" class="format-btn" title="文字颜色" aria-label="文字颜色" :disabled="saving" @click="triggerColorPicker('foreColor')">
          <span class="format-color" aria-hidden="true">A</span>
        </button>
        <button type="button" class="format-btn" title="背景高亮" aria-label="背景高亮" :disabled="saving" @click="triggerColorPicker('hiliteColor')">
          <span class="format-highlight" aria-hidden="true">A</span>
        </button>
        <input ref="colorInputRef" type="color" class="hidden" @change="handleColorChange" />
        <span class="format-divider" aria-hidden="true" />
        <button type="button" class="format-btn" title="无序列表" aria-label="无序列表" :disabled="saving" @click="execCmd('insertUnorderedList')">
          <ListOutline />
        </button>
        <button type="button" class="format-btn" title="有序列表" aria-label="有序列表" :disabled="saving" @click="execCmd('insertOrderedList')">
          <List />
        </button>
        <button type="button" class="format-btn" title="二级标题" aria-label="标题" :disabled="saving" @click="execCmd('formatBlock', '<h2>')">
          <Text />
        </button>
        <button type="button" class="format-btn" title="清除格式" aria-label="清除格式" :disabled="saving" @click="execCmd('removeFormat')">
          <BrushOutline />
        </button>
        <span class="format-divider" aria-hidden="true" />
        <button type="button" class="format-btn" title="插入图片" aria-label="上传图片" :disabled="saving" @click="triggerImageUpload">
          <ImageOutline />
        </button>
        <input ref="imageInputRef" type="file" accept="image/*" class="hidden" @change="handleImageUpload" />
      </div>

      <div class="editor-body">
        <div
          ref="editorRef"
          class="memo-editor"
          contenteditable
          role="textbox"
          aria-label="备忘录正文编辑区"
          aria-multiline="true"
          spellcheck="true"
          data-placeholder="开始写点什么…"
          @input="handleInput"
          @paste="handlePaste"
          @keydown="handleKeydown"
        />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NButton, NIcon, NInput, NTooltip, NSelect, useMessage, useDialog } from 'naive-ui'
import {
  ArrowBackOutline,
  List,
  ListOutline,
  Text,
  BrushOutline,
  ImageOutline,
  SaveOutline,
} from '@vicons/ionicons5'
import { useMemoStore } from '@/stores/memo'
import { useFolderStore } from '@/stores/folder'
import { uploadImage } from '@/api/upload'
import { toRuntimeUploadHtml, toRuntimeUploadUrl, toStoredUploadHtml } from '@/utils/upload'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const dialog = useDialog()
const memoStore = useMemoStore()
const folderStore = useFolderStore()

const editorRef = ref<HTMLElement | null>(null)
const imageInputRef = ref<HTMLInputElement | null>(null)
const colorInputRef = ref<HTMLInputElement | null>(null)
const title = ref('')
const folderId = ref<number | null>(null)
const saving = ref(false)
const lastSaved = ref(false)
const isEdit = ref(false)
const memoId = ref<number | null>(null)
const currentColorCmd = ref('')

const htmlContent = ref('')
const dirty = ref(false)
let autoSaveTimer: ReturnType<typeof setTimeout> | null = null
let savedRange: Range | null = null

const folderOptions = computed(() =>
  folderStore.folders.map((f) => ({ label: f.name, value: f.id }))
)

const saveStateLabel = computed(() => {
  if (saving.value) return '保存中…'
  if (dirty.value) return '未保存'
  if (lastSaved.value) return '已保存'
  return '自动保存已开启'
})

function handleMetaChange() {
  if (!isEdit.value) return
  dirty.value = true
  triggerAutoSave()
}

function execCmd(command: string, value?: string) {
  editorRef.value?.focus()
  document.execCommand(command, false, value)
  handleInput()
}

function triggerColorPicker(command: string) {
  currentColorCmd.value = command
  colorInputRef.value?.click()
}

function handleColorChange(event: Event) {
  const input = event.target as HTMLInputElement
  const color = input.value
  if (color && currentColorCmd.value) {
    editorRef.value?.focus()
    document.execCommand(currentColorCmd.value, false, color)
    handleInput()
  }
  input.value = ''
}

function triggerImageUpload() {
  imageInputRef.value?.click()
}

async function handleImageUpload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  await insertImage(file)
  input.value = ''
}

async function insertImage(file: File) {
  if (!file.type.startsWith('image/')) {
    message.warning('请选择图片文件')
    return
  }

  try {
    // 上传后先把 /uploads/ 规范地址转换成当前入口（直连 / 飞牛网关）可访问的地址。
    const url = toRuntimeUploadUrl(await uploadImage(file))
    insertImageAtCaret(url)
  } catch (error: any) {
    message.error(error?.response?.data?.error || '图片上传失败')
  }
}

function rememberSelection() {
  const editor = editorRef.value
  const selection = window.getSelection()
  if (!editor || !selection || selection.rangeCount === 0) return
  const range = selection.getRangeAt(0)
  if (editor.contains(range.commonAncestorContainer)) {
    savedRange = range.cloneRange()
  }
}

function insertImageAtCaret(url: string) {
  const editor = editorRef.value
  if (!editor) return
  const selection = window.getSelection()
  let range: Range | null = null
  if (selection && selection.rangeCount > 0) {
    const current = selection.getRangeAt(0)
    if (editor.contains(current.commonAncestorContainer)) range = current.cloneRange()
  }
  if (!range && savedRange && editor.contains(savedRange.commonAncestorContainer)) {
    range = savedRange.cloneRange()
  }
  if (!range) {
    range = document.createRange()
    range.selectNodeContents(editor)
    range.collapse(false)
  }

  const image = document.createElement('img')
  image.src = url
  image.alt = '备忘录图片'
  range.deleteContents()
  range.insertNode(image)

  const after = document.createRange()
  after.setStartAfter(image)
  after.collapse(true)
  if (selection) {
    selection.removeAllRanges()
    selection.addRange(after)
  }
  savedRange = after.cloneRange()
  handleInput()
}

async function handlePaste(event: ClipboardEvent) {
  const items = event.clipboardData?.items
  if (!items) return

  for (const item of items) {
    if (item.type.startsWith('image/')) {
      event.preventDefault()
      const file = item.getAsFile()
      if (file) {
        await insertImage(file)
      }
      return
    }
  }
}

function handleInput() {
  htmlContent.value = editorRef.value?.innerHTML || ''
  dirty.value = true
  triggerAutoSave()
}

function triggerAutoSave() {
  if (!isEdit.value || !memoId.value) return
  if (autoSaveTimer) clearTimeout(autoSaveTimer)
  autoSaveTimer = setTimeout(() => {
    doAutoSave()
  }, 2000)
}

async function doAutoSave() {
  const content = toStoredUploadHtml(editorRef.value?.innerHTML || '')
  const plainText = editorRef.value?.innerText?.trim() || ''
  if (!title.value && !plainText) return
  if (!memoId.value) return

  saving.value = true
  try {
    await memoStore.updateMemo(memoId.value, {
      title: title.value,
      content,
      folder_id: folderId.value,
    })
    dirty.value = false
    lastSaved.value = true
    setTimeout(() => { lastSaved.value = false }, 3000)
  } catch {
    // 静默失败，避免干扰用户
  } finally {
    saving.value = false
  }
}

function handleKeydown(event: KeyboardEvent) {
  // Ctrl+S / Cmd+S 保存
  if ((event.ctrlKey || event.metaKey) && event.key === 's') {
    event.preventDefault()
    saveMemo()
  }
}

async function saveMemo() {
  const content = toStoredUploadHtml(editorRef.value?.innerHTML || '')
  const plainText = editorRef.value?.innerText?.trim() || ''

  if (!title.value && !plainText) {
    message.warning('请输入标题或内容')
    return
  }

  saving.value = true
  try {
    if (isEdit.value && memoId.value) {
      await memoStore.updateMemo(memoId.value, {
        title: title.value,
        content,
        folder_id: folderId.value,
      })
      dirty.value = false
      message.success('更新成功')
    } else {
      const res = await memoStore.createMemo({
        title: title.value,
        content,
        folder_id: folderId.value,
      })
      // 新创建后转为编辑模式，开启自动保存
      isEdit.value = true
      memoId.value = res.id
      dirty.value = false
      message.success('保存成功')
    }
    lastSaved.value = true
    setTimeout(() => { lastSaved.value = false }, 3000)
  } finally {
    saving.value = false
  }
}

function goBack() {
  if (dirty.value) {
    dialog.warning({
      title: '提示',
      content: '内容未保存，确定要离开吗？',
      positiveText: '确定离开',
      negativeText: '继续编辑',
      onPositiveClick: () => {
        router.push('/')
      },
    })
    return
  }
  router.push('/')
}

onMounted(async () => {
  document.addEventListener('selectionchange', rememberSelection)
  await folderStore.fetchFolders()

  const id = route.params.id as string
  if (id && id !== 'new') {
    isEdit.value = true
    memoId.value = parseInt(id, 10)
    // 先从 store 中找，如果找不到再从 API 加载
    let memo = memoStore.memos.find((m) => m.id === memoId.value)
    if (!memo) {
      try {
        await memoStore.fetchMemoDetail(memoId.value)
        memo = memoStore.currentMemo
      } catch {
        message.error('备忘录不存在')
        router.push('/')
        return
      }
    }
    if (memo) {
      title.value = memo.title
      folderId.value = memo.folder_id
      if (editorRef.value) {
        const runtimeHtml = toRuntimeUploadHtml(memo.content || '')
        editorRef.value.innerHTML = runtimeHtml
        htmlContent.value = runtimeHtml
      }
    }
  }
})

onUnmounted(() => {
  document.removeEventListener('selectionchange', rememberSelection)
  if (autoSaveTimer) clearTimeout(autoSaveTimer)
})
</script>
