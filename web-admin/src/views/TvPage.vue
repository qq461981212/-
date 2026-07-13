<template>
  <div class="tvBoard">
    <div class="screenGrid" aria-hidden="true"></div>
    <div class="scanLine" aria-hidden="true"></div>

    <header class="tvHeader">
      <div class="brandStack">
        <div class="eyebrow">YUYI LASH STUDIO · LIVE OPS</div>
        <h1>美睫门店经营大屏</h1>
        <div class="signalStrip">
          <span>60 秒自动刷新</span>
          <span>经营日 {{ date }}</span>
          <span>{{ loadState }}</span>
        </div>
      </div>

      <div class="heroTicker">
        <span>今日实收</span>
        <strong>¥{{ cents(overview.orders_income_cents) }}</strong>
        <em>{{ overview.orders_count || 0 }} 笔成交 · 客单 ¥{{ cents(avgTicketCents) }}</em>
      </div>

      <div class="clockBox">
        <strong>{{ nowTime }}</strong>
        <span>{{ date }} · 实时经营舱</span>
      </div>
    </header>

    <main class="tvStage">
      <section class="panel revenuePanel">
        <div class="panelHead">
          <div>
            <div class="eyebrow">REVENUE CORE</div>
            <h2>今日现金流</h2>
          </div>
          <div class="statusPill">{{ paceText }}</div>
        </div>

        <div class="moneyStack">
          <span>实收金额</span>
          <strong>¥{{ cents(overview.orders_income_cents) }}</strong>
          <em>现金净流入 ¥{{ cents(cashNetCents) }}</em>
        </div>

        <div class="paceRail">
          <span :style="{ width: progressWidth(paceRate) }"></span>
        </div>

        <div class="miniGrid">
          <div v-for="m in revenueTiles" :key="m.label">
            <span>{{ m.label }}</span>
            <strong>{{ m.value }}</strong>
          </div>
        </div>
      </section>

      <section class="panel commandPanel">
        <div class="panelHead">
          <div>
            <div class="eyebrow">COMMAND MAP</div>
            <h2>门店经营雷达</h2>
          </div>
          <div class="liveBadge"><span></span>LIVE</div>
        </div>

        <div class="radarDeck">
          <div class="radarCore">
            <div class="coreRing" :style="{ background: scoreConic }">
              <div>
                <strong>{{ healthScore }}</strong>
                <span>会员复购分</span>
              </div>
            </div>
            <div class="orbitLine orbitA"></div>
            <div class="orbitLine orbitB"></div>
          </div>

          <div class="metricConstellation">
            <div v-for="m in overviewMetrics" :key="m.label" class="metricNode">
              <component :is="m.icon" :size="18" />
              <span>{{ m.label }}</span>
              <strong>{{ m.value }}</strong>
              <small>{{ m.hint }}</small>
            </div>
          </div>
        </div>
      </section>

      <section class="panel memberPanel">
        <div class="panelHead">
          <div>
            <div class="eyebrow">MEMBERS</div>
            <h2>会员健康</h2>
          </div>
          <strong class="panelNumber">{{ healthScore }}</strong>
        </div>

        <div class="memberSplit">
          <div class="smallRing" :style="{ background: scoreConic }">
            <div>{{ healthScore }}</div>
          </div>
          <div class="memberStats">
            <div><span>新增会员</span><strong>{{ member.new_members_count || 0 }}</strong></div>
            <div><span>消费会员</span><strong>{{ member.active_members_count || 0 }}</strong></div>
            <div><span>复购率</span><strong>{{ percent(member.repeat_rate || 0) }}</strong></div>
          </div>
        </div>
      </section>

      <section class="panel servicePanel">
        <div class="panelHead">
          <div>
            <div class="eyebrow">HOT SERVICES</div>
            <h2>项目热度排行</h2>
          </div>
          <span class="rankMeta">近 30 天</span>
        </div>

        <div class="rankList">
          <div v-for="(r, idx) in topServicesDisplay" :key="r.service_item_id || idx" class="rankRow">
            <div class="rankIndex">{{ idx + 1 }}</div>
            <div class="rankMain">
              <strong>{{ r.service_name || ('项目 #' + r.service_item_id) }}</strong>
              <span>{{ r.qty || 0 }} 次 · ¥{{ cents(r.pay_cents) }}</span>
            </div>
            <div class="rankValue">¥{{ shortMoney(r.pay_cents) }}</div>
            <div class="rankTrack"><span :style="{ width: barWidth(r.pay_cents, maxServicePay) }"></span></div>
          </div>
          <div v-if="!topServicesDisplay.length" class="empty">暂无项目排行数据</div>
        </div>
      </section>

      <section class="panel trafficPanel">
        <div class="panelHead">
          <div>
            <div class="eyebrow">TRAFFIC HEAT</div>
            <h2>今日时段客流</h2>
          </div>
          <div class="statusPill">{{ peakHourText }}</div>
        </div>

        <div class="trafficBody">
          <div class="hourHeat">
            <div v-for="h in displayHours" :key="h.hour" class="hourCell">
              <div class="heatBox" :style="{ opacity: heatOpacity(h.order_count, maxHourOrders) }">
                <span :style="{ height: barHeight(h.order_count, maxHourOrders) }"></span>
              </div>
              <strong>{{ h.order_count || 0 }}</strong>
              <em>{{ hourLabel(h.hour) }}</em>
            </div>
          </div>

          <div class="trendStrip">
            <div class="trendTitle">
              <span>近 7 日实收</span>
              <strong>峰值 ¥{{ shortMoney(maxDailyIncome) }}</strong>
            </div>
            <div class="trendLine">
              <div v-for="d in dailyTrend" :key="d.date" class="trendDay">
                <em>{{ dayLabel(d.date) }}</em>
                <span class="trendBar"><i :style="{ width: barWidth(d.income, maxDailyIncome) }"></i></span>
                <strong>¥{{ shortMoney(d.income) }}</strong>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section class="panel techPanel">
        <div class="panelHead">
          <div>
            <div class="eyebrow">TECHNICIANS</div>
            <h2>技师业绩</h2>
          </div>
          <span class="rankMeta">近 30 天</span>
        </div>

        <div class="techList">
          <div v-for="(r, idx) in topTechsDisplay" :key="r.technician_id || idx" class="techRow">
            <div class="techAvatar">{{ techInitial(r.technician_name, idx) }}</div>
            <div>
              <strong>{{ r.technician_name || ('技师 #' + r.technician_id) }}</strong>
              <span>{{ r.order_count || 0 }} 单 · ¥{{ cents(r.pay_cents) }}</span>
            </div>
            <em>{{ percent((r.pay_cents || 0) / maxTechPay) }}</em>
          </div>
          <div v-if="!topTechsDisplay.length" class="empty">暂无技师排行数据</div>
        </div>
      </section>

      <section class="panel paymentPanel">
        <div class="panelHead">
          <div>
            <div class="eyebrow">PAYMENT MIX</div>
            <h2>支付结构</h2>
          </div>
          <strong class="panelNumber">¥{{ shortMoney(paymentTotalCents) }}</strong>
        </div>

        <div class="paymentBody">
          <div class="donut" :style="{ background: paymentConic }">
            <div>
              <strong>{{ payShareTop.length || 0 }}</strong>
              <span>方式</span>
            </div>
          </div>
          <div class="legend">
            <div v-for="p in payShareTop" :key="p.method" class="legendRow">
              <span class="dot" :style="{ background: methodColor(p.method) }"></span>
              <strong>{{ methodText(p.method) }}</strong>
              <em>{{ percent(p.ratio) }}</em>
            </div>
            <div v-if="!payShareTop.length" class="empty">暂无支付数据</div>
          </div>
        </div>
      </section>

      <section class="panel alertPanel">
        <div class="panelHead">
          <div>
            <div class="eyebrow">ACTION</div>
            <h2>现场提醒</h2>
          </div>
          <div class="statusPill warning">{{ alertLevel }}</div>
        </div>

        <div class="alertGrid">
          <div>
            <span>挂单</span>
            <strong>{{ overview.pending_orders_count || 0 }}</strong>
          </div>
          <div>
            <span>退款</span>
            <strong>{{ overview.refund_count || 0 }}</strong>
          </div>
          <div>
            <span>预约</span>
            <strong>{{ overview.appointments_count || 0 }}</strong>
          </div>
        </div>
        <div class="alertHint">{{ actionHint }}</div>
      </section>
    </main>

    <footer class="tvFooter">
      <span>御艺美睫经营实时数据舱</span>
      <span>今日 {{ overview.orders_count || 0 }} 单 · 预约 {{ overview.appointments_count || 0 }} 个 · 新会员 {{ overview.new_members_count || 0 }} 位</span>
      <span>全屏展示建议使用 16:9 屏幕</span>
    </footer>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  CalendarDays,
  ReceiptText,
  Scissors,
  Sparkles,
  TrendingUp,
  Users,
  Wallet,
} from '@lucide/vue'
import { api } from '../services/api'

const date = ref(localDate())
const nowTime = ref(timeText())
const loadState = ref('数据连接中')
const overview = ref({})
const payShare = ref([])
const topServices = ref([])
const topTechs = ref([])
const hourly = ref([])
const member = ref({})
const dailyTrend = ref([])

function localDate(offset = 0) {
  const d = new Date()
  d.setDate(d.getDate() + offset)
  d.setMinutes(d.getMinutes() - d.getTimezoneOffset())
  return d.toISOString().slice(0, 10)
}

function timeText() {
  const d = new Date()
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

function cents(v) {
  return ((Number(v || 0)) / 100).toFixed(2)
}

function shortMoney(centsValue = 0) {
  const yuan = Number(centsValue || 0) / 100
  if (yuan >= 10000) return `${(yuan / 10000).toFixed(1)}万`
  if (yuan >= 1000) return `${(yuan / 1000).toFixed(1)}k`
  return yuan.toFixed(0)
}

function percent(v = 0) {
  return `${Math.round(Number(v || 0) * 100)}%`
}

function progressWidth(v = 0) {
  return `${Math.max(4, Math.min(100, Number(v || 0) * 100))}%`
}

function barWidth(value = 0, max = 1) {
  if (!max) return '0%'
  return `${Math.max(value > 0 ? 6 : 0, Math.min(100, (Number(value || 0) / max) * 100))}%`
}

function barHeight(value = 0, max = 1) {
  if (!max) return '5%'
  return `${Math.max(value > 0 ? 10 : 5, Math.min(100, (Number(value || 0) / max) * 100))}%`
}

function heatOpacity(value = 0, max = 1) {
  if (!Number(value || 0)) return 0.34
  return Math.max(0.42, Math.min(1, 0.38 + (Number(value || 0) / max) * 0.62))
}

function hourLabel(hour) {
  return `${String(hour).padStart(2, '0')}`
}

function dayLabel(day) {
  return String(day || '').slice(5)
}

function methodText(method) {
  const map = { cash: '现金', wechat: '微信', alipay: '支付宝', bank: '银行卡', balance: '余额', other: '其他' }
  return map[method] || method || '-'
}

const methodColors = {
  cash: '#f6d77a',
  wechat: '#66e0b8',
  alipay: '#72a7ff',
  bank: '#ff7fa8',
  balance: '#b993ff',
  other: '#c9d5df',
}

function methodColor(method) {
  return methodColors[method] || '#c9d5df'
}

function techInitial(name, idx) {
  const text = String(name || '')
  return text ? text.slice(0, 1) : String(idx + 1)
}

async function safeGet(url, config, fallback) {
  try {
    return (await api.get(url, config)) || fallback
  } catch {
    return fallback
  }
}

async function loadTrend() {
  const days = Array.from({ length: 7 }, (_, i) => localDate(i - 6))
  dailyTrend.value = await Promise.all(
    days.map(async (day) => {
      const row = await safeGet('/dashboard/overview', { params: { date: day } }, {})
      return { date: day, income: row.orders_income_cents || 0, orders: row.orders_count || 0 }
    }),
  )
}

async function loadAll() {
  date.value = localDate()
  loadState.value = '数据刷新中'
  const start = localDate(-29)
  const end = date.value
  const [ov, ps, ts, tt, hf, ma] = await Promise.all([
    safeGet('/dashboard/overview', { params: { date: date.value } }, {}),
    safeGet('/analytics/payment_share', { params: { date: date.value } }, { list: [] }),
    safeGet('/analytics/top_services', { params: { start, end, limit: 8 } }, { list: [] }),
    safeGet('/analytics/top_technicians', { params: { start, end, limit: 8 } }, { list: [] }),
    safeGet('/analytics/hourly_flow', { params: { date: date.value } }, { list: [] }),
    safeGet('/analytics/member_analysis', { params: { start, end } }, {}),
    loadTrend(),
  ])
  overview.value = ov || {}
  payShare.value = ps?.list || []
  topServices.value = ts?.list || []
  topTechs.value = tt?.list || []
  hourly.value = hf?.list || []
  member.value = ma || {}
  loadState.value = '数据已同步'
}

const avgTicketCents = computed(() => {
  const count = overview.value.orders_count || 0
  return count ? Math.round((overview.value.orders_income_cents || 0) / count) : 0
})
const cashNetCents = computed(() => (overview.value.cash_ledger_income_cents || 0) - (overview.value.cash_ledger_expense_cents || 0))
const avg7Cents = computed(() => {
  const rows = dailyTrend.value || []
  if (!rows.length) return 0
  return Math.round(rows.reduce((sum, row) => sum + Number(row.income || 0), 0) / rows.length)
})
const paceRate = computed(() => {
  if (!avg7Cents.value) return 0
  return (overview.value.orders_income_cents || 0) / avg7Cents.value
})
const paceText = computed(() => (paceRate.value >= 1 ? `高于均值 ${percent(paceRate.value)}` : `达成均值 ${percent(paceRate.value)}`))
const paymentTotalCents = computed(() => payShare.value.reduce((sum, r) => sum + Number(r.amount_cents || 0), 0))
const payShareTop = computed(() => payShare.value.slice(0, 5))
const paymentConic = computed(() => {
  if (!payShare.value.length || !paymentTotalCents.value) return 'conic-gradient(rgba(255,255,255,.14) 0 100%)'
  let start = 0
  const stops = payShare.value.map((r) => {
    const span = (Number(r.amount_cents || 0) / paymentTotalCents.value) * 100
    const color = methodColor(r.method)
    const part = `${color} ${start}% ${start + span}%`
    start += span
    return part
  })
  return `conic-gradient(${stops.join(', ')})`
})
const healthScore = computed(() => Math.round((member.value.repeat_rate || 0) * 100))
const scoreConic = computed(() => `conic-gradient(#ff7fa8 0 ${healthScore.value}%, rgba(255,255,255,.12) 0 100%)`)
const topServicesDisplay = computed(() => topServices.value.slice(0, 4))
const topTechsDisplay = computed(() => topTechs.value.slice(0, 4))
const maxServicePay = computed(() => Math.max(1, ...topServicesDisplay.value.map((r) => Number(r.pay_cents || 0))))
const maxTechPay = computed(() => Math.max(1, ...topTechsDisplay.value.map((r) => Number(r.pay_cents || 0))))
const displayHours = computed(() => {
  const rows = hourly.value.filter((h) => h.hour >= 9 && h.hour <= 22)
  if (rows.length) return rows
  return Array.from({ length: 14 }, (_, i) => ({ hour: i + 9, order_count: 0, pay_cents: 0 }))
})
const maxHourOrders = computed(() => Math.max(1, ...displayHours.value.map((h) => Number(h.order_count || 0))))
const maxDailyIncome = computed(() => Math.max(1, ...dailyTrend.value.map((d) => Number(d.income || 0))))
const peakHour = computed(() => [...displayHours.value].sort((a, b) => (b.order_count || 0) - (a.order_count || 0))[0])
const peakHourText = computed(() => (peakHour.value?.order_count ? `${hourLabel(peakHour.value.hour)} 点高峰` : '等待高峰'))
const alertLevel = computed(() => ((overview.value.pending_orders_count || 0) || (overview.value.refund_count || 0) ? '需关注' : '平稳'))
const actionHint = computed(() => {
  if ((overview.value.pending_orders_count || 0) > 0) return '优先处理挂单，避免晚间日结对不上。'
  if ((overview.value.refund_count || 0) > 0) return '今日出现退款，建议复盘服务项目和沟通记录。'
  if ((overview.value.appointments_count || 0) > (overview.value.orders_count || 0)) return '预约数高于成交数，注意确认到店和收款状态。'
  return '现场节奏稳定，可以关注爆款项目和高峰时段排班。'
})

const revenueTiles = computed(() => [
  { label: '成交', value: `${overview.value.orders_count || 0}` },
  { label: '预约', value: `${overview.value.appointments_count || 0}` },
  { label: '新会员', value: `${overview.value.new_members_count || 0}` },
  { label: '客单价', value: `¥${cents(avgTicketCents.value)}` },
])

const overviewMetrics = computed(() => [
  { label: '订单', value: `${overview.value.orders_count || 0}`, hint: '今日成交', icon: ReceiptText },
  { label: '预约', value: `${overview.value.appointments_count || 0}`, hint: '今日到店池', icon: CalendarDays },
  { label: '项目', value: `${topServicesDisplay.value.length}`, hint: '热销榜', icon: Scissors },
  { label: '会员', value: `${overview.value.new_members_count || 0}`, hint: '新增客户', icon: Users },
  { label: '支付', value: `¥${shortMoney(paymentTotalCents.value)}`, hint: '支付合计', icon: Wallet },
  { label: '趋势', value: percent(paceRate.value), hint: '对比 7 日均值', icon: TrendingUp },
  { label: '复购', value: `${healthScore.value}`, hint: '会员健康', icon: Sparkles },
])

let refreshTimer = null
let clockTimer = null

onMounted(async () => {
  await loadAll()
  refreshTimer = setInterval(loadAll, 60000)
  clockTimer = setInterval(() => {
    nowTime.value = timeText()
  }, 1000)
})

onUnmounted(() => {
  if (refreshTimer) clearInterval(refreshTimer)
  if (clockTimer) clearInterval(clockTimer)
})
</script>

<style scoped>
.tvBoard {
  --tv-gap: 12px;
  --tv-pad: 14px;
  width: 100vw;
  height: 100dvh;
  overflow: hidden;
  display: grid;
  grid-template-rows: 88px minmax(0, 1fr) 24px;
  gap: 8px;
  padding: 18px 20px 14px;
  color: #fff;
  box-sizing: border-box;
  background:
    linear-gradient(115deg, rgba(255, 127, 168, 0.16), transparent 28%),
    linear-gradient(245deg, rgba(102, 224, 184, 0.1), transparent 30%),
    linear-gradient(180deg, #151821 0%, #221521 45%, #111621 100%);
}

.screenGrid,
.scanLine {
  position: fixed;
  inset: 0;
  pointer-events: none;
}

.screenGrid {
  background:
    linear-gradient(rgba(246, 215, 122, 0.06) 1px, transparent 1px),
    linear-gradient(90deg, rgba(102, 224, 184, 0.05) 1px, transparent 1px),
    repeating-linear-gradient(120deg, rgba(255, 255, 255, 0.025) 0 1px, transparent 1px 28px);
  background-size: 72px 72px, 72px 72px, auto;
  mask-image: radial-gradient(ellipse at center, #000 0 72%, transparent 100%);
}

.scanLine {
  opacity: 0.2;
  background: linear-gradient(180deg, transparent, rgba(255, 255, 255, 0.16), transparent);
  height: 22%;
  animation: scan 8s linear infinite;
}

.tvHeader,
.tvStage,
.tvFooter {
  position: relative;
  z-index: 1;
}

.tvHeader {
  display: grid;
  grid-template-columns: minmax(280px, 1fr) minmax(360px, 560px) minmax(220px, 0.8fr);
  align-items: center;
  gap: var(--tv-gap);
}

.brandStack,
.clockBox {
  min-width: 0;
}

.eyebrow {
  color: #f6d77a;
  font-size: 12px;
  font-weight: 900;
}

h1,
h2 {
  margin: 0;
  font-family: var(--font-display);
  font-weight: 700;
  letter-spacing: 0;
}

h1 {
  margin-top: 6px;
  font-size: 34px;
  line-height: 1.08;
}

h2 {
  margin-top: 4px;
  font-size: 21px;
  line-height: 1.12;
}

.signalStrip {
  margin-top: 9px;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.signalStrip span,
.statusPill,
.liveBadge,
.rankMeta {
  border: 1px solid rgba(246, 215, 122, 0.25);
  border-radius: 8px;
  padding: 5px 8px;
  background: rgba(246, 215, 122, 0.08);
  color: rgba(255, 241, 198, 0.86);
  font-size: 12px;
  font-weight: 850;
  white-space: nowrap;
}

.heroTicker {
  min-width: 0;
  height: 70px;
  display: grid;
  place-items: center;
  align-content: center;
  border: 1px solid rgba(255, 127, 168, 0.34);
  border-radius: 8px;
  background:
    linear-gradient(90deg, rgba(255, 127, 168, 0.16), rgba(246, 215, 122, 0.1), rgba(102, 224, 184, 0.12)),
    rgba(255, 255, 255, 0.06);
  box-shadow: 0 0 40px rgba(255, 127, 168, 0.14), 0 18px 50px rgba(0, 0, 0, 0.24);
}

.heroTicker span,
.heroTicker em {
  color: rgba(255, 255, 255, 0.7);
  font-size: 12px;
  font-style: normal;
  font-weight: 850;
}

.heroTicker strong {
  margin-top: 1px;
  font-family: var(--font-display);
  font-size: 31px;
  line-height: 1;
}

.clockBox {
  text-align: right;
}

.clockBox strong {
  display: block;
  font-family: var(--font-display);
  font-size: 36px;
  line-height: 1;
}

.clockBox span {
  display: block;
  margin-top: 6px;
  color: rgba(255, 255, 255, 0.62);
  font-weight: 850;
}

.tvStage {
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(270px, 0.92fr) minmax(460px, 1.36fr) minmax(270px, 0.92fr);
  grid-template-rows: minmax(0, 0.96fr) minmax(0, 1.08fr) minmax(0, 0.86fr);
  grid-template-areas:
    "revenue command member"
    "service command tech"
    "payment traffic alert";
  gap: var(--tv-gap);
}

.panel {
  position: relative;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
  padding: var(--tv-pad);
  border: 1px solid rgba(255, 255, 255, 0.13);
  border-radius: 8px;
  background:
    linear-gradient(135deg, rgba(255, 255, 255, 0.085), rgba(255, 255, 255, 0.035)),
    rgba(12, 13, 22, 0.42);
  box-shadow: 0 18px 54px rgba(0, 0, 0, 0.26);
  backdrop-filter: blur(18px);
}

.panel::before,
.panel::after {
  content: "";
  position: absolute;
  pointer-events: none;
}

.panel::before {
  inset: 0 0 auto;
  height: 2px;
  background: linear-gradient(90deg, transparent, rgba(255, 127, 168, 0.75), rgba(246, 215, 122, 0.68), transparent);
}

.panel::after {
  right: 12px;
  bottom: 12px;
  width: 42px;
  height: 42px;
  border-right: 1px solid rgba(246, 215, 122, 0.36);
  border-bottom: 1px solid rgba(246, 215, 122, 0.36);
}

.revenuePanel {
  grid-area: revenue;
  background:
    linear-gradient(145deg, rgba(124, 48, 69, 0.88), rgba(255, 127, 168, 0.22) 56%, rgba(102, 224, 184, 0.08)),
    rgba(15, 17, 27, 0.74);
}

.commandPanel {
  grid-area: command;
}

.memberPanel {
  grid-area: member;
}

.servicePanel {
  grid-area: service;
}

.trafficPanel {
  grid-area: traffic;
  display: grid;
  grid-template-rows: auto minmax(0, 1fr);
  gap: 10px;
}

.trafficPanel .panelHead {
  margin-bottom: 0;
}

.techPanel {
  grid-area: tech;
}

.paymentPanel {
  grid-area: payment;
}

.alertPanel {
  grid-area: alert;
}

.panelHead {
  position: relative;
  z-index: 1;
  display: flex;
  justify-content: space-between;
  align-items: start;
  gap: 12px;
  margin-bottom: 12px;
}

.panelNumber {
  color: #f6d77a;
  font-family: var(--font-display);
  font-size: 28px;
  line-height: 1;
}

.liveBadge {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}

.liveBadge span {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: #66e0b8;
  box-shadow: 0 0 16px rgba(102, 224, 184, 0.8);
}

.moneyStack {
  position: relative;
  z-index: 1;
  display: grid;
  gap: 5px;
}

.moneyStack span,
.moneyStack em {
  color: rgba(255, 255, 255, 0.66);
  font-style: normal;
  font-weight: 850;
}

.moneyStack strong {
  font-family: var(--font-display);
  font-size: 48px;
  line-height: 0.98;
}

.paceRail,
.rankTrack {
  overflow: hidden;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.12);
}

.paceRail {
  height: 9px;
  margin: 10px 0;
}

.paceRail span,
.rankTrack span {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, #ff7fa8, #f6d77a, #66e0b8);
  box-shadow: 0 0 22px rgba(255, 127, 168, 0.28);
}

.miniGrid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
}

.miniGrid div,
.alertGrid div,
.memberStats div {
  min-width: 0;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  padding: 8px;
  background: rgba(255, 255, 255, 0.075);
}

.miniGrid span,
.alertGrid span,
.memberStats span {
  display: block;
  color: rgba(255, 255, 255, 0.58);
  font-size: 12px;
  font-weight: 850;
}

.miniGrid strong,
.alertGrid strong,
.memberStats strong {
  display: block;
  margin-top: 5px;
  font-family: var(--font-display);
  font-size: 21px;
  line-height: 1;
}

.radarDeck {
  height: calc(100% - 64px);
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(210px, 0.82fr) minmax(0, 1.18fr);
  gap: 16px;
  align-items: center;
}

.radarCore {
  position: relative;
  min-height: 220px;
  overflow: hidden;
  display: grid;
  place-items: center;
}

.coreRing,
.smallRing,
.donut {
  border-radius: 50%;
  display: grid;
  place-items: center;
}

.coreRing {
  width: 192px;
  height: 192px;
  box-shadow: 0 0 46px rgba(255, 127, 168, 0.14);
}

.coreRing > div,
.smallRing > div,
.donut > div {
  width: 68%;
  height: 68%;
  border-radius: 50%;
  display: grid;
  place-items: center;
  align-content: center;
  background: #151821;
  box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.16), inset 0 0 34px rgba(255, 127, 168, 0.08);
}

.coreRing strong {
  font-family: var(--font-display);
  font-size: 42px;
  line-height: 1;
}

.coreRing span,
.donut span {
  margin-top: 4px;
  color: rgba(255, 255, 255, 0.62);
  font-size: 12px;
  font-weight: 850;
}

.orbitLine {
  position: absolute;
  border: 1px solid rgba(246, 215, 122, 0.14);
  border-radius: 50%;
}

.orbitA {
  width: 232px;
  height: 112px;
  transform: rotate(26deg);
}

.orbitB {
  width: 232px;
  height: 112px;
  transform: rotate(-26deg);
}

.metricConstellation {
  min-height: 0;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 9px;
}

.metricNode {
  min-width: 0;
  min-height: 76px;
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  gap: 4px 9px;
  align-content: center;
  padding: 8px 10px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.07);
}

.metricNode svg {
  color: #66e0b8;
}

.metricNode span,
.metricNode small {
  color: rgba(255, 255, 255, 0.58);
  font-size: 12px;
  font-weight: 850;
}

.metricNode strong {
  grid-column: 1 / -1;
  font-family: var(--font-display);
  font-size: 22px;
  line-height: 1;
}

.memberSplit {
  min-height: 0;
  display: grid;
  grid-template-columns: 104px minmax(0, 1fr);
  gap: 10px;
  align-items: center;
}

.smallRing {
  width: 100px;
  height: 100px;
}

.smallRing div {
  color: #fff;
  font-family: var(--font-display);
  font-size: 34px;
}

.memberStats {
  display: grid;
  gap: 8px;
}

.rankList,
.techList,
.legend {
  display: grid;
  gap: 3px;
}

.rankRow {
  min-width: 0;
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr) auto;
  gap: 9px;
  align-items: center;
  padding: 4px 6px;
  border: 1px solid rgba(255, 255, 255, 0.11);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.065);
}

.rankIndex,
.techAvatar {
  width: 24px;
  height: 24px;
  display: grid;
  place-items: center;
  border-radius: 8px;
  background: rgba(246, 215, 122, 0.16);
  color: #f6d77a;
  font-weight: 900;
}

.rankMain {
  min-width: 0;
}

.rankMain strong,
.rankMain span,
.techRow strong,
.techRow span {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rankMain strong,
.techRow strong {
  font-size: 12px;
}

.rankMain span,
.techRow span {
  margin-top: 1px;
  color: rgba(255, 255, 255, 0.58);
  font-size: 10px;
  font-weight: 850;
}

.rankValue,
.techRow em,
.legendRow em {
  color: #f6d77a;
  font-style: normal;
  font-weight: 900;
}

.rankTrack {
  grid-column: 2 / -1;
  height: 3px;
}

.trafficBody {
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(160px, 0.42fr);
  gap: 10px;
  align-items: stretch;
}

.hourHeat {
  min-height: 0;
  display: grid;
  grid-template-columns: repeat(14, minmax(0, 1fr));
  gap: 6px;
  align-items: stretch;
}

.hourCell {
  min-width: 0;
  display: grid;
  grid-template-rows: minmax(52px, 1fr) 16px 14px;
  gap: 3px;
  text-align: center;
}

.heatBox {
  min-height: 0;
  display: flex;
  align-items: end;
  border: 1px solid rgba(102, 224, 184, 0.18);
  border-radius: 8px;
  background: rgba(102, 224, 184, 0.1);
  overflow: hidden;
}

.heatBox span {
  width: 100%;
  border-radius: 8px 8px 0 0;
  background: linear-gradient(180deg, #66e0b8, #f6d77a, #ff7fa8);
}

.hourCell strong {
  display: block;
  overflow: hidden;
  color: rgba(255, 255, 255, 0.92);
  font-size: 13px;
  line-height: 16px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.hourCell em,
.trendDay em {
  color: rgba(255, 255, 255, 0.5);
  font-size: 11px;
  font-style: normal;
  font-weight: 850;
}

.trendStrip {
  min-height: 0;
  display: grid;
  grid-template-rows: auto minmax(0, 1fr);
  gap: 7px;
  padding: 8px;
  border: 1px solid rgba(246, 215, 122, 0.14);
  border-radius: 8px;
  background:
    linear-gradient(90deg, rgba(255, 127, 168, 0.08), rgba(246, 215, 122, 0.07), rgba(102, 224, 184, 0.06)),
    rgba(255, 255, 255, 0.045);
}

.trendTitle {
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  color: rgba(255, 255, 255, 0.62);
  font-size: 11px;
  font-weight: 900;
  line-height: 1;
}

.trendTitle strong {
  color: #f6d77a;
  font-size: 11px;
  white-space: nowrap;
}

.trendLine {
  min-height: 0;
  display: grid;
  gap: 5px;
  align-content: space-between;
}

.trendDay {
  min-width: 0;
  display: grid;
  grid-template-columns: 38px minmax(0, 1fr) 46px;
  gap: 6px;
  align-items: center;
}

.trendBar {
  min-width: 0;
  width: 100%;
  height: 7px;
  overflow: hidden;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.12);
}

.trendBar i {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, #ff7fa8, #f6d77a);
}

.trendDay em {
  justify-self: start;
  font-size: 10px;
  line-height: 1;
  white-space: nowrap;
}

.trendDay strong {
  justify-self: end;
  color: rgba(255, 255, 255, 0.72);
  font-size: 10px;
  line-height: 1;
  overflow: hidden;
  text-align: right;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.techRow {
  min-width: 0;
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr) auto;
  gap: 9px;
  align-items: center;
  padding: 7px;
  border: 1px solid rgba(255, 255, 255, 0.11);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.065);
}

.paymentBody {
  display: grid;
  grid-template-columns: 104px minmax(0, 1fr);
  gap: 12px;
  align-items: center;
}

.donut {
  width: 104px;
  height: 104px;
}

.donut strong {
  font-family: var(--font-display);
  font-size: 28px;
  line-height: 1;
}

.legendRow {
  min-width: 0;
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  gap: 8px;
  align-items: center;
  padding: 7px 8px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.065);
}

.legendRow strong {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dot {
  width: 9px;
  height: 9px;
  border-radius: 999px;
}

.alertGrid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}

.alertHint {
  margin-top: 8px;
  min-height: 38px;
  display: flex;
  align-items: center;
  padding: 11px;
  border: 1px solid rgba(246, 215, 122, 0.18);
  border-radius: 8px;
  background: rgba(246, 215, 122, 0.1);
  color: #ffe5a2;
  font-weight: 850;
}

.warning {
  border-color: rgba(255, 127, 168, 0.35);
  background: rgba(255, 127, 168, 0.12);
  color: #ffc3d4;
}

.empty {
  color: rgba(255, 255, 255, 0.55);
  font-weight: 850;
}

.tvFooter {
  display: flex;
  justify-content: space-between;
  align-items: end;
  gap: 14px;
  color: rgba(255, 255, 255, 0.52);
  font-size: 12px;
  font-weight: 850;
}

@keyframes scan {
  from {
    transform: translateY(-120%);
  }
  to {
    transform: translateY(520%);
  }
}

@media (max-height: 820px) {
  .tvBoard {
    --tv-gap: 10px;
    --tv-pad: 10px;
    grid-template-rows: 70px minmax(0, 1fr) 18px;
    padding: 12px 14px 10px;
  }

  h1 {
    font-size: 27px;
  }

  h2 {
    font-size: 18px;
  }

  .signalStrip {
    display: none;
  }

  .heroTicker {
    height: 54px;
  }

  .heroTicker strong {
    font-size: 24px;
  }

  .clockBox strong {
    font-size: 28px;
  }

  .moneyStack strong {
    font-size: 28px;
  }

  .panelHead {
    margin-bottom: 7px;
  }

  .moneyStack {
    gap: 2px;
  }

  .moneyStack span,
  .moneyStack em,
  .rankMain span,
  .techRow span,
  .metricNode span,
  .metricNode small {
    font-size: 11px;
  }

  .paceRail {
    height: 5px;
    margin: 5px 0;
  }

  .miniGrid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 5px;
  }

  .miniGrid div,
  .alertGrid div,
  .memberStats div {
    padding: 4px 5px;
  }

  .miniGrid strong,
  .alertGrid strong,
  .memberStats strong {
    font-size: 15px;
  }

  .miniGrid span,
  .alertGrid span,
  .memberStats span {
    font-size: 10px;
  }

  .radarCore {
    display: none;
  }

  .radarDeck {
    grid-template-columns: 1fr;
    height: calc(100% - 40px);
  }

  .metricNode {
    min-height: 62px;
    padding: 7px;
  }

  .metricNode strong {
    font-size: 18px;
  }

  .rankRow,
  .techRow {
    padding: 5px 6px;
    gap: 7px;
  }

  .servicePanel .rankRow:nth-child(n + 4),
  .techPanel .techRow:nth-child(n + 4) {
    display: none;
  }

  .servicePanel .rankTrack {
    display: none;
  }

  .panel::after {
    display: none;
  }

  .rankIndex,
  .techAvatar {
    width: 26px;
    height: 26px;
  }

  .rankRow,
  .techRow {
    grid-template-columns: 26px minmax(0, 1fr) auto;
  }

  .servicePanel .rankRow,
  .techPanel .techRow {
    min-height: 44px;
  }

  .rankMain strong,
  .techRow strong {
    font-size: 12px;
  }

  .rankValue,
  .techRow em {
    font-size: 12px;
  }

  .rankTrack {
    height: 4px;
  }

  .trafficPanel {
    gap: 6px;
  }

  .trafficBody {
    grid-template-columns: minmax(0, 1fr) 148px;
    gap: 8px;
  }

  .hourHeat {
    gap: 4px;
  }

  .hourCell {
    grid-template-rows: minmax(42px, 1fr) 13px 12px;
    gap: 2px;
  }

  .hourCell strong,
  .hourCell em {
    font-size: 10px;
    line-height: 1;
  }

  .trendStrip {
    gap: 5px;
    padding: 6px;
  }

  .trendTitle,
  .trendTitle strong {
    font-size: 10px;
  }

  .trendLine {
    gap: 4px;
  }

  .trendDay {
    grid-template-columns: 34px minmax(0, 1fr) 40px;
    gap: 4px;
  }

  .trendDay em,
  .trendDay strong {
    font-size: 9px;
  }

  .smallRing {
    width: 68px;
    height: 68px;
  }

  .memberSplit {
    grid-template-columns: 72px minmax(0, 1fr);
    gap: 7px;
  }

  .smallRing div {
    font-size: 22px;
  }

  .memberStats {
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 6px;
  }

  .donut {
    width: 86px;
    height: 86px;
  }

  .paymentBody {
    grid-template-columns: 86px minmax(0, 1fr);
  }

  .legendRow {
    padding: 5px 7px;
    font-size: 12px;
  }

  .alertHint {
    min-height: 36px;
    padding: 8px;
    font-size: 12px;
  }

  .alertGrid {
    gap: 6px;
  }
}

@media (max-width: 1320px) {
  .tvStage {
    grid-template-columns: minmax(240px, 0.9fr) minmax(420px, 1.32fr) minmax(240px, 0.9fr);
  }

  .radarDeck {
    grid-template-columns: 1fr;
  }

  .radarCore {
    display: none;
  }

  .metricConstellation {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 980px) {
  .tvBoard {
    height: auto;
    min-height: 100dvh;
    overflow: auto;
  }

  .tvHeader,
  .tvStage {
    height: auto;
    grid-template-columns: 1fr;
  }

  .tvBoard {
    display: block;
  }

  .tvStage {
    grid-template-rows: none;
    grid-template-areas:
      "revenue"
      "command"
      "member"
      "service"
      "traffic"
      "tech"
      "payment"
      "alert";
  }

  .heroTicker,
  .clockBox {
    text-align: left;
  }

  .radarDeck,
  .paymentBody,
  .memberSplit {
    grid-template-columns: 1fr;
  }

  .trafficBody {
    grid-template-columns: 1fr;
  }

  .hourHeat {
    min-height: 160px;
  }

  .trendLine {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    align-content: start;
  }

  .radarCore {
    display: grid;
  }

  .tvFooter {
    align-items: start;
    flex-direction: column;
    margin-top: 12px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .scanLine {
    animation: none;
  }
}
</style>
