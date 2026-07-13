<template>
  <div class="apptPage">
    <header class="apptHeader">
      <div>
        <div class="h">预约工作台</div>
        <p>{{ dateLabel }} · {{ list.length }} 个预约</p>
      </div>
      <div class="headerTools">
        <input v-model="date" class="input dateInput" type="date" @change="load" />
        <button class="btn" @click="load">
          <RefreshCw :size="16" />
          <span>刷新</span>
        </button>
        <button class="btn primary" @click="openCreate">
          <Plus :size="16" />
          <span>代客预约</span>
        </button>
      </div>
    </header>

    <section class="statsGrid">
      <div v-for="s in stats" :key="s.label" class="statCard">
        <component :is="s.icon" :size="18" />
        <span>{{ s.label }}</span>
        <strong>{{ s.value }}</strong>
      </div>
    </section>

    <section v-if="pendingList.length" class="priorityPanel">
      <div class="panelTitle">
        <Clock3 :size="18" />
        <strong>待确认</strong>
        <span>{{ pendingList.length }}</span>
      </div>
      <div class="cardGrid">
        <article v-for="a in pendingList" :key="a.id" class="apptCard pending">
          <div class="cardTop">
            <div>
              <strong>{{ customerText(a) }}</strong>
              <span>{{ techText(a) }}</span>
            </div>
            <span class="statusPill s-pending">{{ statusText(a.status) }}</span>
          </div>
          <div class="timeLine">
            <CalendarCheck :size="17" />
            <span>{{ fmt(a.start_at) }} 开始</span>
          </div>
          <div v-if="appointmentItems(a).length" class="serviceSummary">
            <span v-for="item in appointmentItems(a)" :key="`${a.id}-${item.service_item_id}`">{{ itemText(item) }}</span>
          </div>
          <div v-if="hasCustomerSignal(a)" class="customerSignal">
            <div v-if="profileLine(a)" class="signalLine neutral"><span>档案</span><strong>{{ profileLine(a) }}</strong></div>
            <div v-if="signalPreference(a)" class="signalLine"><span>偏好</span><strong>{{ signalPreference(a) }}</strong></div>
            <div v-if="signalContraindication(a)" class="signalLine warning"><span>禁忌</span><strong>{{ signalContraindication(a) }}</strong></div>
            <div v-if="lastServiceText(a)" class="signalLine neutral"><span>上次</span><strong>{{ lastServiceText(a) }}</strong></div>
            <div v-if="lastSuggestion(a)" class="signalLine"><span>建议</span><strong>{{ lastSuggestion(a) }}</strong></div>
            <div v-if="signalNote(a)" class="signalLine neutral"><span>备注</span><strong>{{ signalNote(a) }}</strong></div>
          </div>
          <p v-if="a.note">{{ a.note }}</p>
          <div class="cardActions">
            <button class="btn primary" @click="openConfirm(a)">
              <CheckCircle2 :size="16" />
              <span>确认</span>
            </button>
            <button class="btn" @click="setStatus(a, 'cancelled')">
              <X :size="16" />
              <span>取消</span>
            </button>
          </div>
        </article>
      </div>
    </section>

    <section class="listPanel">
      <div class="panelTitle">
        <CalendarCheck :size="18" />
        <strong>全部预约</strong>
      </div>
      <div class="cardGrid">
        <article v-for="a in list" :key="a.id" class="apptCard">
          <div class="cardTop">
            <div>
              <strong>{{ customerText(a) }}</strong>
              <span>{{ techText(a) }}</span>
            </div>
            <span class="statusPill" :class="'s-' + a.status">{{ statusText(a.status) }}</span>
          </div>
          <div class="timeLine">
            <Clock3 :size="17" />
            <span>{{ fmt(a.start_at) }} - {{ endText(a) }}</span>
          </div>
          <div v-if="appointmentItems(a).length" class="serviceSummary">
            <span v-for="item in appointmentItems(a)" :key="`${a.id}-${item.service_item_id}`">{{ itemText(item) }}</span>
          </div>
          <div v-if="hasCustomerSignal(a)" class="customerSignal">
            <div v-if="profileLine(a)" class="signalLine neutral"><span>档案</span><strong>{{ profileLine(a) }}</strong></div>
            <div v-if="signalPreference(a)" class="signalLine"><span>偏好</span><strong>{{ signalPreference(a) }}</strong></div>
            <div v-if="signalContraindication(a)" class="signalLine warning"><span>禁忌</span><strong>{{ signalContraindication(a) }}</strong></div>
            <div v-if="lastServiceText(a)" class="signalLine neutral"><span>上次</span><strong>{{ lastServiceText(a) }}</strong></div>
            <div v-if="lastSuggestion(a)" class="signalLine"><span>建议</span><strong>{{ lastSuggestion(a) }}</strong></div>
            <div v-if="signalNote(a)" class="signalLine neutral"><span>备注</span><strong>{{ signalNote(a) }}</strong></div>
          </div>
          <p v-if="a.note">{{ a.note }}</p>
          <div class="cardActions">
            <button v-if="a.status === 'pending'" class="btn primary" @click="openConfirm(a)">
              <CheckCircle2 :size="16" />
              <span>确认</span>
            </button>
            <button v-if="canArrive(a)" class="btn" @click="setStatus(a, 'arrived')">
              <MapPinCheck :size="16" />
              <span>到店</span>
            </button>
            <button v-if="canStart(a)" class="btn" @click="setStatus(a, 'in_service')">
              <Play :size="16" />
              <span>开始</span>
            </button>
            <button v-if="canFinish(a)" class="btn primary" @click="openServiceRecord(a)">
              <Flag :size="16" />
              <span>完成</span>
            </button>
            <button v-if="canNoShow(a)" class="btn" @click="setStatus(a, 'no_show')">
              <AlertTriangle :size="16" />
              <span>爽约</span>
            </button>
            <button v-if="canCancel(a)" class="btn dangerBtn" @click="setStatus(a, 'cancelled')">
              <X :size="16" />
              <span>取消</span>
            </button>
          </div>
        </article>
      </div>
      <div v-if="!list.length" class="emptyState">暂无预约</div>
    </section>

    <dialog ref="createDlg" class="dlg">
      <div class="dlgBox">
        <div class="dlgTitle">代客预约</div>
        <div class="formGrid">
          <label>
            <span>员工 *</span>
            <select v-model.number="form.technician_id">
              <option :value="0">请选择员工</option>
              <option v-for="t in techs" :key="t.id" :value="t.id">{{ t.name }}</option>
            </select>
          </label>
          <label>
            <span>客户类型</span>
            <select v-model="customerType">
              <option value="guest">手机号</option>
              <option value="member">会员ID</option>
            </select>
          </label>
          <label v-if="customerType === 'member'">
            <span>会员ID *</span>
            <input v-model="memberIdText" class="input" inputmode="numeric" />
          </label>
          <template v-else>
            <label>
              <span>手机号 *</span>
              <input v-model="form.guest_phone" class="input" inputmode="tel" />
            </label>
            <label>
              <span>称呼</span>
              <input v-model="form.guest_name" class="input" />
            </label>
          </template>
          <label>
            <span>开始时间 *</span>
            <input v-model="startLocal" class="input" type="datetime-local" />
          </label>
          <label>
            <span>结束时间</span>
            <input v-model="endLocal" class="input" type="datetime-local" />
          </label>
          <div class="full">
            <span class="labelText">项目 *</span>
            <div class="servicePick">
              <button
                v-for="s in serviceItems"
                :key="s.id"
                type="button"
                class="serviceChip"
                :class="{ selected: selectedServiceIds.includes(s.id) }"
                @click="toggleService(s.id)"
              >
                {{ s.name }}
              </button>
            </div>
          </div>
          <label class="full">
            <span>备注</span>
            <textarea v-model="form.note" rows="3"></textarea>
          </label>
        </div>
        <div class="dialogActions">
          <button class="btn" @click="createDlg.close()">关闭</button>
          <button class="btn primary" @click="save">保存</button>
        </div>
      </div>
    </dialog>

    <dialog ref="confirmDlg" class="dlg">
      <div class="dlgBox small">
        <div class="dlgTitle">确认预约</div>
        <div v-if="current" class="confirmSummary">
          <strong>{{ customerText(current) }}</strong>
          <span>{{ fmt(current.start_at) }} 开始 · {{ techText(current) }}</span>
        </div>
        <label>
          <span>结束时间 *</span>
          <input v-model="confirmEndLocal" class="input" type="datetime-local" />
        </label>
        <div class="quickRow">
          <button
            v-for="preset in confirmEndPresets"
            :key="preset.minutes"
            type="button"
            class="quickBtn"
            @click="applyConfirmEndPreset(preset.minutes)"
          >
            {{ preset.label }}
          </button>
        </div>
        <div class="dialogActions">
          <button class="btn" @click="confirmDlg.close()">关闭</button>
          <button class="btn primary" @click="confirmAppointment">确认并锁定</button>
        </div>
      </div>
    </dialog>

    <dialog ref="serviceDlg" class="dlg">
      <div class="dlgBox">
        <div class="dlgTitle">完成服务记录</div>
        <div v-if="current" class="confirmSummary">
          <strong>{{ customerText(current) }}</strong>
          <span>{{ fmt(current.start_at) }} 开始 · {{ techText(current) }}</span>
        </div>
        <div v-if="current && appointmentItems(current).length" class="serviceRecordItems">
          <span v-for="item in appointmentItems(current)" :key="`record-${current.id}-${item.service_item_id}`">
            {{ itemText(item) }}
          </span>
        </div>
        <div v-if="current && hasCustomerSignal(current)" class="customerSignal serviceContext">
          <div v-if="profileLine(current)" class="signalLine neutral"><span>档案</span><strong>{{ profileLine(current) }}</strong></div>
          <div v-if="signalPreference(current)" class="signalLine"><span>偏好</span><strong>{{ signalPreference(current) }}</strong></div>
          <div v-if="signalContraindication(current)" class="signalLine warning"><span>禁忌</span><strong>{{ signalContraindication(current) }}</strong></div>
          <div v-if="lastServiceText(current)" class="signalLine neutral"><span>上次</span><strong>{{ lastServiceText(current) }}</strong></div>
          <div v-if="lastSuggestion(current)" class="signalLine"><span>建议</span><strong>{{ lastSuggestion(current) }}</strong></div>
          <div v-if="signalNote(current)" class="signalLine neutral"><span>备注</span><strong>{{ signalNote(current) }}</strong></div>
        </div>

        <div class="formGrid">
          <label>
            <span>开始时间</span>
            <input v-model="serviceForm.startedLocal" class="input" type="datetime-local" />
          </label>
          <label>
            <span>结束时间 *</span>
            <input v-model="serviceForm.finishedLocal" class="input" type="datetime-local" />
          </label>
          <div class="quickRow full compactQuick">
            <button type="button" class="quickBtn" @click="serviceForm.finishedLocal = toLocalInput(new Date().toISOString())">
              现在结束
            </button>
            <button v-if="current?.end_at" type="button" class="quickBtn" @click="serviceForm.finishedLocal = toLocalInput(current.end_at)">
              按预约结束
            </button>
          </div>
          <label>
            <span>实收金额（元）</span>
            <input v-model="serviceForm.actualPayYuan" class="input" inputmode="decimal" placeholder="例如 188" />
          </label>
          <label>
            <span>图片</span>
            <input class="input fileInput" type="file" accept="image/*" multiple @change="uploadServiceImages" />
          </label>
          <label class="full">
            <span>客户偏好</span>
            <textarea v-model="serviceForm.preferenceNote" rows="3" placeholder="例如：喜欢显白裸粉、短款、细闪"></textarea>
          </label>
          <div class="quickBlock full">
            <span>偏好快选</span>
            <div class="quickRow">
              <button
                v-for="txt in preferenceQuickNotes"
                :key="txt"
                type="button"
                class="quickBtn"
                @click="appendServiceText('preferenceNote', txt)"
              >
                {{ txt }}
              </button>
            </div>
          </div>
          <label class="full">
            <span>禁忌/注意事项</span>
            <textarea v-model="serviceForm.contraindicationNote" rows="2" placeholder="例如：眼尾易敏感、对某类胶水不适"></textarea>
          </label>
          <div class="quickBlock full warningQuick">
            <span>注意快选</span>
            <div class="quickRow">
              <button
                v-for="txt in contraindicationQuickNotes"
                :key="txt"
                type="button"
                class="quickBtn"
                @click="appendServiceText('contraindicationNote', txt)"
              >
                {{ txt }}
              </button>
            </div>
          </div>
          <label class="full">
            <span>下次建议</span>
            <textarea v-model="serviceForm.nextSuggestion" rows="2" placeholder="例如：下次可尝试短款猫眼，建议 4 周后护理"></textarea>
          </label>
          <div class="quickBlock full">
            <span>建议快选</span>
            <div class="quickRow">
              <button
                v-for="txt in nextSuggestionQuickNotes"
                :key="txt"
                type="button"
                class="quickBtn"
                @click="appendServiceText('nextSuggestion', txt)"
              >
                {{ txt }}
              </button>
            </div>
          </div>
          <label class="full">
            <span>服务备注</span>
            <textarea v-model="serviceForm.note" rows="2" placeholder="可稍后补充"></textarea>
          </label>
        </div>

        <div v-if="serviceImages.length" class="imageGrid">
          <div v-for="(url, idx) in serviceImages" :key="url" class="imageTile">
            <img :src="url" alt="" />
            <button class="imageRemove" type="button" @click="serviceImages.splice(idx, 1)">移除</button>
          </div>
        </div>

        <div class="dialogActions">
          <button class="btn" @click="serviceDlg.close()">关闭</button>
          <button class="btn primary" :disabled="savingServiceRecord" @click="saveServiceRecord">
            {{ savingServiceRecord ? '保存中' : '保存并完成' }}
          </button>
        </div>
      </div>
    </dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import {
  AlertTriangle,
  CalendarCheck,
  CheckCircle2,
  Clock3,
  Flag,
  MapPinCheck,
  Play,
  Plus,
  RefreshCw,
  Scissors,
  X,
} from '@lucide/vue'
import { api } from '../../services/api'

const date = ref(localDate())
const list = ref([])
const techs = ref([])
const serviceItems = ref([])

const createDlg = ref(null)
const confirmDlg = ref(null)
const serviceDlg = ref(null)
const customerType = ref('guest')
const memberIdText = ref('')
const selectedServiceIds = ref([])
const startLocal = ref('')
const endLocal = ref('')
const current = ref(null)
const confirmEndLocal = ref('')
const serviceImages = ref([])
const savingServiceRecord = ref(false)
const serviceForm = reactive({
  startedLocal: '',
  finishedLocal: '',
  actualPayYuan: '',
  preferenceNote: '',
  contraindicationNote: '',
  nextSuggestion: '',
  note: '',
})

const confirmEndPresets = [
  { label: '1 小时', minutes: 60 },
  { label: '1.5 小时', minutes: 90 },
  { label: '2 小时', minutes: 120 },
  { label: '2.5 小时', minutes: 150 },
  { label: '3 小时', minutes: 180 },
]

const preferenceQuickNotes = ['喜欢自然款', '显白裸粉', '短款', '细闪', '猫眼', '不喜欢太夸张']
const contraindicationQuickNotes = ['眼尾易敏感', '胶水敏感', '不贴钻', '指缘易干', '赶时间']
const nextSuggestionQuickNotes = ['建议 3-4 周后护理', '下次可尝试短款猫眼', '下次保留本次长度', '下次尝试晕染', '注意加强保湿']

const form = reactive({
  technician_id: 0,
  member_id: null,
  guest_name: '',
  guest_phone: '',
  style_id: null,
  deposit_cents: 0,
  note: '',
})

const techMap = computed(() => {
  const m = {}
  techs.value.forEach((t) => {
    m[t.id] = t
  })
  return m
})

const pendingList = computed(() => list.value.filter((a) => a.status === 'pending'))
const confirmedCount = computed(() => list.value.filter((a) => ['confirmed', 'booked'].includes(a.status)).length)
const inServiceCount = computed(() => list.value.filter((a) => a.status === 'in_service').length)
const completedCount = computed(() => list.value.filter((a) => a.status === 'completed').length)

const stats = computed(() => [
  { label: '待确认', value: pendingList.value.length, icon: Clock3 },
  { label: '已确认', value: confirmedCount.value, icon: CalendarCheck },
  { label: '服务中', value: inServiceCount.value, icon: Scissors },
  { label: '已完成', value: completedCount.value, icon: CheckCircle2 },
])

const dateLabel = computed(() => {
  const d = new Date(`${date.value}T00:00:00`)
  if (Number.isNaN(d.getTime())) return date.value
  return d.toLocaleDateString('zh-CN', { month: 'long', day: 'numeric', weekday: 'short' })
})

function localDate(offset = 0) {
  const d = new Date()
  d.setDate(d.getDate() + offset)
  d.setMinutes(d.getMinutes() - d.getTimezoneOffset())
  return d.toISOString().slice(0, 10)
}

function fmt(s) {
  if (!s) return '-'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return String(s).replace('T', ' ').slice(0, 16)
  return d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false })
}

function toLocalInput(s) {
  const d = s ? new Date(s) : new Date()
  if (Number.isNaN(d.getTime())) return ''
  d.setMinutes(d.getMinutes() - d.getTimezoneOffset())
  return d.toISOString().slice(0, 16)
}

function localInputToISO(value) {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  return d.toISOString()
}

function applyConfirmEndPreset(minutes) {
  if (!current.value?.start_at) return
  const start = new Date(current.value.start_at)
  if (Number.isNaN(start.getTime())) return
  start.setMinutes(start.getMinutes() + Number(minutes || 0))
  confirmEndLocal.value = toLocalInput(start.toISOString())
}

function appendServiceText(field, text) {
  const value = String(text || '').trim()
  if (!value || !(field in serviceForm)) return
  const existing = String(serviceForm[field] || '').trim()
  if (!existing) {
    serviceForm[field] = value
    return
  }
  if (existing.includes(value)) return
  serviceForm[field] = `${existing}；${value}`
}

function endText(a) {
  if (!a?.end_at || a.status === 'pending' || a.end_at === a.start_at) return '待确认'
  return fmt(a.end_at)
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

function customerText(a) {
  if (!a) return '-'
  if (a.guest_name) return `${a.guest_name}${a.guest_phone ? ` · ${a.guest_phone}` : ''}`
  if (a.guest_phone) return a.guest_phone
  if (a.member_id) return `会员 #${a.member_id}`
  return `预约 #${a.id}`
}

function techText(a) {
  return techMap.value[a?.technician_id]?.name || `员工 #${a?.technician_id || '-'}`
}

function appointmentItems(a) {
  return Array.isArray(a?.items) ? a.items.filter((item) => item?.service_item_id) : []
}

function itemText(item) {
  const name = item?.service_name || `项目 #${item?.service_item_id || '-'}`
  const qty = Number(item?.quantity || 1)
  return qty > 1 ? `${name} x${qty}` : name
}

function serviceItemByID(id) {
  return serviceItems.value.find((item) => Number(item.id) === Number(id))
}

function estimateAppointmentPayCents(a) {
  return appointmentItems(a).reduce((sum, item) => {
    const service = serviceItemByID(item.service_item_id)
    if (!service) return sum
    const qty = Math.max(1, Number(item.quantity || 1))
    let price = Number(service.price_cents || 0)
    if (a?.member && Number(service.member_price_cents || 0) > 0) {
      price = Number(service.member_price_cents || 0)
    }
    return sum + price * qty
  }, 0)
}

function centsInputText(cents) {
  if (!cents) return ''
  return (Number(cents || 0) / 100).toFixed(2).replace(/\.00$/, '')
}

function profileLine(a) {
  const member = a?.member
  if (!member) return ''
  const parts = []
  if (member.service_count) parts.push(`服务 ${member.service_count} 次`)
  if (member.total_spend_cents) parts.push(`累计 ¥${(Number(member.total_spend_cents || 0) / 100).toFixed(0)}`)
  if (member.last_visit_at) parts.push(`上次到店 ${shortDate(member.last_visit_at)}`)
  return parts.join(' · ')
}

function signalPreference(a) {
  return a?.member?.preferences || a?.last_service?.preference_note || ''
}

function signalContraindication(a) {
  return a?.member?.contraindications || a?.last_service?.contraindication_note || ''
}

function lastSuggestion(a) {
  return a?.last_service?.next_suggestion || ''
}

function signalNote(a) {
  return a?.member?.note || a?.last_service?.note || ''
}

function lastServiceText(a) {
  const last = a?.last_service
  if (!last) return ''
  const parts = []
  if (last.finished_at) parts.push(fmt(last.finished_at))
  if (last.duration_minutes) parts.push(`${last.duration_minutes} 分钟`)
  if (last.actual_pay_cents) parts.push(`¥${(Number(last.actual_pay_cents || 0) / 100).toFixed(0)}`)
  return parts.join(' · ')
}

function shortDate(value) {
  if (!value) return ''
  return String(value).slice(0, 10)
}

function hasCustomerSignal(a) {
  return Boolean(
    profileLine(a) ||
      signalPreference(a) ||
      signalContraindication(a) ||
      lastServiceText(a) ||
      lastSuggestion(a) ||
      signalNote(a),
  )
}

function canArrive(a) {
  return ['confirmed', 'booked'].includes(a.status)
}

function canStart(a) {
  return ['confirmed', 'booked', 'arrived'].includes(a.status)
}

function canFinish(a) {
  return ['in_service', 'arrived'].includes(a.status)
}

function canNoShow(a) {
  return ['confirmed', 'booked', 'arrived'].includes(a.status)
}

function canCancel(a) {
  return ['pending', 'confirmed', 'booked', 'arrived'].includes(a.status)
}

function toggleService(id) {
  if (selectedServiceIds.value.includes(id)) {
    selectedServiceIds.value = selectedServiceIds.value.filter((x) => x !== id)
  } else {
    selectedServiceIds.value = [...selectedServiceIds.value, id]
  }
}

async function load() {
  const params = {}
  if (date.value) params.date = date.value
  list.value = (await api.get('/appointments', { params })) || []
}

async function loadBase() {
  const [t, s] = await Promise.all([api.get('/technicians'), api.get('/services/items')])
  techs.value = t.list || t || []
  serviceItems.value = (s.list || s || []).filter((x) => x.is_active)
}

function openCreate() {
  customerType.value = 'guest'
  memberIdText.value = ''
  selectedServiceIds.value = []
  startLocal.value = ''
  endLocal.value = ''
  Object.assign(form, {
    technician_id: 0,
    member_id: null,
    guest_name: '',
    guest_phone: '',
    style_id: null,
    deposit_cents: 0,
    note: '',
  })
  createDlg.value?.showModal()
}

function openConfirm(a) {
  current.value = a
  confirmEndLocal.value = toLocalInput(a.end_at && a.end_at !== a.start_at ? a.end_at : a.start_at)
  confirmDlg.value?.showModal()
}

function openServiceRecord(a) {
  current.value = a
  Object.assign(serviceForm, {
    startedLocal: toLocalInput(a.started_at || a.start_at),
    finishedLocal: toLocalInput(new Date().toISOString()),
    actualPayYuan: centsInputText(estimateAppointmentPayCents(a)),
    preferenceNote: signalPreference(a),
    contraindicationNote: signalContraindication(a),
    nextSuggestion: '',
    note: '',
  })
  serviceImages.value = []
  serviceDlg.value?.showModal()
}

async function save() {
  if (!form.technician_id) return window.alert('请选择员工')
  if (!selectedServiceIds.value.length) return window.alert('请选择至少一个项目')
  const startAt = localInputToISO(startLocal.value)
  if (!startAt) return window.alert('请选择开始时间')
  const payload = {
    technician_id: form.technician_id,
    guest_name: form.guest_name.trim(),
    guest_phone: form.guest_phone.trim(),
    start_at: startAt,
    note: form.note.trim(),
    items: selectedServiceIds.value.map((id) => ({ service_item_id: id, quantity: 1 })),
  }
  const endAt = localInputToISO(endLocal.value)
  if (endAt) payload.end_at = endAt

  if (customerType.value === 'member') {
    const mid = Number(memberIdText.value || 0)
    if (!mid) return window.alert('请输入会员ID')
    payload.member_id = mid
    payload.guest_name = ''
    payload.guest_phone = ''
  } else if (!payload.guest_phone) {
    return window.alert('请输入手机号')
  }

  await api.post('/appointments', payload)
  createDlg.value?.close()
  await load()
}

async function confirmAppointment() {
  if (!current.value) return
  const endAt = localInputToISO(confirmEndLocal.value)
  if (!endAt) return window.alert('请选择结束时间')
  await api.put(`/appointments/${current.value.id}`, { status: 'confirmed', end_at: endAt })
  confirmDlg.value?.close()
  await load()
}

async function setStatus(a, status) {
  if (status === 'cancelled' && !window.confirm('确认取消该预约？')) return
  if (status === 'no_show' && !window.confirm('确认标记为爽约？')) return
  await api.put(`/appointments/${a.id}`, { status })
  await load()
}

async function uploadServiceImages(e) {
  const files = Array.from(e.target?.files || [])
  if (!files.length) return
  for (const file of files) {
    const fd = new FormData()
    fd.append('file', file)
    const data = await api.post('/uploads', fd, { headers: { 'Content-Type': 'multipart/form-data' } })
    if (data?.url) serviceImages.value.push(data.url)
  }
  e.target.value = ''
}

async function saveServiceRecord() {
  if (!current.value) return
  const finishedAt = localInputToISO(serviceForm.finishedLocal)
  if (!finishedAt) return window.alert('请选择结束时间')
  const startedAt = localInputToISO(serviceForm.startedLocal)
  const amountText = String(serviceForm.actualPayYuan || '').trim()
  savingServiceRecord.value = true
  try {
    const payload = {
      appointment_id: current.value.id,
      started_at: startedAt || undefined,
      finished_at: finishedAt,
      preference_note: serviceForm.preferenceNote.trim(),
      contraindication_note: serviceForm.contraindicationNote.trim(),
      next_suggestion: serviceForm.nextSuggestion.trim(),
      note: serviceForm.note.trim(),
      image_urls: serviceImages.value,
    }
    if (amountText !== '') {
      payload.actual_pay_cents = Math.max(0, Math.round(Number(amountText || 0) * 100))
    }
    await api.post('/service_records', payload)
    serviceDlg.value?.close()
    await load()
  } finally {
    savingServiceRecord.value = false
  }
}

onMounted(async () => {
  await loadBase()
  await load()
})
</script>

<style scoped>
.apptPage {
  display: grid;
  gap: 14px;
}

.apptHeader {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background:
    linear-gradient(135deg, rgba(255, 255, 255, 0.96), rgba(249, 229, 235, 0.68)),
    var(--paper);
  box-shadow: var(--shadow-card);
}

.apptHeader p {
  margin: 4px 0 0;
  color: var(--ink-soft);
  font-weight: 800;
}

.headerTools {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  flex-wrap: wrap;
}

.dateInput {
  width: 150px;
}

.statsGrid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.statCard {
  min-height: 86px;
  display: grid;
  align-content: center;
  gap: 4px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 251, 252, 0.94);
  box-shadow: var(--shadow-card);
}

.statCard svg {
  color: var(--rose-deep);
}

.statCard span {
  color: var(--ink-soft);
  font-size: 13px;
  font-weight: 850;
}

.statCard strong {
  color: var(--ink);
  font-size: 24px;
  line-height: 1;
}

.priorityPanel,
.listPanel {
  display: grid;
  gap: 10px;
}

.panelTitle {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--ink);
}

.panelTitle strong {
  font-size: 17px;
}

.panelTitle span {
  min-width: 24px;
  min-height: 24px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  color: #fff;
  background: var(--rose-deep);
  font-weight: 900;
  font-size: 12px;
}

.cardGrid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.apptCard {
  display: grid;
  gap: 12px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 251, 252, 0.96);
  box-shadow: var(--shadow-card);
}

.apptCard.pending {
  border-color: rgba(191, 82, 109, 0.36);
  background:
    linear-gradient(135deg, rgba(255, 246, 249, 0.98), rgba(255, 251, 252, 0.96));
}

.cardTop {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.cardTop strong,
.cardTop span {
  display: block;
}

.cardTop strong {
  color: var(--ink);
  font-size: 16px;
}

.cardTop div > span {
  color: var(--ink-soft);
  font-size: 13px;
  font-weight: 800;
}

.timeLine {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--ink);
  font-weight: 900;
}

.timeLine svg {
  color: var(--rose-deep);
}

.apptCard p {
  margin: 0;
  color: var(--ink-soft);
  font-weight: 760;
}

.serviceSummary {
  display: flex;
  gap: 7px;
  flex-wrap: wrap;
}

.serviceSummary span {
  min-height: 28px;
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  padding: 0 9px;
  border: 1px solid rgba(91, 37, 53, 0.12);
  border-radius: 999px;
  color: var(--rose-deep);
  background: rgba(191, 82, 109, 0.08);
  font-size: 12px;
  font-weight: 900;
  overflow-wrap: anywhere;
}

.customerSignal {
  display: grid;
  gap: 7px;
  padding: 10px;
  border: 1px solid rgba(107, 143, 130, 0.18);
  border-radius: var(--radius);
  background: rgba(248, 252, 249, 0.76);
}

.serviceContext {
  margin-bottom: 12px;
}

.signalLine {
  display: grid;
  grid-template-columns: 42px minmax(0, 1fr);
  gap: 8px;
  align-items: start;
}

.signalLine span {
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

.signalLine strong {
  min-width: 0;
  color: var(--ink);
  font-size: 13px;
  line-height: 1.55;
  font-weight: 820;
  overflow-wrap: anywhere;
}

.signalLine.warning span {
  color: #8e3030;
  background: rgba(164, 67, 67, 0.12);
}

.signalLine.warning strong {
  color: #8e3030;
}

.signalLine.neutral span {
  color: rgba(42, 32, 36, 0.62);
  background: rgba(42, 32, 36, 0.08);
}

.cardActions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.statusPill {
  flex: 0 0 auto;
  min-height: 26px;
  display: inline-flex;
  align-items: center;
  padding: 0 9px;
  border-radius: 999px;
  color: var(--ink);
  background: rgba(91, 37, 53, 0.08);
  font-size: 12px;
  font-weight: 900;
}

.s-pending {
  color: #7c3045;
  background: rgba(191, 82, 109, 0.14);
}

.s-confirmed,
.s-booked {
  color: #315d51;
  background: rgba(107, 143, 130, 0.18);
}

.s-arrived,
.s-in_service {
  color: #805d1e;
  background: rgba(195, 161, 91, 0.24);
}

.s-completed {
  color: #385c47;
  background: rgba(73, 139, 91, 0.16);
}

.s-cancelled,
.s-no_show {
  color: rgba(42, 32, 36, 0.56);
  background: rgba(42, 32, 36, 0.08);
}

.dangerBtn {
  border-color: rgba(191, 82, 109, 0.52);
  color: #fff;
  background: var(--lacquer);
}

.emptyState {
  padding: 22px;
  border: 1px dashed var(--line-strong);
  border-radius: var(--radius);
  color: var(--ink-soft);
  font-weight: 900;
  text-align: center;
}

.dlg {
  width: min(720px, 94vw);
  border: none;
  padding: 0;
  background: transparent;
}

.dlg::backdrop {
  background: rgba(47, 32, 40, 0.32);
}

.dlgBox {
  width: 100%;
  max-height: min(86vh, 760px);
  overflow-y: auto;
  padding: 18px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--paper);
  box-shadow: var(--shadow-float);
}

.dlgBox.small {
  max-width: 460px;
  margin: auto;
}

.dlgTitle {
  margin-bottom: 14px;
  font-family: var(--font-display);
  font-size: 20px;
}

.formGrid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

label span,
.labelText {
  display: block;
  margin-bottom: 6px;
  color: var(--ink-soft);
  font-size: 13px;
  font-weight: 850;
}

.full {
  grid-column: 1 / -1;
}

.servicePick {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.serviceChip {
  min-height: 36px;
  padding: 0 12px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  color: var(--ink);
  background: #fff;
  font-weight: 850;
  cursor: pointer;
}

.serviceChip.selected {
  border-color: rgba(124, 48, 69, 0.72);
  color: #fff;
  background: linear-gradient(135deg, #7c3045, #bf526d);
}

.quickBlock {
  display: grid;
  gap: 8px;
  padding: 10px;
  border: 1px solid rgba(107, 143, 130, 0.16);
  border-radius: var(--radius);
  background: rgba(248, 252, 249, 0.72);
}

.quickBlock > span {
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 900;
}

.warningQuick {
  border-color: rgba(164, 67, 67, 0.16);
  background: rgba(164, 67, 67, 0.055);
}

.quickRow {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.compactQuick {
  margin-top: -4px;
}

.quickBtn {
  min-height: 32px;
  padding: 0 10px;
  border: 1px solid rgba(91, 37, 53, 0.14);
  border-radius: var(--radius);
  color: var(--ink);
  background: #fff;
  font-size: 12px;
  font-weight: 900;
  cursor: pointer;
}

.quickBtn:hover {
  border-color: rgba(191, 82, 109, 0.36);
  color: var(--rose-deep);
}

.dialogActions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 16px;
}

.confirmSummary {
  display: grid;
  gap: 4px;
  margin-bottom: 12px;
  padding: 12px;
  border-radius: var(--radius);
  background: var(--surface-muted);
}

.confirmSummary span {
  color: var(--ink-soft);
  font-weight: 800;
}

.serviceRecordItems {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: -2px 0 12px;
}

.serviceRecordItems span {
  min-height: 30px;
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  padding: 0 10px;
  border-radius: 999px;
  color: var(--rose-deep);
  background: rgba(191, 82, 109, 0.1);
  font-size: 12px;
  font-weight: 900;
  overflow-wrap: anywhere;
}

.fileInput {
  padding-top: 7px;
}

.imageGrid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  margin-top: 14px;
}

.imageTile {
  position: relative;
  aspect-ratio: 1;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--surface-muted);
}

.imageTile img {
  width: 100%;
  height: 100%;
  display: block;
  object-fit: cover;
}

.imageRemove {
  position: absolute;
  right: 6px;
  bottom: 6px;
  min-height: 28px;
  border: none;
  border-radius: var(--radius);
  color: #fff;
  background: rgba(47, 32, 40, 0.72);
  font-size: 12px;
  font-weight: 900;
  cursor: pointer;
}

@media (max-width: 920px) {
  .apptHeader {
    align-items: stretch;
    flex-direction: column;
  }

  .headerTools {
    justify-content: stretch;
  }

  .dateInput,
  .headerTools .btn {
    flex: 1 1 130px;
  }

  .statsGrid,
  .cardGrid,
  .formGrid {
    grid-template-columns: 1fr;
  }

  .cardActions .btn {
    flex: 1 1 116px;
  }

  .imageGrid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
