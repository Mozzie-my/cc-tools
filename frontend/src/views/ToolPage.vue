<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import {
  GenerateAddresses, LookupBIN, GenerateCards,
  ListSnippets, CreateSnippet, UpdateSnippet, DeleteSnippet, GetSnippetCategories,
  CreateTempMailbox, GetTempMailInbox, GetTempMailMessage,
} from '../../wailsjs/go/main/App'

const activeTab = ref('address')

const tabs = [
  { key: 'address', label: '地址生成' },
  { key: 'tempmail', label: '临时邮箱' },
  { key: 'codelib', label: '代码库' },
  { key: 'bin', label: 'BIN查询' },
  { key: 'cardgen', label: '卡料生成' },
  { key: 'addrfix', label: '地址修复' },
]

// ── Address Generation ──
const addrCount = ref(5)
const addrResults = ref<any[]>([])
const addrLoading = ref(false)

async function genAddresses() {
  addrLoading.value = true
  try {
    addrResults.value = await GenerateAddresses(addrCount.value)
  } catch (e) {
    console.error(e)
  } finally {
    addrLoading.value = false
  }
}

function copyAddresses() {
  const text = addrResults.value.map(a =>
    `${a.firstName} ${a.lastName}\t${a.street}\t${a.city}\t${a.state}\t${a.zip}\t${a.phone}\t${a.email}\t${a.birthdate}\t${a.gender}`
  ).join('\n')
  navigator.clipboard.writeText(text)
}

// ── BIN Lookup ──
const binInput = ref('')
const binResult = ref<any>(null)
const binError = ref('')
const binLoading = ref(false)

async function lookupBin() {
  binLoading.value = true
  binError.value = ''
  binResult.value = null
  try {
    binResult.value = await LookupBIN(binInput.value)
  } catch (e: any) {
    binError.value = e?.message || String(e)
  } finally {
    binLoading.value = false
  }
}

function copyBinResult() {
  if (!binResult.value) return
  const r = binResult.value
  const text = `BIN: ${r.bin}\n品牌: ${r.brand}\n类型: ${r.type}\n级别: ${r.level}\n银行: ${r.bank}\n国家: ${r.country} (${r.countryCode})`
  navigator.clipboard.writeText(text)
}

// ── Card Generation ──
const cardBin = ref('')
const cardCount = ref(10)
const cardExpiry = ref('')
const cardCvv = ref('')
const cardResults = ref<any[]>([])
const cardError = ref('')
const cardLoading = ref(false)

async function genCards() {
  cardLoading.value = true
  cardError.value = ''
  cardResults.value = []
  try {
    cardResults.value = await GenerateCards({
      bin: cardBin.value,
      count: cardCount.value,
      expiry: cardExpiry.value,
      cvv: cardCvv.value,
    })
  } catch (e: any) {
    cardError.value = e?.message || String(e)
  } finally {
    cardLoading.value = false
  }
}

function copyCards() {
  const text = cardResults.value.map(c => `${c.number}|${c.expiry}|${c.cvv}`).join('\n')
  navigator.clipboard.writeText(text)
}

// ── Temp Mail ──
const tempMailbox = ref({ name: '', address: '' })
const tempMailInbox = ref<any[]>([])
const tempMailLoading = ref(false)
const tempMailContent = ref<any>(null)
const tempMailContentLoading = ref(false)
let tempMailTimer: any = null

async function createMailbox() {
  tempMailbox.value = await CreateTempMailbox()
  tempMailInbox.value = []
  tempMailContent.value = null
  refreshInbox()
}

async function refreshInbox() {
  if (!tempMailbox.value.name) return
  tempMailLoading.value = true
  try {
    tempMailInbox.value = await GetTempMailInbox(tempMailbox.value.name)
  } catch (e) { console.error(e) }
  finally { tempMailLoading.value = false }
}

async function viewMessage(id: string) {
  if (!tempMailbox.value.name) return
  tempMailContentLoading.value = true
  try {
    tempMailContent.value = await GetTempMailMessage(tempMailbox.value.name, id)
  } catch (e: any) { alert(e?.message || e) }
  finally { tempMailContentLoading.value = false }
}

function startAutoRefresh() {
  stopAutoRefresh()
  tempMailTimer = setInterval(refreshInbox, 5000)
}

function stopAutoRefresh() {
  if (tempMailTimer) { clearInterval(tempMailTimer); tempMailTimer = null }
}

function copyMailAddress() {
  if (tempMailbox.value.address) {
    navigator.clipboard.writeText(tempMailbox.value.address)
  }
}

// ── Code Library ──
type SnippetItem = {
  id: number
  title: string
  category: string
  language: string
  code: string
  description: string
  createdAt?: string
  updatedAt?: string
}

const snippets = ref<SnippetItem[]>([])
const categories = ref<string[]>([])
const filterCat = ref('')
const filterSearch = ref('')
const selectedSnippet = ref<SnippetItem | null>(null)
const showSnippetEditor = ref(false)
const snippetEditMode = ref<'create' | 'edit'>('create')
const snippetForm = ref<SnippetItem>({
  id: 0, title: '', category: '', language: 'javascript', code: '', description: '',
})
const copyMsg = ref('')

const defaultCategories = ['表单填充', 'JS注入', '反检测', '数据提取', '验证码', '通用']

async function loadSnippets() {
  try {
    snippets.value = await ListSnippets(filterCat.value, filterSearch.value)
    const cats = await GetSnippetCategories()
    categories.value = [...new Set([...defaultCategories, ...cats])]
  } catch (e) { console.error(e) }
}

watch(activeTab, (v) => { if (v === 'codelib') loadSnippets() })

function selectSnippet(s: SnippetItem) {
  selectedSnippet.value = s
}

function openSnippetCreate() {
  snippetEditMode.value = 'create'
  snippetForm.value = { id: 0, title: '', category: defaultCategories[0], language: 'javascript', code: '', description: '' }
  showSnippetEditor.value = true
}

function openSnippetEdit(s: SnippetItem) {
  snippetEditMode.value = 'edit'
  snippetForm.value = { ...s }
  showSnippetEditor.value = true
}

async function saveSnippet() {
  try {
    if (snippetEditMode.value === 'create') {
      await CreateSnippet(snippetForm.value as any)
    } else {
      await UpdateSnippet(snippetForm.value as any)
    }
    showSnippetEditor.value = false
    await loadSnippets()
  } catch (e: any) { alert(e?.message || e) }
}

async function removeSnippet(id: number) {
  if (!confirm('确认删除此代码片段?')) return
  await DeleteSnippet(id)
  if (selectedSnippet.value?.id === id) selectedSnippet.value = null
  await loadSnippets()
}

function copySnippetCode(code: string) {
  navigator.clipboard.writeText(code)
  copyMsg.value = '已复制'
  setTimeout(() => { copyMsg.value = '' }, 1500)
}

function searchSnippets() {
  loadSnippets()
}
</script>

<template>
  <div class="page">
    <div class="tabs">
      <div
        v-for="tab in tabs"
        :key="tab.key"
        class="tab-item"
        :class="{ active: activeTab === tab.key }"
        @click="activeTab = tab.key"
      >
        {{ tab.label }}
      </div>
    </div>

    <!-- Address Generation -->
    <div v-if="activeTab === 'address'">
      <div class="card" style="margin-bottom: 16px;">
        <div class="card-title">地址生成</div>
        <div class="config-row">
          <span class="config-label">国家:</span>
          <select class="input" style="width: 200px;">
            <option>US - 美国</option>
          </select>
        </div>
        <div class="config-row">
          <span class="config-label">数量:</span>
          <input class="input" type="number" v-model.number="addrCount" min="1" max="100" style="width: 100px;" />
        </div>
        <div style="display: flex; gap: 8px; margin-top: 12px;">
          <button class="btn btn-primary" @click="genAddresses" :disabled="addrLoading">
            {{ addrLoading ? '生成中...' : '生成' }}
          </button>
          <button class="btn btn-outline" @click="copyAddresses" v-if="addrResults.length">复制全部</button>
        </div>
      </div>
      <div class="card selectable" v-if="addrResults.length">
        <table class="table-skeleton">
          <thead>
            <tr>
              <th>#</th>
              <th>姓名</th>
              <th>街道</th>
              <th>城市</th>
              <th>州</th>
              <th>邮编</th>
              <th>电话</th>
              <th>邮箱</th>
              <th>生日</th>
              <th>性别</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(addr, i) in addrResults" :key="i">
              <td>{{ i + 1 }}</td>
              <td>{{ addr.firstName }} {{ addr.lastName }}</td>
              <td>{{ addr.street }}</td>
              <td>{{ addr.city }}</td>
              <td>{{ addr.state }}</td>
              <td>{{ addr.zip }}</td>
              <td>{{ addr.phone }}</td>
              <td>{{ addr.email }}</td>
              <td>{{ addr.birthdate }}</td>
              <td>{{ addr.gender }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Temp Mail -->
    <div v-else-if="activeTab === 'tempmail'">
      <div class="card" style="margin-bottom: 16px;">
        <div class="card-title">临时邮箱 (Maildrop)</div>
        <div class="config-row">
          <span class="config-label">邮箱地址:</span>
          <input class="input config-value" :value="tempMailbox.address" readonly placeholder="点击生成创建邮箱" />
          <button class="btn btn-primary" @click="createMailbox">生成</button>
          <button class="btn btn-outline" @click="copyMailAddress" v-if="tempMailbox.address">复制</button>
        </div>
        <div v-if="tempMailbox.address" style="display: flex; gap: 8px; margin-top: 10px;">
          <button class="btn btn-outline" @click="refreshInbox" :disabled="tempMailLoading">
            {{ tempMailLoading ? '刷新中...' : '刷新收件箱' }}
          </button>
          <button class="btn btn-outline" @click="startAutoRefresh">自动刷新 (5s)</button>
          <button class="btn btn-outline" @click="stopAutoRefresh">停止刷新</button>
        </div>
      </div>

      <div style="display: flex; gap: 16px; flex: 1; min-height: 0;" v-if="tempMailbox.address">
        <div class="card" style="width: 360px; flex-shrink: 0; display: flex; flex-direction: column;">
          <div class="card-title" style="margin-bottom: 8px;">收件箱</div>
          <div v-if="!tempMailInbox.length" style="color: var(--text-muted); text-align: center; padding: 30px; font-size: 12px;">
            暂无邮件，等待接收中...
          </div>
          <div style="flex: 1; overflow-y: auto;">
            <div v-for="msg in tempMailInbox" :key="msg.id"
                 class="mail-item" :class="{ 'mail-active': tempMailContent?.id === msg.id }"
                 @click="viewMessage(msg.id)">
              <div style="font-size: 12px; font-weight: 500; color: var(--text-primary); margin-bottom: 2px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">
                {{ msg.subject || '(无主题)' }}
              </div>
              <div style="font-size: 11px; color: var(--text-muted); display: flex; justify-content: space-between;">
                <span>{{ msg.from }}</span>
                <span>{{ msg.date }}</span>
              </div>
            </div>
          </div>
        </div>

        <div class="card" style="flex: 1; display: flex; flex-direction: column; min-width: 0;">
          <div v-if="tempMailContentLoading" style="text-align: center; padding: 40px; color: var(--text-muted);">
            加载中...
          </div>
          <div v-else-if="tempMailContent" style="flex: 1; display: flex; flex-direction: column; min-height: 0;">
            <div style="margin-bottom: 8px;">
              <div style="font-size: 14px; font-weight: 600; color: var(--text-primary);">{{ tempMailContent.subject }}</div>
              <div style="font-size: 11px; color: var(--text-muted); margin-top: 4px;">
                来自: {{ tempMailContent.from }} | {{ tempMailContent.date }}
              </div>
            </div>
            <div class="mail-body selectable" v-html="tempMailContent.body"></div>
          </div>
          <div v-else style="text-align: center; padding: 40px; color: var(--text-muted);">
            选择左侧邮件查看内容
          </div>
        </div>
      </div>
    </div>

    <!-- Code Library -->
    <div v-else-if="activeTab === 'codelib'" class="codelib-layout">
      <!-- Left: list -->
      <div class="codelib-list">
        <div class="card" style="display: flex; flex-direction: column; height: 100%;">
          <div style="display: flex; gap: 6px; margin-bottom: 10px; align-items: center;">
            <select class="input" v-model="filterCat" @change="loadSnippets" style="width: 110px;">
              <option value="">全部分类</option>
              <option v-for="c in categories" :key="c" :value="c">{{ c }}</option>
            </select>
            <input class="input" v-model="filterSearch" placeholder="搜索..." style="flex: 1;"
                   @keyup.enter="searchSnippets" />
            <button class="btn btn-primary" @click="openSnippetCreate" style="white-space: nowrap;">+ 新建</button>
          </div>
          <div class="snippet-items">
            <div v-if="!snippets.length" style="color: var(--text-muted); text-align: center; padding: 30px;">
              暂无代码片段
            </div>
            <div v-for="s in snippets" :key="s.id"
                 class="snippet-item" :class="{ 'snippet-active': selectedSnippet?.id === s.id }"
                 @click="selectSnippet(s)">
              <div class="snippet-item-header">
                <span class="snippet-title">{{ s.title }}</span>
                <span class="snippet-lang">{{ s.language }}</span>
              </div>
              <div class="snippet-item-meta">
                <span class="snippet-cat">{{ s.category }}</span>
                <span class="snippet-desc">{{ s.description }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Right: preview -->
      <div class="codelib-preview">
        <div class="card" style="display: flex; flex-direction: column; height: 100%;" v-if="selectedSnippet">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px;">
            <div>
              <span class="card-title" style="margin-bottom: 0;">{{ selectedSnippet.title }}</span>
              <span style="font-size: 11px; color: var(--text-muted); margin-left: 8px;">{{ selectedSnippet.category }} / {{ selectedSnippet.language }}</span>
            </div>
            <div style="display: flex; gap: 4px;">
              <button class="btn-sm" @click="copySnippetCode(selectedSnippet.code)">
                {{ copyMsg || '复制代码' }}
              </button>
              <button class="btn-sm" @click="openSnippetEdit(selectedSnippet)">编辑</button>
              <button class="btn-sm btn-sm-danger" @click="removeSnippet(selectedSnippet.id)">删除</button>
            </div>
          </div>
          <div v-if="selectedSnippet.description" class="snippet-preview-desc">
            {{ selectedSnippet.description }}
          </div>
          <pre class="snippet-code selectable">{{ selectedSnippet.code }}</pre>
        </div>
        <div class="card" style="height: 100%; display: flex; align-items: center; justify-content: center;" v-else>
          <span style="color: var(--text-muted);">选择左侧代码片段查看详情</span>
        </div>
      </div>

      <!-- Snippet editor modal -->
      <div class="modal-overlay" v-if="showSnippetEditor" @click.self="showSnippetEditor = false">
        <div class="modal" style="width: 680px;">
          <div class="modal-header">
            <span>{{ snippetEditMode === 'create' ? '新建代码片段' : '编辑代码片段' }}</span>
            <button class="btn-sm" @click="showSnippetEditor = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="config-row">
              <span class="config-label">标题:</span>
              <input class="input config-value" v-model="snippetForm.title" placeholder="代码片段标题" />
            </div>
            <div class="config-row">
              <span class="config-label">分类:</span>
              <select class="input" v-model="snippetForm.category" style="width: 150px;">
                <option v-for="c in categories" :key="c" :value="c">{{ c }}</option>
              </select>
              <input class="input" v-model="snippetForm.category" placeholder="或输入新分类" style="flex: 1;" />
            </div>
            <div class="config-row">
              <span class="config-label">语言:</span>
              <select class="input" v-model="snippetForm.language" style="width: 150px;">
                <option>javascript</option>
                <option>python</option>
                <option>html</option>
                <option>css</option>
                <option>json</option>
                <option>shell</option>
                <option>text</option>
              </select>
            </div>
            <div class="config-row" style="align-items: flex-start;">
              <span class="config-label">说明:</span>
              <input class="input config-value" v-model="snippetForm.description" placeholder="简要描述 (可选)" />
            </div>
            <div style="margin-top: 10px;">
              <span class="config-label" style="display: block; margin-bottom: 6px;">代码:</span>
              <textarea class="input snippet-editor-code" v-model="snippetForm.code"
                        placeholder="在此输入代码..."></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn" @click="showSnippetEditor = false"
                    style="background: var(--bg-input); color: var(--text-secondary);">取消</button>
            <button class="btn btn-primary" @click="saveSnippet">保存</button>
          </div>
        </div>
      </div>
    </div>

    <!-- BIN Lookup -->
    <div v-else-if="activeTab === 'bin'">
      <div class="card" style="margin-bottom: 16px;">
        <div class="card-title">BIN查询</div>
        <div class="config-row">
          <span class="config-label">BIN:</span>
          <input class="input config-value" type="text" v-model="binInput"
                 placeholder="输入BIN (前6-8位)" @keyup.enter="lookupBin" />
          <button class="btn btn-primary" @click="lookupBin" :disabled="binLoading">
            {{ binLoading ? '查询中...' : '查询' }}
          </button>
        </div>
      </div>
      <div class="card selectable" v-if="binResult">
        <div class="card-title" style="display: flex; justify-content: space-between; align-items: center;">
          <span>查询结果</span>
          <button class="btn-sm" @click="copyBinResult">复制</button>
        </div>
        <div class="bin-result-grid">
          <div class="bin-result-item">
            <span class="bin-result-label">BIN</span>
            <span class="bin-result-value">{{ binResult.bin }}</span>
          </div>
          <div class="bin-result-item">
            <span class="bin-result-label">品牌</span>
            <span class="bin-result-value">{{ binResult.brand || '-' }}</span>
          </div>
          <div class="bin-result-item">
            <span class="bin-result-label">类型</span>
            <span class="bin-result-value">{{ binResult.type || '-' }}</span>
          </div>
          <div class="bin-result-item">
            <span class="bin-result-label">级别</span>
            <span class="bin-result-value">{{ binResult.level || '-' }}</span>
          </div>
          <div class="bin-result-item">
            <span class="bin-result-label">银行</span>
            <span class="bin-result-value">{{ binResult.bank || '-' }}</span>
          </div>
          <div class="bin-result-item">
            <span class="bin-result-label">国家</span>
            <span class="bin-result-value">{{ binResult.country || '-' }} {{ binResult.countryCode ? '(' + binResult.countryCode + ')' : '' }}</span>
          </div>
        </div>
      </div>
      <div class="card" v-if="binError" style="color: var(--color-danger); padding: 16px;">
        {{ binError }}
      </div>
    </div>

    <!-- Card Generation -->
    <div v-else-if="activeTab === 'cardgen'">
      <div class="card" style="margin-bottom: 16px;">
        <div class="card-title">卡料生成</div>
        <div class="config-row">
          <span class="config-label">BIN:</span>
          <input class="input config-value" type="text" v-model="cardBin"
                 placeholder="输入BIN (6-8位)" />
        </div>
        <div class="config-row">
          <span class="config-label">数量:</span>
          <input class="input" type="number" v-model.number="cardCount" min="1" max="1000" style="width: 100px;" />
        </div>
        <div class="config-row">
          <span class="config-label">有效期:</span>
          <input class="input" type="text" v-model="cardExpiry" placeholder="MM/YY (留空随机)" style="width: 120px;" />
        </div>
        <div class="config-row">
          <span class="config-label">CVV:</span>
          <input class="input" type="text" v-model="cardCvv" placeholder="留空随机" style="width: 100px;" />
        </div>
        <div style="display: flex; gap: 8px; margin-top: 12px;">
          <button class="btn btn-primary" @click="genCards" :disabled="cardLoading">
            {{ cardLoading ? '生成中...' : '生成' }}
          </button>
          <button class="btn btn-outline" @click="copyCards" v-if="cardResults.length">复制全部</button>
        </div>
        <div v-if="cardError" style="color: var(--color-danger); margin-top: 8px; font-size: 12px;">
          {{ cardError }}
        </div>
      </div>
      <div class="card selectable" v-if="cardResults.length">
        <div class="card-results-text">
          <div v-for="(c, i) in cardResults" :key="i" class="card-result-line">
            {{ c.number }}|{{ c.expiry }}|{{ c.cvv }}
          </div>
        </div>
      </div>
    </div>

    <!-- Address Fix -->
    <div v-else-if="activeTab === 'addrfix'" class="card">
      <div style="color: var(--text-secondary); text-align: center; padding: 40px;">
        地址修复 - 功能开发中
      </div>
    </div>
  </div>
</template>

<style scoped>
.btn-outline {
  background: transparent;
  border: 1px solid var(--border-color);
  color: var(--text-secondary);
  padding: 6px 16px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  transition: all 0.2s;
}
.btn-outline:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.bin-result-grid {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 16px;
}
.bin-result-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.bin-result-label {
  font-size: 11px;
  color: var(--text-muted);
  text-transform: uppercase;
}
.bin-result-value {
  font-size: 14px;
  color: var(--text-primary);
}

.card-results-text {
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 12px;
  line-height: 1.8;
  max-height: 400px;
  overflow-y: auto;
  color: var(--text-secondary);
}
.card-result-line {
  padding: 2px 0;
}
.card-result-line:hover {
  color: var(--text-primary);
  background: rgba(255,255,255,0.03);
}

/* Code Library */
.codelib-layout {
  display: flex;
  gap: 16px;
  flex: 1;
  min-height: 0;
}
.codelib-list {
  width: 340px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
}
.codelib-preview {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.snippet-items {
  flex: 1;
  overflow-y: auto;
}
.snippet-item {
  padding: 8px 10px;
  border-bottom: 1px solid var(--border-color-light);
  cursor: pointer;
  transition: background 0.15s;
}
.snippet-item:hover {
  background: rgba(255,255,255,0.03);
}
.snippet-active {
  background: rgba(24, 144, 255, 0.1) !important;
  border-left: 3px solid var(--color-primary);
}
.snippet-item-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 3px;
}
.snippet-title {
  font-size: 13px;
  color: var(--text-primary);
  font-weight: 500;
}
.snippet-lang {
  font-size: 10px;
  color: var(--color-primary);
  background: rgba(24,144,255,0.1);
  padding: 1px 6px;
  border-radius: 3px;
}
.snippet-item-meta {
  display: flex;
  gap: 8px;
  font-size: 11px;
  color: var(--text-muted);
}
.snippet-cat {
  color: var(--text-secondary);
}
.snippet-desc {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.snippet-preview-desc {
  font-size: 12px;
  color: var(--text-secondary);
  margin-bottom: 10px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border-color-light);
}
.snippet-code {
  flex: 1;
  background: var(--bg-input);
  border: 1px solid var(--border-color-light);
  border-radius: 6px;
  padding: 12px;
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 12px;
  line-height: 1.6;
  color: var(--text-secondary);
  overflow: auto;
  white-space: pre;
  margin: 0;
  min-height: 0;
}
.snippet-editor-code {
  width: 100%;
  height: 200px;
  resize: vertical;
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 12px;
  line-height: 1.6;
}

/* Temp Mail */
.mail-item {
  padding: 8px 10px;
  border-bottom: 1px solid var(--border-color-light);
  cursor: pointer;
  transition: background 0.15s;
}
.mail-item:hover {
  background: rgba(255,255,255,0.03);
}
.mail-active {
  background: rgba(24, 144, 255, 0.1) !important;
  border-left: 3px solid var(--color-primary);
}
.mail-body {
  flex: 1;
  background: var(--bg-input);
  border: 1px solid var(--border-color-light);
  border-radius: 6px;
  padding: 12px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--text-secondary);
  overflow: auto;
  min-height: 0;
}
.mail-body img { max-width: 100%; }
.mail-body a { color: var(--color-primary); }

.btn-sm {
  padding: 2px 8px;
  font-size: 11px;
  border: 1px solid var(--border-color);
  background: transparent;
  color: var(--text-secondary);
  border-radius: 3px;
  cursor: pointer;
  margin-right: 2px;
}
.btn-sm:hover { border-color: var(--color-primary); color: var(--color-primary); }
.btn-sm-danger:hover { border-color: var(--color-danger); color: var(--color-danger); }

/* Modal */
.modal-overlay {
  position: fixed; inset: 0; background: rgba(0,0,0,0.6);
  display: flex; align-items: center; justify-content: center; z-index: 1000;
}
.modal {
  background: var(--bg-card); border: 1px solid var(--border-color); border-radius: 10px;
  max-height: 80vh; display: flex; flex-direction: column;
}
.modal-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 14px 20px; border-bottom: 1px solid var(--border-color);
  font-size: 14px; font-weight: 600;
}
.modal-body { padding: 16px 20px; overflow-y: auto; flex: 1; }
.modal-footer {
  padding: 12px 20px; border-top: 1px solid var(--border-color);
  display: flex; justify-content: flex-end; gap: 8px;
}
</style>
