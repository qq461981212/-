<template>
  <div class="topbar">
    <div class="h">库存分析</div>
    <div class="row">
      <input v-model="start" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="load" />
      <input v-model="end" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="load" />
      <button class="btn" @click="load">查询</button>
      <button class="btn primary" @click="exportXlsx">导出Excel</button>
    </div>
  </div>

  <div class="grid3">
    <div class="kpi">
      <div class="t">库存金额（成本）</div>
      <div class="v">¥{{ cents(meta.stock_value_cents) }}</div>
    </div>
    <div class="kpi">
      <div class="t">期间采购数量</div>
      <div class="v">{{ meta.purchase_qty || 0 }}</div>
    </div>
    <div class="kpi">
      <div class="t">期间消耗/售卖</div>
      <div class="v">{{ (meta.consume_qty || 0) + (meta.sale_qty || 0) }}</div>
    </div>
  </div>

  <div class="grid2" style="margin-top: 12px">
    <div class="card p">
      <div class="h2">低库存预警</div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>名称</th>
              <th>类型</th>
              <th>库存</th>
              <th>预警线</th>
              <th>成本</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="it in meta.low_stock_list" :key="it.id">
              <td>{{ it.name }}</td>
              <td>{{ it.type }}</td>
              <td>{{ it.stock_qty }} {{ it.unit }}</td>
              <td>{{ it.warn_stock_qty }} {{ it.unit }}</td>
              <td>¥{{ ((it.cost_cents || 0) / 100).toFixed(2) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="!(meta.low_stock_list || []).length" class="muted" style="padding: 12px">暂无</div>
    </div>

    <div class="card p">
      <div class="h2">耗材消耗排行（Top20）</div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>名称</th>
              <th>数量</th>
              <th>成本</th>
              <th>消耗金额</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in meta.top_consumes" :key="r.item_id">
              <td>{{ r.name }}</td>
              <td>{{ r.qty }}</td>
              <td>¥{{ ((r.cost_cents || 0) / 100).toFixed(2) }}</td>
              <td class="strong">¥{{ ((r.amount_cents || 0) / 100).toFixed(2) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="!(meta.top_consumes || []).length" class="muted" style="padding: 12px">暂无</div>
    </div>
  </div>

  <div class="card p" style="margin-top: 12px">
    <div class="h2">商品售卖排行（Top20）</div>
    <div class="tableWrap">
      <table class="tbl wide">
        <thead>
          <tr>
            <th>名称</th>
            <th>数量</th>
            <th>售价</th>
            <th>销售额（估算）</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in meta.top_sales" :key="r.item_id">
            <td>{{ r.name }}</td>
            <td>{{ r.qty }}</td>
            <td>¥{{ ((findSalePrice(r.item_id) || 0) / 100).toFixed(2) }}</td>
            <td class="strong">¥{{ ((r.revenue_cents || 0) / 100).toFixed(2) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!(meta.top_sales || []).length" class="muted" style="padding: 12px">暂无</div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../../services/api'
import { getToken } from '../../services/auth'

const start = ref(new Date(new Date().getTime() - 30 * 86400000).toISOString().slice(0, 10))
const end = ref(new Date().toISOString().slice(0, 10))
const meta = ref({ low_stock_list: [], top_consumes: [], top_sales: [] })
const invItems = ref([])

function cents(v) {
  return ((Number(v || 0)) / 100).toFixed(2)
}
function findSalePrice(id) {
  const it = (invItems.value || []).find((x) => x.id === id)
  return it?.sale_price_cents || 0
}

async function load() {
  meta.value = await api.get('/inventory/analysis/overview', { params: { start: start.value.trim(), end: end.value.trim() } })
}

async function exportXlsx() {
  const r = await fetch(`/api/v1/reports/inventory_analysis.xlsx?start=${encodeURIComponent(start.value)}&end=${encodeURIComponent(end.value)}`, {
    headers: { Authorization: `Bearer ${getToken()}` },
  })
  if (!r.ok) return window.alert('导出失败')
  const blob = await r.blob()
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = `库存分析_${start.value}_${end.value}.xlsx`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(a.href)
}

onMounted(async () => {
  invItems.value = (await api.get('/inventory/items')).filter((x) => x.is_active)
  await load()
})
</script>

<style scoped>
.topbar { display:flex; justify-content: space-between; align-items:center; margin-bottom:12px; }
.h { font-weight:900; font-size:18px; }
.h2 { font-weight:900; margin-bottom:10px; }
.p { padding:16px; }
.grid2 { display:grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.grid3 { display:grid; grid-template-columns: repeat(3, 1fr); gap: 12px; }
.kpi { border-radius: 8px; background:#fff; border: 1px solid rgba(31,31,46,.08); padding: 14px; }
.kpi .t { color: rgba(31,31,46,.6); font-weight: 800; }
.kpi .v { margin-top: 6px; font-weight: 900; font-size: 18px; }
.tableWrap { overflow:auto; }
.tbl { width:100%; border-collapse: collapse; font-size:14px; }
.tbl.wide { min-width: 900px; }
.tbl th,.tbl td { border-bottom: 1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space: nowrap; }
.strong { font-weight: 900; }
.muted { color: rgba(31,31,46,.6); font-weight: 700; }
@media (max-width: 980px) { .grid2, .grid3 { grid-template-columns: 1fr; } }
</style>
