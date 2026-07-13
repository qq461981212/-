<template>
  <div class="topbar">
    <div class="h">经营分析</div>
    <div class="row">
      <input v-model="date" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="load" />
      <button class="btn" @click="load">查询</button>
    </div>
  </div>

  <div class="grid2">
    <div class="card p">
      <div class="h2">支付方式占比（{{ date }}）</div>
      <table class="tbl">
        <thead>
          <tr>
            <th>方式</th>
            <th>金额</th>
            <th>占比</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in payShare" :key="r.method">
            <td>{{ r.method }}</td>
            <td>¥{{ (r.amount_cents / 100).toFixed(2) }}</td>
            <td>{{ (r.ratio * 100).toFixed(1) }}%</td>
          </tr>
        </tbody>
      </table>
      <div v-if="!payShare.length" class="muted" style="padding: 10px">暂无数据</div>
    </div>

    <div class="card p">
      <div class="h2">时段客流（订单数）</div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>小时</th>
              <th>订单数</th>
              <th>实收</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in hourly" :key="r.hour">
              <td>{{ r.hour }}:00</td>
              <td>{{ r.order_count }}</td>
              <td>¥{{ (r.pay_cents / 100).toFixed(2) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>

  <div class="grid2" style="margin-top: 12px">
    <div class="card p">
      <div class="row" style="justify-content: space-between; align-items:center">
        <div class="h2">项目排行（近30天）</div>
      </div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>项目</th>
              <th>次数</th>
              <th>实收口径</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in topServices" :key="r.service_item_id">
              <td>{{ r.service_name || ('#' + r.service_item_id) }}</td>
              <td>{{ r.qty }}</td>
              <td>¥{{ (r.pay_cents / 100).toFixed(2) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <div class="card p">
      <div class="h2">技师排行（近30天）</div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>技师</th>
              <th>订单数</th>
              <th>实收</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in topTechs" :key="r.technician_id">
              <td>{{ r.technician_name || ('#' + r.technician_id) }}</td>
              <td>{{ r.order_count }}</td>
              <td>¥{{ (r.pay_cents / 100).toFixed(2) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>

  <div class="card p" style="margin-top: 12px">
    <div class="h2">会员分析（近30天）</div>
    <div class="grid3">
      <div class="kpi">
        <div class="t">新增会员</div>
        <div class="v">{{ member.new_members_count || 0 }}</div>
      </div>
      <div class="kpi">
        <div class="t">有消费会员</div>
        <div class="v">{{ member.active_members_count || 0 }}</div>
      </div>
      <div class="kpi">
        <div class="t">复购率</div>
        <div class="v">{{ ((member.repeat_rate || 0) * 100).toFixed(1) }}%</div>
      </div>
      <div class="kpi">
        <div class="t">客单价</div>
        <div class="v">¥{{ ((member.avg_order_cents || 0) / 100).toFixed(2) }}</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../services/api'

const date = ref(new Date().toISOString().slice(0, 10))
const payShare = ref([])
const hourly = ref([])
const topServices = ref([])
const topTechs = ref([])
const member = ref({})

function daysAgo(n) {
  const d = new Date()
  d.setDate(d.getDate() - n)
  return d.toISOString().slice(0, 10)
}

async function load() {
  const d = date.value.trim()
  const start = daysAgo(30)
  const end = d
  const [ps, hf, ts, tt, ma] = await Promise.all([
    api.get('/analytics/payment_share', { params: { date: d } }),
    api.get('/analytics/hourly_flow', { params: { date: d } }),
    api.get('/analytics/top_services', { params: { start, end, limit: 20 } }),
    api.get('/analytics/top_technicians', { params: { start, end, limit: 20 } }),
    api.get('/analytics/member_analysis', { params: { start, end } }),
  ])
  payShare.value = ps.list || []
  hourly.value = hf.list || []
  topServices.value = ts.list || []
  topTechs.value = tt.list || []
  member.value = ma || {}
}

onMounted(load)
</script>

<style scoped>
.topbar {
  display:flex;
  justify-content: space-between;
  align-items:center;
  margin-bottom:12px;
  gap: 12px;
}
.h {
  font-weight:900;
  font-size:20px;
  color: var(--ink);
}
.h2 {
  font-weight:900;
  margin-bottom:10px;
  color: var(--ink);
}
.p {
  padding:16px;
}
.grid2 {
  display:grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.grid3 {
  display:grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 10px;
}
.kpi {
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 12px;
  background: rgba(255,255,252,.72);
  box-shadow: 0 8px 22px rgba(18, 42, 34, 0.05);
}
.kpi .t {
  color: var(--ink-soft);
  font-weight: 800;
}
.kpi .v {
  margin-top: 6px;
  font-weight: 900;
  font-size: 18px;
  color: var(--forest);
}
.tbl {
  width:100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: 14px;
}
.tbl.wide {
  min-width: 640px;
}
.tbl th,.tbl td {
  border-bottom: 1px solid var(--line);
  padding: 10px 8px;
  text-align:left;
  white-space: nowrap;
}
.tbl th:first-child,
.tbl td:first-child {
  padding-left: 12px;
}
.tbl tbody tr:hover {
  background: rgba(22, 116, 103, 0.045);
}
.tableWrap {
  overflow:auto;
}
.muted {
  color: var(--ink-soft);
}
@media (max-width: 980px) {
  .topbar {
    align-items: flex-start;
    flex-direction: column;
  }
  .grid2 {
    grid-template-columns: 1fr;
  }
  .grid3 {
    grid-template-columns: 1fr 1fr;
  }
}
</style>
