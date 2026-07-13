<template>
  <div class="topbar">
    <div class="h">客户记录 · 会员 #{{ id }}</div>
    <div class="row">
      <RouterLink class="btn" :to="`/members/${id}`">返回会员</RouterLink>
      <button class="btn" @click="load">刷新</button>
    </div>
  </div>

  <div class="card p">
    <div class="h2">服务记录</div>
    <div class="recordGrid">
      <article v-for="r in serviceRecords" :key="r.id" class="recordCard">
        <div class="recordTop">
          <div>
            <strong>{{ fmt(r.finished_at || r.started_at || r.created_at) }}</strong>
            <span>员工 #{{ r.technician_id }} · {{ durationText(r) }}</span>
          </div>
          <b>¥{{ ((r.actual_pay_cents || 0) / 100).toFixed(2) }}</b>
        </div>
        <div class="recordMeta">
          <span>{{ recordItemText(r.id) }}</span>
          <span v-if="r.appointment_id">预约 #{{ r.appointment_id }}</span>
        </div>
        <p v-if="r.preference_note"><em>偏好</em>{{ r.preference_note }}</p>
        <p v-if="r.contraindication_note"><em>注意</em>{{ r.contraindication_note }}</p>
        <p v-if="r.next_suggestion"><em>下次</em>{{ r.next_suggestion }}</p>
        <p v-if="r.note"><em>备注</em>{{ r.note }}</p>
        <div v-if="imageMap[r.id]?.length" class="thumbs">
          <img v-for="img in imageMap[r.id]" :key="img.id" :src="img.url" alt="" />
        </div>
      </article>
    </div>
    <div v-if="!serviceRecords.length" class="muted" style="padding: 12px">暂无服务记录</div>
  </div>

  <div class="card p">
    <div class="h2">消费/挂账（订单）</div>
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>状态</th>
            <th>时间</th>
            <th>实收</th>
            <th>退款</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="o in orders" :key="o.id">
            <td>{{ o.id }}</td>
            <td><span class="statusPill" :class="`s-${o.status || 'paid'}`">{{ orderStatusText(o.status) }}</span></td>
            <td>{{ fmt(o.paid_at || o.created_at) }}</td>
            <td>¥{{ ((o.pay_cents || 0) / 100).toFixed(2) }}</td>
            <td>¥{{ ((o.refund_cents || 0) / 100).toFixed(2) }}</td>
            <td><RouterLink class="btn" :to="`/orders/${o.id}`">详情</RouterLink></td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!orders.length" class="muted" style="padding: 12px">暂无订单</div>
  </div>

  <div class="grid2" style="margin-top: 12px">
    <div class="card p">
      <div class="h2">退款记录（明细）</div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>订单</th>
              <th>方式</th>
              <th>退款</th>
              <th>手续费</th>
              <th>时间</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in refunds" :key="r.id">
              <td>#{{ r.order_id }}</td>
              <td>{{ r.method }}</td>
              <td>¥{{ ((r.refund_cents || 0) / 100).toFixed(2) }}</td>
              <td>¥{{ ((r.fee_cents || 0) / 100).toFixed(2) }}</td>
              <td>{{ fmt(r.occurred_at) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="!refunds.length" class="muted" style="padding: 12px">暂无退款</div>
    </div>

    <div class="card p">
      <div class="h2">到店/预约</div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>ID</th>
              <th>开始</th>
              <th>结束</th>
              <th>状态</th>
              <th>到店/开始/结束</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="a in appts" :key="a.id">
              <td>{{ a.id }}</td>
              <td>{{ fmt(a.start_at) }}</td>
              <td>{{ fmt(a.end_at) }}</td>
              <td><span class="statusPill" :class="`s-${a.status || 'pending'}`">{{ appointmentStatusText(a.status) }}</span></td>
              <td class="muted">{{ fmt(a.arrived_at) }} / {{ fmt(a.started_at) }} / {{ fmt(a.finished_at) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="!appts.length" class="muted" style="padding: 12px">暂无预约</div>
    </div>
  </div>

  <div class="grid2" style="margin-top: 12px">
    <div class="card p">
      <div class="h2">余额流水</div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>时间</th>
              <th>类型</th>
              <th>变动</th>
              <th>余额后</th>
              <th>关联订单</th>
              <th>备注</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="t in walletTxns" :key="t.id">
              <td>{{ fmt(t.occurred_at) }}</td>
              <td>{{ t.type }}</td>
              <td :style="{ color: (t.delta_cents || 0) < 0 ? '#ff4757' : '#1e9f56' }">
                {{ (t.delta_cents / 100).toFixed(2) }}
              </td>
              <td>¥{{ ((t.balance_after_cents || 0) / 100).toFixed(2) }}</td>
              <td>{{ t.related_order_id || '-' }}</td>
              <td class="muted">{{ t.note || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="!walletTxns.length" class="muted" style="padding: 12px">暂无流水</div>
    </div>

    <div class="card p">
      <div class="h2">积分流水</div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>时间</th>
              <th>类型</th>
              <th>变动</th>
              <th>余额后</th>
              <th>关联订单</th>
              <th>备注</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="t in pointsTxns" :key="t.id">
              <td>{{ fmt(t.occurred_at) }}</td>
              <td>{{ t.type }}</td>
              <td :style="{ color: (t.delta || 0) < 0 ? '#ff4757' : '#1e9f56' }">{{ t.delta }}</td>
              <td>{{ t.points_after || 0 }}</td>
              <td>{{ t.related_order_id || '-' }}</td>
              <td class="muted">{{ t.note || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="!pointsTxns.length" class="muted" style="padding: 12px">暂无流水</div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../services/api'

const route = useRoute()
const id = computed(() => route.params.id)

const orders = ref([])
const refunds = ref([])
const appts = ref([])
const serviceRecords = ref([])
const serviceRecordItems = ref([])
const serviceRecordImages = ref([])
const walletTxns = ref([])
const pointsTxns = ref([])
const serviceItems = ref([])

const imageMap = computed(() => {
  const m = {}
  serviceRecordImages.value.forEach((img) => {
    if (!m[img.service_record_id]) m[img.service_record_id] = []
    m[img.service_record_id].push(img)
  })
  return m
})

const serviceItemMap = computed(() => Object.fromEntries(serviceItems.value.map((x) => [Number(x.id), x])))

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

function durationText(r) {
  const mins = Number(r.duration_minutes || 0)
  if (mins <= 0) return '未记录耗时'
  return `${mins} 分钟`
}

function recordItemText(recordID) {
  const rows = serviceRecordItems.value.filter((x) => x.service_record_id === recordID)
  if (!rows.length) return '未记录项目'
  return rows
    .map((x) => {
      const name = serviceItemMap.value[Number(x.service_item_id)]?.name || `项目 #${x.service_item_id}`
      return x.quantity > 1 ? `${name} x${x.quantity}` : name
    })
    .join('、')
}

function orderStatusText(status) {
  return (
    {
      paid: '已支付',
      pending: '待支付',
      refunded: '已退款',
      cancelled: '已取消',
      voided: '已作废',
    }[status] ||
    status ||
    '-'
  )
}

function appointmentStatusText(status) {
  return (
    {
      pending: '待确认',
      confirmed: '已确认',
      booked: '已确认',
      arrived: '已到店',
      in_service: '服务中',
      completed: '已完成',
      cancelled: '已取消',
      no_show: '爽约',
    }[status] ||
    status ||
    '-'
  )
}

async function load() {
  const [data, serviceData] = await Promise.all([api.get(`/members/${id.value}/records`), api.get('/services/items')])
  orders.value = data.orders || []
  refunds.value = data.refunds || []
  appts.value = data.appointments || []
  serviceRecords.value = data.service_records || []
  serviceRecordItems.value = data.service_record_items || []
  serviceRecordImages.value = data.service_record_images || []
  walletTxns.value = data.wallet_txns || []
  pointsTxns.value = data.points_txns || []
  serviceItems.value = serviceData.list || serviceData || []
}

onMounted(load)
</script>

<style scoped>
.topbar { display:flex; justify-content: space-between; align-items:center; margin-bottom:12px; }
.h { font-weight: 900; font-size:18px; }
.h2 { font-weight: 900; margin-bottom: 10px; }
.p { padding:16px; }
.recordGrid { display:grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.recordCard { display:grid; gap:10px; padding:14px; border:1px solid var(--line); border-radius:8px; background:rgba(255,251,252,.9); }
.recordTop { display:flex; justify-content:space-between; gap:12px; align-items:flex-start; }
.recordTop strong,.recordTop span { display:block; }
.recordTop span,.recordMeta { color:var(--ink-soft); font-weight:800; font-size:13px; }
.recordTop b { color:var(--rose-deep); white-space:nowrap; }
.recordMeta { display:flex; flex-wrap:wrap; gap:8px; }
.recordCard p { margin:0; color:var(--ink); font-weight:760; }
.recordCard em { display:inline-flex; margin-right:8px; padding:2px 7px; border-radius:999px; color:#fff; background:var(--rose-deep); font-size:12px; font-style:normal; font-weight:900; }
.thumbs { display:grid; grid-template-columns: repeat(4, 1fr); gap:8px; }
.thumbs img { width:100%; aspect-ratio:1; object-fit:cover; border-radius:8px; border:1px solid var(--line); }
.grid2 { display:grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.tableWrap { overflow:auto; }
.tbl { width:100%; border-collapse: collapse; font-size:14px; }
.tbl.wide { min-width: 920px; }
.tbl th,.tbl td { border-bottom: 1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space: nowrap; }
.muted { color: rgba(31,31,46,.6); font-weight: 700; }
.statusPill { min-height:26px; display:inline-flex; align-items:center; padding:0 9px; border-radius:999px; background:rgba(91,37,53,.08); color:var(--ink-soft); font-size:12px; font-weight:900; }
.s-paid,.s-completed,.s-confirmed,.s-booked { color:#315d51; background:rgba(107,143,130,.17); }
.s-pending { color:#806428; background:rgba(195,161,91,.2); }
.s-arrived,.s-in_service { color:#7c3045; background:rgba(191,82,109,.12); }
.s-refunded,.s-cancelled,.s-voided,.s-no_show { color:rgba(42,32,36,.58); background:rgba(42,32,36,.08); }
@media (max-width: 980px) { .grid2,.recordGrid { grid-template-columns: 1fr; } }
</style>
