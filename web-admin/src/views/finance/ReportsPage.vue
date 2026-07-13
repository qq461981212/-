<template>
  <div class="topbar reportTopbar">
    <div class="h">报表</div>
    <div class="row reportFilters">
      <input v-model="month" class="input" style="width: 150px" placeholder="YYYY-MM" @keyup.enter="load" />
      <button class="btn" @click="load">查询</button>
      <button class="btn primary" @click="exportCsv">导出CSV</button>
    </div>
  </div>

  <div class="card p">
    <div class="h2">技师月业绩/提成（{{ month }}）</div>
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>技师</th>
            <th>订单数</th>
            <th>实收</th>
            <th>提成</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in list" :key="r.technician_id">
            <td>{{ r.technician_name }}</td>
            <td>{{ r.order_count }}</td>
            <td>¥{{ (r.pay_cents || 0) / 100 }}</td>
            <td>¥{{ (r.commission_cents || 0) / 100 }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无数据</div>
  </div>

  <div class="card p" style="margin-top:12px">
    <div class="reportSectionHead row" style="justify-content: space-between; align-items:center">
      <div class="h2">技师绩效（日期范围）</div>
      <div class="row reportFilters">
        <input v-model="start" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="loadRange" />
        <input v-model="end" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="loadRange" />
        <button class="btn" @click="loadRange">查询</button>
        <button class="btn primary" @click="exportRangeCsv">导出CSV</button>
        <button class="btn primary" @click="exportRangeXlsx">导出Excel</button>
      </div>
    </div>

    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>技师</th>
            <th>订单数</th>
            <th>实收</th>
            <th>客单价</th>
            <th>提成</th>
            <th>服务次数</th>
            <th>服务实付</th>
            <th>商品实付</th>
            <th>充值实收</th>
            <th>套餐售卖</th>
            <th>Top项目</th>
            <th>现金</th>
            <th>微信</th>
            <th>支付宝</th>
            <th>银行卡</th>
            <th>余额</th>
            <th>其他</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in rangeList" :key="r.technician_id">
            <td>{{ r.technician_name }}</td>
            <td>{{ r.order_count }}</td>
            <td>¥{{ (r.pay_cents || 0) / 100 }}</td>
            <td>¥{{ ((r.avg_order_cents || 0) / 100).toFixed(2) }}</td>
            <td>¥{{ (r.commission_cents || 0) / 100 }}</td>
            <td>{{ r.service_qty || 0 }}</td>
            <td>¥{{ ((r.service_pay_cents || 0) / 100).toFixed(2) }}</td>
            <td>¥{{ ((r.product_pay_cents || 0) / 100).toFixed(2) }}</td>
            <td>¥{{ ((r.recharge_pay_cents || 0) / 100).toFixed(2) }}</td>
            <td>¥{{ ((r.package_sale_pay_cents || 0) / 100).toFixed(2) }}</td>
            <td class="muted">
              {{
                (r.top_services || [])
                  .map((x) => `${x.service_name || ('#' + x.service_item_id)}×${x.qty}`)
                  .join('；') || '-'
              }}
            </td>
            <td>¥{{ ((r.payments?.cash || 0) / 100).toFixed(2) }}</td>
            <td>¥{{ ((r.payments?.wechat || 0) / 100).toFixed(2) }}</td>
            <td>¥{{ ((r.payments?.alipay || 0) / 100).toFixed(2) }}</td>
            <td>¥{{ ((r.payments?.bank || 0) / 100).toFixed(2) }}</td>
            <td>¥{{ ((r.payments?.balance || 0) / 100).toFixed(2) }}</td>
            <td>¥{{ ((r.payments?.other || 0) / 100).toFixed(2) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!rangeList.length" class="muted" style="padding: 12px">暂无数据</div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../../services/api'
import { getToken } from '../../services/auth'

const month = ref(new Date().toISOString().slice(0, 7))
const list = ref([])
const start = ref(new Date(new Date().getFullYear(), new Date().getMonth(), 1).toISOString().slice(0, 10))
const end = ref(new Date().toISOString().slice(0, 10))
const rangeList = ref([])

async function load() {
  const data = await api.get('/reports/technician_commissions', { params: { month: month.value } })
  list.value = data.list || []
}

async function loadRange() {
  const data = await api.get('/reports/technician_performance', { params: { start: start.value, end: end.value } })
  rangeList.value = data.list || []
}

function exportCsv() {
  const rows = list.value || []
  const header = ['月份', '技师', '订单数', '实收(元)', '提成(元)']
  const lines = [header.join(',')]
  for (const r of rows) {
    lines.push(
      [
        month.value,
        `"${String(r.technician_name || '').replaceAll('"', '""')}"`,
        r.order_count || 0,
        ((r.pay_cents || 0) / 100).toFixed(2),
        ((r.commission_cents || 0) / 100).toFixed(2),
      ].join(','),
    )
  }
  const blob = new Blob([lines.join('\n')], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `技师提成_${month.value}.csv`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

function exportRangeCsv() {
  const rows = rangeList.value || []
  const header = [
    '开始',
    '结束',
    '技师',
    '订单数',
    '实收(元)',
    '客单价(元)',
    '提成(元)',
    '服务次数',
    '服务实付(元)',
    '商品实付(元)',
    '充值实收(元)',
    '套餐售卖(元)',
    'Top项目',
    '现金',
    '微信',
    '支付宝',
    '银行卡',
    '余额',
    '其他',
  ]
  const lines = [header.join(',')]
  for (const r of rows) {
    const p = r.payments || {}
    const tops = (r.top_services || [])
      .map((x) => `${x.service_name || ('#' + x.service_item_id)}x${x.qty}`)
      .join(';')
    lines.push(
      [
        start.value,
        end.value,
        `"${String(r.technician_name || '').replaceAll('"', '""')}"`,
        r.order_count || 0,
        ((r.pay_cents || 0) / 100).toFixed(2),
        ((r.avg_order_cents || 0) / 100).toFixed(2),
        ((r.commission_cents || 0) / 100).toFixed(2),
        r.service_qty || 0,
        ((r.service_pay_cents || 0) / 100).toFixed(2),
        ((r.product_pay_cents || 0) / 100).toFixed(2),
        ((r.recharge_pay_cents || 0) / 100).toFixed(2),
        ((r.package_sale_pay_cents || 0) / 100).toFixed(2),
        `"${String(tops).replaceAll('"', '""')}"`,
        ((p.cash || 0) / 100).toFixed(2),
        ((p.wechat || 0) / 100).toFixed(2),
        ((p.alipay || 0) / 100).toFixed(2),
        ((p.bank || 0) / 100).toFixed(2),
        ((p.balance || 0) / 100).toFixed(2),
        ((p.other || 0) / 100).toFixed(2),
      ].join(','),
    )
  }
  const blob = new Blob([lines.join('\n')], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `技师绩效_${start.value}_${end.value}.csv`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

async function exportRangeXlsx() {
  const r = await fetch(`/api/v1/reports/technician_performance.xlsx?start=${encodeURIComponent(start.value)}&end=${encodeURIComponent(end.value)}`, {
    headers: { Authorization: `Bearer ${getToken()}` },
  })
  if (!r.ok) return window.alert('导出失败')
  const blob = await r.blob()
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = `技师绩效_${start.value}_${end.value}.xlsx`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(a.href)
}

onMounted(load)
</script>

<style scoped>
.topbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.reportTopbar,
.reportSectionHead,
.reportFilters {
  min-width: 0;
  flex-wrap: wrap;
}
.reportFilters {
  justify-content: flex-end;
}
.reportFilters .input {
  flex: 1 1 150px;
  min-width: 150px;
}
.reportFilters .btn {
  flex: 0 0 auto;
}
.h {
  font-weight: 900;
  font-size: 18px;
}
.h2 {
  font-weight: 900;
  margin-bottom: 10px;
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
  min-width: 720px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
  white-space: nowrap;
}
@media (max-width: 760px) {
  .reportTopbar,
  .reportSectionHead,
  .reportFilters {
    align-items: stretch !important;
    flex-direction: column;
  }

  .reportFilters .input,
  .reportFilters .btn {
    width: 100% !important;
    max-width: none;
  }
}
</style>
