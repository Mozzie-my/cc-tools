<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import {
  ListScripts, CreateScript, UpdateScript, DeleteScript,
  StartScript, StopScript, GetRunStatus, GetRunLogs, ClearRunLogs,
  DebugContinue,
} from '../../wailsjs/go/main/App'
import { EventsOn, EventsOff } from '../../wailsjs/runtime/runtime'

// ── Script list ──
type Step = {
  action: string
  selector: string
  value: string
}
type ScriptItem = {
  id: number
  name: string
  siteUrl: string
  steps: Step[]
  createdAt?: any
  updatedAt?: any
}

const scripts = ref<ScriptItem[]>([])
const selectedId = ref<number>(0)
const loading = ref(false)
const pageTab = ref<'script' | 'history'>('script')

async function loadScripts() {
  loading.value = true
  try {
    scripts.value = await ListScripts()
  } catch (e) { console.error(e) }
  loading.value = false
}

onMounted(loadScripts)

// ── Editor ──
const showEditor = ref(false)
const editMode = ref<'create' | 'edit'>('create')
const editForm = ref<{ name: string; siteUrl: string; steps: Step[] }>({
  name: '', siteUrl: '', steps: [],
})

function openCreate() {
  editMode.value = 'create'
  editForm.value = { name: '', siteUrl: '', steps: [{ action: 'navigate', selector: '', value: '' }] }
  showEditor.value = true
}

function openEdit(s: ScriptItem) {
  editMode.value = 'edit'
  selectedId.value = s.id
  editForm.value = {
    name: s.name,
    siteUrl: s.siteUrl,
    steps: s.steps?.length ? JSON.parse(JSON.stringify(s.steps)) : [{ action: 'navigate', selector: '', value: '' }],
  }
  showEditor.value = true
}

async function saveScript() {
  try {
    if (editMode.value === 'create') {
      await CreateScript({
        id: 0, name: editForm.value.name, siteUrl: editForm.value.siteUrl,
        steps: editForm.value.steps,
      } as any)
    } else {
      await UpdateScript({
        id: selectedId.value, name: editForm.value.name, siteUrl: editForm.value.siteUrl,
        steps: editForm.value.steps,
      } as any)
    }
    showEditor.value = false
    await loadScripts()
  } catch (e: any) {
    alert(e?.message || e)
  }
}

async function removeScript(id: number) {
  if (!confirm('确认删除此脚本?')) return
  await DeleteScript(id)
  if (selectedId.value === id) selectedId.value = 0
  await loadScripts()
}

function addStep() {
  editForm.value.steps.push({ action: 'click', selector: '', value: '' })
}
function removeStep(i: number) {
  editForm.value.steps.splice(i, 1)
}
function moveStep(i: number, dir: number) {
  const j = i + dir
  if (j < 0 || j >= editForm.value.steps.length) return
  const tmp = editForm.value.steps[i]
  editForm.value.steps[i] = editForm.value.steps[j]
  editForm.value.steps[j] = tmp
}

const actionOptions = [
  { value: 'navigate', label: '导航到URL' },
  { value: 'click', label: '点击元素' },
  { value: 'fill', label: '填写输入框' },
  { value: 'fill_iframe', label: '填写iframe内输入框' },
  { value: 'wait', label: '等待(ms)' },
  { value: 'wait_selector', label: '等待元素' },
  { value: 'captcha', label: '解决验证码(v2)' },
  { value: 'captcha_v3', label: '解决验证码(v3)' },
  { value: 'captcha_enterprise', label: '解决验证码(Enterprise)' },
  { value: 'detect_captcha', label: '检测验证码类型' },
  { value: 'eval', label: '执行JS' },
  { value: 'check', label: '检查文本' },
  { value: 'screenshot', label: '截图' },
]

// ── Script templates ──
const scriptTemplates = [
  {
    label: 'Paramount+ (自动打码)',
    name: 'Paramount+',
    siteUrl: 'https://www.paramountplus.com',
    steps: [
      // 1. Navigate to Paramount+
      { action: 'navigate', selector: '', value: 'https://www.paramountplus.com' },
      { action: 'wait', selector: '', value: '5000' },
      // 2. Human-like mouse movement on homepage
      { action: 'human_move', selector: '', value: '' },
      // 3. Click GET STARTED
      { action: 'eval', selector: '', value: `(function(){ var el = document.querySelector('a.js-cta-tracking'); if(el) el.click(); else window.location.href='/account/user-flow/f-upsell/'; })()` },
      { action: 'wait', selector: '', value: '5000' },
      // 4. Select Essential $8.99 plan
      { action: 'eval', selector: '', value: `(function(){ var btns = document.querySelectorAll('.qt-continuebtn'); if(btns.length > 1) btns[1].click(); else if(btns.length === 1) btns[0].click(); })()` },
      { action: 'wait', selector: '', value: '8000' },
      // 5. Fill registration form
      { action: 'fill', selector: 'input[name="fullName"]', value: '{{card_holder}}' },
      { action: 'fill', selector: 'input[name="email"]', value: '{{temp_email}}' },
      { action: 'fill', selector: 'input[name="password"]', value: 'Pp@{{card_cvv}}2025!' },
      { action: 'fill', selector: 'input[name="zip"]', value: '{{address_zip}}' },
      { action: 'fill', selector: 'input[name="birthday"]', value: '{{address_birthdate}}' },
      { action: 'eval', selector: '', value: `(function(){ var s = document.getElementById('gender'); if(s){ s.value = '{{address_gender}}'; s.dispatchEvent(new Event('change',{bubbles:true})); } })()` },
      // 6. Click Agree & Continue
      { action: 'eval', selector: '', value: `(function(){ var el = document.querySelector('.qt-continuebtn'); if(el) el.click(); })()` },
      { action: 'wait', selector: '', value: '8000' },
      // 7. Fill billing address
      { action: 'fill', selector: '#address1', value: '{{address_street}}' },
      { action: 'fill', selector: '#city', value: '{{address_city}}' },
      { action: 'eval', selector: '', value: `(function(){ var s = document.getElementById('state'); if(s){ s.value = '{{address_state}}'; s.dispatchEvent(new Event('change',{bubbles:true})); } })()` },
      { action: 'fill', selector: '#postal_code', value: '{{address_zip}}' },
      // 8. Fill card info in Recurly iframes
      { action: 'fill_iframe', selector: '#cc-number', value: '{{card_number}}' },
      { action: 'fill_iframe', selector: '#cc-expire-month', value: '{{card_month}}' },
      { action: 'fill_iframe', selector: '#cc-expire-year', value: '{{card_year_full}}' },
      { action: 'fill_iframe', selector: '#cc-cvv', value: '{{card_cvv}}' },
      { action: 'screenshot', selector: '', value: '' },
      // 9. Hook XHR to monitor response
      { action: 'hook_xhr', selector: 'processPayment', value: '' },
      // 10. Solve reCAPTCHA Enterprise
      { action: 'captcha_enterprise', selector: '6Lc9vl8hAAAAADbAKaH_26skdqX2JDcZdVMEJzio', value: 'FORM_PAYMENT|https://www.paramountplus.com/' },
      // 11. Click SUBSCRIBE
      { action: 'click_element', selector: '.qt-submitbtn', value: '' },
      // 12. Wait for payment response (auto-retry on recaptcha failure)
      { action: 'wait_response', selector: 'processPayment', value: '30000' },
      { action: 'screenshot', selector: '', value: '' },
    ],
  },
]
const showTemplates = ref(false)
function applyTemplate(tpl: typeof scriptTemplates[0]) {
  editForm.value.name = tpl.name
  editForm.value.siteUrl = tpl.siteUrl
  editForm.value.steps = JSON.parse(JSON.stringify(tpl.steps))
  showTemplates.value = false
}

// ── Preset steps ──
const presetSteps = [
  {
    label: 'reCAPTCHA Hook提取SiteKey',
    step: {
      action: 'eval', selector: '',
      value: `(function(){try{var originalExecute;if(typeof grecaptcha!=='undefined'){if(typeof grecaptcha.enterprise!=='undefined'){originalExecute=grecaptcha.enterprise.execute;grecaptcha.enterprise.execute=function(sitekey,options){alert('Sitekey: '+sitekey+'\\nAction: '+options.action);originalExecute(sitekey,options)};}else if(typeof grecaptcha.execute!=='undefined'){originalExecute=grecaptcha.execute;grecaptcha.execute=function(sitekey,options){alert('Sitekey: '+sitekey+'\\nAction: '+options.action);originalExecute(sitekey,options)};}}else{alert("Captcha not found");}}catch(error){console.error(error);}})();`,
    },
  },
  {
    label: 'reCAPTCHA 全量信息提取',
    step: {
      action: 'eval', selector: '',
      value: `(function(){function findRecaptchaClients(){if(typeof ___grecaptcha_cfg!=='undefined'){return Object.entries(___grecaptcha_cfg.clients).map(function(e){var cid=e[0],client=e[1];var data={id:cid,version:cid>=10000?'V3':'V2'};var objects=Object.entries(client).filter(function(e){return e[1]&&typeof e[1]==='object'});objects.forEach(function(e){var toplevelKey=e[0],toplevel=e[1];var found=Object.entries(toplevel).find(function(e){return e[1]&&typeof e[1]==='object'&&'sitekey' in e[1]&&'size' in e[1]});if(typeof toplevel==='object'&&toplevel instanceof HTMLElement&&toplevel.tagName==='DIV'){data.pageurl=toplevel.baseURI}if(found){var sublevelKey=found[0],sublevel=found[1];data.sitekey=sublevel.sitekey;var callbackKey=data.version==='V2'?'callback':'promise-callback';var callback=sublevel[callbackKey];if(!callback){data.callback=null;data.function=null}else{data.function=callback;var keys=[cid,toplevelKey,sublevelKey,callbackKey].map(function(key){return "['"+key+"']"}).join('');data.callback='___grecaptcha_cfg.clients'+keys}}});return data})}return[]}var res=findRecaptchaClients();console.log(res);JSON.stringify(res)})()`,
    },
  },
]

const showPresets = ref(false)

function insertPreset(preset: typeof presetSteps[0]) {
  editForm.value.steps.push({ ...preset.step })
  showPresets.value = false
}

// ── Run config ──
const runConfig = ref({
  concurrency: 1,
  intervalMs: 1000,
  timeoutSec: 60,
  cards: '',
  useProxy: false,
  debugMode: false,
})

const runStatus = ref({ running: false, total: 0, completed: 0, success: 0, failed: 0, current: '' })
const runLogs = ref<any[]>([])

// ── Debug mode state ──
const debugPaused = ref(false)
const debugStepInfo = ref({ step: 0, total: 0, action: '', selector: '', value: '' })
const debugStepResults = ref<Array<{ step: number; action: string; status: string; error?: string }>>([])
const screenshots = ref<Array<{ step: number; data: string; file: string }>>([])
const showScreenshot = ref('')

function onDebugContinue() {
  debugPaused.value = false
  DebugContinue()
}

let statusTimer: any = null

async function startRun() {
  if (!selectedId.value) { alert('请先选择一个脚本'); return }
  if (!runConfig.value.cards.trim()) { alert('请输入卡料数据'); return }
  debugStepResults.value = []
  screenshots.value = []
  try {
    await StartScript({
      scriptId: selectedId.value,
      concurrency: runConfig.value.concurrency,
      intervalMs: runConfig.value.intervalMs,
      timeoutSec: runConfig.value.timeoutSec,
      cards: runConfig.value.cards,
      useProxy: runConfig.value.useProxy,
      debugMode: runConfig.value.debugMode,
    } as any)
    pollStatus()
  } catch (e: any) {
    alert(e?.message || e)
  }
}

async function stopRun() {
  StopScript()
}

function pollStatus() {
  if (statusTimer) clearInterval(statusTimer)
  statusTimer = setInterval(async () => {
    try {
      runStatus.value = await GetRunStatus()
      if (!runStatus.value.running) {
        clearInterval(statusTimer)
        statusTimer = null
      }
    } catch (_) {}
  }, 500)
}

// Event-based log updates
function onProgress(data: any) {
  runLogs.value.unshift({
    card: data.card,
    status: data.status,
    message: data.message,
  })
  if (runLogs.value.length > 200) runLogs.value.length = 200
}

onMounted(() => {
  EventsOn('script:done', () => {
    if (pageTab.value === 'history') loadHistory()
  })
  EventsOn('script:progress', onProgress)
  EventsOn('script:debug_pause', (data: any) => {
    debugPaused.value = true
    debugStepInfo.value = data
  })
  EventsOn('script:debug_step_done', (data: any) => {
    debugStepResults.value.push(data)
  })
  EventsOn('script:screenshot', (data: any) => {
    screenshots.value.push({ step: data.step, data: data.data, file: data.file })
    runLogs.value.unshift({
      card: `步骤${data.step}`,
      status: 'info',
      message: `[screenshot] 已保存: ${data.file}`,
    })
  })
  EventsOn('script:log', (data: any) => {
    runLogs.value.unshift({
      card: `步骤${data.step}`,
      status: 'info',
      message: `[${data.action}] ${data.message}`,
    })
  })
})

onUnmounted(() => {
  EventsOff('script:done')
  EventsOff('script:progress')
  EventsOff('script:debug_pause')
  EventsOff('script:debug_step_done')
  EventsOff('script:screenshot')
  EventsOff('script:log')
  if (statusTimer) clearInterval(statusTimer)
})

function copyLogs() {
  const text = runLogs.value.map(l => `${l.card}\t${l.status === 'success' ? '成功' : '失败'}\t${l.message}`).join('\n')
  navigator.clipboard.writeText(text)
}

async function clearLogs() {
  if (selectedId.value) {
    await ClearRunLogs(selectedId.value)
  }
  runLogs.value = []
}

const selectedScript = computed(() => scripts.value.find(s => s.id === selectedId.value))
const progressPct = computed(() => {
  if (runStatus.value.total === 0) return 0
  return Math.round((runStatus.value.completed / runStatus.value.total) * 100)
})

// ── History records ──
const historyLogs = ref<any[]>([])
const historyTotal = ref(0)
const historyPage = ref(1)
const historyPageSize = 50
const historyFilter = ref<number>(0) // 0 = all scripts
const historyLoading = ref(false)

async function loadHistory() {
  historyLoading.value = true
  try {
    const res = await GetRunLogs(historyFilter.value, historyPage.value, historyPageSize)
    historyLogs.value = res.items || []
    historyTotal.value = res.total || 0
  } catch (e) { console.error(e) }
  historyLoading.value = false
}

function historyPrev() {
  if (historyPage.value > 1) {
    historyPage.value--
    loadHistory()
  }
}
function historyNext() {
  if (historyPage.value * historyPageSize < historyTotal.value) {
    historyPage.value++
    loadHistory()
  }
}

function copyHistory() {
  const text = historyLogs.value.map((l: any) =>
    `${l.createdAt}\t${l.card}\t${l.status === 'success' ? '成功' : '失败'}\t${l.message}`
  ).join('\n')
  navigator.clipboard.writeText(text)
}

const historyTotalPages = computed(() => Math.max(1, Math.ceil(historyTotal.value / historyPageSize)))

function formatTime(t: string) {
  if (!t) return ''
  const d = new Date(t)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth()+1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

async function clearHistoryLogs() {
  if (!confirm('确认清空历史记录?')) return
  await ClearRunLogs(historyFilter.value)
  await loadHistory()
}
</script>

<template>
  <div class="page">
    <div class="tabs">
      <div class="tab-item" :class="{ active: pageTab === 'script' }" @click="pageTab = 'script'">自定义脚本</div>
      <div class="tab-item" :class="{ active: pageTab === 'history' }" @click="pageTab = 'history'; loadHistory()">历史记录</div>
    </div>

    <!-- History tab -->
    <div v-if="pageTab === 'history'" style="padding: 0;">
      <div class="card">
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px;">
          <span class="card-title" style="margin-bottom: 0;">运行历史 ({{ historyTotal }}条)</span>
          <div style="display: flex; gap: 6px; align-items: center;">
            <select class="input" v-model.number="historyFilter" @change="historyPage = 1; loadHistory()" style="width: 150px; font-size: 12px;">
              <option :value="0">全部脚本</option>
              <option v-for="s in scripts" :key="s.id" :value="s.id">{{ s.name }}</option>
            </select>
            <button class="btn-sm" @click="copyHistory" v-if="historyLogs.length">复制</button>
            <button class="btn-sm btn-sm-danger" @click="clearHistoryLogs">清空</button>
          </div>
        </div>
        <table class="table-skeleton">
          <thead>
            <tr>
              <th style="width: 50px;">#</th>
              <th style="width: 160px;">时间</th>
              <th>卡料</th>
              <th style="width: 60px;">状态</th>
              <th>消息</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="historyLoading">
              <td colspan="5" style="text-align: center; color: var(--text-muted);">加载中...</td>
            </tr>
            <tr v-else-if="!historyLogs.length">
              <td colspan="5" style="text-align: center; color: var(--text-muted);">暂无记录</td>
            </tr>
            <tr v-for="(log, i) in historyLogs" :key="log.id" class="selectable">
              <td>{{ (historyPage - 1) * historyPageSize + i + 1 }}</td>
              <td style="font-size: 11px; color: var(--text-muted);">{{ formatTime(log.createdAt) }}</td>
              <td style="font-family: Consolas, monospace; font-size: 11px;">{{ log.card }}</td>
              <td>
                <span :style="{ color: log.status === 'success' ? 'var(--color-success)' : 'var(--color-danger)', fontWeight: 600, fontSize: '11px' }">
                  {{ log.status === 'success' ? '成功' : '失败' }}
                </span>
              </td>
              <td style="font-size: 11px; color: var(--text-secondary);">{{ log.message }}</td>
            </tr>
          </tbody>
        </table>
        <div v-if="historyTotal > historyPageSize" style="display: flex; justify-content: center; align-items: center; gap: 12px; margin-top: 10px; font-size: 12px;">
          <button class="btn-sm" @click="historyPrev" :disabled="historyPage <= 1">上一页</button>
          <span style="color: var(--text-muted);">{{ historyPage }} / {{ historyTotalPages }}</span>
          <button class="btn-sm" @click="historyNext" :disabled="historyPage >= historyTotalPages">下一页</button>
        </div>
      </div>
    </div>

    <div v-show="pageTab === 'script'" class="split-layout">
      <!-- Left: script list + logs -->
      <div class="split-left">
        <div class="card" style="margin-bottom: 12px;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px;">
            <span class="card-title" style="margin-bottom: 0;">脚本列表</span>
            <button class="btn btn-primary" @click="openCreate">+ 新建脚本</button>
          </div>
          <table class="table-skeleton">
            <thead>
              <tr>
                <th style="width: 40px;">#</th>
                <th>脚本名称</th>
                <th>目标网站</th>
                <th style="width: 80px;">步骤数</th>
                <th style="width: 140px;">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="!scripts.length" class="empty-row">
                <td colspan="5">暂无脚本，点击"新建脚本"创建</td>
              </tr>
              <tr v-for="(s, i) in scripts" :key="s.id"
                  :class="{ 'row-selected': selectedId === s.id }"
                  @click="selectedId = s.id" style="cursor: pointer;">
                <td>{{ i + 1 }}</td>
                <td>{{ s.name }}</td>
                <td class="text-ellipsis">{{ s.siteUrl }}</td>
                <td>{{ s.steps?.length || 0 }}</td>
                <td>
                  <button class="btn-sm" @click.stop="openEdit(s)">编辑</button>
                  <button class="btn-sm btn-sm-danger" @click.stop="removeScript(s.id)">删除</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Run logs -->
        <div class="card" style="flex: 1; display: flex; flex-direction: column; min-height: 0;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
            <span class="card-title" style="margin-bottom: 0;">运行日志</span>
            <div style="display: flex; gap: 4px;">
              <button class="btn-sm" @click="copyLogs" v-if="runLogs.length">复制</button>
              <button class="btn-sm" @click="clearLogs">清空</button>
            </div>
          </div>
          <div class="log-container selectable">
            <div v-if="!runLogs.length" style="color: var(--text-muted); text-align: center; padding: 20px;">
              暂无日志
            </div>
            <div v-for="(log, i) in runLogs" :key="i" class="log-line"
                 :class="'log-' + log.status">
              <span class="log-card">{{ log.card }}</span>
              <span class="log-status">{{ log.status === 'success' ? '成功' : log.status === 'info' ? '信息' : '失败' }}</span>
              <span class="log-msg">{{ log.message }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Right: run config panel -->
      <div class="split-right">
        <div class="card" style="margin-bottom: 12px;">
          <div class="card-title">运行配置</div>
          <div class="config-row">
            <span class="config-label">当前脚本:</span>
            <span style="color: var(--color-primary); font-size: 12px;">
              {{ selectedScript?.name || '未选择' }}
            </span>
          </div>
          <div class="config-row">
            <span class="config-label">并发数:</span>
            <input class="input config-value" type="number" v-model.number="runConfig.concurrency" min="1" max="20" />
          </div>
          <div class="config-row">
            <span class="config-label">间隔(ms):</span>
            <input class="input config-value" type="number" v-model.number="runConfig.intervalMs" min="0" />
          </div>
          <div class="config-row">
            <span class="config-label">超时(s):</span>
            <input class="input config-value" type="number" v-model.number="runConfig.timeoutSec" min="5" />
          </div>
          <div class="config-row">
            <span class="config-label">使用代理:</span>
            <label class="toggle-label">
              <input type="checkbox" v-model="runConfig.useProxy" /> 启用
            </label>
          </div>
          <div class="config-row">
            <span class="config-label">调试模式:</span>
            <label class="toggle-label">
              <input type="checkbox" v-model="runConfig.debugMode" /> 启用 (逐步执行)
            </label>
          </div>
          <div style="display: flex; gap: 8px; margin-top: 12px;">
            <button class="btn btn-primary" style="flex: 1;" @click="startRun"
                    :disabled="runStatus.running">
              {{ runStatus.running ? '运行中...' : '开始运行' }}
            </button>
            <button class="btn btn-danger" style="flex: 1;" @click="stopRun"
                    :disabled="!runStatus.running">
              停止
            </button>
          </div>
        </div>

        <!-- Progress -->
        <div class="card" style="margin-bottom: 12px;" v-if="runStatus.total > 0">
          <div class="card-title">运行进度</div>
          <div class="progress-bar">
            <div class="progress-fill" :style="{ width: progressPct + '%' }"></div>
          </div>
          <div class="progress-stats">
            <span>总计: {{ runStatus.total }}</span>
            <span style="color: var(--color-success);">成功: {{ runStatus.success }}</span>
            <span style="color: var(--color-danger);">失败: {{ runStatus.failed }}</span>
            <span>{{ progressPct }}%</span>
          </div>
        </div>

        <!-- Debug panel -->
        <div class="card" style="margin-bottom: 12px;" v-if="runConfig.debugMode && runStatus.running">
          <div class="card-title" style="color: #f0a020;">调试模式</div>
          <div v-if="debugPaused" style="margin-bottom: 8px;">
            <div style="background: var(--bg-input); border-radius: 6px; padding: 10px; margin-bottom: 8px;">
              <div style="font-size: 12px; margin-bottom: 4px; color: var(--text-muted);">
                即将执行步骤 {{ debugStepInfo.step }} / {{ debugStepInfo.total }}
              </div>
              <div style="font-size: 13px; font-weight: 600; color: var(--accent);">
                {{ debugStepInfo.action }}
              </div>
              <div v-if="debugStepInfo.selector" style="font-size: 11px; color: var(--text-secondary); margin-top: 2px; word-break: break-all;">
                选择器: {{ debugStepInfo.selector }}
              </div>
              <div v-if="debugStepInfo.value" style="font-size: 11px; color: var(--text-secondary); margin-top: 2px; word-break: break-all; max-height: 60px; overflow: auto;">
                值: {{ debugStepInfo.value.length > 100 ? debugStepInfo.value.substring(0, 100) + '...' : debugStepInfo.value }}
              </div>
            </div>
            <button class="btn btn-primary" @click="onDebugContinue" style="width: 100%; padding: 8px;">
              ▶ 继续执行
            </button>
          </div>
          <div v-else style="font-size: 12px; color: var(--text-muted);">
            执行中...
          </div>
          <div v-if="debugStepResults.length" style="margin-top: 8px; max-height: 120px; overflow-y: auto;">
            <div v-for="r in debugStepResults" :key="r.step"
                 style="font-size: 11px; padding: 2px 0; display: flex; gap: 6px;">
              <span style="color: var(--text-muted);">步骤{{ r.step }}</span>
              <span style="color: var(--text-secondary);">{{ r.action }}</span>
              <span :style="{ color: r.status === 'ok' ? 'var(--color-success)' : 'var(--color-danger)' }">
                {{ r.status === 'ok' ? '✓' : '✗ ' + (r.error || '') }}
              </span>
            </div>
          </div>
        </div>

        <!-- Screenshots -->
        <div class="card" style="margin-bottom: 12px;" v-if="screenshots.length">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
            <span class="card-title" style="margin-bottom: 0;">截图 ({{ screenshots.length }})</span>
            <button class="btn-sm" @click="screenshots = []">清空</button>
          </div>
          <div style="display: flex; gap: 6px; flex-wrap: wrap;">
            <div v-for="(ss, i) in screenshots" :key="i"
                 style="cursor: pointer; border: 1px solid var(--border-color); border-radius: 4px; overflow: hidden;"
                 @click="showScreenshot = ss.data">
              <img :src="'data:image/png;base64,' + ss.data"
                   style="width: 120px; height: 70px; object-fit: cover; display: block;" />
              <div style="font-size: 10px; text-align: center; padding: 2px; color: var(--text-muted);">
                步骤{{ ss.step }}
              </div>
            </div>
          </div>
        </div>

        <!-- Card data input -->
        <div class="card" style="flex: 1; display: flex; flex-direction: column; min-height: 0;">
          <div class="card-title">卡料数据</div>
          <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 6px;">
            格式: 卡号|有效期|CVV 每行一条
          </div>
          <textarea class="input card-textarea" v-model="runConfig.cards"
                    placeholder="4111111111111111|12/25|123&#10;5200000000001005|06/26|456"></textarea>
        </div>
      </div>
    </div>

    <!-- Screenshot viewer -->
    <div class="modal-overlay" v-if="showScreenshot" @click.self="showScreenshot = ''" style="cursor: zoom-out;">
      <img :src="'data:image/png;base64,' + showScreenshot"
           style="max-width: 90vw; max-height: 85vh; border-radius: 8px; box-shadow: 0 8px 32px rgba(0,0,0,0.5);" />
    </div>

    <!-- Script editor modal -->
    <div class="modal-overlay" v-if="showEditor" @click.self="showEditor = false">
      <div class="modal">
        <div class="modal-header">
          <span>{{ editMode === 'create' ? '新建脚本' : '编辑脚本' }}</span>
          <button class="btn-sm" @click="showEditor = false">✕</button>
        </div>
        <div class="modal-body">
          <div v-if="editMode === 'create'" style="margin-bottom: 12px; position: relative;">
            <button class="btn" style="padding: 4px 12px; background: var(--bg-input); color: var(--accent); border: 1px solid var(--accent); font-size: 12px;" @click="showTemplates = !showTemplates">
              从模板创建 ▾
            </button>
            <div v-if="showTemplates" style="position: absolute; left: 0; top: 100%; margin-top: 4px; background: var(--bg-card); border: 1px solid var(--border-color); border-radius: 6px; z-index: 10; min-width: 260px; box-shadow: 0 4px 12px rgba(0,0,0,0.3);">
              <div v-for="(tpl, idx) in scriptTemplates" :key="idx"
                   style="padding: 8px 12px; cursor: pointer; font-size: 12px; color: var(--text-primary); border-bottom: 1px solid var(--border-color);"
                   @mouseenter="($event.target as HTMLElement).style.background='var(--bg-hover)'"
                   @mouseleave="($event.target as HTMLElement).style.background='transparent'"
                   @click="applyTemplate(tpl)">
                {{ tpl.label }}
              </div>
            </div>
          </div>
          <div class="config-row">
            <span class="config-label">脚本名称:</span>
            <input class="input config-value" v-model="editForm.name" placeholder="脚本名称" />
          </div>
          <div class="config-row">
            <span class="config-label">目标网站:</span>
            <input class="input config-value" v-model="editForm.siteUrl" placeholder="https://example.com" />
          </div>

          <div style="margin-top: 16px;">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
              <span style="font-size: 13px; font-weight: 600;">脚本步骤</span>
              <div style="display: flex; gap: 6px; position: relative;">
                <button class="btn btn-primary" @click="addStep" style="padding: 4px 10px;">+ 添加步骤</button>
                <button class="btn" style="padding: 4px 10px; background: var(--bg-input); color: var(--text-secondary);" @click="showPresets = !showPresets">插入预置 ▾</button>
                <div v-if="showPresets" style="position: absolute; right: 0; top: 100%; margin-top: 4px; background: var(--bg-card); border: 1px solid var(--border-color); border-radius: 6px; z-index: 10; min-width: 220px; box-shadow: 0 4px 12px rgba(0,0,0,0.3);">
                  <div v-for="(preset, idx) in presetSteps" :key="idx"
                       style="padding: 8px 12px; cursor: pointer; font-size: 12px; color: var(--text-primary); border-bottom: 1px solid var(--border-color);"
                       @mouseenter="($event.target as HTMLElement).style.background='var(--bg-hover)'"
                       @mouseleave="($event.target as HTMLElement).style.background='transparent'"
                       @click="insertPreset(preset)">
                    {{ preset.label }}
                  </div>
                </div>
              </div>
            </div>

            <div class="step-list">
              <div v-for="(step, i) in editForm.steps" :key="i" class="step-item">
                <div class="step-header">
                  <span class="step-num">{{ i + 1 }}</span>
                  <select class="input" v-model="step.action" style="width: 130px;">
                    <option v-for="opt in actionOptions" :key="opt.value" :value="opt.value">
                      {{ opt.label }}
                    </option>
                  </select>
                  <div class="step-actions">
                    <button class="btn-sm" @click="moveStep(i, -1)" :disabled="i === 0">↑</button>
                    <button class="btn-sm" @click="moveStep(i, 1)" :disabled="i === editForm.steps.length - 1">↓</button>
                    <button class="btn-sm btn-sm-danger" @click="removeStep(i)">✕</button>
                  </div>
                </div>
                <div class="step-fields">
                  <input v-if="step.action !== 'wait' && step.action !== 'screenshot'"
                         class="input" v-model="step.selector"
                         :placeholder="step.action === 'navigate' ? '(不需要)' : step.action === 'captcha' || step.action === 'captcha_v3' || step.action === 'captcha_enterprise' ? 'siteKey' : step.action === 'fill_iframe' ? 'iframe容器选择器 (如 #cc-number)' : 'CSS选择器'"
                         style="flex: 1;" />
                  <input class="input" v-model="step.value"
                         :placeholder="step.action === 'navigate' ? 'URL (支持变量)' : step.action === 'fill' ? '值 (支持 {{card_number}} 等变量)' : step.action === 'wait' ? '毫秒数' : step.action === 'check' ? '期望包含的文本' : step.action === 'eval' ? 'JavaScript代码' : step.action === 'captcha' || step.action === 'captcha_v3' ? '页面URL' : ''"
                         style="flex: 1;" />
                </div>
              </div>
            </div>

            <div v-pre style="margin-top: 8px; font-size: 11px; color: var(--text-muted);">
              卡片: {{card_number}} {{card_expiry}} {{card_cvv}} {{card_month}} {{card_year}} {{card_year_full}} {{card_holder}}
            </div>
            <div v-pre style="font-size: 11px; color: var(--text-muted);">
              地址: {{address_name}} {{address_first}} {{address_last}} {{address_street}} {{address_city}} {{address_state}} {{address_zip}} {{address_phone}} {{address_birthdate}} {{address_gender}}
            </div>
            <div v-pre style="font-size: 11px; color: var(--text-muted);">
              邮箱: {{temp_email}} {{temp_mail_name}}
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="showEditor = false" style="background: var(--bg-input); color: var(--text-secondary);">取消</button>
          <button class="btn btn-primary" @click="saveScript">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.row-selected {
  background: rgba(24, 144, 255, 0.1) !important;
}
.row-selected td {
  color: var(--text-primary) !important;
}
.text-ellipsis {
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.btn-sm {
  padding: 2px 8px;
  font-size: 11px;
  border: 1px solid var(--border-color);
  background: transparent;
  color: var(--text-secondary);
  border-radius: 3px;
  cursor: pointer;
  margin-right: 4px;
}
.btn-sm:hover { border-color: var(--color-primary); color: var(--color-primary); }
.btn-sm-danger:hover { border-color: var(--color-danger); color: var(--color-danger); }
.btn-sm:disabled { opacity: 0.3; cursor: default; }
.btn-danger {
  background: var(--color-danger);
  color: #fff;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  padding: 6px 16px;
}
.toggle-label {
  display: flex; align-items: center; gap: 6px;
  color: var(--text-secondary); cursor: pointer; font-size: 12px;
}
.toggle-label input { accent-color: var(--color-primary); }

.card-textarea {
  flex: 1;
  resize: none;
  font-family: 'Consolas', monospace;
  font-size: 11px;
  line-height: 1.6;
  min-height: 100px;
}

/* Progress */
.progress-bar {
  height: 6px; background: var(--bg-input); border-radius: 3px; overflow: hidden; margin-bottom: 8px;
}
.progress-fill {
  height: 100%; background: var(--color-primary); border-radius: 3px; transition: width 0.3s;
}
.progress-stats {
  display: flex; justify-content: space-between; font-size: 11px; color: var(--text-secondary);
}

/* Log */
.log-container {
  flex: 1; overflow-y: auto; font-family: 'Consolas', monospace; font-size: 11px;
  min-height: 0;
}
.log-line {
  display: flex; gap: 8px; padding: 3px 0; border-bottom: 1px solid var(--border-color-light);
}
.log-card { color: var(--text-secondary); min-width: 180px; }
.log-status { min-width: 40px; font-weight: 600; }
.log-msg { color: var(--text-muted); flex: 1; }
.log-success .log-status { color: var(--color-success); }
.log-failed .log-status, .log-error .log-status { color: var(--color-danger); }
.log-info .log-status { color: var(--accent, #1890ff); }
.log-info .log-msg { color: var(--text-secondary); }

/* Modal */
.modal-overlay {
  position: fixed; inset: 0; background: rgba(0,0,0,0.6); display: flex;
  align-items: center; justify-content: center; z-index: 1000;
}
.modal {
  background: var(--bg-card); border: 1px solid var(--border-color); border-radius: 10px;
  width: 700px; max-height: 80vh; display: flex; flex-direction: column;
}
.modal-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 14px 20px; border-bottom: 1px solid var(--border-color);
  font-size: 14px; font-weight: 600;
}
.modal-body {
  padding: 16px 20px; overflow-y: auto; flex: 1;
}
.modal-footer {
  padding: 12px 20px; border-top: 1px solid var(--border-color);
  display: flex; justify-content: flex-end; gap: 8px;
}

/* Steps */
.step-list { display: flex; flex-direction: column; gap: 8px; }
.step-item {
  background: var(--bg-input); border: 1px solid var(--border-color-light);
  border-radius: 6px; padding: 8px 10px;
}
.step-header {
  display: flex; align-items: center; gap: 8px; margin-bottom: 6px;
}
.step-num {
  width: 20px; height: 20px; background: var(--color-primary); color: #fff;
  border-radius: 50%; display: flex; align-items: center; justify-content: center;
  font-size: 11px; font-weight: 600; flex-shrink: 0;
}
.step-actions { margin-left: auto; display: flex; gap: 2px; }
.step-fields { display: flex; gap: 6px; }
</style>
