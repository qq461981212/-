<template>
  <div class="remindersPage">
    <div class="topbar remindersTopbar">
      <div class="titleBlock">
        <div class="h">提醒关怀</div>
        <div class="subline">生日 · 到期 · 沉睡客户</div>
      </div>
      <div class="toolbar">
        <input v-model="date" class="input dateInput" type="date" @keyup.enter="load" />
        <input v-model="days" class="input smallInput" inputmode="numeric" placeholder="天数" @keyup.enter="load" />
        <input
          v-model="dormantDaysText"
          class="input dormantInput"
          inputmode="numeric"
          placeholder="沉睡天数"
          @keyup.enter="saveDormant"
        />
        <button class="btn" :disabled="loading" title="查询" @click="load">
          <RefreshCw :size="16" />
          <span>查询</span>
        </button>
        <button class="btn primary" :disabled="savingRule" @click="saveDormant">
          <Save :size="16" />
          <span>保存规则</span>
        </button>
      </div>
    </div>

    <section class="metricStrip" aria-label="提醒指标">
      <div class="metric">
        <span>生日</span>
        <strong>{{ summary.birthdays }}</strong>
      </div>
      <div class="metric">
        <span>套餐到期</span>
        <strong>{{ summary.packages }}</strong>
      </div>
      <div class="metric">
        <span>卡券到期</span>
        <strong>{{ summary.coupons }}</strong>
      </div>
      <div class="metric">
        <span>沉睡客户</span>
        <strong>{{ summary.dormant }}</strong>
      </div>
    </section>

    <section class="reminderGrid">
      <div v-for="section in sections" :key="section.key" class="sectionPanel">
        <div class="sectionHead">
          <div class="sectionTitle">
            <component :is="section.icon" :size="19" />
            <div>
              <div class="h2">{{ section.title }}</div>
              <div class="sectionMeta">{{ section.meta }}</div>
            </div>
          </div>
          <button class="btn" :disabled="!section.items.length || isSending(section.key)" @click="sendBatch(section)">
            <Send :size="16" />
            <span>批量发送</span>
          </button>
        </div>

        <div class="reminderList">
          <article v-for="item in section.items" :key="section.key + '-' + itemKey(item)" class="reminderItem">
            <div class="itemMain">
              <div class="itemTop">
                <strong>{{ customerName(item) }}</strong>
                <span class="typePill" :class="`type-${section.key}`">{{ section.tag }}</span>
              </div>
              <div class="phoneLine">
                <Phone :size="14" />
                <span>{{ item.phone || '-' }}</span>
              </div>
              <div class="itemReason">{{ itemReason(section.key, item) }}</div>
              <div class="itemFacts">
                <span v-if="item.service_count">服务 {{ item.service_count }} 次</span>
                <span v-if="item.total_spend_cents">累计 {{ formatMoney(item.total_spend_cents) }}</span>
                <span v-if="item.preferences">偏好：{{ item.preferences }}</span>
                <span v-if="item.contraindications">禁忌：{{ item.contraindications }}</span>
              </div>
            </div>
            <div class="itemActions">
              <button class="btn miniBtn" :disabled="isSending(section.key, item)" @click="sendOne(section, item)">
                <Send :size="15" />
                <span>发送</span>
              </button>
              <RouterLink class="btn iconBtn" :to="`/members/${item.member_id}`" title="客户档案">
                <UserRound :size="16" />
              </RouterLink>
            </div>
          </article>

          <div v-if="loading" class="emptyState">
            <RefreshCw :size="24" />
            <span>加载中</span>
          </div>
          <div v-else-if="!section.items.length" class="emptyState">
            <component :is="section.icon" :size="24" />
            <span>暂无{{ section.title }}</span>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { Bell, Cake, Gift, PackageCheck, Phone, RefreshCw, Save, Send, UserRound, UsersRound } from '@lucide/vue'
import { api } from '../../services/api'

const date = ref(new Date().toISOString().slice(0, 10))
const days = ref('7')
const dormantDaysText = ref('30')
const loading = ref(false)
const savingRule = ref(false)
const sending = ref('')
const data = ref({
  birthdays: [],
  packages_expiring: [],
  coupons_expiring: [],
  dormant: [],
  dormant_days: 30,
  range: null,
})

const summary = computed(() => ({
  birthdays: data.value.birthdays?.length || 0,
  packages: data.value.packages_expiring?.length || 0,
  coupons: data.value.coupons_expiring?.length || 0,
  dormant: data.value.dormant?.length || 0,
}))

const sections = computed(() => [
  {
    key: 'birthday',
    title: '生日提醒',
    tag: '生日',
    icon: Cake,
    meta: `${rangeText.value} · ${summary.value.birthdays} 位客户`,
    items: data.value.birthdays || [],
  },
  {
    key: 'package_expiring',
    title: '套餐到期',
    tag: '套餐',
    icon: PackageCheck,
    meta: `${rangeText.value} · ${summary.value.packages} 份资产`,
    items: data.value.packages_expiring || [],
  },
  {
    key: 'coupon_expiring',
    title: '卡券到期',
    tag: '卡券',
    icon: Gift,
    meta: `${rangeText.value} · ${summary.value.coupons} 张卡券`,
    items: data.value.coupons_expiring || [],
  },
  {
    key: 'dormant',
    title: '沉睡客户',
    tag: '沉睡',
    icon: UsersRound,
    meta: `≥ ${dormantDaysText.value || 30} 天未到店 · ${summary.value.dormant} 位客户`,
    items: data.value.dormant || [],
  },
])

const rangeText = computed(() => {
  const range = data.value.range
  if (!range?.start || !range?.end) return `${date.value} 起 ${days.value || 7} 天`
  return `${range.start} 至 ${range.end}`
})

function itemKey(item) {
  return item.id || `${item.member_id}-${item.date || item.expires_at || item.last_at || ''}`
}

function isSending(sectionKey, item = null) {
  if (!sending.value) return false
  if (!item) return sending.value === `${sectionKey}:batch`
  return sending.value === `${sectionKey}:${itemKey(item)}`
}

function customerName(item) {
  return item.name || `#${item.member_id}`
}

function fmtDate(value) {
  if (!value) return '-'
  return String(value).replace('T', ' ').slice(0, 10)
}

function formatMoney(cents) {
  return `¥${((Number(cents) || 0) / 100).toFixed(0)}`
}

function couponValue(item) {
  if (item.coupon_type === 'amount') return `${formatMoney(item.amount_cents)} 立减`
  if (item.coupon_type === 'discount' && item.discount_rate) return `${(Number(item.discount_rate) * 10).toFixed(1)} 折`
  return '卡券'
}

function itemReason(type, item) {
  if (type === 'birthday') return `${fmtDate(item.date)} 生日，适合发送生日关怀`
  if (type === 'package_expiring') {
    return `${item.product_name || `套餐 #${item.product_id}`} 将于 ${fmtDate(item.expires_at)} 到期，剩余 ${item.remaining_times || 0}/${item.total_times || 0} 次`
  }
  if (type === 'coupon_expiring') return `${item.template_name || `卡券 #${item.template_id}`} 将于 ${fmtDate(item.expires_at)} 到期，${couponValue(item)}`
  return `${item.days || 0} 天未到店，上次到店 ${fmtDate(item.last_at)}`
}

function notificationPayload(type, item) {
  const titleMap = {
    birthday: '生日关怀',
    package_expiring: '套餐到期提醒',
    coupon_expiring: '卡券到期提醒',
    dormant: '久未到店提醒',
  }
  return {
    kind: type === 'package_expiring' || type === 'coupon_expiring' ? 'expiring' : type,
    member_id: item.member_id,
    target: item.phone || '',
    title: titleMap[type] || '客户关怀',
    payload: {
      type,
      member_id: item.member_id,
      name: item.name,
      phone: item.phone,
      date: item.date,
      expires_at: item.expires_at,
      last_at: item.last_at,
      days: item.days,
      package_id: item.id,
      product_id: item.product_id,
      product_name: item.product_name,
      remaining_times: item.remaining_times,
      coupon_id: item.id,
      template_id: item.template_id,
      template_name: item.template_name,
      reason: itemReason(type, item),
    },
  }
}

async function load() {
  loading.value = true
  try {
    data.value = (await api.get('/reminders', { params: { date: date.value, days: days.value } })) || data.value
    dormantDaysText.value = String(data.value.dormant_days || dormantDaysText.value || '30')
  } finally {
    loading.value = false
  }
}

async function saveDormant() {
  const value = Math.max(1, parseInt(dormantDaysText.value || '30', 10) || 30)
  savingRule.value = true
  try {
    await api.put('/care/config', { dormant_days: value, is_active: true })
    await load()
    window.alert('保存成功')
  } finally {
    savingRule.value = false
  }
}

async function sendOne(section, item) {
  if (!item.phone) {
    window.alert('该客户没有手机号')
    return
  }
  sending.value = `${section.key}:${itemKey(item)}`
  try {
    await api.post('/notifications/send', notificationPayload(section.key, item))
    window.alert('已提交发送')
  } finally {
    sending.value = ''
  }
}

async function sendBatch(section) {
  const targets = section.items.filter((item) => item.phone)
  if (!targets.length) {
    window.alert('没有可发送的手机号')
    return
  }
  sending.value = `${section.key}:batch`
  let sent = 0
  let failed = 0
  try {
    for (const item of targets) {
      try {
        await api.post('/notifications/send', notificationPayload(section.key, item))
        sent += 1
      } catch (err) {
        failed += 1
      }
    }
    window.alert(`批量发送完成：成功 ${sent} 人，失败 ${failed} 人`)
  } finally {
    sending.value = ''
  }
}

onMounted(load)
</script>

<style scoped>
.remindersPage {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.remindersTopbar {
  align-items: flex-start;
}

.titleBlock {
  min-width: 0;
}

.subline {
  margin-top: 4px;
  color: var(--ink-soft);
  font-weight: 760;
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 10px;
}

.dateInput {
  width: 160px;
}

.smallInput {
  width: 86px;
}

.dormantInput {
  width: 128px;
}

.metricStrip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.metric {
  min-height: 78px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.94), rgba(247, 240, 242, 0.78));
  box-shadow: 0 12px 28px rgba(76, 38, 49, 0.08);
}

.metric span {
  display: block;
  color: var(--ink-soft);
  font-weight: 800;
}

.metric strong {
  display: block;
  margin-top: 4px;
  color: var(--ink);
  font-family: var(--font-display);
  font-size: 28px;
  line-height: 1;
}

.reminderGrid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  align-items: start;
}

.sectionPanel {
  min-width: 0;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 251, 252, 0.9);
  box-shadow: var(--shadow-card);
  overflow: hidden;
}

.sectionHead {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 15px;
  border-bottom: 1px solid var(--line);
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.96), rgba(244, 223, 230, 0.5));
}

.sectionTitle {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.sectionTitle svg {
  flex: 0 0 auto;
  color: var(--rose-deep);
}

.h2 {
  font-weight: 900;
}

.sectionMeta {
  margin-top: 3px;
  color: var(--ink-soft);
  font-size: 13px;
  font-weight: 760;
}

.reminderList {
  display: grid;
  gap: 10px;
  padding: 12px;
}

.reminderItem {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 12px;
  align-items: center;
  padding: 13px;
  border: 1px solid rgba(91, 37, 53, 0.1);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.76);
}

.itemMain {
  min-width: 0;
}

.itemTop {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  min-width: 0;
}

.itemTop strong {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.typePill {
  flex: 0 0 auto;
  min-height: 26px;
  display: inline-flex;
  align-items: center;
  padding: 0 9px;
  border-radius: 999px;
  background: rgba(91, 37, 53, 0.08);
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 900;
}

.type-birthday {
  background: rgba(191, 82, 109, 0.13);
  color: #8f3049;
}

.type-package_expiring {
  background: rgba(107, 143, 130, 0.16);
  color: #31584d;
}

.type-coupon_expiring {
  background: rgba(195, 161, 91, 0.18);
  color: #806428;
}

.type-dormant {
  background: rgba(78, 111, 156, 0.13);
  color: #315d8e;
}

.phoneLine {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
  color: var(--ink-soft);
  font-weight: 800;
}

.itemReason {
  margin-top: 8px;
  color: var(--ink);
  font-weight: 780;
  line-height: 1.48;
  word-break: break-word;
}

.itemFacts {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-top: 8px;
}

.itemFacts span {
  min-height: 24px;
  display: inline-flex;
  align-items: center;
  padding: 0 8px;
  border-radius: 999px;
  background: rgba(42, 32, 36, 0.06);
  color: rgba(42, 32, 36, 0.62);
  font-size: 12px;
  font-weight: 800;
  max-width: 100%;
  word-break: break-word;
}

.itemActions {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}

.miniBtn {
  min-height: 34px;
  padding: 0 10px;
}

.iconBtn {
  width: 38px;
  padding: 0;
}

.emptyState {
  min-height: 132px;
  display: grid;
  place-items: center;
  align-content: center;
  gap: 8px;
  border: 1px dashed rgba(91, 37, 53, 0.16);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.42);
  color: var(--ink-soft);
  font-weight: 850;
}

@media (max-width: 1180px) {
  .reminderGrid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 760px) {
  .remindersTopbar,
  .sectionHead,
  .reminderItem {
    flex-direction: column;
    align-items: stretch;
  }

  .toolbar,
  .sectionHead,
  .itemActions {
    justify-content: stretch;
  }

  .toolbar > *,
  .sectionHead .btn,
  .itemActions .btn {
    flex: 1 1 auto;
  }

  .dateInput,
  .smallInput,
  .dormantInput {
    width: auto;
  }

  .metricStrip {
    grid-template-columns: 1fr 1fr;
  }

  .reminderItem {
    display: flex;
  }
}

@media (max-width: 520px) {
  .metricStrip {
    grid-template-columns: 1fr;
  }
}
</style>
