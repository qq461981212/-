<template>
  <div class="topbar">
    <div class="h">采购单</div>
    <div class="row">
      <input v-model="date" class="input" style="width:150px" placeholder="YYYY-MM-DD" @keyup.enter="load" />
      <select v-model="status" style="width:150px">
        <option value="">全部状态</option>
        <option value="draft">draft</option>
        <option value="received">received</option>
        <option value="cancelled">cancelled</option>
      </select>
      <button class="btn" @click="load">查询</button>
      <button class="btn primary" @click="openCreate">新建采购单</button>
    </div>
  </div>

  <div class="card p">
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>状态</th>
            <th>时间</th>
            <th>供应商</th>
            <th>金额</th>
            <th>备注</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in list" :key="r.id">
            <td>{{ r.id }}</td>
            <td><span :style="{ fontWeight: 900, color: r.status === 'received' ? '#1e9f56' : (r.status === 'draft' ? '#ff9500' : '#ff4757') }">{{ r.status }}</span></td>
            <td>{{ fmt(r.occurred_at) }}</td>
            <td>{{ r.supplier_name || '-' }}</td>
            <td>¥{{ (r.total_cost_cents || 0) / 100 }}</td>
            <td class="note">{{ r.note || '-' }}</td>
            <td><RouterLink class="btn" :to="`/inventory/purchases/${r.id}`">详情</RouterLink></td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding:12px">暂无数据</div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">新建采购单</div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">供应商（可选）</div>
          <select v-model.number="form.supplier_id">
            <option :value="0">不选择</option>
            <option v-for="s in suppliers" :key="s.id" :value="s.id">{{ s.name }}</option>
          </select>
        </div>
        <div>
          <div class="label">发生时间（RFC3339）</div>
          <input v-model="form.occurred_at" class="input" />
        </div>
        <div>
          <div class="label">备注</div>
          <input v-model="form.note" class="input" />
        </div>
      </div>

      <div class="h2" style="margin-top:14px">明细</div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>物品</th>
              <th>数量</th>
              <th>单价（元）</th>
              <th>小计</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(it, idx) in form.items" :key="idx">
              <td>
                <select v-model.number="it.inventory_item_id">
                  <option :value="0">请选择</option>
                  <option v-for="m in invItems" :key="m.id" :value="m.id">{{ m.name }}（{{ m.type }}）</option>
                </select>
              </td>
              <td><input v-model="it.qtyText" class="input" style="width:90px" placeholder="1" /></td>
              <td><input v-model="it.unitYuanText" class="input" style="width:120px" placeholder="例如 10" /></td>
              <td>¥{{ itemSubtotalYuan(it) }}</td>
              <td><button class="btn" @click="form.items.splice(idx, 1)">删除</button></td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="row" style="justify-content: space-between; margin-top:10px">
        <button class="btn" @click="form.items.push({ inventory_item_id: 0, qtyText: '1', unitYuanText: '0' })">+ 添加物品</button>
        <div class="strong">合计：¥{{ totalYuan }}</div>
      </div>

      <div class="row" style="justify-content:flex-end; margin-top:14px">
        <button class="btn" @click="dlg.close()">取消</button>
        <button class="btn primary" @click="create">创建</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../services/api'

const date = ref('')
const status = ref('')
const list = ref([])
const suppliers = ref([])
const invItems = ref([])

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function load() {
  const data = await api.get('/inventory/purchases', { params: { date: date.value.trim() || undefined, status: status.value || undefined } })
  list.value = data.list || []
}

const dlg = ref(null)
const form = reactive({
  supplier_id: 0,
  occurred_at: '',
  note: '',
  items: [{ inventory_item_id: 0, qtyText: '1', unitYuanText: '0' }],
})

function openCreate() {
  form.supplier_id = 0
  form.occurred_at = new Date().toISOString()
  form.note = ''
  form.items = [{ inventory_item_id: 0, qtyText: '1', unitYuanText: '0' }]
  dlg.value?.showModal()
}

function itemSubtotalYuan(it) {
  const qty = Math.max(0, parseInt(it.qtyText || '0', 10) || 0)
  const unit = Math.max(0, Math.round(Number(it.unitYuanText || 0) * 100))
  return ((qty * unit) / 100).toFixed(2)
}

const totalYuan = computed(() => {
  let sum = 0
  for (const it of form.items || []) {
    const qty = Math.max(0, parseInt(it.qtyText || '0', 10) || 0)
    const unit = Math.max(0, Math.round(Number(it.unitYuanText || 0) * 100))
    sum += qty * unit
  }
  return (sum / 100).toFixed(2)
})

async function create() {
  const payloadItems = (form.items || [])
    .map((it) => ({
      inventory_item_id: Number(it.inventory_item_id || 0),
      quantity: Math.max(0, parseInt(it.qtyText || '0', 10) || 0),
      unit_cost_cents: Math.max(0, Math.round(Number(it.unitYuanText || 0) * 100)),
    }))
    .filter((x) => x.inventory_item_id > 0 && x.quantity > 0)
  if (!payloadItems.length) return window.alert('请至少添加 1 个物品明细')
  const created = await api.post('/inventory/purchases', {
    supplier_id: form.supplier_id ? form.supplier_id : null,
    occurred_at: form.occurred_at,
    note: form.note,
    items: payloadItems,
  })
  dlg.value?.close()
  await load()
  if (created?.id) location.href = `/inventory/purchases/${created.id}`
}

onMounted(async () => {
  suppliers.value = (await api.get('/inventory/suppliers')).list || []
  invItems.value = (await api.get('/inventory/items')).filter((x) => x.is_active)
  await load()
})
</script>

<style scoped>
.topbar { display:flex; justify-content: space-between; align-items:center; margin-bottom:12px; }
.h { font-weight: 900; font-size:18px; }
.h2 { font-weight: 900; }
.p { padding:16px; }
.tableWrap { overflow:auto; }
.tbl { width:100%; border-collapse: collapse; font-size:14px; min-width: 980px; }
.tbl.wide { min-width: 980px; }
.tbl th,.tbl td { border-bottom: 1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space: nowrap; }
.note { max-width: 260px; overflow:hidden; text-overflow: ellipsis; }
.strong { font-weight: 900; }
.dlg::backdrop { background: rgba(0,0,0,.25); }
.dlg { border:none; background: transparent; }
.dlgBox { width: 980px; max-width:94vw; background:#fff; border-radius: 8px; padding:16px; box-shadow: 0 18px 60px rgba(0,0,0,.18); }
.dlgTitle { font-weight:900; margin-bottom:10px; }
.label { font-weight:800; font-size:13px; margin-bottom:6px; }
.grid { display:grid; grid-template-columns: 1fr 1fr; gap:12px; }
@media (max-width: 980px) { .grid { grid-template-columns: 1fr; } }
</style>

