<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { GetAllSettings, SaveSettings, SelectBrowserPath, SelectBinDBPath, BitCleanAllProfiles } from '../../wailsjs/go/main/App'

const saving = ref(false)
const statusMsg = ref('')

const form = ref({
  browser_type: 'local',
  browser_path: '',
  browser_headless: 'true',
  browser_user_agent: '',
  proxy_type: 'HTTP',
  proxy_address: '',
  proxy_api: '',
  captcha_platform: '2Captcha',
  captcha_api_key: '',
  bin_db_path: '',
})

onMounted(async () => {
  try {
    const settings = await GetAllSettings()
    for (const key of Object.keys(form.value) as (keyof typeof form.value)[]) {
      if (settings[key] !== undefined && settings[key] !== '') {
        form.value[key] = settings[key]
      }
    }
  } catch (e) {
    console.error('Failed to load settings', e)
  }
})

async function save() {
  saving.value = true
  statusMsg.value = ''
  try {
    await SaveSettings(form.value as unknown as Record<string, string>)
    statusMsg.value = '设置已保存'
    setTimeout(() => { statusMsg.value = '' }, 2000)
  } catch (e: any) {
    statusMsg.value = '保存失败: ' + (e?.message || e)
  } finally {
    saving.value = false
  }
}

async function pickBrowserPath() {
  try {
    const path = await SelectBrowserPath()
    if (path) form.value.browser_path = path
  } catch (_) {}
}

async function pickBinDBPath() {
  try {
    const path = await SelectBinDBPath()
    if (path) form.value.bin_db_path = path
  } catch (_) {}
}

async function cleanBitProfiles() {
  try {
    const res = await BitCleanAllProfiles()
    alert(res.message || `已清理 ${res.deleted} 个窗口`)
  } catch (e: any) {
    alert('清理失败: ' + (e?.message || e))
  }
}
</script>

<template>
  <div class="page">
    <div class="page-header">
      <h2 class="page-title">系统设置</h2>
    </div>

    <div class="config-section card" style="margin-bottom: 16px;">
      <div class="config-section-title">浏览器配置</div>
      <div class="config-row">
        <span class="config-label">浏览器类型:</span>
        <select class="input" style="width: 150px;" v-model="form.browser_type">
          <option value="local">本地Chrome</option>
          <option value="bitbrowser">比特浏览器</option>
        </select>
        <button v-if="form.browser_type === 'bitbrowser'" class="btn" style="margin-left: 8px; padding: 4px 12px; font-size: 12px; background: var(--color-danger); color: #fff; border: none;" @click="cleanBitProfiles">
          清理所有窗口
        </button>
      </div>
      <div class="config-row" v-if="form.browser_type === 'local'">
        <span class="config-label">浏览器路径:</span>
        <input class="input config-value" type="text" v-model="form.browser_path"
               placeholder="Chrome/Edge 可执行文件路径" />
        <button class="btn btn-primary" @click="pickBrowserPath">选择</button>
      </div>
      <div class="config-row">
        <span class="config-label">无头模式:</span>
        <label class="toggle-label">
          <input type="checkbox" :checked="form.browser_headless === 'true'"
                 @change="form.browser_headless = ($event.target as HTMLInputElement).checked ? 'true' : 'false'" />
          <span>启用</span>
        </label>
      </div>
      <div class="config-row">
        <span class="config-label">User-Agent:</span>
        <input class="input config-value" type="text" v-model="form.browser_user_agent"
               placeholder="自定义 UA (留空使用默认)" />
      </div>
    </div>

    <div class="config-section card" style="margin-bottom: 16px;">
      <div class="config-section-title">代理配置</div>
      <div class="config-row">
        <span class="config-label">代理类型:</span>
        <select class="input" style="width: 150px;" v-model="form.proxy_type">
          <option>HTTP</option>
          <option>SOCKS5</option>
        </select>
      </div>
      <div class="config-row">
        <span class="config-label">代理地址:</span>
        <input class="input config-value" type="text" v-model="form.proxy_address"
               placeholder="ip:port 或 ip:port:user:pass" />
      </div>
      <div class="config-row">
        <span class="config-label">代理API:</span>
        <input class="input config-value" type="text" v-model="form.proxy_api"
               placeholder="代理提取API地址" />
      </div>
    </div>

    <div class="config-section card" style="margin-bottom: 16px;">
      <div class="config-section-title">验证码配置</div>
      <div class="config-row">
        <span class="config-label">平台:</span>
        <select class="input" style="width: 150px;" v-model="form.captcha_platform">
          <option>2Captcha</option>
          <option>CapSolver</option>
          <option>YesCaptcha</option>
          <option>OhMyCaptcha</option>
        </select>
      </div>
      <div class="config-row">
        <span class="config-label">API Key:</span>
        <input class="input config-value" type="text" v-model="form.captcha_api_key"
               placeholder="输入验证码平台API Key" />
      </div>
    </div>

    <div class="config-section card" style="margin-bottom: 16px;">
      <div class="config-section-title">数据库配置</div>
      <div class="config-row">
        <span class="config-label">BIN数据库:</span>
        <input class="input config-value" type="text" v-model="form.bin_db_path"
               placeholder="bin.db 文件路径" />
        <button class="btn btn-primary" @click="pickBinDBPath">选择</button>
      </div>
    </div>

    <div style="display: flex; align-items: center; gap: 12px; margin-top: 20px;">
      <button class="btn btn-primary" @click="save" :disabled="saving">
        {{ saving ? '保存中...' : '保存设置' }}
      </button>
      <span v-if="statusMsg" :style="{ color: statusMsg.startsWith('保存失败') ? 'var(--color-danger)' : 'var(--color-success)', fontSize: '12px' }">
        {{ statusMsg }}
      </span>
    </div>
  </div>
</template>

<style scoped>
.toggle-label {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--text-secondary);
  cursor: pointer;
}
.toggle-label input[type="checkbox"] {
  accent-color: var(--color-primary);
}
</style>
