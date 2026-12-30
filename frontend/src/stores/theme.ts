import { defineStore } from 'pinia'
import { ref } from 'vue'

export type MemoPalette = 'qinglan' | 'paper'

const PALETTE_STORAGE_KEY = 'memo.palette'

function readPalette(): MemoPalette {
  if (typeof localStorage === 'undefined') return 'qinglan'
  return localStorage.getItem(PALETTE_STORAGE_KEY) === 'paper' ? 'paper' : 'qinglan'
}

function applyPalette(palette: MemoPalette) {
  if (typeof document !== 'undefined') {
    document.documentElement.dataset.theme = palette
  }
}

export const useThemeStore = defineStore('theme', () => {
  const darkMode = ref(localStorage.getItem('darkMode') === 'true')
  const palette = ref<MemoPalette>(readPalette())
  applyPalette(palette.value)

  function toggleDarkMode() {
    darkMode.value = !darkMode.value
    localStorage.setItem('darkMode', darkMode.value ? 'true' : 'false')
  }

  function setPalette(next: MemoPalette) {
    palette.value = next === 'paper' ? 'paper' : 'qinglan'
    localStorage.setItem(PALETTE_STORAGE_KEY, palette.value)
    applyPalette(palette.value)
  }

  return {
    darkMode,
    palette,
    toggleDarkMode,
    setPalette,
  }
})
