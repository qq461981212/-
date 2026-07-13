<template>
  <div class="cashier">
    <div class="left">
      <div class="card block">
        <div class="h">开单</div>
        <div class="row2">
          <div class="field">
            <div class="label">主技师 *</div>
            <select v-model.number="technicianId">
              <option :value="0">请选择</option>
              <option v-for="t in technicians" :key="t.id" :value="t.id">{{ t.name }}</option>
            </select>
          </div>
          <div class="field">
            <div class="label">客户类型</div>
            <select v-model="customerType" @change="onSwitchCustomer">
              <option value="member">会员</option>
              <option value="guest">散客</option>
            </select>
          </div>
        </div>
      </div>

      <div class="card block" v-if="customerType === 'member'">
        <div class="h">会员信息</div>
        <div class="row">
          <input v-model="memberKeyword" class="input" placeholder="输入手机号/姓名搜索" @keyup.enter="searchMembers" />
          <button class="btn" @click="searchMembers">搜索</button>
        </div>
        <div v-if="memberOptions.length" class="pickBox">
          <div v-for="m in memberOptions" :key="m.id" class="pickRow" @click="pickMember(m)">
            <div class="strong">{{ m.name || '-' }}</div>
            <div class="muted">{{ m.phone }} · #{{ m.id }}</div>
          </div>
        </div>
        <div v-if="member" class="metaLine">
          <div class="strong">{{ member.name || '-' }}（{{ member.phone }}）</div>
          <div class="muted">可用余额：¥{{ walletYuan }}</div>
        </div>
      </div>

      <div class="card block" v-else>
        <div class="h">散客信息</div>
        <div class="row2">
          <div class="field">
            <div class="label">手机号 *</div>
            <input v-model="guestPhone" class="input" placeholder="必填" />
          </div>
          <div class="field">
            <div class="label">姓名</div>
            <input v-model="guestName" class="input" placeholder="可不填" />
          </div>
        </div>
      </div>

      <div class="card block" v-if="customerType === 'member' && member">
        <div class="h">持卡信息</div>
        <div class="cards">
          <div v-for="p in packages" :key="p.id" class="pCard">
            <div class="pTitle">{{ packageName(p) }}</div>
            <div class="pMeta muted">到期：{{ (p.expires_at || '').slice(0, 10) || '不限' }}</div>
          </div>
          <div v-if="!packages.length" class="muted">暂无次卡/套餐</div>
        </div>
      </div>

      <div class="card block" v-if="customerType === 'member' && member">
        <div class="h">积分抵现</div>
        <div class="muted">可用积分：{{ points }}</div>
        <div class="row2" style="margin-top: 10px">
          <div class="field">
            <div class="label">使用积分</div>
            <input v-model="pointsToUseText" class="input" placeholder="例如 100" />
          </div>
          <div class="field">
            <div class="label">预计抵扣</div>
            <div class="strong">-¥{{ (pointsDiscountEst / 100).toFixed(2) }}</div>
          </div>
        </div>
        <div class="muted" style="margin-top: 8px">说明：抵扣规则以“系统规则配置”为准（多少积分抵1元、单笔上限）。</div>
      </div>

      <div class="card block">
        <div class="h">选择项目</div>
        <div class="items">
          <label v-for="s in serviceItems" :key="s.id" class="it">
            <input type="checkbox" :value="s.id" v-model="selectedServiceIds" />
            <span class="nm">{{ s.name }}</span>
            <span class="muted">¥{{ unitPrice(s) / 100 }}</span>
          </label>
        </div>
      </div>

      <div class="card block">
        <div class="row" style="justify-content: space-between; align-items:center">
          <div class="h">商品售卖（可选）</div>
          <button class="btn" @click="productRows.push({ inventory_item_id: 0, qtyText: '1' })">+ 添加商品</button>
        </div>
        <div v-if="!productRows.length" class="muted" style="margin-top: 8px">不售卖商品可忽略</div>
        <div v-else class="tableWrap" style="margin-top: 10px">
          <table class="tbl">
            <thead>
              <tr>
                <th>商品</th>
                <th>数量</th>
                <th>单价</th>
                <th>小计</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(r, idx) in productRows" :key="idx">
                <td>
                  <select v-model.number="r.inventory_item_id">
                    <option :value="0">请选择</option>
                    <option v-for="p in productOptions" :key="p.id" :value="p.id">{{ p.name }}</option>
                  </select>
                </td>
                <td><input v-model="r.qtyText" class="input" style="width: 90px" placeholder="1" /></td>
                <td>¥{{ (productOptions.find((x) => x.id === r.inventory_item_id)?.sale_price_cents || 0) / 100 }}</td>
                <td>
                  ¥{{
                    (((productOptions.find((x) => x.id === r.inventory_item_id)?.sale_price_cents || 0) *
                      (parseInt(r.qtyText || '0', 10) || 0)) /
                      100
                    ).toFixed(2)
                  }}
                </td>
                <td><button class="btn" @click="productRows.splice(idx, 1)">删除</button></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <div class="right">
      <div class="card panel">
        <div class="h">收银</div>

        <div class="field">
          <div class="label">手工优惠（元）</div>
          <input v-model="discountYuan" class="input" placeholder="例如 10" />
        </div>

        <div class="field">
          <div class="label">支付方式</div>
          <div class="row" style="justify-content: space-between">
            <select v-model="paymentMethod" :disabled="multiPayEnabled">
              <option value="cash">现金</option>
              <option value="wechat">微信</option>
              <option value="alipay">支付宝</option>
              <option value="bank">银行卡</option>
              <option value="other">其他</option>
              <option v-if="customerType === 'member'" value="balance">余额(储值)</option>
            </select>
            <label class="muted" style="display:flex; gap:8px; align-items:center">
              <input type="checkbox" v-model="multiPayEnabled" />
              组合支付
            </label>
          </div>
        </div>

        <div v-if="multiPayEnabled" class="card inner">
          <div class="row" style="justify-content: space-between">
            <div class="strong">支付明细</div>
            <div class="muted">合计需等于应收</div>
          </div>
          <div class="tableWrap" style="margin-top:10px">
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
                      <option v-if="customerType === 'member'" value="balance">余额(储值)</option>
                    </select>
                  </td>
                  <td><input v-model="p.amountYuan" class="input" placeholder="例如 50" /></td>
                  <td><button class="btn" @click="payRows.splice(idx, 1)">删除</button></td>
                </tr>
              </tbody>
            </table>
          </div>
          <div class="row" style="margin-top:10px; justify-content: space-between">
            <button class="btn" @click="payRows.push({ method: 'cash', amountYuan: '0' })">+ 添加</button>
            <div class="strong">
              合计：¥{{ (multiPaySumCents / 100).toFixed(2) }}
              <span v-if="multiPaySumCents !== payCentsEst" style="color:#ff4757">（需等于应收）</span>
            </div>
          </div>
          <div v-if="balancePayCentsEst > 0 && customerType === 'member'" class="muted" style="margin-top: 8px">
            余额支付：将扣减 ¥{{ (balancePayCentsEst / 100).toFixed(2) }}，可用 ¥{{ walletYuan }}
            <span v-if="walletInsufficient" style="color: #ff4757; font-weight: 900">（余额不足）</span>
          </div>
        </div>

        <div v-if="customerType === 'member' && member" class="card inner">
          <div class="row" style="justify-content: space-between">
            <div class="strong">卡券/套餐抵扣</div>
            <div class="muted">每单最多各1个</div>
          </div>
          <div class="row2" style="margin-top: 10px">
            <div class="field">
              <div class="label">卡券</div>
              <select v-model.number="couponId">
                <option :value="0">不使用</option>
                <option v-for="c in coupons" :key="c.id" :value="c.id">#{{ c.id }} {{ couponName(c) }}</option>
              </select>
            </div>
            <div class="field">
              <div class="label">次卡/套餐</div>
              <select v-model.number="memberPackageId">
                <option :value="0">不使用</option>
                <option v-for="p in packages" :key="p.id" :value="p.id">#{{ p.id }} {{ packageName(p) }}</option>
              </select>
            </div>
          </div>
          <div class="field" style="margin-top: 10px">
            <div class="label">消耗次数</div>
            <input v-model="consumeTimesText" class="input" placeholder="1" />
          </div>
        </div>

        <div class="field">
          <div class="label">备注</div>
          <textarea v-model="note" placeholder="可不填" />
        </div>

        <div class="card inner">
          <div class="row" style="justify-content: space-between">
            <div class="strong">补单</div>
            <label class="muted" style="display: flex; gap: 8px; align-items: center">
              <input type="checkbox" v-model="supplementMode" />
              开启
            </label>
          </div>
          <div class="muted" style="margin-top: 6px">开启后将使用你填写的 paid_at 作为订单收款时间（RFC3339）</div>
          <div class="field" style="margin-top: 10px">
            <div class="label">paid_at（RFC3339）</div>
            <input v-model="paidAtText" class="input" placeholder="例如 2026-04-20T10:00:00+08:00" :disabled="!supplementMode" />
          </div>
        </div>

        <div class="sum">
          <div class="row" style="justify-content: space-between">
            <div class="muted">总价</div>
            <div>¥{{ (totalCents / 100).toFixed(2) }}</div>
          </div>
          <div class="row" style="justify-content: space-between">
            <div class="muted">手工优惠</div>
            <div>-¥{{ (discountCents / 100).toFixed(2) }}</div>
          </div>
          <div class="row" style="justify-content: space-between">
            <div class="strong">应收</div>
            <div class="strong" style="color: var(--forest)">¥{{ (payCentsEst / 100).toFixed(2) }}</div>
          </div>
          <div v-if="!multiPayEnabled && paymentMethod === 'balance' && customerType === 'member'" class="muted" style="margin-top: 8px">
            余额支付：可用 ¥{{ walletYuan }}
            <span v-if="walletInsufficient" style="color: #ff4757; font-weight: 900">（余额不足）</span>
          </div>
        </div>

        <div class="row" style="margin-top: 12px; justify-content: flex-end">
          <button class="btn" @click="submit(true)">挂单</button>
          <button class="btn primary" @click="submit(false)">收款</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../../services/api'

const router = useRouter()

const technicians = ref([])
const serviceItems = ref([])
const productOptions = ref([])

const technicianId = ref(0)
const customerType = ref('member')

const memberKeyword = ref('')
const memberOptions = ref([])
const member = ref(null)
const guestPhone = ref('')
const guestName = ref('')

const selectedServiceIds = ref([])
const productRows = ref([]) // { inventory_item_id, qtyText }

const discountYuan = ref('0')
const paymentMethod = ref('cash')
const note = ref('')
const supplementMode = ref(false)
const paidAtText = ref('')

const multiPayEnabled = ref(false)
const payRows = ref([{ method: 'cash', amountYuan: '0' }])

const wallet = ref({ balance_cents: 0, gift_cents: 0 })
const points = ref(0)
const rules = ref({ points_redeem_enabled: false, points_per_yuan: 100, points_max_percent: 30 })

// 资产
const coupons = ref([])
const couponTemplates = ref({})
const couponId = ref(0)
const packages = ref([])
const packageProducts = ref({})
const memberPackageId = ref(0)
const consumeTimesText = ref('1')

// 积分抵现
const pointsToUseText = ref('')

const totalCents = computed(() => {
  let sum = 0
  for (const sid of selectedServiceIds.value) {
    const s = serviceItems.value.find((x) => x.id === sid)
    if (!s) continue
    sum += unitPrice(s)
  }
  for (const r of productRows.value || []) {
    const id = Number(r.inventory_item_id || 0)
    const qty = Math.max(0, parseInt(r.qtyText || '0', 10) || 0)
    if (!id || qty <= 0) continue
    const it = productOptions.value.find((x) => x.id === id)
    if (!it) continue
    sum += Number(it.sale_price_cents || 0) * qty
  }
  return sum
})
const discountCents = computed(() => Math.max(0, Math.round(Number(discountYuan.value || 0) * 100)))
const pointsToUse = computed(() => Math.max(0, parseInt(pointsToUseText.value || '0', 10) || 0))
const pointsDiscountEst = computed(() => {
  if (customerType.value !== 'member' || !member.value) return 0
  if (!rules.value.points_redeem_enabled) return 0
  const perYuan = Number(rules.value.points_per_yuan || 100)
  if (!perYuan || perYuan <= 0) return 0
  const raw = Math.floor(pointsToUse.value / perYuan) * 100
  const base = Math.max(0, totalCents.value - discountCents.value)
  const maxPercent = Math.min(100, Math.max(0, Number(rules.value.points_max_percent || 0)))
  const maxDiscount = Math.floor((base * maxPercent) / 100)
  return Math.min(raw, maxDiscount, base)
})
const payCentsEst = computed(() => Math.max(0, totalCents.value - discountCents.value - pointsDiscountEst.value))

const multiPaySumCents = computed(() => {
  let sum = 0
  for (const r of payRows.value || []) {
    sum += Math.max(0, Math.round(Number(r.amountYuan || 0) * 100))
  }
  return sum
})

const balancePayCentsEst = computed(() => {
  if (!multiPayEnabled.value) {
    return paymentMethod.value === 'balance' ? payCentsEst.value : 0
  }
  let sum = 0
  for (const r of payRows.value || []) {
    if (r.method === 'balance') sum += Math.max(0, Math.round(Number(r.amountYuan || 0) * 100))
  }
  return sum
})

const walletCents = computed(() => Number(wallet.value.balance_cents || 0) + Number(wallet.value.gift_cents || 0))
const walletYuan = computed(() => (walletCents.value / 100).toFixed(2))
const walletInsufficient = computed(() => balancePayCentsEst.value > 0 && walletCents.value < balancePayCentsEst.value)

function unitPrice(s) {
  if (customerType.value === 'member' && Number(s.member_price_cents || 0) > 0) return Number(s.member_price_cents || 0)
  return Number(s.price_cents || 0)
}

function onSwitchCustomer() {
  member.value = null
  memberOptions.value = []
  coupons.value = []
  packages.value = []
  couponId.value = 0
  memberPackageId.value = 0
  multiPayEnabled.value = false
  payRows.value = [{ method: 'cash', amountYuan: '0' }]
  if (customerType.value !== 'member' && paymentMethod.value === 'balance') paymentMethod.value = 'cash'
}

async function loadBase() {
  const [techs, items, inv] = await Promise.all([api.get('/technicians'), api.get('/services/items'), api.get('/inventory/items', { params: { type: 'product' } })])
  technicians.value = techs.list || techs || []
  serviceItems.value = (items.list || items || []).filter((x) => x.is_active)
  productOptions.value = (inv || []).filter((x) => x.is_active)
}

async function searchMembers() {
  const data = await api.get('/members', { params: { keyword: memberKeyword.value } })
  memberOptions.value = data.list || []
}

async function pickMember(m) {
  member.value = m
  memberOptions.value = []
  const [w, p, c, pk, r] = await Promise.all([
    api.get(`/members/${m.id}/wallet`),
    api.get(`/members/${m.id}/points`),
    api.get(`/members/${m.id}/coupons`),
    api.get(`/members/${m.id}/packages`),
    api.get('/settings/rules'),
  ])
  wallet.value = w || { balance_cents: 0, gift_cents: 0 }
  points.value = p?.points || 0
  coupons.value = (c.list || []).filter((x) => x.status === 'unused')
  couponTemplates.value = c.templates || {}
  packages.value = (pk.list || []).filter((x) => x.status === 'active' && (x.remaining_times || 0) > 0)
  packageProducts.value = pk.products || {}
  rules.value = r || rules.value
}

function couponName(c) {
  const tpl = couponTemplates.value[c.template_id]
  return tpl?.name || `模板#${c.template_id}`
}

function packageName(p) {
  const prod = packageProducts.value[p.product_id]
  const nm = prod?.name || `商品#${p.product_id}`
  return `${nm}（剩余${p.remaining_times}次）`
}

const consumeTimes = computed(() => {
  const n = parseInt(consumeTimesText.value || '1', 10)
  return !n || n <= 0 ? 1 : n
})

async function submit(hold) {
  if (!technicianId.value) {
    window.alert('请选择主技师')
    return
  }
  if (!selectedServiceIds.value.length) {
    window.alert('请选择项目')
    return
  }
  let memberId = null
  let guest_phone = ''
  let guest_name = ''
  if (customerType.value === 'member') {
    if (!member.value) {
      window.alert('请选择会员')
      return
    }
    memberId = member.value.id
    if (walletInsufficient.value) {
      window.alert('余额不足')
      return
    }
  } else {
    if (!guestPhone.value.trim()) {
      window.alert('散客手机号不能为空')
      return
    }
    guest_phone = guestPhone.value.trim()
    guest_name = guestName.value.trim()
  }

  const items = selectedServiceIds.value.map((sid) => ({
    service_item_id: sid,
    technician_id: technicianId.value,
    quantity: 1,
  }))

  const products = (productRows.value || [])
    .map((r) => ({
      inventory_item_id: Number(r.inventory_item_id || 0),
      quantity: Math.max(0, parseInt(r.qtyText || '0', 10) || 0),
    }))
    .filter((x) => x.inventory_item_id > 0 && x.quantity > 0)

  const payload = {
    technician_id: technicianId.value,
    member_id: memberId,
    guest_phone,
    guest_name,
    payment_method: paymentMethod.value,
    payments: multiPayEnabled.value
      ? (payRows.value || [])
          .map((r) => ({ method: r.method, amount_cents: Math.max(0, Math.round(Number(r.amountYuan || 0) * 100)) }))
          .filter((x) => x.amount_cents > 0)
      : [],
    discount_cents: discountCents.value,
    coupon_id: couponId.value ? couponId.value : null,
    member_package_id: memberPackageId.value ? memberPackageId.value : null,
    package_consume_times: memberPackageId.value ? consumeTimes.value : 0,
    note: note.value,
    items,
    products,
    hold: !!hold,
    paid_at: supplementMode.value ? paidAtText.value.trim() : '',
    points_to_use: customerType.value === 'member' && member.value ? pointsToUse.value : 0,
  }

  if (!hold && multiPayEnabled.value && multiPaySumCents.value !== payCentsEst.value) {
    window.alert('组合支付金额之和必须等于应收金额')
    return
  }

  const created = await api.post('/orders', payload)
  router.push(`/orders/${created.id}`)
}

watch(
  () => customerType.value,
  () => onSwitchCustomer(),
)

onMounted(loadBase)
</script>

<style scoped>
.cashier {
  display: grid;
  grid-template-columns: 1fr 420px;
  gap: 14px;
  align-items: start;
}
.left,
.right {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.block {
  padding: 14px;
}
.panel {
  padding: 14px;
}
.h {
  font-weight: 900;
  font-size: 16px;
  margin-bottom: 10px;
}
.h2 {
  font-weight: 900;
  font-size: 14px;
}
.strong {
  font-weight: 900;
}
.label {
  font-weight: 800;
  font-size: 13px;
  margin-bottom: 6px;
}
.field {
  margin-top: 10px;
}
.row2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.items {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px 12px;
  padding: 10px;
  border: 1px dashed var(--line-strong);
  border-radius: 8px;
  background: rgba(255, 255, 252, 0.7);
}
.it {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
}
.nm {
  font-weight: 800;
}
.pickBox {
  margin-top: 8px;
  border: 1px solid var(--line);
  border-radius: 8px;
  overflow: hidden;
}
.pickRow {
  padding: 10px 12px;
  border-bottom: 1px solid rgba(31, 31, 46, 0.06);
  cursor: pointer;
}
.pickRow:hover {
  background: rgba(22, 116, 103, 0.06);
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
.metaLine {
  margin-top: 10px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.cards {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
}
.pCard {
  border-radius: 8px;
  padding: 10px;
  background: linear-gradient(135deg, #0c473d, #167467);
  color: #fff;
  min-height: 72px;
}
.pTitle {
  font-weight: 900;
  font-size: 14px;
}
.pMeta {
  margin-top: 6px;
  color: rgba(255, 255, 255, 0.85);
  font-weight: 800;
  font-size: 12px;
}
.inner {
  padding: 12px;
  margin-top: 12px;
  background: rgba(31, 31, 46, 0.02);
}
.sum {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px dashed rgba(31, 31, 46, 0.16);
}
@media (max-width: 1100px) {
  .cashier {
    grid-template-columns: 1fr;
  }
  .cards {
    grid-template-columns: 1fr;
  }
  .items {
    grid-template-columns: 1fr;
  }
  .row2 {
    grid-template-columns: 1fr;
  }
}
</style>
