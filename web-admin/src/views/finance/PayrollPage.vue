<template>
  <div class="topbar">
    <div class="h">工资结算</div>
    <div class="row">
      <input v-model="month" class="input" style="width: 150px" placeholder="YYYY-MM" @keyup.enter="load" />
      <button class="btn" @click="load">生成/刷新</button>
      <button class="btn" :disabled="period.status !== 'open'" @click="lock">锁定</button>
      <button class="btn" :disabled="period.status === 'paid'" @click="pay">标记已发放</button>
      <button class="btn primary" @click="exportCsv">导出CSV</button>
    </div>
  </div>

  <section class="guidePanel">
    <div class="guideIcon">
      <HandCoins :size="20" />
    </div>
    <div class="guideBody">
      <h2 class="guideTitle">按月份生成技师工资单，确认无误后再锁定</h2>
      <div class="guideText">
        系统会先把当月订单提成算出来，你只需要补底薪、奖惩调整和备注。锁定后就不能再改，标记已发放表示这月工资已经处理完。
      </div>
      <div class="guideSteps">
        <div class="guideStep">
          <strong>生成/刷新</strong>
          <span>选择月份后拉取当月最新提成和订单数据。</span>
        </div>
        <div class="guideStep">
          <strong>填写调整</strong>
          <span>底薪填正数；罚款或扣款可在调整里填负数。</span>
        </div>
        <div class="guideStep">
          <strong>锁定发放</strong>
          <span>确认给财务或老板看过后再锁定，发完工资再标记已发放。</span>
        </div>
      </div>
    </div>
  </section>

  <div class="card p">
    <div class="row" style="justify-content: space-between">
      <div class="h2">工资单（{{ month }}）</div>
      <div class="muted">状态：<span class="strong">{{ period.status || '-' }}</span></div>
    </div>
    <div class="muted" style="margin-top:6px">说明：应发 = 提成（按订单已计算） + 底薪 + 调整。锁定后禁止修改。</div>

    <div class="tableWrap" style="margin-top:10px">
      <table class="tbl">
        <thead>
          <tr>
            <th>技师</th>
            <th>订单数</th>
            <th>实收</th>
            <th>手工费</th>
            <th>提成</th>
            <th>底薪(元)</th>
            <th>调整(元)</th>
            <th>应发</th>
            <th>备注</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in list" :key="r.id">
            <td class="strong">{{ r.technician_name }}</td>
            <td>{{ r.order_count }}</td>
            <td>¥{{ (r.pay_cents / 100).toFixed(2) }}</td>
            <td>¥{{ (r.manual_fee_cents / 100).toFixed(2) }}</td>
            <td>¥{{ (r.commission_cents / 100).toFixed(2) }}</td>
            <td><input v-model="r.baseYuanText" class="input" style="width: 90px" :disabled="period.status !== 'open'" /></td>
            <td><input v-model="r.adjustYuanText" class="input" style="width: 90px" :disabled="period.status !== 'open'" /></td>
            <td class="strong">¥{{ ((r.payable_cents || 0) / 100).toFixed(2) }}</td>
            <td><input v-model="r.note" class="input" style="width: 160px" :disabled="period.status !== 'open'" /></td>
            <td><button class="btn" :disabled="period.status !== 'open'" @click="save(r)">保存</button></td>
          </tr>
        </tbody>
      </table>
    </div>
    <div class="row" style="justify-content: flex-end; margin-top: 10px">
      <div class="strong">合计应发：¥{{ ((totalPayableCents || 0) / 100).toFixed(2) }}</div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { HandCoins } from '@lucide/vue'
import { api } from '../../services/api'
import { getToken } from '../../services/auth'

const month = ref(new Date().toISOString().slice(0, 7))
const period = ref({ status: '' })
const list = ref([])
const totalPayableCents = ref(0)

function toCentsFromYuanText(s) {
  const n = Number(s || 0)
  if (Number.isNaN(n)) return 0
  return Math.round(n * 100)
}

async function load() {
  const data = await api.get('/payroll/period', { params: { month: month.value } })
  period.value = data.period || {}
  totalPayableCents.value = data.total_payable_cents || 0
  list.value =
    (data.list || []).map((r) => ({
      ...r,
      baseYuanText: ((r.base_salary_cents || 0) / 100).toFixed(2),
      adjustYuanText: ((r.adjust_cents || 0) / 100).toFixed(2),
    })) || []
}

async function save(r) {
  const base = toCentsFromYuanText(r.baseYuanText)
  const adj = toCentsFromYuanText(r.adjustYuanText)
  await api.put(`/payroll/items/${r.id}`, { base_salary_cents: base, adjust_cents: adj, note: r.note })
  await load()
}

async function lock() {
  if (!window.confirm('锁定后将禁止修改，确认锁定？')) return
  await api.post('/payroll/period/lock', null, { params: { month: month.value } })
  await load()
}
async function pay() {
  if (!window.confirm('标记已发放？')) return
  await api.post('/payroll/period/pay', null, { params: { month: month.value } })
  await load()
}

async function exportCsv() {
  const qs = new URLSearchParams({ month: month.value }).toString()
  const r = await fetch(`/api/v1/payroll/period/export.csv?${qs}`, { headers: { Authorization: `Bearer ${getToken()}` } })
  if (!r.ok) return window.alert('导出失败')
  const blob = await r.blob()
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = `工资单_${month.value}.csv`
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
.tableWrap { overflow:auto; }
.tbl { width:100%; border-collapse: collapse; font-size:14px; min-width: 1180px; }
.tbl th,.tbl td { border-bottom: 1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space: nowrap; }
.strong { font-weight: 900; }
.muted { color: rgba(31,31,46,.6); font-weight: 700; }
</style>
