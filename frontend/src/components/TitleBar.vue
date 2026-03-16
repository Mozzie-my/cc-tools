<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useAppStore } from '../stores/app'
import { WindowMinimise, WindowMaximise, WindowClose } from '../../wailsjs/go/main/App'

const route = useRoute()
const appStore = useAppStore()

const pageNames: Record<string, string> = {
  '/cardkey': '卡密管理',
  '/script': '脚本管理',
  '/data': '数据管理',
  '/tool': '工具管理',
  '/setting': '系统设置',
}

const currentTitle = computed(() => pageNames[route.path] || 'CC Tool')

function windowMinimise() {
  WindowMinimise()
}

function windowMaximise() {
  WindowMaximise()
}

function windowClose() {
  WindowClose()
}

function toggleTheme() {
  appStore.toggleTheme()
}
</script>

<template>
  <div class="titlebar">
    <div class="titlebar-title">{{ currentTitle }}</div>
    <div class="titlebar-controls">
      <button class="titlebar-btn" title="置顶" @click.stop>📌</button>
      <button class="titlebar-btn" title="主题" @click.stop="toggleTheme">
        {{ appStore.theme === 'dark' ? '☀' : '🌙' }}
      </button>
      <button class="titlebar-btn" title="最小化" @click.stop="windowMinimise">─</button>
      <button class="titlebar-btn" title="最大化" @click.stop="windowMaximise">☐</button>
      <button class="titlebar-btn close" title="关闭" @click.stop="windowClose">✕</button>
    </div>
  </div>
</template>
