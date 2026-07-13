<template>
  <div class="topbar">
    <div class="h">对账中心</div>
    <div class="row">
      <input v-model="date" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="load" />
      <button class="btn" @click="load">查询</button>
      <button class="btn" @click="exportOrders">导出订单CSV</button>
      <button class="btn" @click="exportLedger">导出台账CSV</button>
      <button class="btn" @click="exportPurchases">导出采购CSV</button>
    </div>
  </div>

  <div class="card p">
    <div class="h2">汇总（{{ date }}）</div>
    <table class="tbl">
      <thead>
        <tr>
          <th>渠道</th>
          <th>订单收入</th>
          <th>退款支出</th>
          <th>退款手续费</th>
          <th>台账收入</th>
          <th>台账支出</th>
          <th>净额</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="m in methods" :key="m.key">
          <td class="strong">{{ m.label }}</td>
          <td>¥{{ cents(orders[m.key]) }}</td>
          <td style="color:#ff4757">-¥{{ cents(refunds[m.key]) }}</td>
          <td style="color:#ff4757">-¥{{ cents(refundFees[m.key]) }}</td>
          <td>¥{{ cents(ledgerIn[m.key]) }}</td>
          <td style="color:#ff4757">-¥{{ cents(ledgerOut[m.key]) }}</td>
          <td class="strong">¥{{ cents(net[m.key]) }}</td>
        </tr>
      </tbody>
    </table>

    <div class="row" style="justify-content: space-between; margin-top: 12px">
      <div class="muted">采购入库成本（不分支付方式）：¥{{ cents(purchaseCostCents) }}</div>
      <div class="muted">提示：净额 = 订单 - 退款 + 台账收入 - 台账支出</div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../../services/api'
import { getToken } from '../../services/auth'

const date = ref(new Date().toISOString().slice(0, 10))
const orders = ref({})
const refunds = ref({})
const refundFees = ref({})
const ledgerIn = ref({})
const ledgerOut = ref({})
const net = ref({})
const purchaseCostCents = ref(0)

const methods = [
  { key: 'cash', label: '现金' },
  { key: 'wechat', label: '微信' },
  { key: 'alipay', label: '支付宝' },
  { key: 'bank', label: '银行卡' },
  { key: 'balance', label: '余额' },
  { key: 'other', label: '其他' },
]

function cents(v) {
  return ((Number(v || 0)) / 100).toFixed(2)
}

async function load() {
  const data = await api.get('/reconcile/day', { params: { date: date.value.trim() } })
  orders.value = data.orders_by_method || {}
  refunds.value = data.refunds_by_method || {}
  refundFees.value = data.refund_fees_by_method || {}
  ledgerIn.value = data.ledger_income_by_method || {}
  ledgerOut.value = data.ledger_expense_by_method || {}
  net.value = data.net_by_method || {}
  purchaseCostCents.value = data.purchase_cost_cents || 0
}

async function download(url, filename) {
  const r = await fetch(url, { headers: { Authorization: `Bearer ${getToken()}` } })
  if (!r.ok) return window.alert('导出失败')
  const blob = await r.blob()
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(a.href)
}

function exportOrders() {
  const qs = new URLSearchParams({ date: date.value.trim() }).toString()
  download(`/api/v1/orders/export.csv?${qs}`, `订单_${date.value.trim()}.csv`)
}
function exportLedger() {
  const qs = new URLSearchParams({ type: 'income', date: date.value.trim() }).toString()
  download(`/api/v1/ledger/entries/export.csv?${qs}`, `台账_income_${date.value.trim()}.csv`)
}
function exportPurchases() {
  const qs = new URLSearchParams({ date: date.value.trim() }).toString()
  download(`/api/v1/inventory/purchases/export.csv?${qs}`, `采购_${date.value.trim()}.csv`)
}

onMounted(load)
</script>

<style scoped>
.topbar { display:flex; justify-content: space-between; align-items:center; margin-bottom:12px; }
.h { font-weight: 900; font-size:18px; }
.h2 { font-weight: 900; margin-bottom:10px; }
.p { padding:16px; }
.tbl { width:100%; border-collapse: collapse; font-size:14px; }
.tbl th,.tbl td { border-bottom: 1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space: nowrap; }
.strong { font-weight: 900; }
.muted { color: rgba(31,31,46,.6); font-weight: 700; }
</style>

