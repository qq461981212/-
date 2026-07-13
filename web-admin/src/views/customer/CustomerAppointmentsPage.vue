<template>
  <div class="apptQuery card p">
    <div>
      <div class="h">我的预约</div>
      <div class="muted">输入手机号后可查询、改期、取消和提醒。</div>
    </div>
    <div class="queryRow">
      <input v-model="phone" class="input" placeholder="输入手机号查询" inputmode="tel" @keyup.enter="load" />
      <button class="btn primary" :disabled="loading" @click="load">
        <RefreshCw :size="16" />
        {{ loading ? '查询中' : '查询' }}
      </button>
    </div>
  </div>

  <section class="apptList">
    <article v-for="a in list" :key="a.id" class="apptCard">
      <div class="cardTop">
        <div>
          <strong>{{ dateTitle(a.start_at) }}</strong>
          <span>{{ timeRange(a) }}</span>
        </div>
        <span class="statusPill" :class="'s-' + a.status">{{ statusText(a.status) }}</span>
      </div>

      <div class="infoGrid">
        <div>
          <UserRound :size="16" />
          <span>{{ techText(a) }}</span>
        </div>
        <div>
          <Scissors :size="16" />
          <span>{{ itemSummary(a) }}</span>
        </div>
        <div>
          <Clock3 :size="16" />
          <span>{{ endText(a) }}</span>
        </div>
        <div>
          <CalendarClock :size="16" />
          <span>预约金 ¥{{ cents(a.deposit_cents) }}</span>
        </div>
      </div>

      <div class="cardActions">
        <button class="btn" @click="remind(a)">
          <Bell :size="16" />
          提醒
        </button>
        <button class="btn" :disabled="!canChange(a)" @click="openReschedule(a)">
          <RotateCcw :size="16" />
          改期
        </button>
        <button class="btn dangerBtn" :disabled="!canChange(a)" @click="cancel(a)">
          <X :size="16" />
          取消
        </button>
      </div>
    </article>

    <div v-if="loaded && !list.length" class="emptyState">暂无预约</div>
  </section>

  <dialog ref="rescheduleDlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">改期</div>
      <div v-if="current" class="changeSummary">
        <strong>{{ techText(current) }}</strong>
        <span>{{ itemSummary(current) }}</span>
      </div>
      <label class="field">
        <span>日期</span>
        <input v-model="rescheduleDate" class="input" type="date" @change="loadAvailability" />
      </label>
      <div class="slotGrid">
        <button
          v-for="slot in timeSlots"
          :key="slot"
          type="button"
          class="slotBtn"
          :class="{ selected: rescheduleTime === slot, disabled: isSlotDisabled(slot) }"
          :disabled="isSlotDisabled(slot)"
          :title="slotReason(slot)"
          @click="selectSlot(slot)"
        >
          <span>{{ slot }}</span>
          <em v-if="isSlotDisabled(slot)">{{ slotReason(slot) || '不可选' }}</em>
        </button>
      </div>
      <div v-if="availabilityLoading" class="muted">可用时段加载中</div>
      <div class="dialogActions">
        <button class="btn" @click="rescheduleDlg.close()">关闭</button>
        <button class="btn primary" :disabled="savingReschedule" @click="submitReschedule">提交改期</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Bell, CalendarClock, Clock3, RefreshCw, RotateCcw, Scissors, UserRound, X } from '@lucide/vue'
import { publicApi } from '../../services/publicApi'
import { customerAuthHeaders, ensureCustomerToken, getSavedCustomerPhone, setSavedCustomerPhone } from '../../services/customerAuth'

const route = useRoute()
const phone = ref('')
const token = ref('')
const list = ref([])
const loaded = ref(false)
const loading = ref(false)
const rescheduleDlg = ref(null)
const current = ref(null)
const rescheduleDate = ref('')
const rescheduleTime = ref('')
const slotAvailability = ref({})
const availabilityLoading = ref(false)
const savingReschedule = ref(false)

const timeSlots = [
  '10:00',
  '10:30',
  '11:00',
  '11:30',
  '12:00',
  '12:30',
  '13:00',
  '13:30',
  '14:00',
  '14:30',
  '15:00',
  '15:30',
  '16:00',
  '16:30',
  '17:00',
  '17:30',
  '18:00',
  '18:30',
  '19:00',
  '19:30',
  '20:00',
  '20:30',
  '21:00',
]

function fmt(s) {
  if (!s) return '-'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return String(s).replace('T', ' ').slice(0, 16)
  return d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false })
}

function dateTitle(s) {
  if (!s) return '-'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return String(s).slice(0, 10)
  return d.toLocaleDateString('zh-CN', { month: 'long', day: 'numeric', weekday: 'short' })
}

function localDateFromISO(s) {
  const d = s ? new Date(s) : new Date()
  if (Number.isNaN(d.getTime())) return ''
  d.setMinutes(d.getMinutes() - d.getTimezoneOffset())
  return d.toISOString().slice(0, 10)
}

function timeFromISO(s) {
  const d = s ? new Date(s) : new Date()
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false })
}

function timeRange(a) {
  return `${timeFromISO(a.start_at)} - ${endText(a)}`
}

function endText(a) {
  if (!a?.end_at || a.status === 'pending' || a.end_at === a.start_at) return '待确认'
  return timeFromISO(a.end_at)
}

function cents(v) {
  return ((Number(v || 0)) / 100).toFixed(2)
}

function statusText(s) {
  const map = {
    pending: '待确认',
    confirmed: '已确认',
    booked: '已确认',
    arrived: '已到店',
    in_service: '服务中',
    completed: '已完成',
    cancelled: '已取消',
    no_show: '爽约',
  }
  return map[s] || s || '-'
}

function techText(a) {
  return a?.technician_name || `员工 #${a?.technician_id || '-'}`
}

function itemSummary(a) {
  const items = Array.isArray(a?.items) ? a.items : []
  if (!items.length) return '未记录项目'
  return items
    .map((item) => {
      const name = item.service_name || `项目 #${item.service_item_id}`
      return Number(item.quantity || 1) > 1 ? `${name} x${item.quantity}` : name
    })
    .join('、')
}

function canChange(a) {
  return ['pending', 'confirmed', 'booked'].includes(a?.status)
}

async function load() {
  if (!phone.value.trim()) return window.alert('请输入手机号')
  loading.value = true
  try {
    phone.value = setSavedCustomerPhone(phone.value)
    token.value = await ensureCustomerToken(phone.value)
    list.value = (await publicApi.get('/appointments', {
      params: { phone: phone.value },
      headers: customerAuthHeaders(token.value),
    })) || []
    loaded.value = true
  } finally {
    loading.value = false
  }
}

async function authToken() {
  phone.value = setSavedCustomerPhone(phone.value)
  return token.value || await ensureCustomerToken(phone.value)
}

async function cancel(a) {
  if (!window.confirm('确认取消该预约？')) return
  await publicApi.post(`/appointments/${a.id}/cancel`, { phone: phone.value.trim() }, { headers: customerAuthHeaders(await authToken()) })
  await load()
}

async function remind(a) {
  await publicApi.post(`/appointments/${a.id}/remind`, { phone: phone.value.trim() }, { headers: customerAuthHeaders(await authToken()) })
  window.alert('已提交提醒')
}

function openReschedule(a) {
  current.value = a
  rescheduleDate.value = localDateFromISO(a.start_at)
  rescheduleTime.value = timeFromISO(a.start_at)
  slotAvailability.value = {}
  rescheduleDlg.value?.showModal()
  loadAvailability()
}

async function loadAvailability() {
  slotAvailability.value = {}
  if (!current.value?.technician_id || !rescheduleDate.value) return
  availabilityLoading.value = true
  try {
    const data = await publicApi.get('/availability', {
      params: {
        technician_id: current.value.technician_id,
        date: rescheduleDate.value,
        exclude_appointment_id: current.value.id,
      },
    })
    const next = {}
    for (const slot of data?.slots || []) next[slot.time] = slot
    slotAvailability.value = next
    if (rescheduleTime.value && next[rescheduleTime.value] && !next[rescheduleTime.value].available) {
      rescheduleTime.value = ''
    }
  } finally {
    availabilityLoading.value = false
  }
}

function isSlotDisabled(slot) {
  const hit = slotAvailability.value[slot]
  return Boolean(hit && !hit.available)
}

function slotReason(slot) {
  return slotAvailability.value[slot]?.reason || ''
}

function selectSlot(slot) {
  if (isSlotDisabled(slot)) return
  rescheduleTime.value = slot
}

function selectedStartISO() {
  if (!rescheduleDate.value || !rescheduleTime.value) return ''
  const dt = new Date(`${rescheduleDate.value}T${rescheduleTime.value}:00`)
  if (Number.isNaN(dt.getTime())) return ''
  return dt.toISOString()
}

async function submitReschedule() {
  if (!current.value) return
  const startAt = selectedStartISO()
  if (!startAt) return window.alert('请选择新的开始时间')
  savingReschedule.value = true
  try {
    await publicApi.post(
      `/appointments/${current.value.id}/reschedule`,
      { phone: phone.value.trim(), start_at: startAt },
      { headers: customerAuthHeaders(await authToken()) },
    )
    rescheduleDlg.value?.close()
    await load()
  } finally {
    savingReschedule.value = false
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
.card {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 8px;
  box-shadow: var(--shadow-card);
}

.p {
  padding: 14px;
}

.apptQuery {
  display: grid;
  gap: 12px;
}

.h {
  font-weight: 900;
  font-size: 18px;
  margin-bottom: 4px;
  color: var(--ink);
}

.muted {
  color: var(--ink-soft);
  font-weight: 700;
}

.queryRow,
.cardActions,
.dialogActions {
  display: flex;
  gap: 10px;
  align-items: center;
  flex-wrap: wrap;
}

.queryRow .input {
  flex: 1 1 190px;
}

.apptList {
  display: grid;
  gap: 12px;
  margin-top: 12px;
}

.apptCard {
  display: grid;
  gap: 12px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: rgba(255, 251, 252, 0.94);
  box-shadow: var(--shadow-card);
}

.cardTop {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  align-items: flex-start;
}

.cardTop strong,
.cardTop span {
  display: block;
}

.cardTop strong {
  color: var(--ink);
  font-size: 17px;
}

.cardTop div > span {
  margin-top: 3px;
  color: var(--ink-soft);
  font-weight: 850;
}

.infoGrid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.infoGrid div {
  min-width: 0;
  display: flex;
  gap: 7px;
  align-items: center;
  min-height: 36px;
  padding: 8px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.7);
  color: var(--ink);
  font-weight: 820;
}

.infoGrid svg {
  flex: 0 0 auto;
  color: var(--rose-deep);
}

.infoGrid span {
  min-width: 0;
  overflow-wrap: anywhere;
}

.cardActions .btn {
  flex: 1 1 92px;
}

.statusPill {
  flex: 0 0 auto;
  display: inline-flex;
  align-items: center;
  min-height: 26px;
  padding: 0 9px;
  border-radius: 999px;
  color: var(--ink);
  background: rgba(91, 37, 53, 0.08);
  font-size: 12px;
  font-weight: 900;
}

.s-pending {
  color: #7c3045;
  background: rgba(191, 82, 109, 0.13);
}

.s-confirmed,
.s-booked {
  color: #315d51;
  background: rgba(107, 143, 130, 0.17);
}

.s-arrived,
.s-in_service {
  color: #8a651f;
  background: rgba(195, 161, 91, 0.22);
}

.s-completed {
  color: #385c47;
  background: rgba(73, 139, 91, 0.15);
}

.s-cancelled,
.s-no_show {
  color: rgba(42, 32, 36, 0.56);
  background: rgba(42, 32, 36, 0.08);
}

.dangerBtn {
  border-color: rgba(191, 82, 109, 0.52);
  background: var(--lacquer);
  color: #fff;
}

.emptyState {
  padding: 22px;
  border: 1px dashed var(--line-strong);
  border-radius: 8px;
  color: var(--ink-soft);
  font-weight: 900;
  text-align: center;
}

.dlg {
  width: min(560px, 94vw);
  border: 0;
  padding: 0;
  background: transparent;
}

.dlg::backdrop {
  background: rgba(47, 32, 40, 0.32);
}

.dlgBox {
  width: 100%;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--paper);
  box-shadow: var(--shadow-float);
}

.dlgTitle {
  margin-bottom: 12px;
  font-family: var(--font-display);
  font-size: 20px;
  font-weight: 900;
}

.changeSummary {
  display: grid;
  gap: 3px;
  margin-bottom: 12px;
  padding: 12px;
  border-radius: 8px;
  background: var(--surface-muted);
}

.changeSummary span {
  color: var(--ink-soft);
  font-weight: 800;
}

.field span {
  display: block;
  margin-bottom: 6px;
  color: var(--ink-soft);
  font-size: 13px;
  font-weight: 850;
}

.slotGrid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  margin-top: 12px;
}

.slotBtn {
  min-height: 46px;
  display: grid;
  place-items: center;
  gap: 2px;
  border: 1px solid rgba(91, 37, 53, 0.14);
  border-radius: 8px;
  color: var(--ink);
  background: #fff;
  font-weight: 900;
  cursor: pointer;
}

.slotBtn em {
  max-width: 100%;
  color: rgba(42, 32, 36, 0.5);
  font-size: 11px;
  font-style: normal;
  font-weight: 820;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.slotBtn.selected {
  border-color: rgba(124, 48, 69, 0.74);
  color: #fff;
  background: linear-gradient(135deg, #7c3045, #bf526d);
  box-shadow: 0 12px 24px rgba(124, 48, 69, 0.2);
}

.slotBtn.disabled {
  color: rgba(42, 32, 36, 0.36);
  background: rgba(42, 32, 36, 0.05);
  cursor: not-allowed;
  box-shadow: none;
}

.dialogActions {
  justify-content: flex-end;
  margin-top: 14px;
}

@media (max-width: 560px) {
  .infoGrid {
    grid-template-columns: 1fr;
  }

  .queryRow .btn,
  .dialogActions .btn {
    width: 100%;
  }
}
</style>
