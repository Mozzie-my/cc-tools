<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import {
  ListOrders, DeleteOrders, ClearOrders, ExportOrdersCSV,
  ListCardsData, ImportCards, DeleteCardsData, ClearCardsData, ExportCardsCSV,
  ListScriptData, ClearRunLogs,
  ListErrorsData, ClearErrorsData,
} from '../../wailsjs/go/main/App'

const activeTab = ref('order')
const search = ref('')
const page = ref(1)
const pageSize = 50
const total = ref(0)
const items = ref<any[]>([])
const loading = ref(false)
const selectedIds = ref<number[]>([])

const tabs = [
  { key: 'order', label: '订单数据' },
  { key: 'card', label: '卡数据' },
  { key: 'script', label: '脚本数据' },
  { key: 'error', label: '错误信息' },
]

const columns: Record<string, { key: string; label: string; width?: string }[]> = {
  order: [
    { key: 'id', label: '#', width: '50px' },
    { key: 'orderNo', label: '订单号' },
    { key: 'site', label: '网站' },
    { key: 'amount', label: '金额', width: '80px' },
    { key: 'card', label: '卡号' },
    { key: 'status', label: '状态', width: '70px' },
    { key: 'message', label: '信息' },
    { key: 'createdAt', label: '时间', width: '140px' },
  ],
  card: [
    { key: 'id', label: '#', width: '50px' },
    { key: 'number', label: '卡号' },
    { key: 'expiry', label: '有效期', width: '70px' },
    { key: 'cvv', label: 'CVV', width: '50px' },
    { key: 'holder', label: '持卡人' },
    { key: 'bin', label: 'BIN', width: '70px' },
    { key: 'status', label: '状态', width: '70px' },
    { key: 'createdAt', label: '时间', width: '140px' },
  ],
  script: [
    { key: 'id', label: '#', width: '50px' },
    { key: 'scriptId', label: '脚本ID', width: '70px' },
    { key: 'card', label: '卡号' },
    { key: 'status', label: '状态', width: '70px' },
    { key: 'message', label: '信息' },
    { key: 'createdAt', label: '时间', width: '140px' },
  ],
  error: [
    { key: 'id', label: '#', width: '50px' },
    { key: 'scriptName', label: '脚本' },
    { key: 'errorType', label: '类型', width: '100px' },
    { key: 'message', label: '错误信息' },
    { key: 'createdAt', label: '时间', width: '140px' },
  ],
}

async function loadData() {
  loading.value = true
  selectedIds.value = []
  try {
    const q = { search: search.value, page: page.value, pageSize }
    let result: any
    switch (activeTab.value) {
      case 'order':
        result = await ListOrders(q as any)
        break
      case 'card':
        result = await ListCardsData(q as any)
        break
      case 'script':
        result = await ListScriptData(q as any)
        break
      case 'error':
        result = await ListErrorsData(q as any)
        break
    }
    items.value = result?.items || []
    total.value = result?.total || 0
  } catch (e) {
    console.error(e)
    items.value = []
    total.value = 0
  }
  loading.value = false
}

watch(activeTab, () => { page.value = 1; search.value = ''; loadData() })
watch(page, loadData)
onMounted(loadData)

function doSearch() {
  page.value = 1
  loadData()
}

const totalPages = ref(0)
watch(total, (t) => { totalPages.value = Math.ceil(t / pageSize) || 1 })

function toggleSelect(id: number) {
  const idx = selectedIds.value.indexOf(id)
  if (idx >= 0) selectedIds.value.splice(idx, 1)
  else selectedIds.value.push(id)
}

function selectAll() {
  if (selectedIds.value.length === items.value.length) {
    selectedIds.value = []
  } else {
    selectedIds.value = items.value.map((i: any) => i.id)
  }
}

async function deleteSelected() {
  if (!selectedIds.value.length) return
  if (!confirm(`确认删除 ${selectedIds.value.length} 条数据?`)) return
  try {
    switch (activeTab.value) {
      case 'order': await DeleteOrders(selectedIds.value); break
      case 'card': await DeleteCardsData(selectedIds.value); break
    }
    await loadData()
  } catch (e: any) { alert(e?.message || e) }
}

async function clearAll() {
  if (!confirm('确认清空所有数据?')) return
  try {
    switch (activeTab.value) {
      case 'order': await ClearOrders(); break
      case 'card': await ClearCardsData(); break
      case 'script': await ClearRunLogs(0); break
      case 'error': await ClearErrorsData(); break
    }
    await loadData()
  } catch (e: any) { alert(e?.message || e) }
}

async function exportCSV() {
  try {
    let csv = ''
    switch (activeTab.value) {
      case 'order': csv = await ExportOrdersCSV(); break
      case 'card': csv = await ExportCardsCSV(); break
      default: alert('该类型暂不支持导出'); return
    }
    const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${activeTab.value}_export.csv`
    a.click()
    URL.revokeObjectURL(url)
  } catch (e: any) { alert(e?.message || e) }
}

// Import cards
const showImport = ref(false)
const importText = ref('')

async function doImport() {
  if (!importText.value.trim()) return
  try {
    const count = await ImportCards(importText.value)
    alert(`成功导入 ${count} 条卡料`)
    importText.value = ''
    showImport.value = false
    if (activeTab.value === 'card') loadData()
  } catch (e: any) { alert(e?.message || e) }
}

function formatDate(d: string) {
  if (!d) return '-'
  try {
    return new Date(d).toLocaleString('zh-CN')
  } catch { return d }
}

function statusClass(s: string) {
  if (s === 'success') return 'status-success'
  if (s === 'failed' || s === 'error') return 'status-failed'
  return 'status-pending'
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

    <!-- Toolbar -->
    <div class="toolbar">
      <div class="toolbar-left">
        <input class="input" type="text" v-model="search" placeholder="搜索..."
               @keyup.enter="doSearch" style="width: 200px;" />
        <button class="btn btn-primary" @click="doSearch">搜索</button>
        <button class="btn btn-outline" @click="loadData">刷新</button>
      </div>
      <div class="toolbar-right">
        <button v-if="activeTab === 'card'" class="btn btn-outline" @click="showImport = true">导入卡料</button>
        <button v-if="activeTab === 'order' || activeTab === 'card'" class="btn btn-outline" @click="exportCSV">导出CSV</button>
        <button v-if="(activeTab === 'order' || activeTab === 'card') && selectedIds.length"
                class="btn btn-outline btn-outline-danger" @click="deleteSelected">
          删除({{ selectedIds.length }})
        </button>
        <button class="btn btn-outline btn-outline-danger" @click="clearAll">清空</button>
      </div>
    </div>

    <!-- Table -->
    <div class="card" style="flex: 1; display: flex; flex-direction: column; min-height: 0;">
      <div style="flex: 1; overflow: auto;">
        <table class="table-skeleton">
          <thead>
            <tr>
              <th v-if="activeTab === 'order' || activeTab === 'card'" style="width: 30px;">
                <input type="checkbox" :checked="selectedIds.length === items.length && items.length > 0"
                       @change="selectAll" />
              </th>
              <th v-for="col in columns[activeTab]" :key="col.key" :style="col.width ? { width: col.width } : {}">
                {{ col.label }}
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="!items.length" class="empty-row">
              <td :colspan="columns[activeTab].length + (activeTab === 'order' || activeTab === 'card' ? 1 : 0)">
                {{ loading ? '加载中...' : '暂无数据' }}
              </td>
            </tr>
            <tr v-for="item in items" :key="item.id">
              <td v-if="activeTab === 'order' || activeTab === 'card'">
                <input type="checkbox" :checked="selectedIds.includes(item.id)"
                       @change="toggleSelect(item.id)" />
              </td>
              <td v-for="col in columns[activeTab]" :key="col.key">
                <template v-if="col.key === 'createdAt'">{{ formatDate(item[col.key]) }}</template>
                <template v-else-if="col.key === 'status'">
                  <span :class="statusClass(item[col.key])">{{ item[col.key] || '-' }}</span>
                </template>
                <template v-else>{{ item[col.key] ?? '-' }}</template>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div class="pagination" v-if="totalPages > 1">
        <button class="btn-sm" :disabled="page <= 1" @click="page--">上一页</button>
        <span>{{ page }} / {{ totalPages }} (共{{ total }}条)</span>
        <button class="btn-sm" :disabled="page >= totalPages" @click="page++">下一页</button>
      </div>
    </div>

    <!-- Import modal -->
    <div class="modal-overlay" v-if="showImport" @click.self="showImport = false">
      <div class="modal" style="width: 500px;">
        <div class="modal-header">
          <span>导入卡料</span>
          <button class="btn-sm" @click="showImport = false">✕</button>
        </div>
        <div class="modal-body">
          <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 8px;">
            格式: 卡号|有效期|CVV|持卡人 (每行一条)
          </div>
          <textarea class="input" v-model="importText" placeholder="4111111111111111|12/25|123|John Doe"
                    style="width: 100%; height: 200px; resize: none; font-family: monospace; font-size: 11px;"></textarea>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="showImport = false" style="background: var(--bg-input); color: var(--text-secondary);">取消</button>
          <button class="btn btn-primary" @click="doImport">导入</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  gap: 8px;
}
.toolbar-left, .toolbar-right { display: flex; gap: 6px; align-items: center; }

.btn-outline {
  background: transparent;
  border: 1px solid var(--border-color);
  color: var(--text-secondary);
  padding: 5px 12px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  transition: all 0.2s;
}
.btn-outline:hover { border-color: var(--color-primary); color: var(--color-primary); }
.btn-outline-danger:hover { border-color: var(--color-danger) !important; color: var(--color-danger) !important; }

.btn-sm {
  padding: 3px 10px;
  font-size: 11px;
  border: 1px solid var(--border-color);
  background: transparent;
  color: var(--text-secondary);
  border-radius: 3px;
  cursor: pointer;
}
.btn-sm:hover { border-color: var(--color-primary); color: var(--color-primary); }
.btn-sm:disabled { opacity: 0.3; cursor: default; }

.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 10px 0 4px;
  font-size: 12px;
  color: var(--text-secondary);
  border-top: 1px solid var(--border-color);
}

.status-success { color: var(--color-success); }
.status-failed { color: var(--color-danger); }
.status-pending { color: var(--text-muted); }

input[type="checkbox"] { accent-color: var(--color-primary); }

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
