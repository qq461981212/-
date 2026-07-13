<template>
  <main class="memberCenter">
    <section class="queryPanel">
      <div>
        <div class="eyebrow">MEMBER WALLET</div>
        <h2>会员中心</h2>
      </div>
      <div class="queryRow">
        <input v-model="phone" class="input" placeholder="输入手机号" inputmode="tel" @keyup.enter="load" />
        <button class="btn primary" :disabled="loading" @click="load">
          <RefreshCw :size="16" />
          <span>{{ loading ? '查询中' : '查询' }}</span>
        </button>
      </div>
    </section>

    <section v-if="member" class="memberHero">
      <div>
        <span>欢迎回来</span>
        <strong>{{ member.name || member.phone }}</strong>
        <em>{{ member.phone }}</em>
      </div>
      <Gem :size="34" />
    </section>

    <section v-if="member" class="assetGrid">
      <div class="assetMetric">
        <Wallet :size="18" />
        <span>余额</span>
        <strong>¥{{ cents(wallet.balance_cents) }}</strong>
      </div>
      <div class="assetMetric">
        <Gift :size="18" />
        <span>赠送金</span>
        <strong>¥{{ cents(wallet.gift_cents) }}</strong>
      </div>
      <div class="assetMetric">
        <Sparkles :size="18" />
        <span>积分</span>
        <strong>{{ points }}</strong>
      </div>
    </section>

    <section v-if="member && alarms.length" class="alertPanel">
      <div class="sectionHead">
        <div>
          <div class="h2">储值预警</div>
          <div class="muted">{{ alarms.length }} 条提醒</div>
        </div>
        <BellRing :size="20" />
      </div>
      <div class="alertList">
        <article v-for="a in alarms" :key="a.id" class="alertItem">
          <strong>{{ a.title }}</strong>
          <span>{{ a.message }}</span>
          <em>余额 ¥{{ cents(a.balance_cents) }} · 阈值 ¥{{ cents(a.threshold_cents) }}</em>
        </article>
      </div>
    </section>

    <section v-if="member" class="assetSection">
      <div class="sectionHead">
        <div>
          <div class="h2">最近服务</div>
          <div class="muted">{{ serviceRecords.length }} 条记录</div>
        </div>
        <Scissors :size="20" />
      </div>
      <div class="assetList">
        <article v-for="r in serviceRecords" :key="r.id" class="assetCard serviceCard">
          <div class="assetTop">
            <strong>{{ serviceItemSummary(r) }}</strong>
            <span class="statusPill ok">{{ fmtDateTime(recordTime(r)) }}</span>
          </div>
          <div class="serviceMeta">
            <span>{{ r.technician_name || `员工 #${r.technician_id || '-'}` }}</span>
            <span v-if="r.duration_minutes">{{ r.duration_minutes }} 分钟</span>
            <span>实收 ¥{{ cents(r.actual_pay_cents) }}</span>
          </div>
          <div v-if="r.preference_note || r.contraindication_note || r.next_suggestion" class="serviceNotes">
            <div v-if="r.preference_note"><span>偏好</span><strong>{{ r.preference_note }}</strong></div>
            <div v-if="r.contraindication_note" class="warn"><span>注意</span><strong>{{ r.contraindication_note }}</strong></div>
            <div v-if="r.next_suggestion"><span>下次</span><strong>{{ r.next_suggestion }}</strong></div>
          </div>
          <div v-if="recordImages(r).length" class="serviceImages">
            <img v-for="img in recordImages(r)" :key="img.id || img.url" :src="img.url" alt="" />
          </div>
        </article>
        <div v-if="!serviceRecords.length" class="emptyState">暂无服务记录</div>
      </div>
    </section>

    <section v-if="member" class="assetSection">
      <div class="sectionHead">
        <div>
          <div class="h2">我的套餐</div>
          <div class="muted">{{ packages.length }} 份资产</div>
        </div>
        <PackageCheck :size="20" />
      </div>
      <div class="assetList">
        <article v-for="p in packages" :key="p.id" class="assetCard">
          <div class="assetTop">
            <strong>{{ productName(p.product_id) }}</strong>
            <span class="statusPill" :class="packageStatusTone(p)">{{ packageStatusText(p) }}</span>
          </div>
          <div class="assetMain">
            <div>
              <span>剩余次数</span>
              <strong>{{ p.remaining_times || 0 }}/{{ p.total_times || 0 }}</strong>
            </div>
            <div>
              <span>到期</span>
              <strong>{{ fmtDate(p.expires_at) }}</strong>
            </div>
          </div>
          <div class="progressTrack">
            <div :style="{ width: packageProgress(p) }"></div>
          </div>
        </article>
        <div v-if="!packages.length" class="emptyState">暂无套餐</div>
      </div>
    </section>

    <section v-if="member" class="assetSection">
      <div class="sectionHead">
        <div>
          <div class="h2">我的卡券</div>
          <div class="muted">{{ coupons.length }} 张卡券</div>
        </div>
        <TicketPercent :size="20" />
      </div>
      <div class="assetList">
        <article v-for="c in coupons" :key="c.id" class="assetCard couponCard">
          <div class="assetTop">
            <strong>{{ templateName(c.template_id) }}</strong>
            <span class="statusPill" :class="couponStatusTone(c)">{{ couponStatusText(c) }}</span>
          </div>
          <div class="couponValue">{{ couponValue(c.template_id) }}</div>
          <div class="assetMain">
            <div>
              <span>券码</span>
              <strong>{{ c.code || '-' }}</strong>
            </div>
            <div>
              <span>到期</span>
              <strong>{{ fmtDate(c.expires_at) }}</strong>
            </div>
          </div>
        </article>
        <div v-if="!coupons.length" class="emptyState">暂无卡券</div>
      </div>
    </section>

    <section v-if="loaded && !member" class="emptyPanel">
      <UserRound :size="24" />
      <strong>未找到会员</strong>
      <span>请确认手机号是否与门店登记一致</span>
    </section>
  </main>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { BellRing, Gem, Gift, PackageCheck, RefreshCw, Scissors, Sparkles, TicketPercent, UserRound, Wallet } from '@lucide/vue'
import { publicApi } from '../../services/publicApi'
import { customerAuthHeaders, ensureCustomerToken, getSavedCustomerPhone, setSavedCustomerPhone } from '../../services/customerAuth'

const route = useRoute()
const phone = ref('')
const loaded = ref(false)
const loading = ref(false)
const member = ref(null)
const wallet = ref({ balance_cents: 0, gift_cents: 0 })
const points = ref(0)
const packages = ref([])
const packageProducts = ref({})
const coupons = ref([])
const couponTemplates = ref({})
const alarms = ref([])
const serviceRecords = ref([])

function cents(value) {
  return ((Number(value || 0)) / 100).toFixed(2)
}

function fmtDate(value) {
  if (!value) return '长期'
  return String(value).replace('T', ' ').slice(0, 10)
}

function fmtDateTime(value) {
  if (!value) return '-'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return String(value).replace('T', ' ').slice(0, 16)
  return d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false })
}

function productName(id) {
  const product = packageProducts.value?.[id]
  return product?.name || `套餐 #${id}`
}

function templateName(id) {
  const template = couponTemplates.value?.[id]
  return template?.name || `卡券 #${id}`
}

function isExpired(value) {
  if (!value) return false
  const d = new Date(value)
  return !Number.isNaN(d.getTime()) && d.getTime() < Date.now()
}

function packageStatusText(row) {
  if (row?.status === 'active' && isExpired(row.expires_at)) return '已过期'
  if (row?.status === 'active' && Number(row.remaining_times || 0) <= 0) return '已用完'
  return ({ active: '可使用', expired: '已过期', depleted: '已用完', voided: '已作废' })[row?.status] || row?.status || '-'
}

function packageStatusTone(row) {
  const text = packageStatusText(row)
  if (text === '可使用') return 'ok'
  if (text === '已过期') return 'warn'
  return 'neutral'
}

function couponStatusText(row) {
  if (row?.status === 'unused' && isExpired(row.expires_at)) return '已过期'
  return ({ unused: '可使用', used: '已使用', expired: '已过期', voided: '已作废' })[row?.status] || row?.status || '-'
}

function couponStatusTone(row) {
  const text = couponStatusText(row)
  if (text === '可使用') return 'ok'
  if (text === '已过期') return 'warn'
  return 'neutral'
}

function packageProgress(row) {
  const total = Number(row.total_times || 0)
  if (!total) return '0%'
  return `${Math.max(0, Math.min(100, (Number(row.remaining_times || 0) / total) * 100))}%`
}

function couponValue(templateID) {
  const template = couponTemplates.value?.[templateID]
  if (!template) return '到店出示使用'
  if (template.type === 'amount') return `立减 ¥${cents(template.amount_cents)}`
  if (template.type === 'discount' && template.discount_rate) return `${(Number(template.discount_rate) * 10).toFixed(1)} 折优惠`
  return '到店出示使用'
}

function recordTime(row) {
  return row?.finished_at || row?.started_at || row?.created_at
}

function serviceItemSummary(row) {
  const items = Array.isArray(row?.items) ? row.items : []
  if (!items.length) return '服务记录'
  return items
    .map((item) => {
      const name = item.service_name || `项目 #${item.service_item_id}`
      return Number(item.quantity || 1) > 1 ? `${name} x${item.quantity}` : name
    })
    .join('、')
}

function recordImages(row) {
  return Array.isArray(row?.images) ? row.images.filter((x) => x?.url).slice(0, 4) : []
}

async function load() {
  if (!phone.value.trim()) return window.alert('请输入手机号')
  loading.value = true
  try {
    phone.value = setSavedCustomerPhone(phone.value)
    const token = await ensureCustomerToken(phone.value)
    loaded.value = true
    const data = await publicApi.get('/member_center', {
      params: { phone: phone.value },
      headers: customerAuthHeaders(token),
    })
    member.value = data.member || null
    wallet.value = data.wallet || { balance_cents: 0, gift_cents: 0 }
    points.value = data.points || 0
    packages.value = data.packages || []
    packageProducts.value = data.package_products || {}
    coupons.value = data.coupons || []
    couponTemplates.value = data.coupon_templates || {}
    serviceRecords.value = data.service_records || []
    if (member.value) {
      const alarmData = await publicApi.get('/alarms', {
        params: { phone: phone.value.trim() },
        headers: customerAuthHeaders(token),
      })
      alarms.value = alarmData.list || []
    } else {
      alarms.value = []
      serviceRecords.value = []
    }
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  phone.value = String(route.query.phone || getSavedCustomerPhone() || '').trim()
  if (phone.value && String(route.query.autoload || '') === '1') {
    load()
  }
})
</script>

<style scoped>
.memberCenter {
  display: grid;
  gap: 12px;
}

.queryPanel,
.memberHero,
.assetSection,
.alertPanel,
.emptyPanel {
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 251, 252, 0.92);
  box-shadow: var(--shadow-card);
}

.queryPanel {
  display: grid;
  gap: 12px;
  padding: 16px;
}

.eyebrow {
  color: var(--rose-deep);
  font-size: 12px;
  font-weight: 900;
}

h2 {
  margin: 4px 0 0;
  color: var(--ink);
  font-family: var(--font-display);
  font-size: 28px;
  line-height: 1.1;
}

.queryRow {
  display: flex;
  gap: 10px;
  align-items: center;
}

.queryRow .input {
  min-width: 0;
  flex: 1 1 auto;
}

.memberHero {
  min-height: 132px;
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  gap: 16px;
  padding: 20px;
  color: #fff;
  background:
    linear-gradient(45deg, transparent 0 64%, rgba(255, 255, 255, 0.16) 64% 65%, transparent 65%),
    linear-gradient(145deg, #2f2028 0%, #7c3045 58%, #bf526d 128%);
}

.memberHero span,
.memberHero em {
  display: block;
  color: rgba(255, 255, 255, 0.74);
  font-style: normal;
  font-weight: 760;
}

.memberHero strong {
  display: block;
  margin: 4px 0;
  font-family: var(--font-display);
  font-size: 32px;
  line-height: 1.1;
}

.assetGrid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.assetMetric {
  min-height: 94px;
  display: grid;
  align-content: center;
  gap: 4px;
  padding: 13px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.84);
  box-shadow: 0 10px 24px rgba(78, 39, 51, 0.07);
}

.assetMetric svg,
.sectionHead svg {
  color: var(--rose-deep);
}

.assetMetric span,
.muted {
  color: var(--ink-soft);
  font-weight: 780;
}

.assetMetric strong {
  color: var(--ink);
  font-size: 20px;
}

.sectionHead {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
  padding: 14px;
  border-bottom: 1px solid var(--line);
}

.h2 {
  color: var(--ink);
  font-weight: 900;
}

.assetList,
.alertList {
  display: grid;
  gap: 10px;
  padding: 12px;
}

.assetCard,
.alertItem {
  padding: 13px;
  border: 1px solid rgba(91, 37, 53, 0.1);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.76);
}

.assetTop {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  align-items: center;
}

.assetTop strong {
  min-width: 0;
  color: var(--ink);
  font-size: 16px;
  overflow-wrap: anywhere;
}

.statusPill {
  flex: 0 0 auto;
  min-height: 26px;
  display: inline-flex;
  align-items: center;
  padding: 0 9px;
  border-radius: 999px;
  background: rgba(42, 32, 36, 0.08);
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 900;
}

.statusPill.ok {
  color: #315d51;
  background: rgba(107, 143, 130, 0.17);
}

.statusPill.warn {
  color: #806428;
  background: rgba(195, 161, 91, 0.2);
}

.statusPill.neutral {
  color: rgba(42, 32, 36, 0.58);
  background: rgba(42, 32, 36, 0.08);
}

.assetMain {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
  margin-top: 12px;
}

.assetMain span {
  display: block;
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 800;
}

.assetMain strong {
  display: block;
  margin-top: 3px;
  color: var(--ink);
}

.progressTrack {
  height: 8px;
  margin-top: 12px;
  overflow: hidden;
  border-radius: 999px;
  background: rgba(42, 32, 36, 0.08);
}

.progressTrack div {
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, var(--rose-deep), var(--lacquer), var(--champagne));
}

.couponValue {
  margin-top: 10px;
  color: var(--rose-deep);
  font-family: var(--font-display);
  font-size: 24px;
  line-height: 1.1;
  font-weight: 700;
}

.serviceCard {
  display: grid;
  gap: 10px;
}

.serviceMeta {
  display: flex;
  gap: 7px;
  flex-wrap: wrap;
}

.serviceMeta span {
  min-height: 26px;
  display: inline-flex;
  align-items: center;
  padding: 0 9px;
  border-radius: 999px;
  color: var(--ink-soft);
  background: rgba(42, 32, 36, 0.07);
  font-size: 12px;
  font-weight: 900;
}

.serviceNotes {
  display: grid;
  gap: 7px;
  padding: 10px;
  border: 1px solid rgba(107, 143, 130, 0.18);
  border-radius: var(--radius);
  background: rgba(248, 252, 249, 0.72);
}

.serviceNotes div {
  display: grid;
  grid-template-columns: 42px minmax(0, 1fr);
  gap: 8px;
  align-items: start;
}

.serviceNotes span {
  min-height: 22px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  color: #315d51;
  background: rgba(107, 143, 130, 0.15);
  font-size: 12px;
  font-weight: 900;
}

.serviceNotes strong {
  min-width: 0;
  color: var(--ink);
  font-size: 13px;
  line-height: 1.5;
  font-weight: 820;
  overflow-wrap: anywhere;
}

.serviceNotes .warn span {
  color: #8e3030;
  background: rgba(164, 67, 67, 0.12);
}

.serviceNotes .warn strong {
  color: #8e3030;
}

.serviceImages {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
}

.serviceImages img {
  width: 100%;
  aspect-ratio: 1;
  display: block;
  object-fit: cover;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--surface-muted);
}

.alertPanel {
  border-color: rgba(181, 65, 52, 0.22);
}

.alertItem {
  display: grid;
  gap: 3px;
  background: rgba(181, 65, 52, 0.055);
}

.alertItem strong {
  color: var(--lacquer);
}

.alertItem span {
  color: var(--ink);
  font-weight: 800;
}

.alertItem em {
  color: var(--ink-soft);
  font-size: 12px;
  font-style: normal;
  font-weight: 800;
}

.emptyState,
.emptyPanel {
  min-height: 116px;
  display: grid;
  place-items: center;
  align-content: center;
  gap: 6px;
  color: var(--ink-soft);
  font-weight: 850;
}

.emptyPanel {
  padding: 18px;
}

.emptyPanel strong {
  color: var(--ink);
}

@media (max-width: 620px) {
  .queryRow,
  .assetMain {
    grid-template-columns: 1fr;
  }

  .queryRow {
    display: grid;
  }

  .assetGrid {
    grid-template-columns: 1fr;
  }
}
</style>
