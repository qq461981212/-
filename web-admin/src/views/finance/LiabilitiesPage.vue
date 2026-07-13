<template>
  <div class="topbar">
    <div class="h">储值负债</div>
    <div class="row">
      <button class="btn" @click="load">刷新</button>
      <button class="btn primary" @click="exportCsv">导出CSV</button>
    </div>
  </div>

  <div class="grid3">
    <div class="kpi">
      <div class="t">钱包负债</div>
      <div class="v">¥{{ cents(meta.wallet_total_cents) }}</div>
    </div>
    <div class="kpi">
      <div class="t">套餐负债（估算）</div>
      <div class="v">¥{{ cents(meta.package_total_cents) }}</div>
    </div>
    <div class="kpi">
      <div class="t">合计负债</div>
      <div class="v">¥{{ cents(meta.total_cents) }}</div>
    </div>
  </div>

  <div class="card p" style="margin-top:12px">
    <div class="h2">会员负债明细</div>
    <div class="muted">说明：套餐负债为“剩余次数 × (套餐售价 / 套餐总次数)”的估算值；赠送次数默认不计入金额。</div>
    <div class="tableWrap" style="margin-top:10px">
      <table class="tbl">
        <thead>
          <tr>
            <th>会员</th>
            <th>手机号</th>
            <th>余额</th>
            <th>赠送金</th>
            <th>套餐剩余次数</th>
            <th>套餐估算金额</th>
            <th>合计</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in list" :key="r.member_id">
            <td>{{ r.name || ('会员#' + r.member_id) }}</td>
            <td>{{ r.phone || '-' }}</td>
            <td>¥{{ cents(r.balance_cents) }}</td>
            <td>¥{{ cents(r.gift_cents) }}</td>
            <td>{{ r.package_times || 0 }}</td>
            <td>¥{{ cents(r.package_cents) }}</td>
            <td class="strong">¥{{ cents(r.total_cents) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无数据</div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../../services/api'
import { getToken } from '../../services/auth'

const meta = ref({ wallet_total_cents: 0, package_total_cents: 0, total_cents: 0 })
const list = ref([])

function cents(v) {
  return ((Number(v || 0)) / 100).toFixed(2)
}

async function load() {
  const data = await api.get('/reports/liabilities')
  meta.value = { wallet_total_cents: data.wallet_total_cents || 0, package_total_cents: data.package_total_cents || 0, total_cents: data.total_cents || 0 }
  list.value = data.list || []
}

async function exportCsv() {
  const r = await fetch('/api/v1/reports/liabilities.csv', { headers: { Authorization: `Bearer ${getToken()}` } })
  if (!r.ok) return window.alert('导出失败')
  const blob = await r.blob()
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = '储值负债.csv'
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(a.href)
}

onMounted(load)
</script>

<style scoped>
.topbar { display:flex; justify-content: space-between; align-items:center; margin-bottom:12px; }
.h { font-weight: 900; font-size:18px; }
.h2 { font-weight: 900; }
.p { padding:16px; }
.grid3 { display:grid; grid-template-columns: repeat(3, 1fr); gap: 12px; }
.kpi { border-radius: 8px; background:#fff; border: 1px solid rgba(31,31,46,.08); padding: 14px; }
.kpi .t { color: rgba(31,31,46,.6); font-weight: 800; }
.kpi .v { margin-top: 6px; font-weight: 900; font-size: 18px; }
.tableWrap { overflow:auto; }
.tbl { width:100%; border-collapse: collapse; font-size:14px; min-width: 980px; }
.tbl th,.tbl td { border-bottom: 1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space: nowrap; }
.strong { font-weight: 900; }
.muted { color: rgba(31,31,46,.6); font-weight: 700; }
@media (max-width: 980px) { .grid3 { grid-template-columns: 1fr; } }
</style>

