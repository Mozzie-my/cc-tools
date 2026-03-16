<script setup lang="ts">
import SideBar from './components/SideBar.vue'
import TitleBar from './components/TitleBar.vue'
</script>

<template>
  <div class="app-layout">
    <SideBar />
    <div class="main-area">
      <TitleBar />
      <div class="content-area">
        <router-view v-slot="{ Component }">
          <keep-alive>
            <component :is="Component" />
          </keep-alive>
        </router-view>
      </div>
    </div>
  </div>
</template>
