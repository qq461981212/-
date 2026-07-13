<template>
  <div class="wrap">
    <div class="actions noprint">
      <button class="btn" @click="print">打印</button>
      <RouterLink class="btn" :to="`/orders/${id}`">返回订单</RouterLink>
    </div>

    <div class="ticket">
      <div class="title">{{ store.name || '门店' }}</div>
      <div class="muted">{{ store.address || '' }}</div>
      <div class="muted" v-if="store.phone">电话：{{ store.phone }}</div>
      <div class="muted" v-if="store.business_hours">营业时间：{{ store.business_hours }}</div>
      <div class="line"></div>

      <div class="row"><span>小票号</span><span>{{ order.receipt_no || ('#' + id) }}</span></div>
      <div class="row"><span>订单号</span><span>#{{ id }}</span></div>
      <div class="row"><span>时间</span><span>{{ fmt(order.paid_at || order.created_at) }}</span></div>
      <div class="row"><span>客户</span><span>{{ order.member_id ? ('会员#' + order.member_id) : (order.guest_phone || '-') }}</span></div>
      <div class="row"><span>状态</span><span>{{ order.status }}</span></div>
      <div class="line"></div>

      <div class="sec">项目明细</div>
      <div class="items">
        <div class="it" v-for="it in items" :key="it.id">
          <div class="row">
            <span class="nm">{{ svcMap[it.service_item_id]?.name || ('#' + it.service_item_id) }}</span>
            <span>¥{{ ((it.subtotal_cents || 0) / 100).toFixed(2) }}</span>
          </div>
          <div class="muted">x{{ it.quantity }}  单价¥{{ ((it.unit_price_cents || 0) / 100).toFixed(2) }}</div>
        </div>
      </div>

      <div v-if="productItems.length" class="line"></div>
      <div v-if="productItems.length" class="sec">商品售卖</div>
      <div v-if="productItems.length" class="items">
        <div class="it" v-for="it in productItems" :key="it.id">
          <div class="row">
            <span class="nm">{{ invMap[it.inventory_item_id]?.name || ('#' + it.inventory_item_id) }}</span>
            <span>¥{{ ((it.subtotal_cents || 0) / 100).toFixed(2) }}</span>
          </div>
          <div class="muted">x{{ it.quantity }}  单价¥{{ ((it.unit_price_cents || 0) / 100).toFixed(2) }}</div>
        </div>
      </div>

      <div class="line"></div>
      <div class="sec">支付明细</div>
      <div v-if="payments.length" class="items">
        <div class="row" v-for="p in payments" :key="p.id">
          <span>{{ p.method }}</span>
          <span>¥{{ ((p.amount_cents || 0) / 100).toFixed(2) }}</span>
        </div>
      </div>
      <div v-else class="muted">（无支付明细）</div>

      <div class="line"></div>
      <div class="row"><span>总价</span><span>¥{{ ((order.total_cents || 0) / 100).toFixed(2) }}</span></div>
      <div class="row"><span>手工优惠</span><span>-¥{{ ((order.discount_cents || 0) / 100).toFixed(2) }}</span></div>
      <div class="row"><span>卡券优惠</span><span>-¥{{ ((order.coupon_discount_cents || 0) / 100).toFixed(2) }}</span></div>
      <div class="row"><span>套餐抵扣</span><span>-¥{{ ((order.package_discount_cents || 0) / 100).toFixed(2) }}</span></div>
      <div class="row" v-if="(order.points_discount_cents || 0) > 0"><span>积分抵现</span><span>-¥{{ ((order.points_discount_cents || 0) / 100).toFixed(2) }}</span></div>
      <div class="row"><span>抹零</span><span>-¥{{ ((order.rounding_cents || 0) / 100).toFixed(2) }}</span></div>
      <div class="row total"><span>实收</span><span>¥{{ ((order.pay_cents || 0) / 100).toFixed(2) }}</span></div>

      <div class="line"></div>
      <div class="muted center">谢谢惠顾，欢迎下次光临</div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../services/api'

const route = useRoute()
const id = computed(() => route.params.id)

const store = ref({})
const order = ref({})
const items = ref([])
const productItems = ref([])
const payments = ref([])
const svcMap = ref({})
const invMap = ref({})

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

function print() {
  window.print()
}

async function load() {
  const [st, data] = await Promise.all([api.get('/store'), api.get(`/orders/${id.value}`)])
  store.value = st.store || st || {}
  order.value = data.order || {}
  items.value = data.items || []
  productItems.value = data.product_items || []
  payments.value = data.payments || []
  const m = {}
  ;(data.service_items || []).forEach((s) => (m[s.id] = s))
  svcMap.value = m

  const im = {}
  ;(data.inventory_items || []).forEach((x) => (im[x.id] = x))
  invMap.value = im
}

onMounted(load)
</script>

<style scoped>
.wrap { padding: 14px; }
.actions { display:flex; gap:10px; margin-bottom: 12px; }
.ticket {
  width: 320px;
  max-width: 100%;
  background: #fff;
  border: 1px solid rgba(31,31,46,.12);
  border-radius: 8px;
  padding: 12px;
  font-size: 13px;
  line-height: 1.25;
}
.title { font-weight: 900; font-size: 18px; text-align: center; margin-bottom: 4px; }
.center { text-align:center; }
.line { border-top: 1px dashed rgba(31,31,46,.25); margin: 10px 0; }
.row { display:flex; justify-content: space-between; gap: 10px; }
.sec { font-weight: 900; margin-bottom: 6px; }
.items { display:flex; flex-direction: column; gap: 8px; }
.nm { font-weight: 800; }
.total { font-weight: 900; font-size: 15px; }
.muted { color: rgba(31,31,46,.6); }
.noprint {}
@media print {
  .noprint { display:none !important; }
  .wrap { padding: 0; }
  .ticket { border: none; border-radius: 0; width: 58mm; }
}
</style>
