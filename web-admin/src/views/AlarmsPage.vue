<template>
  <div class="alarmPage">
    <section class="alarmHero">
      <div>
        <div class="eyebrow">实时风险中心</div>
        <h2>报警中心</h2>
        <p>{{ roleCopy }}</p>
      </div>
      <button class="btn primary" @click="load">
        <RefreshCw :size="16" />
        刷新
      </button>
    </section>

    <div v-if="errorText" class="errorPanel">{{ errorText }}</div>

    <section class="summaryGrid">
      <button
        v-for="card in summaryCards"
        :key="card.key"
        class="summaryTile"
        :class="{ active: filter === card.key }"
        @click="filter = card.key"
      >
        <component :is="card.icon" :size="20" />
        <span>{{ card.label }}</span>
        <strong>{{ card.value }}</strong>
      </button>
    </section>

    <div class="alarmBody">
      <aside class="filterRail" aria-label="报警类型筛选">
        <button
          v-for="item in filters"
          :key="item.key"
          class="filterBtn"
          :class="{ active: filter === item.key }"
          @click="filter = item.key"
        >
          <component :is="item.icon" :size="17" />
          <span>{{ item.label }}</span>
          <b>{{ item.count }}</b>
        </button>
      </aside>

      <section class="alarmStream">
        <article v-for="alarm in filteredList" :key="alarm.id" class="alarmItem" :class="`level-${alarm.level}`">
          <div class="alarmMark">
            <component :is="typeMeta(alarm.type).icon" :size="21" />
          </div>
          <div class="alarmMain">
            <div class="alarmTop">
              <div>
                <div class="alarmTitle">{{ alarm.title }}</div>
                <div class="alarmMsg">{{ alarm.message }}</div>
              </div>
              <span class="levelPill">{{ levelLabel(alarm.level) }}</span>
            </div>

            <div class="alarmFacts">
              <span>{{ typeMeta(alarm.type).label }}</span>
              <span>{{ fmt(alarm.occurred_at) }}</span>
              <span v-if="alarm.source">{{ alarm.source }}</span>
            </div>

            <div v-if="alarm.type === 'wallet_low'" class="detailStrip">
              <span>会员：{{ alarm.member_name || alarm.phone || ('#' + alarm.member_id) }}</span>
              <span>余额 ¥{{ cents(alarm.balance_cents) }}</span>
              <span>赠送 ¥{{ cents(alarm.gift_cents) }}</span>
              <span>阈值 ¥{{ cents(alarm.threshold_cents) }}</span>
            </div>
            <div v-else-if="alarm.type === 'stock_low'" class="detailStrip">
              <span>物品：{{ alarm.item_name }}</span>
              <span>库存 {{ alarm.stock_qty }}{{ alarm.unit || '' }}</span>
              <span>预警 {{ alarm.warn_stock_qty }}{{ alarm.unit || '' }}</span>
              <span>{{ alarm.category || '未分类' }}</span>
            </div>
            <div v-else-if="alarm.type === 'server_exception'" class="detailStrip">
              <span>{{ alarm.method }}</span>
              <span>{{ alarm.path }}</span>
              <span>HTTP {{ alarm.status_code }}</span>
            </div>

            <div class="actions">
              <RouterLink v-if="alarm.type === 'wallet_low' && alarm.member_id" class="btn" :to="`/members/${alarm.member_id}/recharge`">
                充值
              </RouterLink>
              <RouterLink v-if="alarm.type === 'wallet_low' && alarm.member_id" class="btn" :to="`/members/${alarm.member_id}`">
                会员档案
              </RouterLink>
              <RouterLink v-if="alarm.type === 'stock_low'" class="btn" :to="`/inventory/movements?item_id=${alarm.item_id}`">
                库存流水
              </RouterLink>
              <RouterLink v-if="alarm.type === 'stock_low'" class="btn" to="/inventory/purchases">
                采购补货
              </RouterLink>
              <RouterLink v-if="alarm.type === 'server_exception'" class="btn" to="/system/oplogs">
                查看日志
              </RouterLink>
            </div>
          </div>
        </article>

        <div v-if="!filteredList.length" class="emptyState">
          <CircleCheckBig :size="32" />
          <strong>当前范围没有报警</strong>
          <span>刷新后仍为空，说明这个角色可见的风险项暂时都很安静。</span>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { AlertTriangle, BellRing, Boxes, CircleCheckBig, RefreshCw, ServerCrash, WalletCards } from '@lucide/vue'
import { api } from '../services/api'
import { getUser } from '../services/auth'

const list = ref([])
const summary = ref({ total: 0, by_type: {}, by_level: {} })
const thresholds = ref({})
const filter = ref('all')
const errorText = ref('')
const user = getUser()

const typeMap = {
  wallet_low: { label: '储值预警', icon: WalletCards },
  stock_low: { label: '库存不足', icon: Boxes },
  server_exception: { label: '服务器异常', icon: ServerCrash },
}

const roleCopy = computed(() => {
  const role = user?.role_code || ''
  if (role === 'owner') return '老板可查看服务器异常和库存不足报警。'
  if (role === 'manager') return '店长可查看用户储值预警和库存不足报警。'
  if (role === 'technician') return '技师可查看自己服务过的用户储值预警。'
  return '按当前账号权限展示可处理的报警。'
})

const summaryCards = computed(() => [
  { key: 'all', label: '全部报警', value: summary.value.total || 0, icon: BellRing },
  { key: 'critical', label: '紧急', value: summary.value.by_level?.critical || 0, icon: AlertTriangle },
  { key: 'high', label: '高风险', value: summary.value.by_level?.high || 0, icon: AlertTriangle },
  { key: 'medium', label: '中风险', value: summary.value.by_level?.medium || 0, icon: CircleCheckBig },
])

const filters = computed(() => [
  { key: 'all', label: '全部', icon: BellRing, count: summary.value.total || 0 },
  { key: 'wallet_low', label: '用户储值预警', icon: WalletCards, count: summary.value.by_type?.wallet_low || 0 },
  { key: 'stock_low', label: '库存不足报警', icon: Boxes, count: summary.value.by_type?.stock_low || 0 },
  { key: 'server_exception', label: '服务器异常报警', icon: ServerCrash, count: summary.value.by_type?.server_exception || 0 },
])

const filteredList = computed(() => {
  if (filter.value === 'all') return list.value
  if (['critical', 'high', 'medium'].includes(filter.value)) {
    return list.value.filter((x) => x.level === filter.value)
  }
  return list.value.filter((x) => x.type === filter.value)
})

function typeMeta(type) {
  return typeMap[type] || { label: '报警', icon: BellRing }
}

function cents(v) {
  return ((Number(v || 0)) / 100).toFixed(2)
}

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

function levelLabel(level) {
  return ({ critical: '紧急', high: '高风险', medium: '中风险', low: '低风险' })[level] || '提醒'
}

async function load() {
  errorText.value = ''
  try {
    const data = (await api.get('/alarms')) || {}
    list.value = data.list || []
    summary.value = data.summary || { total: list.value.length, by_type: {}, by_level: {} }
    thresholds.value = data.thresholds || {}
  } catch (err) {
    errorText.value = err?.message || '报警数据加载失败'
  }
}

onMounted(load)
</script>

<style scoped>
.alarmPage {
  display: grid;
  gap: 14px;
}

.alarmHero {
  min-height: 132px;
  padding: 22px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background:
    linear-gradient(135deg, rgba(12, 71, 61, 0.92), rgba(22, 116, 103, 0.76)),
    var(--forest);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  box-shadow: var(--shadow-card);
}

.eyebrow {
  font-size: 12px;
  font-weight: 900;
  opacity: 0.78;
}

.alarmHero h2 {
  margin: 4px 0 8px;
  font-size: 28px;
  line-height: 1.1;
}

.alarmHero p {
  margin: 0;
  max-width: 640px;
  color: rgba(255, 255, 255, 0.78);
  font-weight: 800;
}

.summaryGrid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.errorPanel {
  border: 1px solid rgba(181, 65, 52, 0.24);
  border-radius: 8px;
  background: rgba(181, 65, 52, 0.08);
  color: var(--lacquer);
  padding: 10px 12px;
  font-weight: 900;
}

.summaryTile {
  min-height: 86px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: rgba(255, 255, 252, 0.92);
  color: var(--ink);
  padding: 14px;
  display: grid;
  grid-template-columns: 26px 1fr;
  grid-template-rows: auto auto;
  gap: 5px 9px;
  text-align: left;
  cursor: pointer;
  box-shadow: 0 10px 28px rgba(18, 42, 34, 0.06);
}

.summaryTile svg {
  color: var(--jade);
}

.summaryTile span {
  color: var(--ink-soft);
  font-weight: 900;
}

.summaryTile strong {
  grid-column: 1 / -1;
  font-size: 25px;
  line-height: 1;
}

.summaryTile.active {
  border-color: rgba(12, 71, 61, 0.35);
  background: #fff;
}

.alarmBody {
  display: grid;
  grid-template-columns: 224px minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}

.filterRail {
  position: sticky;
  top: 12px;
  display: grid;
  gap: 8px;
}

.filterBtn {
  min-height: 42px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: rgba(255, 255, 252, 0.86);
  color: var(--muted-text);
  display: grid;
  grid-template-columns: 22px minmax(0, 1fr) auto;
  gap: 8px;
  align-items: center;
  padding: 0 10px;
  font-weight: 900;
  cursor: pointer;
}

.filterBtn span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.filterBtn b {
  color: var(--ink);
}

.filterBtn.active {
  color: var(--forest);
  background: rgba(12, 71, 61, 0.09);
  border-color: rgba(12, 71, 61, 0.22);
}

.alarmStream {
  display: grid;
  gap: 10px;
}

.alarmItem {
  border: 1px solid var(--line);
  border-left: 4px solid var(--brass);
  border-radius: 8px;
  background: rgba(255, 255, 252, 0.94);
  box-shadow: var(--shadow-card);
  display: grid;
  grid-template-columns: 54px minmax(0, 1fr);
  overflow: hidden;
}

.alarmItem.level-critical {
  border-left-color: var(--lacquer);
}

.alarmItem.level-high {
  border-left-color: #d97706;
}

.alarmItem.level-medium {
  border-left-color: var(--jade);
}

.alarmMark {
  display: grid;
  place-items: start center;
  padding-top: 18px;
  color: var(--forest);
  background: rgba(12, 71, 61, 0.045);
}

.alarmMain {
  min-width: 0;
  padding: 16px;
}

.alarmTop {
  display: flex;
  justify-content: space-between;
  gap: 12px;
}

.alarmTitle {
  font-weight: 900;
  font-size: 16px;
}

.alarmMsg {
  margin-top: 3px;
  color: var(--ink-soft);
  font-weight: 800;
}

.levelPill {
  height: 26px;
  padding: 0 9px;
  border-radius: 999px;
  background: rgba(181, 65, 52, 0.1);
  color: var(--lacquer);
  display: inline-flex;
  align-items: center;
  font-size: 12px;
  font-weight: 900;
  white-space: nowrap;
}

.alarmFacts,
.detailStrip,
.actions {
  margin-top: 12px;
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  align-items: center;
}

.alarmFacts span,
.detailStrip span {
  min-height: 28px;
  padding: 5px 9px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: rgba(246, 248, 244, 0.72);
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 850;
}

.detailStrip span {
  color: var(--ink);
}

.emptyState {
  min-height: 220px;
  border: 1px dashed var(--line-strong);
  border-radius: 8px;
  color: var(--ink-soft);
  display: grid;
  place-items: center;
  align-content: center;
  gap: 8px;
  background: rgba(255, 255, 252, 0.62);
  font-weight: 850;
}

.emptyState strong {
  color: var(--ink);
  font-size: 16px;
}

@media (max-width: 1080px) {
  .summaryGrid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .alarmBody {
    grid-template-columns: 1fr;
  }

  .filterRail {
    position: static;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 680px) {
  .alarmHero,
  .alarmTop {
    align-items: stretch;
    flex-direction: column;
  }

  .summaryGrid,
  .filterRail {
    grid-template-columns: 1fr;
  }

  .alarmItem {
    grid-template-columns: 1fr;
  }

  .alarmMark {
    display: none;
  }
}
</style>
