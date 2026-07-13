<template>
  <div class="card p">
    <div class="row" style="justify-content: space-between">
      <div class="h">订单详情 #{{ id }}</div>
      <div class="row" style="gap:8px">
        <RouterLink v-if="order && order.status !== 'pending'" class="btn" :to="`/orders/${id}/receipt`">小票</RouterLink>
        <RouterLink class="btn" to="/orders">返回列表</RouterLink>
      </div>
    </div>

    <div v-if="order" class="meta">
      <div v-if="order.receipt_no">小票号：<span class="strong">{{ order.receipt_no }}</span></div>
      <div>状态：<span class="strong">{{ order.status }}</span></div>
      <div>时间：{{ fmt(order.paid_at || order.created_at) }}</div>
      <div>客户：{{ order.member_id ? ('会员#' + order.member_id) : (order.guest_name || order.guest_phone || '-') }}</div>
      <div>支付方式：{{ order.payment_method }}</div>
      <div>总价：¥{{ (order.total_cents || 0) / 100 }}</div>
      <div>手工优惠：-¥{{ (order.discount_cents || 0) / 100 }}</div>
      <div>卡券优惠：-¥{{ (order.coupon_discount_cents || 0) / 100 }}</div>
      <div>套餐抵扣：-¥{{ (order.package_discount_cents || 0) / 100 }}</div>
      <div v-if="(order.points_discount_cents || 0) > 0">积分抵现：-¥{{ (order.points_discount_cents || 0) / 100 }}（{{ order.points_used }}积分）</div>
      <div>抹零：-¥{{ (order.rounding_cents || 0) / 100 }}</div>
      <div class="strong">实收：¥{{ (order.pay_cents || 0) / 100 }}</div>
      <div v-if="order.status === 'refunded'" class="strong" style="color:#ff4757">
        已退款：¥{{ (order.refund_cents || 0) / 100 }}（手续费¥{{ (order.refund_fee_cents || 0) / 100 }}）
      </div>
    </div>

    <div v-if="order && payments.length" class="card inner" style="margin-top: 12px">
      <div class="h2">支付明细</div>
      <table class="tbl" style="margin-top: 8px">
        <thead>
          <tr>
            <th>方式</th>
            <th>金额</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in payments" :key="p.id">
            <td>{{ p.method }}</td>
            <td>¥{{ ((p.amount_cents || 0) / 100).toFixed(2) }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="order && order.status === 'refunded' && refunds.length" class="card inner" style="margin-top: 12px">
      <div class="h2">退款明细（原路退）</div>
      <table class="tbl" style="margin-top: 8px">
        <thead>
          <tr>
            <th>方式</th>
            <th>实退</th>
            <th>手续费</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in refunds" :key="r.id">
            <td>{{ r.method }}</td>
            <td>¥{{ ((r.refund_cents || 0) / 100).toFixed(2) }}</td>
            <td>¥{{ ((r.fee_cents || 0) / 100).toFixed(2) }}</td>
          </tr>
        </tbody>
      </table>
      <div class="muted" style="margin-top: 8px">说明：手续费按原支付明细比例分摊；余额渠道会退回到会员余额。</div>
    </div>

    <div v-if="order" class="card inner">
      <div class="row" style="justify-content: space-between">
        <div class="h2">操作</div>
        <div class="muted">（仅管理员/店长/前台）</div>
      </div>

      <template v-if="order.status === 'pending'">
        <div class="row2">
          <div>
            <div class="label">收款方式</div>
            <select v-model="payMethod">
              <option value="cash">现金</option>
              <option value="wechat">微信</option>
              <option value="alipay">支付宝</option>
              <option value="bank">银行卡</option>
              <option value="other">其他</option>
              <option v-if="order.member_id" value="balance">余额(储值)</option>
            </select>
          </div>
          <div>
            <div class="label">补单 paid_at（可选，RFC3339）</div>
            <input v-model="paidAtText" class="input" placeholder="留空=当前时间" />
          </div>
        </div>
        <div class="row" style="justify-content: space-between; margin-top: 10px">
          <div class="muted">应收：¥{{ ((order.pay_cents || 0) / 100).toFixed(2) }}</div>
          <label class="muted" style="display:flex; gap:8px; align-items:center">
            <input type="checkbox" v-model="multiPayEnabled" />
            组合支付
          </label>
        </div>

        <div v-if="multiPayEnabled" class="card inner" style="margin-top: 10px">
          <div class="tableWrap">
            <table class="tbl">
              <thead>
                <tr>
                  <th>方式</th>
                  <th>金额（元）</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(p, idx) in payRows" :key="idx">
                  <td>
                    <select v-model="p.method">
                      <option value="cash">现金</option>
                      <option value="wechat">微信</option>
                      <option value="alipay">支付宝</option>
                      <option value="bank">银行卡</option>
                      <option value="other">其他</option>
                      <option v-if="order.member_id" value="balance">余额(储值)</option>
                    </select>
                  </td>
                  <td><input v-model="p.amountYuan" class="input" placeholder="例如 50" /></td>
                  <td><button class="btn" @click="payRows.splice(idx, 1)">删除</button></td>
                </tr>
              </tbody>
            </table>
          </div>
          <div class="row" style="margin-top: 10px; justify-content: space-between">
            <button class="btn" @click="payRows.push({ method: 'cash', amountYuan: '0' })">+ 添加</button>
            <div class="strong">
              合计：¥{{ multiPaySumYuan }}
              <span v-if="multiPaySumYuan !== ((order.pay_cents || 0) / 100).toFixed(2)" style="color:#ff4757">（需等于应收）</span>
            </div>
          </div>
        </div>

        <div class="label" style="margin-top:10px">备注</div>
        <input v-model="opNote" class="input" placeholder="可不填" />
        <div class="row" style="justify-content: flex-end; margin-top: 12px">
          <button class="btn" @click="cancel">取消挂单</button>
          <button class="btn primary" @click="pay">收款</button>
        </div>
      </template>

      <template v-else-if="order.status === 'paid'">
        <div class="row2">
          <div>
            <div class="label">退款方式</div>
            <select v-model="refundMethod" :disabled="payments.length">
              <option value="cash">现金</option>
              <option value="wechat">微信</option>
              <option value="alipay">支付宝</option>
              <option value="bank">银行卡</option>
              <option value="other">其他</option>
              <option v-if="hasBalancePayment" value="balance">退回余额</option>
            </select>
          </div>
          <div>
            <div class="label">退款时间（可选，RFC3339）</div>
            <input v-model="refundAtText" class="input" placeholder="留空=当前时间" />
          </div>
        </div>
        <div v-if="payments.length" class="muted" style="margin-top: 8px">
          该订单存在支付明细，退款将按“原路退”自动分摊到各支付方式（含手续费分摊）。
        </div>
        <div class="label" style="margin-top:10px">退款原因</div>
        <input v-model="refundNote" class="input" placeholder="例如：顾客取消" />
        <div class="row" style="justify-content: flex-end; margin-top: 12px">
          <button class="btn primary" style="background:#ff4757" @click="refund">退款</button>
        </div>
      </template>
    </div>

    <div class="h2" style="margin-top: 14px">明细</div>
    <table class="tbl">
      <thead>
        <tr>
          <th>项目</th>
          <th>数量</th>
          <th>单价</th>
          <th>小计</th>
          <th>技师</th>
          <th v-if="order?.status === 'pending'">操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="it in items" :key="it.id">
          <td>{{ serviceMap[it.service_item_id]?.name || ('#' + it.service_item_id) }}</td>
          <td>{{ it.quantity }}</td>
          <td>¥{{ (it.unit_price_cents || 0) / 100 }}</td>
          <td>¥{{ (it.subtotal_cents || 0) / 100 }}</td>
          <td>{{ techMap[it.technician_id]?.name || ('#' + it.technician_id) }}</td>
          <td v-if="order?.status === 'pending'"><button class="btn" @click="openReprice(it)">改价</button></td>
        </tr>
      </tbody>
    </table>

    <div v-if="productItems.length" class="h2" style="margin-top: 14px">商品售卖</div>
    <table v-if="productItems.length" class="tbl">
      <thead>
        <tr>
          <th>商品</th>
          <th>数量</th>
          <th>单价</th>
          <th>小计</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="it in productItems" :key="it.id">
          <td>{{ invMap[it.inventory_item_id]?.name || ('#' + it.inventory_item_id) }}</td>
          <td>{{ it.quantity }}</td>
          <td>¥{{ (it.unit_price_cents || 0) / 100 }}</td>
          <td>¥{{ (it.subtotal_cents || 0) / 100 }}</td>
        </tr>
      </tbody>
    </table>

    <dialog ref="dlgReprice" class="dlg">
      <div class="dlgBox">
        <div class="dlgTitle">改价（订单挂单）</div>
        <div class="muted" style="margin-bottom: 10px">
          项目：{{ serviceMap[currentItem?.service_item_id]?.name || ('#' + currentItem?.service_item_id) }} ｜ 数量：{{ currentItem?.quantity }}
        </div>
        <div class="grid2">
          <div>
            <div class="label">新单价（元）</div>
            <input v-model="newPriceYuan" class="input" />
          </div>
          <div>
            <div class="label">改价原因 *</div>
            <input v-model="repriceReason" class="input" placeholder="例如：补差价/活动" />
          </div>
        </div>
        <div class="row" style="justify-content:flex-end; margin-top: 14px">
          <button class="btn" @click="dlgReprice.close()">取消</button>
          <button class="btn primary" @click="doReprice">保存</button>
        </div>
      </div>
    </dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../services/api'

const route = useRoute()
const id = computed(() => route.params.id)

const order = ref(null)
const items = ref([])
const payments = ref([])
const refunds = ref([])
const productItems = ref([])
const invMap = ref({})
const serviceMap = ref({})
const techMap = ref({})

const payMethod = ref('cash')
const opNote = ref('')
const paidAtText = ref('')
const refundMethod = ref('cash')
const refundNote = ref('')
const refundAtText = ref('')
const multiPayEnabled = ref(false)
const payRows = ref([{ method: 'cash', amountYuan: '0' }])

const dlgReprice = ref(null)
const currentItem = ref(null)
const newPriceYuan = ref('0')
const repriceReason = ref('')

const multiPaySumYuan = computed(() => {
  let sum = 0
  for (const r of payRows.value || []) sum += Math.max(0, Math.round(Number(r.amountYuan || 0) * 100))
  return (sum / 100).toFixed(2)
})

const hasBalancePayment = computed(() => {
  if (order.value?.payment_method === 'balance') return true
  return (payments.value || []).some((p) => p.method === 'balance')
})

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

function openReprice(it) {
  currentItem.value = it
  newPriceYuan.value = String((it.unit_price_cents || 0) / 100)
  repriceReason.value = ''
  dlgReprice.value?.showModal()
}

async function doReprice() {
  if (!currentItem.value) return
  if (!repriceReason.value.trim()) return window.alert('请填写改价原因')
  const cents = Math.max(0, Math.round(Number(newPriceYuan.value || 0) * 100))
  await api.put(`/orders/${id.value}/items/${currentItem.value.id}/reprice`, { unit_price_cents: cents, reason: repriceReason.value.trim() })
  dlgReprice.value?.close()
  await load()
}

async function load() {
  const [data, techs] = await Promise.all([api.get(`/orders/${id.value}`), api.get('/technicians')])
  order.value = data.order
  items.value = data.items || []
  productItems.value = data.product_items || []
  payments.value = data.payments || []
  refunds.value = data.refunds || []
  const sm = {}
  ;(data.service_items || []).forEach((s) => (sm[s.id] = s))
  serviceMap.value = sm

  const im = {}
  ;(data.inventory_items || []).forEach((x) => (im[x.id] = x))
  invMap.value = im

  const tm = {}
  ;(techs?.list || techs || []).forEach((t) => (tm[t.id] = t))
  techMap.value = tm
}

async function pay() {
  if (multiPayEnabled.value) {
    let sum = 0
    for (const r of payRows.value || []) sum += Math.max(0, Math.round(Number(r.amountYuan || 0) * 100))
    if (sum !== Number(order.value?.pay_cents || 0)) {
      window.alert('组合支付金额之和必须等于应收金额')
      return
    }
  }
  const payload = {
    payment_method: payMethod.value,
    payments: multiPayEnabled.value
      ? (payRows.value || [])
          .map((r) => ({ method: r.method, amount_cents: Math.max(0, Math.round(Number(r.amountYuan || 0) * 100)) }))
          .filter((x) => x.amount_cents > 0)
      : [],
    note: opNote.value,
    paid_at: paidAtText.value.trim(),
  }
  await api.post(`/orders/${id.value}/pay`, payload)
  await load()
}

async function cancel() {
  if (!window.confirm('确定取消该挂单？')) return
  await api.put(`/orders/${id.value}/cancel`, { note: opNote.value })
  await load()
}

async function refund() {
  if (!window.confirm('确定退款？该操作会尝试返还卡券/套餐次数/余额/积分/耗材。')) return
  await api.post(`/orders/${id.value}/refund`, {
    refund_method: refundMethod.value,
    note: refundNote.value,
    occurred_at: refundAtText.value.trim(),
  })
  await load()
}

onMounted(load)
</script>

<style scoped>
.p {
  padding: 16px;
}
.h {
  font-weight: 900;
  font-size: 18px;
}
.h2 {
  font-weight: 900;
}
.label {
  font-weight: 800;
  font-size: 13px;
  margin-bottom: 6px;
}
.row2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-top: 10px;
}
.meta {
  margin-top: 10px;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px 14px;
  color: rgba(31, 31, 46, 0.8);
}
.strong {
  font-weight: 900;
  color: var(--forest);
}
.inner {
  padding: 12px;
  margin-top: 12px;
  background: rgba(31, 31, 46, 0.02);
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
  margin-top: 10px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
}
@media (max-width: 980px) {
  .meta {
    grid-template-columns: 1fr;
  }
  .row2 {
    grid-template-columns: 1fr;
  }
}
</style>
