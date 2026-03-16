<script setup lang="ts">
import { useRouter, useRoute } from 'vue-router'
import { useAppStore } from '../stores/app'

const router = useRouter()
const route = useRoute()
const appStore = useAppStore()

const navItems = [
  { path: '/cardkey', label: '卡密管理', icon: '🔑' },
  { path: '/script', label: '脚本管理', icon: '📜' },
  { path: '/data', label: '数据管理', icon: '📊' },
  { path: '/tool', label: '工具管理', icon: '🔧' },
  { path: '/setting', label: '系统设置', icon: '⚙' },
]

function navigateTo(path: string, name: string) {
  router.push(path)
  appStore.setCurrentPage(name)
}
</script>

<template>
  <aside class="sidebar">
    <div class="sidebar-logo">
      <span class="logo-icon">CC Tool</span>
      <span class="logo-text">CC Tool - v{{ appStore.version }}</span>
    </div>
    <nav class="sidebar-nav">
      <div
        v-for="item in navItems"
        :key="item.path"
        class="nav-item"
        :class="{ active: route.path === item.path }"
        @click="navigateTo(item.path, item.label)"
      >
        <span class="nav-icon">{{ item.icon }}</span>
        <span>{{ item.label }}</span>
      </div>
    </nav>
  </aside>
</template>
