<template>
  <div class="topbar">
    <div class="h">财务台账</div>
    <div class="row">
      <button class="btn" :class="{ primary: tab === 'income' }" @click="tab = 'income'">收入</button>
      <button class="btn" :class="{ primary: tab === 'expense' }" @click="tab = 'expense'">支出</button>
      <input v-model="date" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="loadEntries" />
      <button class="btn" @click="loadEntries">筛选</button>
      <button class="btn" @click="exportCsv">导出CSV</button>
      <button class="btn" @click="openCreateCategory">新增分类</button>
      <button class="btn primary" @click="openCreateEntry">新增流水</button>
    </div>
  </div>

  <div class="grid2">
    <div class="card p">
      <div class="h2">分类（{{ tab === 'income' ? '收入' : '支出' }}）</div>
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
            <th>排序</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in categories" :key="c.id">
            <td>{{ c.id }}</td>
            <td>{{ c.name }}</td>
            <td>{{ c.sort || 0 }}</td>
          </tr>
        </tbody>
      </table>
      <div v-if="!categories.length" class="muted" style="padding: 10px">暂无分类</div>
    </div>

    <div class="card p">
      <div class="h2">流水</div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>ID</th>
              <th>时间</th>
              <th>分类</th>
              <th>金额</th>
              <th>方式</th>
              <th>关联订单</th>
              <th>备注</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="e in entries" :key="e.id">
              <td>{{ e.id }}</td>
              <td>{{ fmt(e.occurred_at) }}</td>
              <td>{{ catMap[e.category_id]?.name || ('#' + e.category_id) }}</td>
              <td :style="{ color: tab === 'expense' ? '#ff4757' : '#1e9f56', fontWeight: 900 }">¥{{ (e.amount_cents || 0) / 100 }}</td>
              <td>{{ e.payment_method }}</td>
              <td>{{ e.related_order_id || '-' }}</td>
              <td>{{ e.note || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="!entries.length" class="muted" style="padding: 10px">暂无流水</div>
    </div>
  </div>

  <dialog ref="dlgCat" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">新增分类</div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">名称 *</div>
          <input v-model="catName" class="input" />
        </div>
        <div>
          <div class="label">排序</div>
          <input v-model="catSortText" class="input" />
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlgCat.close()">取消</button>
        <button class="btn primary" @click="createCategory">保存</button>
      </div>
    </div>
  </dialog>

  <dialog ref="dlgEntry" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">新增流水</div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">分类 *</div>
          <select v-model.number="entry.category_id">
            <option :value="0">请选择</option>
            <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
          </select>
        </div>
        <div>
          <div class="label">金额（元）*</div>
          <input v-model="amountYuan" class="input" />
        </div>
        <div>
          <div class="label">支付方式</div>
          <select v-model="entry.payment_method">
            <option value="cash">现金</option>
            <option value="wechat">微信</option>
            <option value="alipay">支付宝</option>
            <option value="bank">银行卡</option>
            <option value="other">其他</option>
          </select>
        </div>
        <div>
          <div class="label">发生时间（RFC3339）*</div>
          <input v-model="entry.occurred_at" class="input" />
        </div>
        <div>
          <div class="label">关联订单ID（可选）</div>
          <input v-model="relatedOrderIdText" class="input" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">备注</div>
          <input v-model="entry.note" class="input" />
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlgEntry.close()">取消</button>
        <button class="btn primary" @click="createEntry">保存</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { api } from '../../services/api'
import { getToken } from '../../services/auth'

const tab = ref('income')
const date = ref('')
const categories = ref([])
const entries = ref([])

const catMap = computed(() => {
  const m = {}
  categories.value.forEach((c) => (m[c.id] = c))
  return m
})

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function loadCategories() {
  categories.value = (await api.get('/ledger/categories', { params: { type: tab.value } })) || []
}

async function loadEntries() {
  const params = { type: tab.value, page: 1, page_size: 100 }
  if (date.value.trim()) params.date = date.value.trim()
  const data = await api.get('/ledger/entries', { params })
  entries.value = data.list || []
}

async function exportCsv() {
  const params = { type: tab.value }
  if (date.value.trim()) params.date = date.value.trim()
  const qs = new URLSearchParams(params).toString()
  const url = `/api/v1/ledger/entries/export.csv?${qs}`
  const r = await fetch(url, { headers: { Authorization: `Bearer ${getToken()}` } })
  if (!r.ok) return window.alert('导出失败')
  const blob = await r.blob()
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = date.value.trim() ? `台账_${tab.value}_${date.value.trim()}.csv` : `台账_${tab.value}.csv`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(a.href)
}

watch(
  () => tab.value,
  async () => {
    await loadCategories()
    await loadEntries()
  },
)

// --- create category ---
const dlgCat = ref(null)
const catName = ref('')
const catSortText = ref('0')

function openCreateCategory() {
  catName.value = ''
  catSortText.value = '0'
  dlgCat.value?.showModal()
}
async function createCategory() {
  if (!catName.value.trim()) return window.alert('名称不能为空')
  await api.post('/ledger/categories', { type: tab.value, name: catName.value.trim(), sort: parseInt(catSortText.value || '0', 10) || 0 })
  dlgCat.value?.close()
  await loadCategories()
}

// --- create entry ---
const dlgEntry = ref(null)
const amountYuan = ref('')
const relatedOrderIdText = ref('')
const entry = reactive({
  category_id: 0,
  payment_method: 'cash',
  occurred_at: '',
  note: '',
})

function openCreateEntry() {
  amountYuan.value = ''
  relatedOrderIdText.value = ''
  entry.category_id = categories.value[0]?.id || 0
  entry.payment_method = 'cash'
  entry.occurred_at = new Date().toISOString()
  entry.note = ''
  dlgEntry.value?.showModal()
}

async function createEntry() {
  if (!entry.category_id) return window.alert('请选择分类')
  const cents = Math.round(Number(amountYuan.value || 0) * 100)
  if (!cents || cents <= 0) return window.alert('金额必须大于0')
  const rid = parseInt(relatedOrderIdText.value || '0', 10) || 0
  await api.post('/ledger/entries', {
    type: tab.value,
    category_id: entry.category_id,
    amount_cents: cents,
    payment_method: entry.payment_method,
    occurred_at: entry.occurred_at,
    note: entry.note,
    related_order_id: rid ? rid : null,
  })
  dlgEntry.value?.close()
  await loadEntries()
}

onMounted(async () => {
  await loadCategories()
  await loadEntries()
})
</script>

<style scoped>
.topbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}
.h {
  font-weight: 900;
  font-size: 18px;
}
.h2 {
  font-weight: 900;
  margin-bottom: 10px;
}
.grid2 {
  display: grid;
  grid-template-columns: 360px 1fr;
  gap: 12px;
}
.p {
  padding: 16px;
}
.tableWrap {
  overflow: auto;
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}
.tbl.wide {
  min-width: 900px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
  white-space: nowrap;
}
.dlg::backdrop {
  background: rgba(0, 0, 0, 0.25);
}
.dlg {
  border: none;
  background: transparent;
}
.dlgBox {
  width: 860px;
  max-width: 94vw;
  background: #fff;
  border-radius: 8px;
  padding: 16px;
  box-shadow: 0 18px 60px rgba(0, 0, 0, 0.18);
}
.dlgTitle {
  font-weight: 900;
  margin-bottom: 10px;
}
.label {
  font-weight: 800;
  font-size: 13px;
  margin-bottom: 6px;
}
.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
@media (max-width: 980px) {
  .grid2 {
    grid-template-columns: 1fr;
  }
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
