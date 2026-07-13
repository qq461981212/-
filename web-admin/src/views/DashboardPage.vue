<template>
  <div class="dashboard">
    <section class="commandHero">
      <div class="heroCopy">
        <div class="eyebrow">LASH STUDIO COMMAND CENTER</div>
        <h2>门店经营驾驶舱</h2>
        <p>今天看预约、完成服务和沉睡客户，近 30 天看项目热度、技师服务量和会员结构。店长打开这一页，就知道下一步该盯哪里。</p>
        <div class="heroActions">
          <RouterLink class="btn primary" to="/orders/new">
            <ReceiptText :size="17" />
            <span>开单收银</span>
          </RouterLink>
          <RouterLink class="btn" to="/base/appointments">
            <CalendarDays :size="17" />
            <span>预约管理</span>
          </RouterLink>
          <button class="btn" @click="loadAll">
            <RefreshCw :size="17" />
            <span>刷新数据</span>
          </button>
        </div>
      </div>

      <div class="heroLedger">
        <div class="heroLedgerTop">
          <span>{{ today }}</span>
          <span class="liveDot" :class="{ bad: health !== 'ok' }">{{ health === 'ok' ? '在线' : '异常' }}</span>
        </div>
        <div class="heroMoney">¥{{ money(todayRevenueCents) }}</div>
        <div class="heroMeta">
          <span>{{ ov.service_records_count || 0 }} 次服务</span>
          <span>{{ ov.orders_count || 0 }} 笔收银 · 客单 ¥{{ money(avgTicketCents) }}</span>
        </div>
        <div class="paceTrack">
          <div class="paceFill" :style="{ width: progressWidth(paceRate) }"></div>
        </div>
        <div class="heroMeta mutedLine">相对近 7 日日均：{{ percent(paceRate) }}</div>
      </div>
    </section>

    <section class="metricGrid">
      <div v-for="m in metrics" :key="m.label" class="metricCard" :class="{ primary: m.primary }">
        <div class="metricIcon">
          <component :is="m.icon" :size="20" />
        </div>
        <div class="metricLabel">{{ m.label }}</div>
        <div class="metricValue">{{ m.value }}</div>
        <div class="metricHint">{{ m.hint }}</div>
      </div>
    </section>

    <section class="mainGrid">
      <div class="leftStack">
        <section class="glassPanel trendPanel">
          <div class="panelHead">
            <div>
              <div class="sectionKicker">7 DAY PULSE</div>
              <div class="panelTitle">近 7 天营收脉搏</div>
            </div>
            <div class="panelStat">日均 ¥{{ money(avg7Cents) }}</div>
          </div>
          <div class="trendBars">
            <div v-for="d in dailyTrend" :key="d.date" class="trendDay">
              <div class="barWrap">
                <div class="barFill" :style="{ height: barHeight(d.income, maxDailyIncome) }"></div>
              </div>
              <div class="barValue">¥{{ shortMoney(d.income) }}</div>
              <div class="barLabel">{{ dayLabel(d.date) }}</div>
            </div>
          </div>
        </section>

        <section class="glassPanel funnelPanel">
          <div class="panelHead">
            <div>
              <div class="sectionKicker">TODAY FLOW</div>
              <div class="panelTitle">今日到店转化链路</div>
            </div>
              <div class="panelStat">{{ ov.appointments_count || 0 }} 个预约</div>
            </div>
            <div class="funnel">
              <div class="funnelStep">
                <span>预约</span>
                <strong>{{ ov.appointments_count || 0 }}</strong>
              </div>
              <div class="funnelLine"></div>
              <div class="funnelStep">
              <span>完成服务</span>
              <strong>{{ ov.completed_services_count || 0 }}</strong>
              </div>
              <div class="funnelLine"></div>
              <div class="funnelStep">
              <span>新增会员</span>
              <strong>{{ ov.new_members_count || 0 }}</strong>
            </div>
            <div class="funnelLine"></div>
            <div class="funnelStep">
              <span>复购客</span>
              <strong>{{ kpis.returning_customers || 0 }}</strong>
            </div>
          </div>
        </section>

        <section class="splitGrid">
          <div class="glassPanel">
            <div class="panelHead">
              <div>
                <div class="sectionKicker">PAYMENT MIX</div>
                <div class="panelTitle">今日支付占比</div>
              </div>
              <div class="panelStat">¥{{ money(paymentTotalCents) }}</div>
            </div>
            <div class="paymentViz">
              <div class="donut" :style="{ background: paymentConic }">
                <div>
                  <strong>{{ payShare.length || 0 }}</strong>
                  <span>方式</span>
                </div>
              </div>
              <div class="legendList">
                <div v-for="p in payShareTop" :key="p.method" class="legendRow">
                  <span class="legendDot" :style="{ background: methodColor(p.method) }"></span>
                  <span>{{ methodText(p.method) }}</span>
                  <strong>{{ percent(p.ratio) }}</strong>
                </div>
                <div v-if="!payShareTop.length" class="emptyText">暂无支付数据</div>
              </div>
            </div>
          </div>

          <div class="glassPanel">
            <div class="panelHead">
              <div>
                <div class="sectionKicker">BUSY HOURS</div>
                <div class="panelTitle">今日时段客流</div>
              </div>
              <div class="panelStat">{{ peakHourText }}</div>
            </div>
            <div class="hourBars">
              <div v-for="h in displayHours" :key="h.hour" class="hourRow">
                <span>{{ hourText(h.hour) }}</span>
                <div class="hourTrack">
                  <div class="hourFill" :style="{ width: barWidth(h.order_count, maxHourOrders) }"></div>
                </div>
                <strong>{{ h.order_count }}</strong>
              </div>
            </div>
          </div>
        </section>

        <section class="splitGrid">
          <div class="glassPanel">
            <div class="panelHead">
              <div>
                <div class="sectionKicker">SERVICE RANKING</div>
                <div class="panelTitle">近 30 天项目排行</div>
              </div>
              <RouterLink class="miniLink" to="/analytics">详情</RouterLink>
            </div>
            <div class="rankList">
              <div v-for="(r, idx) in topServicesTop" :key="r.service_item_id || idx" class="rankRow">
                <span class="rankNo">{{ idx + 1 }}</span>
                <div class="rankMain">
                  <strong>{{ r.service_name || ('项目 #' + r.service_item_id) }}</strong>
                  <div class="rankMeta">
                    {{ r.qty || 0 }} 次<span v-if="r.avg_duration"> · 均时 {{ Math.round(r.avg_duration) }} 分钟</span>
                  </div>
                  <div class="rankTrack"><span :style="{ width: barWidth(r.pay_cents, maxServicePay) }"></span></div>
                </div>
                <div class="rankValue">¥{{ shortMoney(r.pay_cents) }}</div>
              </div>
              <div v-if="!topServicesTop.length" class="emptyText">暂无项目数据</div>
            </div>
          </div>

          <div class="glassPanel">
            <div class="panelHead">
              <div>
                <div class="sectionKicker">TECHNICIAN BOARD</div>
                <div class="panelTitle">近 30 天技师表现</div>
              </div>
              <RouterLink class="miniLink" to="/finance/reports">报表</RouterLink>
            </div>
            <div class="rankList">
              <div v-for="(r, idx) in topTechsTop" :key="r.technician_id || idx" class="rankRow tech">
                <span class="rankNo">{{ idx + 1 }}</span>
                <div class="rankMain">
                  <strong>{{ r.technician_name || ('技师 #' + r.technician_id) }}</strong>
                  <div class="rankMeta">{{ r.service_count || r.order_count || 0 }} 次 · ¥{{ shortMoney(r.pay_cents) }}</div>
                </div>
                <div class="rankValue">{{ percent(r.pay_cents / (maxTechPay || 1)) }}</div>
              </div>
              <div v-if="!topTechsTop.length" class="emptyText">暂无技师数据</div>
            </div>
          </div>
        </section>
      </div>

      <aside class="rightRail">
        <section class="glassPanel insightPanel">
          <div class="sectionKicker">NEXT BEST ACTION</div>
          <div class="panelTitle">今日行动建议</div>
          <div class="adviceList">
            <div v-for="a in advices" :key="a.title" class="advice">
              <component :is="a.icon" :size="18" />
              <div>
                <strong>{{ a.title }}</strong>
                <span>{{ a.text }}</span>
              </div>
            </div>
          </div>
        </section>

        <section class="glassPanel memberPanel">
          <div class="sectionKicker">MEMBER HEALTH</div>
          <div class="panelTitle">近 7 天会员健康度</div>
          <div class="ringWrap">
            <div class="scoreRing" :style="{ background: scoreConic }">
              <div>
                <strong>{{ Math.round((kpis.repeat_rate || 0) * 100) }}</strong>
                <span>复购分</span>
              </div>
            </div>
          </div>
          <div class="sideStats">
            <div><span>新客</span><strong>{{ kpis.new_customers || 0 }}</strong></div>
            <div><span>复购客</span><strong>{{ kpis.returning_customers || 0 }}</strong></div>
            <div><span>消费会员</span><strong>{{ kpis.customers_total || 0 }}</strong></div>
          </div>
        </section>

        <section class="glassPanel cashPanel">
          <div class="sectionKicker">CASH CHECK</div>
          <div class="panelTitle">现金口径核对</div>
          <div class="kv"><span>现金订单</span><strong>¥{{ money(ov.cash_orders_income_cents) }}</strong></div>
          <div class="kv"><span>台账收入</span><strong>¥{{ money(ov.cash_ledger_income_cents) }}</strong></div>
          <div class="kv"><span>台账支出</span><strong>¥{{ money(ov.cash_ledger_expense_cents) }}</strong></div>
          <div class="kv danger"><span>退款</span><strong>¥{{ money(ov.refund_cents) }}</strong></div>
        </section>
      </aside>
    </section>

    <div v-if="loadError" class="loadError">{{ loadError }}</div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import {
  AlertTriangle,
  BarChart3,
  BellRing,
  CalendarDays,
  Clock,
  ReceiptText,
  RefreshCw,
  Scissors,
  Sparkles,
  TrendingUp,
  Users,
  Wallet,
} from '@lucide/vue'
import { api } from '../services/api'

const health = ref('unknown')
const today = ref(localDate())
const ov = ref({})
const kStart = ref(localDate(-6))
const kEnd = ref(localDate())
const kpis = ref({})
const payShare = ref([])
const hourly = ref([])
const topServices = ref([])
const topTechs = ref([])
const dailyTrend = ref([])
const loadError = ref('')

function localDate(offset = 0) {
  const d = new Date()
  d.setDate(d.getDate() + offset)
  d.setMinutes(d.getMinutes() - d.getTimezoneOffset())
  return d.toISOString().slice(0, 10)
}

function money(cents = 0) {
  return ((Number(cents || 0)) / 100).toFixed(2)
}

function shortMoney(cents = 0) {
  const yuan = Number(cents || 0) / 100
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
  if (!max) return '4%'
  return `${Math.max(value > 0 ? 10 : 4, Math.min(100, (Number(value || 0) / max) * 100))}%`
}

function dayLabel(date) {
  return String(date || '').slice(5)
}

function hourText(hour) {
  return `${String(hour).padStart(2, '0')}:00`
}

function methodText(method) {
  const map = { cash: '现金', wechat: '微信', alipay: '支付宝', bank: '银行卡', balance: '余额', other: '其他' }
  return map[method] || method || '-'
}

const methodColors = {
  cash: '#c3a15b',
  wechat: '#6f9084',
  alipay: '#5d7ec9',
  bank: '#bf526d',
  balance: '#7c3045',
  other: '#a98c98',
}

function methodColor(method) {
  return methodColors[method] || '#a98c98'
}

function daysBetween(start, end) {
  const s = new Date(`${start}T00:00:00`)
  const e = new Date(`${end}T00:00:00`)
  return Math.max(1, Math.round((e - s) / 86400000) + 1)
}

async function loadKpis() {
  kpis.value = (await api.get('/dashboard/kpis', { params: { start: kStart.value, end: kEnd.value } })) || {}
}

async function loadTrend() {
  const days = Array.from({ length: 7 }, (_, i) => localDate(i - 6))
  const rows = await Promise.all(
    days.map(async (date) => {
      try {
        const row = await api.get('/dashboard/overview', { params: { date } })
        return { date, income: row?.service_income_cents || row?.orders_income_cents || 0, orders: row?.service_records_count || row?.orders_count || 0 }
      } catch {
        return { date, income: 0, orders: 0 }
      }
    }),
  )
  dailyTrend.value = rows
}

async function loadAll() {
  loadError.value = ''
  today.value = localDate()
  kStart.value = localDate(-6)
  kEnd.value = localDate()
  try {
    const r = await fetch('/healthz')
    health.value = r.ok ? 'ok' : 'bad'
  } catch {
    health.value = 'bad'
  }

  try {
    const start30 = localDate(-29)
    const [overview, ps, hf, ts, tt] = await Promise.all([
      api.get('/dashboard/overview', { params: { date: today.value } }),
      api.get('/analytics/payment_share', { params: { date: today.value } }),
      api.get('/analytics/hourly_flow', { params: { date: today.value } }),
      api.get('/analytics/top_services', { params: { start: start30, end: today.value, limit: 8 } }),
      api.get('/analytics/top_technicians', { params: { start: start30, end: today.value, limit: 8 } }),
      loadKpis(),
      loadTrend(),
    ])
    ov.value = overview || {}
    payShare.value = ps?.list || []
    hourly.value = hf?.list || []
    topServices.value = ts?.list || []
    topTechs.value = tt?.list || []
  } catch (err) {
    loadError.value = err?.message || '数据加载失败'
  }
}

const rangeDays = computed(() => daysBetween(kStart.value, kEnd.value))
const rangeRevenueCents = computed(() => kpis.value.service_income_cents || kpis.value.orders_income_cents || 0)
const todayRevenueCents = computed(() => ov.value.service_income_cents || ov.value.orders_income_cents || 0)
const todayWorkCount = computed(() => ov.value.service_records_count || ov.value.orders_count || 0)
const avg7Cents = computed(() => Math.round(rangeRevenueCents.value / rangeDays.value))
const avgTicketCents = computed(() => {
  const count = todayWorkCount.value
  return count ? Math.round(todayRevenueCents.value / count) : 0
})
const paceRate = computed(() => {
  if (!avg7Cents.value) return 0
  return todayRevenueCents.value / avg7Cents.value
})
const cashNetCents = computed(() => (ov.value.cash_ledger_income_cents || 0) - (ov.value.cash_ledger_expense_cents || 0))
const paymentTotalCents = computed(() => payShare.value.reduce((sum, r) => sum + Number(r.amount_cents || 0), 0))
const payShareTop = computed(() => payShare.value.slice(0, 5))
const paymentConic = computed(() => {
  if (!payShare.value.length || !paymentTotalCents.value) return 'conic-gradient(rgba(255,255,255,.18) 0 100%)'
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
const scoreConic = computed(() => `conic-gradient(var(--rose) 0 ${Math.round((kpis.value.repeat_rate || 0) * 100)}%, rgba(91,37,53,.12) 0 100%)`)
const maxDailyIncome = computed(() => Math.max(1, ...dailyTrend.value.map((d) => Number(d.income || 0))))
const displayHours = computed(() => hourly.value.filter((h) => h.hour >= 9 && h.hour <= 22))
const maxHourOrders = computed(() => Math.max(1, ...displayHours.value.map((h) => Number(h.order_count || 0))))
const peakHour = computed(() => [...displayHours.value].sort((a, b) => (b.order_count || 0) - (a.order_count || 0))[0])
const peakHourText = computed(() => (peakHour.value?.order_count ? `${hourText(peakHour.value.hour)} 高峰` : '等待数据'))
const topServicesTop = computed(() => topServices.value.slice(0, 5))
const topTechsTop = computed(() => topTechs.value.slice(0, 5))
const maxServicePay = computed(() => Math.max(1, ...topServicesTop.value.map((r) => Number(r.pay_cents || 0))))
const maxTechPay = computed(() => Math.max(1, ...topTechsTop.value.map((r) => Number(r.pay_cents || 0))))

const metrics = computed(() => [
  {
    label: '今日营业额',
    value: `¥${money(todayRevenueCents.value)}`,
    hint: `${ov.value.completed_services_count || 0} 次完成 · ${ov.value.orders_count || 0} 笔收银`,
    icon: Wallet,
    primary: true,
  },
  {
    label: '今日预约',
    value: `${ov.value.appointments_count || 0}`,
    hint: `${ov.value.appointments_pending_count || 0} 待确认 · ${ov.value.appointments_confirmed_count || 0} 已确认`,
    icon: CalendarDays,
  },
  {
    label: '完成服务',
    value: `${ov.value.completed_services_count || 0}`,
    hint: `平均耗时 ${Math.round(ov.value.avg_service_duration_mins || 0) || 0} 分钟`,
    icon: Scissors,
  },
  {
    label: '沉睡客户',
    value: `${ov.value.dormant_customers_count || 0}`,
    hint: `≥ ${ov.value.dormant_days || 30} 天未到店`,
    icon: Users,
  },
])

const advices = computed(() => {
  const list = []
  if ((ov.value.pending_orders_count || 0) > 0) {
    list.push({ icon: BellRing, title: '先处理挂单', text: `还有 ${ov.value.pending_orders_count} 笔挂单，收款后经营数据会更准确。` })
  }
  if ((ov.value.appointments_count || 0) > (ov.value.completed_services_count || 0)) {
    list.push({ icon: Clock, title: '盯住预约到店', text: '今日预约数高于完成服务数，适合检查待确认、未到店和待记录服务。' })
  }
  if ((kpis.value.repeat_rate || 0) < 0.45) {
    list.push({ icon: Users, title: '加强老客回访', text: '近 7 天复购率偏低，可以去活动运营生成沉睡唤醒名单。' })
  }
  if ((ov.value.dormant_customers_count || 0) > 0) {
    list.push({ icon: TrendingUp, title: '唤醒沉睡客户', text: `当前有 ${ov.value.dormant_customers_count} 位客户超过 ${ov.value.dormant_days || 30} 天未到店。` })
  }
  if ((ov.value.refund_count || 0) > 0) {
    list.push({ icon: AlertTriangle, title: '复盘退款原因', text: `今日有 ${ov.value.refund_count} 笔退款，建议查看订单备注和技师沟通记录。` })
  }
  if (!list.length) {
    list.push({ icon: Sparkles, title: '经营状态平稳', text: '今日没有明显风险，适合关注项目排行和高峰时段排班。' })
  }
  list.push({ icon: Scissors, title: '复制爆款项目', text: topServicesTop.value[0]?.service_name ? `“${topServicesTop.value[0].service_name}”近 30 天表现最好，可放到顾客端首页推荐。` : '项目数据累计后，可把高频项目放到顾客端重点推荐。' })
  return list.slice(0, 5)
})

onMounted(loadAll)
</script>

<style scoped>
.dashboard {
  display: grid;
  gap: 18px;
  animation: riseIn 420ms ease both;
}

.commandHero,
.glassPanel,
.metricCard {
  position: relative;
  overflow: hidden;
  border: 1px solid rgba(91, 37, 53, 0.13);
  border-radius: 8px;
  box-shadow: var(--shadow-card);
}

.commandHero {
  min-height: 260px;
  padding: 28px;
  color: #fff;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(280px, 330px);
  gap: 24px;
  align-items: end;
  background:
    linear-gradient(45deg, transparent 0 64%, rgba(255, 255, 255, 0.14) 64% 65%, transparent 65%),
    linear-gradient(135deg, #2f2028 0%, #7c3045 56%, #bf526d 112%);
  box-shadow: var(--shadow-float);
}

.commandHero::before {
  content: "";
  position: absolute;
  inset: 14px;
  border: 1px solid rgba(255, 255, 255, 0.18);
  border-radius: 8px;
  pointer-events: none;
}

.heroCopy,
.heroLedger {
  position: relative;
  z-index: 1;
}

.eyebrow,
.sectionKicker {
  color: rgba(195, 161, 91, 0.94);
  font-size: 12px;
  font-weight: 850;
}

.commandHero h2 {
  margin: 8px 0 10px;
  font-family: var(--font-display);
  font-size: 50px;
  line-height: 1.03;
  font-weight: 700;
}

.commandHero p {
  max-width: 720px;
  margin: 0;
  color: rgba(255, 255, 255, 0.76);
  font-weight: 650;
}

.heroActions {
  margin-top: 20px;
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.heroLedger {
  padding: 18px;
  border: 1px solid rgba(255, 255, 255, 0.18);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.12);
  backdrop-filter: blur(14px);
}

.heroLedgerTop,
.heroMeta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  color: rgba(255, 255, 255, 0.72);
  font-weight: 800;
}

.liveDot {
  border: 1px solid rgba(128, 214, 174, 0.35);
  border-radius: 999px;
  padding: 2px 8px;
  color: #b8f0d1;
}

.liveDot.bad {
  border-color: rgba(224, 105, 119, 0.38);
  color: #ffc2c8;
}

.heroMoney {
  margin: 14px 0 8px;
  font-family: var(--font-display);
  font-size: 42px;
  font-weight: 700;
  line-height: 1;
}

.paceTrack {
  height: 8px;
  margin: 14px 0 8px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.16);
  overflow: hidden;
}

.paceFill {
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, #f7d98f, #fff2c3);
}

.mutedLine {
  justify-content: flex-start;
}

.metricGrid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.metricCard {
  min-height: 150px;
  padding: 18px;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.95), rgba(255, 248, 250, 0.88));
}

.metricCard.primary {
  color: #fff;
  background: linear-gradient(145deg, #7c3045 0%, #bf526d 82%, #c3a15b 148%);
}

.metricIcon {
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  border-radius: 8px;
  color: var(--rose-deep);
  background: rgba(191, 82, 109, 0.1);
}

.metricCard.primary .metricIcon {
  color: #fff;
  background: rgba(255, 255, 255, 0.14);
}

.metricLabel {
  margin-top: 12px;
  color: var(--muted-text);
  font-weight: 800;
}

.metricCard.primary .metricLabel,
.metricCard.primary .metricHint {
  color: rgba(255, 255, 255, 0.74);
}

.metricValue {
  margin-top: 6px;
  font-family: var(--font-display);
  font-size: 31px;
  line-height: 1;
  font-weight: 700;
  color: var(--plum);
}

.metricCard.primary .metricValue {
  color: #fff;
}

.metricHint {
  margin-top: 11px;
  color: var(--subtle-text);
  font-size: 12px;
  font-weight: 720;
}

.mainGrid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(286px, 330px);
  gap: 18px;
  align-items: start;
}

.leftStack,
.rightRail {
  display: grid;
  gap: 18px;
  min-width: 0;
}

.glassPanel {
  padding: 18px;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.95), rgba(255, 250, 251, 0.9));
}

.panelHead {
  display: flex;
  justify-content: space-between;
  align-items: start;
  gap: 14px;
  margin-bottom: 16px;
}

.panelTitle {
  margin-top: 4px;
  color: var(--plum);
  font-family: var(--font-display);
  font-size: 22px;
  font-weight: 700;
  line-height: 1.16;
}

.panelStat,
.miniLink {
  color: var(--rose-deep);
  font-weight: 850;
}

.miniLink {
  border-bottom: 1px solid rgba(191, 82, 109, 0.32);
}

.trendBars {
  height: 230px;
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 12px;
  align-items: end;
}

.trendDay {
  min-width: 0;
  display: grid;
  gap: 6px;
  text-align: center;
}

.barWrap {
  height: 158px;
  display: flex;
  align-items: end;
  border-radius: 8px;
  background: rgba(91, 37, 53, 0.06);
  overflow: hidden;
}

.barFill {
  width: 100%;
  border-radius: 8px 8px 0 0;
  background: linear-gradient(180deg, #bf526d, #7c3045);
  transition: height 280ms ease;
}

.barValue {
  color: var(--ink);
  font-weight: 850;
  font-size: 12px;
}

.barLabel {
  color: var(--subtle-text);
  font-weight: 760;
  font-size: 12px;
}

.funnel {
  min-height: 112px;
  display: grid;
  grid-template-columns: 1fr 34px 1fr 34px 1fr 34px 1fr;
  align-items: center;
  gap: 8px;
}

.funnelStep {
  min-height: 92px;
  display: grid;
  place-items: center;
  border: 1px solid rgba(91, 37, 53, 0.12);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.68);
}

.funnelStep span {
  color: var(--muted-text);
  font-weight: 780;
}

.funnelStep strong {
  font-family: var(--font-display);
  font-size: 29px;
  color: var(--rose-deep);
}

.funnelLine {
  height: 2px;
  background: linear-gradient(90deg, rgba(191, 82, 109, 0.15), rgba(191, 82, 109, 0.55));
}

.splitGrid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 18px;
}

.paymentViz {
  display: grid;
  grid-template-columns: 148px minmax(0, 1fr);
  gap: 16px;
  align-items: center;
}

.donut,
.scoreRing {
  border-radius: 50%;
  display: grid;
  place-items: center;
}

.donut {
  width: 148px;
  height: 148px;
}

.donut > div,
.scoreRing > div {
  width: 70%;
  height: 70%;
  border-radius: 50%;
  display: grid;
  place-items: center;
  align-content: center;
  background: #fffafb;
  box-shadow: 0 0 0 1px rgba(91, 37, 53, 0.1);
}

.donut strong,
.scoreRing strong {
  font-family: var(--font-display);
  font-size: 28px;
  line-height: 1;
  color: var(--plum);
}

.donut span,
.scoreRing span {
  margin-top: 3px;
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 800;
}

.legendList,
.hourBars,
.rankList,
.adviceList,
.sideStats {
  display: grid;
  gap: 10px;
}

.legendRow,
.hourRow,
.rankRow,
.kv {
  display: grid;
  align-items: center;
  gap: 10px;
}

.legendRow {
  grid-template-columns: auto minmax(0, 1fr) auto;
  color: var(--ink-soft);
  font-weight: 780;
}

.legendDot {
  width: 10px;
  height: 10px;
  border-radius: 999px;
}

.hourRow {
  grid-template-columns: 52px minmax(0, 1fr) 34px;
  color: var(--ink-soft);
  font-size: 13px;
  font-weight: 800;
}

.hourTrack,
.rankTrack {
  height: 8px;
  border-radius: 999px;
  background: rgba(91, 37, 53, 0.08);
  overflow: hidden;
}

.hourFill,
.rankTrack span {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, #bf526d, #c3a15b);
}

.rankRow {
  grid-template-columns: 30px minmax(0, 1fr) auto;
  padding: 10px 0;
  border-bottom: 1px solid rgba(91, 37, 53, 0.09);
}

.rankRow:last-child {
  border-bottom: 0;
}

.rankNo {
  width: 26px;
  height: 26px;
  display: grid;
  place-items: center;
  border-radius: 8px;
  color: var(--rose-deep);
  background: rgba(191, 82, 109, 0.1);
  font-weight: 900;
}

.rankMain {
  min-width: 0;
  display: grid;
  gap: 7px;
}

.rankMain strong {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--ink);
}

.rankMeta,
.rankValue,
.emptyText {
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 760;
}

.rankValue {
  color: var(--rose-deep);
  font-weight: 850;
}

.advice {
  display: grid;
  grid-template-columns: 28px minmax(0, 1fr);
  gap: 10px;
  padding: 11px;
  border: 1px solid rgba(91, 37, 53, 0.11);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.66);
  color: var(--rose-deep);
}

.advice strong,
.advice span {
  display: block;
}

.advice strong {
  color: var(--ink);
}

.advice span {
  margin-top: 3px;
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 700;
}

.ringWrap {
  display: grid;
  place-items: center;
  padding: 10px 0 16px;
}

.scoreRing {
  width: 170px;
  height: 170px;
}

.sideStats {
  grid-template-columns: repeat(3, 1fr);
}

.sideStats div {
  padding: 10px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.68);
  text-align: center;
}

.sideStats span {
  display: block;
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 760;
}

.sideStats strong {
  display: block;
  margin-top: 4px;
  color: var(--rose-deep);
  font-family: var(--font-display);
  font-size: 22px;
}

.kv {
  grid-template-columns: minmax(0, 1fr) auto;
  padding: 11px 0;
  border-bottom: 1px dashed rgba(91, 37, 53, 0.16);
}

.kv:last-child {
  border-bottom: 0;
}

.kv span {
  color: var(--muted-text);
  font-weight: 780;
}

.kv strong {
  color: var(--ink);
}

.kv.danger strong {
  color: var(--rose-deep);
}

.loadError {
  padding: 12px 14px;
  border-radius: 8px;
  background: rgba(191, 82, 109, 0.1);
  color: var(--rose-deep);
  font-weight: 850;
}

@keyframes riseIn {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (max-width: 1280px) {
  .commandHero,
  .mainGrid {
    grid-template-columns: 1fr;
  }

  .rightRail {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 980px) {
  .commandHero h2 {
    font-size: 40px;
  }

  .metricGrid,
  .splitGrid,
  .rightRail {
    grid-template-columns: 1fr 1fr;
  }

  .paymentViz {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 680px) {
  .commandHero,
  .glassPanel,
  .metricCard {
    padding: 16px;
  }

  .metricGrid,
  .splitGrid,
  .rightRail {
    grid-template-columns: 1fr;
  }

  .commandHero h2 {
    font-size: 32px;
  }

  .trendBars {
    gap: 6px;
  }

  .funnel {
    grid-template-columns: 1fr;
  }

  .funnelLine {
    height: 18px;
    width: 2px;
    justify-self: center;
  }
}
</style>
