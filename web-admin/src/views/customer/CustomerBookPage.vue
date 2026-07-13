<template>
  <main class="bookPage">
    <section class="bookHero">
      <div>
        <p class="eyebrow">公众号预约</p>
        <h2>选择开始时间，员工确认后为你锁定完整时段</h2>
      </div>
      <RouterLink class="ghostLink" to="/c/appointments">查预约</RouterLink>
    </section>

    <section class="bookCard">
      <div class="sectionHead">
        <span>1</span>
        <strong>联系方式</strong>
      </div>
      <div class="fieldGrid">
        <label>
          <span>手机号 *</span>
          <input v-model="phone" class="input" inputmode="tel" placeholder="用于接收确认结果" />
        </label>
        <label>
          <span>称呼</span>
          <input v-model="name" class="input" placeholder="可不填" />
        </label>
      </div>
    </section>

    <section class="bookCard">
      <div class="sectionHead">
        <span>2</span>
        <strong>服务项目</strong>
      </div>
      <div class="serviceGrid">
        <button
          v-for="it in items"
          :key="it.id"
          type="button"
          class="serviceTile"
          :class="{ selected: selectedServiceIds.includes(it.id) }"
          @click="toggleService(it.id)"
        >
          <strong>{{ it.name }}</strong>
          <span>¥{{ money(it.price_cents) }}</span>
        </button>
      </div>
      <div v-if="selectedServices.length" class="bookingHint priceHint">
        <strong>参考原价 ¥{{ money(selectedTotalCents) }}</strong>
        <span>活动价、套餐抵扣和最终实收以到店确认为准</span>
      </div>
      <div v-if="!items.length" class="emptyText">暂无可预约项目</div>
    </section>

    <section class="bookCard">
      <div class="sectionHead">
        <span>3</span>
        <strong>员工与时间</strong>
      </div>
      <div class="fieldGrid">
        <label>
          <span>员工 *</span>
          <select v-model.number="technicianId">
            <option :value="0">请选择员工</option>
            <option v-for="t in techs" :key="t.id" :value="t.id">{{ t.name }}</option>
          </select>
        </label>
        <label>
          <span>日期 *</span>
          <input v-model="dateValue" class="input" type="date" />
        </label>
      </div>
      <div class="dateQuick">
        <button
          v-for="opt in dateOptions"
          :key="opt.value"
          type="button"
          :class="{ active: dateValue === opt.value }"
          @click="dateValue = opt.value"
        >
          <strong>{{ opt.label }}</strong>
          <span>{{ opt.text }}</span>
        </button>
      </div>
      <div class="bookingHint">
        <strong>{{ technicianId ? '选择到店开始时间' : '先选择员工' }}</strong>
        <span>员工确认后会补齐结束时间，并锁定这段服务区间</span>
      </div>
      <div class="slotGrid">
        <button
          v-for="slot in timeSlots"
          :key="slot"
          type="button"
          class="slotBtn"
          :class="{ selected: timeValue === slot, disabled: slotDisabled(slot) }"
          :disabled="slotDisabled(slot)"
          :title="slotReason(slot)"
          @click="selectSlot(slot)"
        >
          <span>{{ slot }}</span>
          <em v-if="slotDisabled(slot)">{{ slotReason(slot) || '不可选' }}</em>
        </button>
      </div>
      <div v-if="availabilityLoading" class="emptyText">可用时段加载中</div>
    </section>

    <section class="bookCard">
      <div class="sectionHead">
        <span>4</span>
        <strong>备注</strong>
      </div>
      <textarea v-model="note" rows="4" placeholder="想做的风格、颜色、是否赶时间、过敏提醒等"></textarea>
    </section>

    <div class="submitDock">
      <div>
        <strong>{{ dockTitle }}</strong>
        <span>{{ dockSubtitle }}</span>
      </div>
      <button class="btn primary" :disabled="submitting" @click="submit">
        {{ submitting ? '提交中' : '提交预约' }}
      </button>
    </div>
  </main>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getSavedCustomerPhone, setSavedCustomerPhone } from '../../services/customerAuth'
import { publicApi } from '../../services/publicApi'

const route = useRoute()
const router = useRouter()
const phone = ref('')
const name = ref('')
const selectedServiceIds = ref([])
const technicianId = ref(0)
const dateValue = ref(localDate())
const timeValue = ref('')
const note = ref('')
const items = ref([])
const techs = ref([])
const inviteCode = ref('')
const submitting = ref(false)
const availabilityLoading = ref(false)
const slotAvailability = ref({})

const dateOptions = computed(() => [
  { label: '今天', text: formatShortDate(localDate()), value: localDate() },
  { label: '明天', text: formatShortDate(localDate(1)), value: localDate(1) },
  { label: '后天', text: formatShortDate(localDate(2)), value: localDate(2) },
])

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

const selectedServices = computed(() => items.value.filter((x) => selectedServiceIds.value.includes(x.id)))
const selectedTotalCents = computed(() => selectedServices.value.reduce((sum, item) => sum + Number(item.price_cents || 0), 0))

const selectedSummary = computed(() => {
  const selected = selectedServices.value.map((x) => x.name)
  if (!selected.length) return '请选择服务项目'
  return selected.slice(0, 2).join('、') + (selected.length > 2 ? ` 等 ${selected.length} 项` : '')
})

const selectedTimeText = computed(() => {
  if (!dateValue.value || !timeValue.value) return '还未选择到店开始时间'
  return `${dateValue.value} ${timeValue.value} 到店`
})

const dockTitle = computed(() => {
  if (!selectedServiceIds.value.length) return '0 个项目'
  return `${selectedServiceIds.value.length} 个项目 · 参考 ¥${money(selectedTotalCents.value)}`
})

const dockSubtitle = computed(() => `${selectedSummary.value} · ${selectedTimeText.value}`)

function localDate(offset = 0) {
  const d = new Date()
  d.setDate(d.getDate() + offset)
  d.setMinutes(d.getMinutes() - d.getTimezoneOffset())
  return d.toISOString().slice(0, 10)
}

function formatShortDate(value) {
  const d = new Date(`${value}T00:00:00`)
  if (Number.isNaN(d.getTime())) return value
  return d.toLocaleDateString('zh-CN', { month: '2-digit', day: '2-digit' })
}

function money(cents = 0) {
  return (Number(cents || 0) / 100).toFixed(0)
}

function toggleService(id) {
  if (selectedServiceIds.value.includes(id)) {
    selectedServiceIds.value = selectedServiceIds.value.filter((x) => x !== id)
  } else {
    selectedServiceIds.value = [...selectedServiceIds.value, id]
  }
}

function localStartToISO() {
  if (!dateValue.value || !timeValue.value) return ''
  const dt = new Date(`${dateValue.value}T${timeValue.value}:00`)
  if (Number.isNaN(dt.getTime())) return ''
  return dt.toISOString()
}

async function loadAvailability() {
  slotAvailability.value = {}
  if (!technicianId.value || !dateValue.value) {
    timeValue.value = ''
    return
  }
  availabilityLoading.value = true
  try {
    const data = await publicApi.get('/availability', {
      params: { technician_id: technicianId.value, date: dateValue.value },
    })
    const next = {}
    for (const slot of data?.slots || []) next[slot.time] = slot
    slotAvailability.value = next
    if (timeValue.value && next[timeValue.value] && !next[timeValue.value].available) {
      timeValue.value = ''
    }
  } finally {
    availabilityLoading.value = false
  }
}

function isSlotDisabled(slot) {
  const hit = slotAvailability.value[slot]
  return Boolean(hit && !hit.available)
}

function slotDisabled(slot) {
  return !technicianId.value || !dateValue.value || availabilityLoading.value || isSlotDisabled(slot)
}

function slotReason(slot) {
  if (!technicianId.value) return '先选员工'
  if (!dateValue.value) return '先选日期'
  if (availabilityLoading.value) return '查询中'
  return slotAvailability.value[slot]?.reason || ''
}

function selectSlot(slot) {
  if (slotDisabled(slot)) return
  timeValue.value = slot
}

onMounted(async () => {
  phone.value = String(route.query.phone || getSavedCustomerPhone() || '').trim()
  inviteCode.value = String(route.query.invite || '').trim()
  const svc = await publicApi.get('/services')
  items.value = (svc.items || []).filter((x) => x.is_active)
  const presetServiceID = Number(route.query.service_id || 0)
  if (presetServiceID && items.value.some((x) => Number(x.id) === presetServiceID)) {
    selectedServiceIds.value = [presetServiceID]
  }
  techs.value = (await publicApi.get('/technicians')) || []
})

watch([technicianId, dateValue], loadAvailability)

async function submit() {
  if (!phone.value.trim()) return window.alert('请输入手机号')
  if (!selectedServiceIds.value.length) return window.alert('请选择至少一个项目')
  if (!technicianId.value) return window.alert('请选择员工')
  const startISO = localStartToISO()
  if (!startISO) return window.alert('请选择日期和开始时间')

  submitting.value = true
  try {
    const savedPhone = setSavedCustomerPhone(phone.value)
    await publicApi.post('/appointments', {
      phone: savedPhone,
      name: name.value.trim(),
      technician_id: technicianId.value,
      start_at: startISO,
      items: selectedServiceIds.value.map((id) => ({ service_item_id: id, quantity: 1 })),
      note: note.value.trim(),
      invite_code: inviteCode.value,
    })
    window.alert('预约已提交，等待员工确认后会为你锁定完整时段')
    selectedServiceIds.value = []
    timeValue.value = ''
    note.value = ''
    router.push({ path: '/c/appointments', query: { phone: savedPhone, autoload: '1' } })
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.bookPage {
  display: grid;
  gap: 12px;
  padding-bottom: 172px;
}

.bookHero {
  min-height: 132px;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  padding: 22px 18px;
  border-radius: var(--radius);
  color: #fff;
  background:
    linear-gradient(135deg, rgba(47, 32, 40, 0.92), rgba(124, 48, 69, 0.88)),
    linear-gradient(45deg, rgba(195, 161, 91, 0.34), transparent 56%);
  box-shadow: var(--shadow-card);
}

.eyebrow {
  margin: 0 0 8px;
  font-size: 12px;
  font-weight: 900;
  letter-spacing: 0;
  color: rgba(255, 255, 255, 0.72);
}

.bookHero h2 {
  max-width: 640px;
  margin: 0;
  font-family: var(--font-display);
  font-size: clamp(22px, 6vw, 34px);
  line-height: 1.18;
  letter-spacing: 0;
}

.ghostLink {
  flex: 0 0 auto;
  min-height: 38px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0 14px;
  border: 1px solid rgba(255, 255, 255, 0.34);
  border-radius: var(--radius);
  font-weight: 900;
  color: #fff;
  background: rgba(255, 255, 255, 0.12);
}

.bookCard {
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 251, 252, 0.94);
  box-shadow: var(--shadow-card);
}

.sectionHead {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
  color: var(--ink);
}

.sectionHead span {
  width: 24px;
  height: 24px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  color: #fff;
  background: var(--rose-deep);
  font-weight: 900;
  font-size: 12px;
}

.sectionHead strong {
  font-size: 16px;
}

.fieldGrid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

label span {
  display: block;
  margin-bottom: 6px;
  color: var(--ink-soft);
  font-size: 13px;
  font-weight: 850;
}

.serviceGrid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.serviceTile,
.slotBtn {
  min-height: 52px;
  border: 1px solid rgba(91, 37, 53, 0.14);
  border-radius: var(--radius);
  color: var(--ink);
  background: #fff;
  cursor: pointer;
}

.serviceTile {
  display: grid;
  gap: 4px;
  padding: 12px;
  text-align: left;
}

.serviceTile strong {
  font-size: 15px;
}

.serviceTile span {
  color: var(--rose-deep);
  font-weight: 900;
}

.serviceTile.selected,
.slotBtn.selected {
  border-color: rgba(124, 48, 69, 0.74);
  color: #fff;
  background: linear-gradient(135deg, #7c3045, #bf526d);
  box-shadow: 0 12px 24px rgba(124, 48, 69, 0.2);
}

.serviceTile.selected span {
  color: rgba(255, 255, 255, 0.86);
}

.bookingHint {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 12px;
  padding: 10px 12px;
  border-radius: var(--radius);
  color: var(--ink);
  background: rgba(124, 48, 69, 0.07);
}

.bookingHint strong,
.bookingHint span {
  min-width: 0;
}

.bookingHint strong {
  flex: 0 0 auto;
  color: var(--rose-deep);
  font-weight: 900;
}

.bookingHint span {
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 820;
  overflow-wrap: anywhere;
}

.priceHint {
  background: rgba(195, 161, 91, 0.13);
}

.dateQuick {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  margin-top: 12px;
}

.dateQuick button {
  min-height: 48px;
  border: 1px solid rgba(91, 37, 53, 0.14);
  border-radius: var(--radius);
  color: var(--ink);
  background: #fff;
  cursor: pointer;
}

.dateQuick strong,
.dateQuick span {
  display: block;
}

.dateQuick strong {
  font-weight: 900;
}

.dateQuick span {
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 800;
}

.dateQuick button.active {
  border-color: rgba(124, 48, 69, 0.7);
  background: rgba(124, 48, 69, 0.09);
  color: var(--rose-deep);
}

.slotGrid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
  margin-top: 12px;
}

.slotBtn {
  min-height: 42px;
  display: grid;
  place-items: center;
  gap: 2px;
  font-weight: 900;
}

.slotBtn span,
.slotBtn em {
  display: block;
  max-width: 100%;
  line-height: 1.1;
}

.slotBtn em {
  color: rgba(42, 32, 36, 0.5);
  font-size: 11px;
  font-style: normal;
  font-weight: 820;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.slotBtn.disabled {
  color: rgba(42, 32, 36, 0.36);
  background: rgba(42, 32, 36, 0.05);
  cursor: not-allowed;
  box-shadow: none;
}

textarea {
  width: 100%;
  resize: vertical;
}

.emptyText {
  padding: 12px 0 2px;
  color: var(--ink-soft);
  font-weight: 800;
}

.submitDock {
  position: fixed;
  left: max(12px, env(safe-area-inset-left));
  right: max(12px, env(safe-area-inset-right));
  bottom: calc(var(--customer-tabbar-height, 58px) + max(12px, env(safe-area-inset-bottom)));
  z-index: 10;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px;
  border: 1px solid rgba(91, 37, 53, 0.14);
  border-radius: var(--radius);
  background: rgba(255, 251, 252, 0.96);
  box-shadow: var(--shadow-float);
  backdrop-filter: blur(16px);
}

.submitDock strong,
.submitDock span {
  display: block;
}

.submitDock span {
  max-width: 52vw;
  overflow: hidden;
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 800;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 720px) {
  .bookHero {
    align-items: flex-start;
    flex-direction: column;
  }

  .fieldGrid,
  .serviceGrid,
  .bookingHint {
    grid-template-columns: 1fr;
  }

  .bookingHint {
    display: grid;
  }

  .slotGrid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
</style>
