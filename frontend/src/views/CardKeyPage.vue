<script setup lang="ts">
</script>

<template>
  <div class="page">
    <div class="page-header">
      <h2 class="page-title">卡密管理</h2>
    </div>
    <div class="card">
      <div class="card-title">授权信息</div>
      <div class="config-row">
        <span class="config-label">卡密:</span>
        <input class="input config-value" type="text" placeholder="请输入卡密" />
        <button class="btn btn-primary">登录</button>
      </div>
      <div class="config-row">
        <span class="config-label">状态:</span>
        <span style="color: var(--text-secondary)">未登录</span>
      </div>
      <div class="config-row">
        <span class="config-label">到期时间:</span>
        <span style="color: var(--text-secondary)">--</span>
      </div>
    </div>
  </div>
</template>
