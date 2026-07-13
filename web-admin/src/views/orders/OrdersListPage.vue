<template>
  <div class="topbar">
    <div class="h">订单列表</div>
    <div class="row">
      <input v-model="date" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="load(true)" />
      <select v-model="status" style="width: 140px">
        <option value="">全部状态</option>
        <option value="pending">pending</option>
        <option value="paid">paid</option>
        <option value="refunded">refunded</option>
        <option value="cancelled">cancelled</option>
      </select>
      <input v-model="keyword" class="input" style="width: 220px" placeholder="手机号/姓名/订单号" @keyup.enter="load(true)" />
      <button class="btn" @click="load(true)">查询</button>
      <button class="btn" @click="exportCsv">导出CSV</button>
      <RouterLink class="btn primary" to="/orders/new">快速开单</RouterLink>
    </div>
  </div>

  <div class="card p">
    <table class="tbl">
      <thead>
        <tr>
          <th>ID</th>
          <th>小票号</th>
          <th>状态</th>
          <th>时间</th>
          <th>客户</th>
          <th>应收</th>
          <th>支付方式</th>
          <th>技师</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="o in list" :key="o.id">
          <td>{{ o.id }}</td>
          <td>{{ o.receipt_no || '-' }}</td>
          <td>
            <span :style="{ color: o.status === 'pending' ? '#ff9500' : (o.status === 'refunded' ? '#ff4757' : '#1e9f56'), fontWeight: 900 }">
              {{ o.status }}
            </span>
          </td>
          <td>{{ fmt(o.paid_at || o.created_at) }}</td>
          <td>{{ o.member_id ? ('会员#' + o.member_id) : (o.guest_name || o.guest_phone || '-') }}</td>
          <td>¥{{ (o.pay_cents || 0) / 100 }}</td>
          <td>{{ o.payment_method }}</td>
          <td>{{ techMap[o.technician_id]?.name || ('#' + o.technician_id) }}</td>
          <td><RouterLink class="btn" :to="`/orders/${o.id}`">详情</RouterLink></td>
        </tr>
      </tbody>
    </table>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无数据</div>
    <div class="row" style="justify-content: space-between; padding: 12px">
      <div class="muted">共 {{ total }} 条</div>
      <div class="row">
        <button class="btn" :disabled="page <= 1" @click="prev">上一页</button>
        <div class="muted" style="padding: 6px 10px">第 {{ page }} 页</div>
        <button class="btn" :disabled="page * pageSize >= total" @click="next">下一页</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../../services/api'
import { getToken } from '../../services/auth'

const list = ref([])
const techMap = ref({})
const date = ref('')
const status = ref('')
const keyword = ref('')
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function exportCsv() {
  const params = {}
  if (date.value.trim()) params.date = date.value.trim()
  if (status.value) params.status = status.value
  if (keyword.value.trim()) params.keyword = keyword.value.trim()
  const qs = new URLSearchParams(params).toString()
  const url = `/api/v1/orders/export.csv${qs ? `?${qs}` : ''}`
  const r = await fetch(url, { headers: { Authorization: `Bearer ${getToken()}` } })
  if (!r.ok) return window.alert('导出失败')
  const blob = await r.blob()
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = date.value.trim() ? `订单_${date.value.trim()}.csv` : '订单.csv'
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(a.href)
}

async function load(reset) {
  if (reset) page.value = 1
  const [resp, techs] = await Promise.all([
    api.get('/orders', { params: { page: page.value, page_size: pageSize.value, date: date.value.trim(), status: status.value, keyword: keyword.value.trim() } }),
    api.get('/technicians'),
  ])
  list.value = resp?.list || []
  total.value = resp?.total || 0
  const map = {}
  ;(techs?.list || techs || []).forEach((t) => (map[t.id] = t))
  techMap.value = map
}

function prev() {
  if (page.value <= 1) return
  page.value -= 1
  load(false)
}
function next() {
  if (page.value * pageSize.value >= total.value) return
  page.value += 1
  load(false)
}

onMounted(() => load(true))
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
.p {
  padding: 16px;
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
}
</style>
