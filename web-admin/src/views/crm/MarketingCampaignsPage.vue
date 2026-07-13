<template>
  <div class="marketingPage">
    <div class="topbar marketingTopbar">
      <div class="titleBlock">
        <div class="h">活动运营</div>
        <div class="subline">客户筛选 · 活动名单 · 跟进状态</div>
      </div>
      <div class="row topActions">
        <button class="btn" :disabled="loading" title="刷新" @click="loadCampaigns">
          <RefreshCw :size="16" />
          <span>刷新</span>
        </button>
        <button class="btn primary" @click="openNew">
          <Plus :size="16" />
          <span>新增活动</span>
        </button>
      </div>
    </div>

    <section class="metricStrip" aria-label="活动指标">
      <div class="metric">
        <span>活动数</span>
        <strong>{{ campaigns.length }}</strong>
      </div>
      <div class="metric">
        <span>当前名单</span>
        <strong>{{ customers.length }}</strong>
      </div>
      <div class="metric">
        <span>已转化</span>
        <strong>{{ customerStats.converted }}</strong>
      </div>
      <div class="metric">
        <span>待联系</span>
        <strong>{{ customerStats.targeted }}</strong>
      </div>
    </section>

    <section class="workbench">
      <aside class="panel campaignPanel">
        <div class="panelHead">
          <div>
            <div class="h2">活动列表</div>
            <div class="panelMeta">{{ loading ? '加载中' : `${campaigns.length} 个活动` }}</div>
          </div>
        </div>

        <div class="campaignList">
          <button
            v-for="campaign in campaigns"
            :key="campaign.id"
            class="campaignRow"
            :class="{ active: campaign.id === selectedId }"
            @click="selectCampaign(campaign)"
          >
            <div class="campaignRowTop">
              <strong>{{ campaign.name }}</strong>
              <span class="statusPill" :class="`status-${campaign.status || 'draft'}`">
                {{ campaignStatusText(campaign.status) }}
              </span>
            </div>
            <div class="campaignOffer">{{ campaign.offer_text || '未填写活动权益' }}</div>
            <div class="campaignMeta">
              <span>{{ goalText(campaign.goal) }}</span>
              <span>{{ campaignTime(campaign) }}</span>
            </div>
          </button>

          <div v-if="!loading && !campaigns.length" class="emptyState">
            <Megaphone :size="24" />
            <span>暂无活动</span>
          </div>
        </div>
      </aside>

      <section class="panel targetPanel">
        <template v-if="selectedCampaign">
          <div class="campaignHero">
            <div class="heroMain">
              <div class="eyebrow">{{ goalText(selectedCampaign.goal) }}</div>
              <h2>{{ selectedCampaign.name }}</h2>
              <p>{{ selectedCampaign.offer_text || '未填写活动权益' }}</p>
            </div>
            <div class="heroActions">
              <button class="btn" @click="openEdit(selectedCampaign)">
                <PencilLine :size="16" />
                <span>编辑</span>
              </button>
              <button class="btn" :disabled="!customers.length || sending" @click="openSendDialog">
                <Send :size="16" />
                <span>发送通知</span>
              </button>
              <button class="btn primary" :disabled="customersLoading" @click="refreshCustomers">
                <Target :size="16" />
                <span>生成名单</span>
              </button>
            </div>
          </div>

          <div class="filterChips">
            <span v-for="chip in filterChips" :key="chip">{{ chip }}</span>
            <span v-if="!filterChips.length">全部活跃客户</span>
          </div>

          <div class="statusBar">
            <div class="statusStat">
              <span>待联系</span>
              <strong>{{ customerStats.targeted }}</strong>
            </div>
            <div class="statusStat">
              <span>已联系</span>
              <strong>{{ customerStats.contacted }}</strong>
            </div>
            <div class="statusStat">
              <span>已转化</span>
              <strong>{{ customerStats.converted }}</strong>
            </div>
            <div class="statusStat">
              <span>已排除</span>
              <strong>{{ customerStats.excluded }}</strong>
            </div>
          </div>

          <div class="targetToolbar">
            <label class="searchField">
              <Search :size="16" />
              <input v-model="customerKeyword" placeholder="搜姓名、手机号、偏好、最近项目" />
            </label>
            <select v-model="customerStatusFilter">
              <option value="">全部状态</option>
              <option value="targeted">待联系</option>
              <option value="contacted">已联系</option>
              <option value="converted">已转化</option>
              <option value="excluded">已排除</option>
            </select>
            <div class="targetCount">显示 {{ visibleCustomers.length }} / {{ customers.length }}</div>
          </div>

          <div class="customerList">
            <article v-for="customer in visibleCustomers" :key="customer.member_id" class="customerItem">
              <div class="customerMain">
                <div class="customerTop">
                  <strong>{{ customer.name || `#${customer.member_id}` }}</strong>
                  <span class="statusPill" :class="`status-${customer.status || 'targeted'}`">
                    {{ customerStatusText(customer.status) }}
                  </span>
                </div>
                <div class="phoneLine">
                  <PhoneCall :size="14" />
                  <span>{{ customer.phone || '-' }}</span>
                </div>
                <div class="reason">{{ customer.reason || '符合活动筛选条件' }}</div>
                <div class="crmSignals">
                  <div>
                    <span>服务次数</span>
                    <strong>{{ customer.service_count || 0 }} 次</strong>
                  </div>
                  <div>
                    <span>累计实收</span>
                    <strong>{{ formatMoney(customer.total_spend_cents || 0) }}</strong>
                  </div>
                  <div>
                    <span>上次到店</span>
                    <strong>{{ customerLastVisitText(customer) }}</strong>
                  </div>
                </div>
                <div v-if="customer.preferences || customer.contraindications" class="signalStack">
                  <div v-if="customer.preferences">
                    <HeartPulse :size="14" />
                    <span>偏好</span>
                    <strong>{{ customer.preferences }}</strong>
                  </div>
                  <div v-if="customer.contraindications" class="warn">
                    <ShieldAlert :size="14" />
                    <span>注意</span>
                    <strong>{{ customer.contraindications }}</strong>
                  </div>
                </div>
                <div v-if="customer.last_service_summary" class="lastServiceBox">
                  <div class="lastServiceTitle">
                    <Clock3 :size="14" />
                    <span>最近服务</span>
                  </div>
                  <div class="lastServiceText">
                    <strong>{{ customer.last_service_summary }}</strong>
                    <span>{{ shortDate(customer.last_service_at) }}</span>
                    <span v-if="customer.last_service_duration_minutes">{{ customer.last_service_duration_minutes }} 分钟</span>
                    <span v-if="customer.last_service_pay_cents">{{ formatMoney(customer.last_service_pay_cents) }}</span>
                  </div>
                </div>
                <div class="followNote">
                  <textarea v-model="customer.note" rows="2" placeholder="跟进备注：例如已微信沟通、客户考虑中、约下周"></textarea>
                  <div class="quickNoteBar">
                    <button v-for="note in customerQuickNotes" :key="note" class="noteChip" @click="appendCustomerNote(customer, note)">
                      {{ note }}
                    </button>
                  </div>
                </div>
              </div>
              <div class="customerActions">
                <a v-if="customer.phone" class="btn iconBtn" :href="`tel:${customer.phone}`" title="拨打电话">
                  <PhoneCall :size="16" />
                </a>
                <button v-if="customer.phone" class="btn iconBtn" title="复制手机号" @click="copyPhone(customer.phone)">
                  <Clipboard :size="16" />
                </button>
                <RouterLink class="btn iconBtn" :to="`/members/${customer.member_id}`" title="客户档案">
                  <UsersRound :size="16" />
                </RouterLink>
                <button class="btn miniBtn" @click="updateCustomerStatus(customer, 'contacted')">已联系</button>
                <button class="btn miniBtn success" @click="updateCustomerStatus(customer, 'converted')">
                  <CheckCircle2 :size="15" />
                  <span>转化</span>
                </button>
                <button class="btn miniBtn danger" @click="updateCustomerStatus(customer, 'excluded')">
                  <Ban :size="15" />
                  <span>排除</span>
                </button>
              </div>
            </article>

            <div v-if="!customersLoading && customers.length && !visibleCustomers.length" class="emptyState targetEmpty">
              <Search :size="26" />
              <span>没有匹配客户</span>
            </div>
            <div v-if="!customersLoading && !customers.length" class="emptyState targetEmpty">
              <Target :size="26" />
              <span>暂无客户名单</span>
            </div>
            <div v-if="customersLoading" class="emptyState targetEmpty">
              <RefreshCw :size="24" />
              <span>名单加载中</span>
            </div>
          </div>
        </template>

        <div v-else class="emptyState bigEmpty">
          <Megaphone :size="30" />
          <span>先新增一个活动</span>
        </div>
      </section>
    </section>

    <dialog ref="dlg" class="dlg">
      <div class="dlgBox">
        <div class="dialogHead">
          <div class="dlgTitle">{{ editing?.id ? '编辑活动' : '新增活动' }}</div>
          <button class="btn iconBtn" title="关闭" @click="closeDialog">
            <X :size="16" />
          </button>
        </div>

        <div class="formGrid">
          <div class="field span2">
            <div class="label">活动名称 *</div>
            <input v-model="form.name" class="input" placeholder="例如：沉睡高价值客户唤醒" />
          </div>
          <div class="field">
            <div class="label">活动目标</div>
            <select v-model="form.goal">
              <option value="wake_dormant">唤醒沉睡客户</option>
              <option value="retain_high_value">维护高价值客户</option>
              <option value="birthday">生日月关怀</option>
              <option value="item_recall">项目复购提醒</option>
              <option value="custom">自定义</option>
            </select>
          </div>
          <div class="field">
            <div class="label">状态</div>
            <select v-model="form.status">
              <option value="draft">草稿</option>
              <option value="active">进行中</option>
              <option value="archived">已归档</option>
            </select>
          </div>
          <div class="field">
            <div class="label">开始时间</div>
            <input v-model="form.start_at" class="input" type="datetime-local" />
          </div>
          <div class="field">
            <div class="label">结束时间</div>
            <input v-model="form.end_at" class="input" type="datetime-local" />
          </div>
          <div class="field span2">
            <div class="label">活动权益</div>
            <textarea v-model="form.offer_text" rows="3" placeholder="例如：护理项目立减 50 元，可微信私聊预约"></textarea>
          </div>
        </div>

        <div class="sectionTitle">筛选条件</div>
        <div class="formGrid">
          <div class="field">
            <div class="label">关键词</div>
            <input v-model="form.keyword" class="input" placeholder="姓名或手机号" />
          </div>
          <div class="field">
            <div class="label">客户标签</div>
            <input v-model="form.tags_csv" class="input" placeholder="高价值,需回访" />
          </div>
          <div class="field">
            <div class="label">久未到店天数</div>
            <input v-model="form.dormant_days" class="input" inputmode="numeric" placeholder="例如 45" />
          </div>
          <div class="field">
            <div class="label">做过项目</div>
            <select v-model="form.service_item_id">
              <option value="">不限</option>
              <option v-for="item in serviceItems" :key="item.id" :value="String(item.id)">{{ item.name }}</option>
            </select>
          </div>
          <div class="field">
            <div class="label">服务次数下限</div>
            <input v-model="form.min_service_count" class="input" inputmode="numeric" />
          </div>
          <div class="field">
            <div class="label">服务次数上限</div>
            <input v-model="form.max_service_count" class="input" inputmode="numeric" />
          </div>
          <div class="field">
            <div class="label">累计消费下限（元）</div>
            <input v-model="form.min_spend_yuan" class="input" inputmode="decimal" />
          </div>
          <div class="field">
            <div class="label">累计消费上限（元）</div>
            <input v-model="form.max_spend_yuan" class="input" inputmode="decimal" />
          </div>
          <label class="toggleField span2">
            <input v-model="form.birthday_month" type="checkbox" />
            <span>仅筛选本月生日客户</span>
          </label>
          <div class="field span2">
            <div class="label">备注</div>
            <textarea v-model="form.note" rows="2"></textarea>
          </div>
        </div>

        <div class="dialogFoot">
          <button class="btn" @click="closeDialog">取消</button>
          <button class="btn primary" :disabled="saving" @click="saveCampaign">
            <Save :size="16" />
            <span>保存</span>
          </button>
        </div>
      </div>
    </dialog>

    <dialog ref="sendDlg" class="dlg">
      <div class="dlgBox sendBox">
        <div class="dialogHead">
          <div>
            <div class="dlgTitle">发送活动通知</div>
            <div class="dialogMeta">{{ selectedCampaign?.name || '-' }}</div>
          </div>
          <button class="btn iconBtn" title="关闭" @click="closeSendDialog">
            <X :size="16" />
          </button>
        </div>

        <div class="sendSummary">
          <div>
            <span>待联系</span>
            <strong>{{ customerStats.targeted }}</strong>
          </div>
          <div>
            <span>已联系</span>
            <strong>{{ customerStats.contacted }}</strong>
          </div>
          <div>
            <span>总名单</span>
            <strong>{{ customers.length }}</strong>
          </div>
        </div>

        <div class="formGrid sendFormGrid">
          <div class="field">
            <div class="label">发送对象</div>
            <select v-model="sendForm.status">
              <option value="targeted">仅待联系客户</option>
              <option value="contacted">仅已联系客户</option>
              <option value="all">待联系 + 已联系</option>
            </select>
          </div>
          <div class="field">
            <div class="label">通知标题</div>
            <input v-model="sendForm.title" class="input" maxlength="64" />
          </div>
          <div class="field span2">
            <div class="label">通知内容</div>
            <textarea v-model="sendForm.message" rows="5" maxlength="500"></textarea>
          </div>
        </div>

        <div class="dialogFoot">
          <button class="btn" @click="closeSendDialog">取消</button>
          <button class="btn primary" :disabled="sending || !canSendNotification" @click="sendCampaignNotifications">
            <Send :size="16" />
            <span>{{ sending ? '发送中' : '确认发送' }}</span>
          </button>
        </div>
      </div>
    </dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  Ban,
  CheckCircle2,
  Clipboard,
  Clock3,
  HeartPulse,
  Megaphone,
  PencilLine,
  PhoneCall,
  Plus,
  RefreshCw,
  Save,
  Search,
  Send,
  ShieldAlert,
  Target,
  UsersRound,
  X,
} from '@lucide/vue'
import { api } from '../../services/api'

const route = useRoute()
const campaigns = ref([])
const customers = ref([])
const serviceItems = ref([])
const selectedId = ref(0)
const loading = ref(false)
const customersLoading = ref(false)
const saving = ref(false)
const sending = ref(false)
const customerKeyword = ref('')
const customerStatusFilter = ref('')
const dlg = ref(null)
const sendDlg = ref(null)
const editing = ref(null)

const form = reactive({
  name: '',
  goal: 'wake_dormant',
  offer_text: '',
  status: 'draft',
  start_at: '',
  end_at: '',
  keyword: '',
  tags_csv: '',
  dormant_days: '',
  min_service_count: '',
  max_service_count: '',
  min_spend_yuan: '',
  max_spend_yuan: '',
  service_item_id: '',
  birthday_month: false,
  note: '',
})

const sendForm = reactive({
  status: 'targeted',
  title: '',
  message: '',
})

const selectedCampaign = computed(() => campaigns.value.find((item) => item.id === selectedId.value))
const customerQuickNotes = ['已微信沟通', '客户考虑中', '想看款式', '约下周', '已发活动', '不打扰']

const canSendNotification = computed(() => {
  return Boolean(selectedId.value && sendForm.title.trim() && sendForm.message.trim())
})

const customerStats = computed(() => {
  const out = { targeted: 0, contacted: 0, converted: 0, excluded: 0 }
  for (const customer of customers.value) {
    const key = customer.status || 'targeted'
    if (out[key] !== undefined) out[key] += 1
  }
  return out
})

const visibleCustomers = computed(() => {
  const keyword = customerKeyword.value.trim().toLowerCase()
  const status = customerStatusFilter.value
  return customers.value.filter((customer) => {
    if (status && (customer.status || 'targeted') !== status) return false
    if (!keyword) return true
    return customerSearchText(customer).includes(keyword)
  })
})

const filterChips = computed(() => {
  const c = selectedCampaign.value
  if (!c) return []
  const chips = []
  if (c.keyword) chips.push(`关键词：${c.keyword}`)
  if (c.tags_csv) chips.push(`标签：${c.tags_csv}`)
  if (c.dormant_days) chips.push(`${c.dormant_days} 天未到店`)
  if (c.min_service_count) chips.push(`服务 ≥ ${c.min_service_count} 次`)
  if (c.max_service_count) chips.push(`服务 ≤ ${c.max_service_count} 次`)
  if (c.min_spend_cents) chips.push(`消费 ≥ ${formatMoney(c.min_spend_cents)}`)
  if (c.max_spend_cents) chips.push(`消费 ≤ ${formatMoney(c.max_spend_cents)}`)
  if (c.service_item_id) chips.push(`做过：${serviceName(c.service_item_id)}`)
  if (c.birthday_month) chips.push('本月生日')
  return chips
})

function campaignStatusText(status) {
  return ({ draft: '草稿', active: '进行中', archived: '已归档' })[status] || '草稿'
}

function customerStatusText(status) {
  return ({ targeted: '待联系', contacted: '已联系', converted: '已转化', excluded: '已排除' })[status] || '待联系'
}

function goalText(goal) {
  return (
    {
      wake_dormant: '沉睡唤醒',
      retain_high_value: '高价值维护',
      birthday: '生日关怀',
      item_recall: '项目复购',
      custom: '自定义',
    }[goal] || '自定义'
  )
}

function formatMoney(cents) {
  return `¥${((Number(cents) || 0) / 100).toFixed(0)}`
}

function fmtDateTime(value) {
  if (!value) return '-'
  return String(value).replace('T', ' ').slice(0, 16)
}

function shortDate(value) {
  if (!value) return '-'
  return String(value).slice(0, 10)
}

function campaignTime(campaign) {
  if (!campaign.start_at && !campaign.end_at) return '长期'
  return `${fmtDateTime(campaign.start_at)} ~ ${fmtDateTime(campaign.end_at)}`
}

function serviceName(id) {
  const item = serviceItems.value.find((row) => Number(row.id) === Number(id))
  return item?.name || `#${id}`
}

function toLocalInput(value) {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function toRFC3339(value) {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  return d.toISOString()
}

function yuanToCents(value) {
  return Math.max(0, Math.round((Number(value) || 0) * 100))
}

function centsToYuan(value) {
  if (!value) return ''
  return String((Number(value) || 0) / 100)
}

function intValue(value) {
  return Math.max(0, parseInt(value || '0', 10) || 0)
}

function daysSince(value) {
  if (!value) return 0
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return 0
  return Math.max(0, Math.floor((Date.now() - d.getTime()) / 86400000))
}

function customerLastVisitText(customer) {
  if (!customer.last_visit_at) return '未记录'
  const days = daysSince(customer.last_visit_at)
  if (days <= 0) return '今天'
  if (days < 31) return `${days} 天前`
  return shortDate(customer.last_visit_at)
}

function customerSearchText(customer) {
  return [
    customer.name,
    customer.phone,
    customer.reason,
    customer.note,
    customer.preferences,
    customer.contraindications,
    customer.last_service_summary,
  ]
    .filter(Boolean)
    .join(' ')
    .toLowerCase()
}

function appendCustomerNote(customer, note) {
  const current = String(customer.note || '').trim()
  if (current.includes(note)) return
  customer.note = current ? `${current}；${note}` : note
}

async function copyPhone(phone) {
  try {
    await navigator.clipboard.writeText(phone)
    window.alert('手机号已复制')
  } catch {
    window.alert(phone)
  }
}

function queryCampaignId() {
  return Number(route.query.campaign_id || 0)
}

function resetForm() {
  Object.assign(form, {
    name: '',
    goal: 'wake_dormant',
    offer_text: '',
    status: 'draft',
    start_at: '',
    end_at: '',
    keyword: '',
    tags_csv: '',
    dormant_days: '45',
    min_service_count: '',
    max_service_count: '',
    min_spend_yuan: '',
    max_spend_yuan: '',
    service_item_id: '',
    birthday_month: false,
    note: '',
  })
}

async function loadServices() {
  const data = await api.get('/services/items')
  serviceItems.value = Array.isArray(data) ? data : data?.list || []
}

async function loadCampaigns() {
  loading.value = true
  try {
    const data = await api.get('/marketing_campaigns')
    campaigns.value = data?.list || []
    const routeId = queryCampaignId()
    if (routeId && campaigns.value.find((item) => Number(item.id) === routeId)) {
      selectedId.value = routeId
    } else if (!campaigns.value.find((item) => item.id === selectedId.value)) {
      selectedId.value = campaigns.value[0]?.id || 0
    }
    await loadCustomers()
  } finally {
    loading.value = false
  }
}

async function loadCustomers() {
  customers.value = []
  if (!selectedId.value) return
  customersLoading.value = true
  try {
    const data = await api.get(`/marketing_campaigns/${selectedId.value}/customers`)
    customers.value = data?.list || []
  } finally {
    customersLoading.value = false
  }
}

function selectCampaign(campaign) {
  selectedId.value = campaign.id
  loadCustomers()
}

function openNew() {
  editing.value = null
  resetForm()
  dlg.value?.showModal()
}

function openEdit(campaign) {
  editing.value = campaign
  Object.assign(form, {
    name: campaign.name || '',
    goal: campaign.goal || 'custom',
    offer_text: campaign.offer_text || '',
    status: campaign.status || 'draft',
    start_at: toLocalInput(campaign.start_at),
    end_at: toLocalInput(campaign.end_at),
    keyword: campaign.keyword || '',
    tags_csv: campaign.tags_csv || '',
    dormant_days: campaign.dormant_days ? String(campaign.dormant_days) : '',
    min_service_count: campaign.min_service_count ? String(campaign.min_service_count) : '',
    max_service_count: campaign.max_service_count ? String(campaign.max_service_count) : '',
    min_spend_yuan: centsToYuan(campaign.min_spend_cents),
    max_spend_yuan: centsToYuan(campaign.max_spend_cents),
    service_item_id: campaign.service_item_id ? String(campaign.service_item_id) : '',
    birthday_month: Boolean(campaign.birthday_month),
    note: campaign.note || '',
  })
  dlg.value?.showModal()
}

function closeDialog() {
  dlg.value?.close()
}

function openSendDialog() {
  if (!selectedCampaign.value) return
  Object.assign(sendForm, {
    status: customerStats.value.targeted > 0 ? 'targeted' : 'all',
    title: selectedCampaign.value.name || '活动通知',
    message: selectedCampaign.value.offer_text || '',
  })
  sendDlg.value?.showModal()
}

function closeSendDialog() {
  sendDlg.value?.close()
}

function campaignPayload() {
  return {
    name: form.name.trim(),
    goal: form.goal || 'custom',
    offer_text: form.offer_text.trim(),
    status: form.status || 'draft',
    start_at: toRFC3339(form.start_at),
    end_at: toRFC3339(form.end_at),
    keyword: form.keyword.trim(),
    tags_csv: form.tags_csv.trim(),
    dormant_days: intValue(form.dormant_days),
    min_service_count: intValue(form.min_service_count),
    max_service_count: intValue(form.max_service_count),
    min_spend_cents: yuanToCents(form.min_spend_yuan),
    max_spend_cents: yuanToCents(form.max_spend_yuan),
    service_item_id: form.service_item_id ? Number(form.service_item_id) : null,
    birthday_month: Boolean(form.birthday_month),
    note: form.note.trim(),
  }
}

async function saveCampaign() {
  if (!form.name.trim()) {
    window.alert('请输入活动名称')
    return
  }
  saving.value = true
  try {
    const payload = campaignPayload()
    let nextId = editing.value?.id || 0
    if (nextId) {
      await api.put(`/marketing_campaigns/${nextId}`, payload)
    } else {
      const row = await api.post('/marketing_campaigns', payload)
      nextId = row.id
    }
    selectedId.value = nextId
    closeDialog()
    await loadCampaigns()
  } finally {
    saving.value = false
  }
}

async function refreshCustomers() {
  if (!selectedId.value) return
  customersLoading.value = true
  try {
    const data = await api.post(`/marketing_campaigns/${selectedId.value}/refresh_customers`)
    await loadCustomers()
    window.alert(`已生成 ${data?.count || 0} 位客户`)
  } finally {
    customersLoading.value = false
  }
}

async function updateCustomerStatus(customer, status) {
  await api.put(`/marketing_campaigns/${selectedId.value}/customers/${customer.member_id}`, {
    status,
    note: customer.note || '',
  })
  await loadCustomers()
}

async function sendCampaignNotifications() {
  if (!canSendNotification.value) {
    window.alert('请填写通知标题和内容')
    return
  }
  sending.value = true
  try {
    const data = await api.post(`/marketing_campaigns/${selectedId.value}/send_notifications`, {
      status: sendForm.status,
      title: sendForm.title.trim(),
      message: sendForm.message.trim(),
    })
    closeSendDialog()
    await loadCustomers()
    const total = data?.total || 0
    const sent = data?.sent || 0
    const failed = data?.failed || 0
    const skipped = data?.skipped || 0
    window.alert(`通知发送完成：共 ${total} 人，成功 ${sent} 人，失败 ${failed} 人，跳过 ${skipped} 人`)
  } finally {
    sending.value = false
  }
}

onMounted(async () => {
  await loadServices()
  await loadCampaigns()
})

watch(
  () => route.query.campaign_id,
  async () => {
    const id = queryCampaignId()
    if (!id || id === selectedId.value) return
    selectedId.value = id
    if (campaigns.value.length) await loadCustomers()
  },
)
</script>

<style scoped>
.marketingPage {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.marketingTopbar {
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

.topActions {
  justify-content: flex-end;
}

.metricStrip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.metric {
  min-height: 82px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.92), rgba(255, 249, 251, 0.82));
  box-shadow: 0 12px 28px rgba(76, 38, 49, 0.08);
}

.metric span {
  display: block;
  color: var(--ink-soft);
  font-weight: 780;
}

.metric strong {
  display: block;
  margin-top: 6px;
  color: var(--ink);
  font-family: var(--font-display);
  font-size: 28px;
  line-height: 1;
}

.workbench {
  display: grid;
  grid-template-columns: minmax(280px, 360px) minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}

.panel {
  min-width: 0;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 251, 252, 0.9);
  box-shadow: var(--shadow-card);
  overflow: hidden;
}

.panelHead {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 16px;
  border-bottom: 1px solid var(--line);
}

.h2 {
  font-weight: 900;
}

.panelMeta {
  margin-top: 4px;
  color: var(--ink-soft);
  font-weight: 760;
  font-size: 13px;
}

.campaignList {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
  max-height: calc(100vh - 286px);
  overflow: auto;
}

.campaignRow {
  width: 100%;
  min-width: 0;
  padding: 12px;
  border: 1px solid transparent;
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.68);
  color: var(--ink);
  text-align: left;
  cursor: pointer;
}

.campaignRow:hover,
.campaignRow.active {
  border-color: rgba(191, 82, 109, 0.28);
  background: #fff;
  box-shadow: 0 10px 22px rgba(78, 39, 51, 0.08);
}

.campaignRowTop,
.customerTop {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  min-width: 0;
}

.campaignRowTop strong,
.customerTop strong {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.campaignOffer {
  margin-top: 7px;
  color: var(--ink-soft);
  font-weight: 760;
  line-height: 1.45;
}

.campaignMeta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 9px;
  color: rgba(42, 32, 36, 0.52);
  font-size: 12px;
  font-weight: 800;
}

.targetPanel {
  min-height: 540px;
}

.campaignHero {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  padding: 18px;
  border-bottom: 1px solid var(--line);
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.9), rgba(244, 223, 230, 0.56));
}

.heroMain {
  min-width: 0;
}

.eyebrow {
  color: var(--rose-deep);
  font-weight: 900;
  font-size: 13px;
}

.heroMain h2 {
  margin: 4px 0 6px;
  color: var(--ink);
  font-family: var(--font-display);
  font-size: 24px;
  line-height: 1.2;
  letter-spacing: 0;
}

.heroMain p {
  margin: 0;
  color: var(--ink-soft);
  font-weight: 760;
  line-height: 1.55;
}

.heroActions {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.filterChips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 14px 18px 4px;
}

.filterChips span {
  min-height: 30px;
  display: inline-flex;
  align-items: center;
  padding: 0 10px;
  border-radius: 999px;
  background: rgba(107, 143, 130, 0.12);
  color: #31584d;
  font-weight: 820;
  font-size: 13px;
}

.statusBar {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
  padding: 12px 18px 14px;
}

.statusStat {
  min-height: 58px;
  padding: 10px;
  border: 1px solid rgba(91, 37, 53, 0.1);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.7);
}

.statusStat span {
  display: block;
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 800;
}

.statusStat strong {
  display: block;
  margin-top: 3px;
  color: var(--ink);
  font-size: 20px;
}

.targetToolbar {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 150px auto;
  gap: 10px;
  align-items: center;
  padding: 0 18px 14px;
}

.searchField {
  min-width: 0;
  min-height: 42px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 12px;
  border: 1px solid rgba(91, 37, 53, 0.12);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.8);
  color: var(--ink-soft);
}

.searchField input {
  width: 100%;
  min-width: 0;
  border: none;
  outline: none;
  background: transparent;
  color: var(--ink);
  font: inherit;
  font-weight: 760;
}

.targetCount {
  color: var(--ink-soft);
  font-size: 13px;
  font-weight: 850;
  white-space: nowrap;
}

.customerList {
  display: grid;
  gap: 10px;
  padding: 0 18px 18px;
}

.customerItem {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(150px, 180px);
  gap: 12px;
  align-items: start;
  padding: 13px;
  border: 1px solid rgba(91, 37, 53, 0.1);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.78);
}

.customerMain {
  min-width: 0;
}

.phoneLine {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
  color: var(--ink-soft);
  font-weight: 800;
}

.reason {
  margin-top: 8px;
  color: var(--ink);
  font-weight: 760;
  line-height: 1.5;
  word-break: break-word;
}

.crmSignals {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  margin-top: 10px;
}

.crmSignals > div {
  min-width: 0;
  min-height: 58px;
  padding: 9px;
  border: 1px solid rgba(91, 37, 53, 0.08);
  border-radius: var(--radius);
  background: rgba(250, 244, 246, 0.62);
}

.crmSignals span,
.lastServiceTitle,
.signalStack span {
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 850;
}

.crmSignals strong {
  display: block;
  margin-top: 3px;
  overflow: hidden;
  color: var(--ink);
  font-size: 15px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.signalStack {
  display: grid;
  gap: 7px;
  margin-top: 9px;
}

.signalStack > div,
.lastServiceBox {
  padding: 9px 10px;
  border: 1px solid rgba(107, 143, 130, 0.18);
  border-radius: var(--radius);
  background: rgba(107, 143, 130, 0.08);
}

.signalStack > div {
  display: grid;
  grid-template-columns: auto auto minmax(0, 1fr);
  gap: 7px;
  align-items: start;
}

.signalStack .warn {
  border-color: rgba(164, 54, 64, 0.16);
  background: rgba(164, 54, 64, 0.07);
}

.signalStack strong {
  min-width: 0;
  color: var(--ink);
  font-size: 13px;
  line-height: 1.45;
  word-break: break-word;
}

.lastServiceBox {
  margin-top: 9px;
  border-color: rgba(78, 111, 156, 0.14);
  background: rgba(78, 111, 156, 0.07);
}

.lastServiceTitle {
  display: flex;
  align-items: center;
  gap: 6px;
}

.lastServiceText {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 6px;
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 820;
}

.lastServiceText strong {
  color: var(--ink);
  font-size: 13px;
}

.followNote {
  margin-top: 10px;
}

.followNote textarea {
  min-height: 58px;
  resize: vertical;
}

.quickNoteBar {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 7px;
}

.noteChip {
  min-height: 28px;
  padding: 0 9px;
  border: 1px solid rgba(91, 37, 53, 0.12);
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.7);
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 850;
  cursor: pointer;
}

.customerActions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-content: flex-start;
  justify-content: flex-end;
}

.customerActions .miniBtn {
  flex: 1 1 68px;
}

.customerActions .iconBtn {
  flex: 0 0 38px;
}

.statusPill {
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

.status-active,
.status-converted {
  background: rgba(34, 121, 91, 0.12);
  color: #226f56;
}

.status-draft,
.status-targeted {
  background: rgba(195, 161, 91, 0.18);
  color: #806428;
}

.status-contacted {
  background: rgba(78, 111, 156, 0.13);
  color: #315d8e;
}

.status-archived,
.status-excluded {
  background: rgba(42, 32, 36, 0.1);
  color: rgba(42, 32, 36, 0.62);
}

.miniBtn {
  min-height: 34px;
  padding: 0 10px;
}

.iconBtn {
  width: 38px;
  padding: 0;
}

.success {
  border-color: rgba(34, 121, 91, 0.32);
  color: #226f56;
}

.danger {
  border-color: rgba(164, 54, 64, 0.25);
  color: #93323d;
}

.emptyState {
  min-height: 140px;
  display: grid;
  place-items: center;
  align-content: center;
  gap: 8px;
  color: var(--ink-soft);
  font-weight: 850;
}

.targetEmpty {
  border: 1px dashed rgba(91, 37, 53, 0.16);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.42);
}

.bigEmpty {
  min-height: 520px;
}

.dlg::backdrop {
  background: rgba(42, 32, 36, 0.28);
}

.dlg {
  border: none;
  background: transparent;
  padding: 0;
}

.dlgBox {
  width: 920px;
  max-width: 94vw;
  max-height: 90vh;
  overflow: auto;
  padding: 16px;
  border-radius: var(--radius);
  background: #fff;
  box-shadow: var(--shadow-float);
}

.dialogHead,
.dialogFoot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.dlgTitle {
  font-size: 18px;
  font-weight: 900;
}

.dialogMeta {
  margin-top: 3px;
  color: var(--ink-soft);
  font-size: 13px;
  font-weight: 780;
}

.formGrid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-top: 12px;
}

.field,
.span2 {
  min-width: 0;
}

.span2 {
  grid-column: 1 / -1;
}

.label {
  margin-bottom: 6px;
  color: var(--ink);
  font-size: 13px;
  font-weight: 850;
}

.sectionTitle {
  margin-top: 18px;
  color: var(--ink);
  font-weight: 900;
}

.toggleField {
  min-height: 42px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid rgba(91, 37, 53, 0.13);
  border-radius: var(--radius);
  background: rgba(249, 239, 242, 0.52);
  color: var(--ink);
  font-weight: 840;
}

.toggleField input {
  width: 18px;
  height: 18px;
}

.dialogFoot {
  justify-content: flex-end;
  margin-top: 16px;
}

.sendBox {
  width: 620px;
}

.sendSummary {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  margin-top: 14px;
}

.sendSummary > div {
  min-height: 66px;
  padding: 11px;
  border: 1px solid rgba(91, 37, 53, 0.1);
  border-radius: var(--radius);
  background: rgba(250, 244, 246, 0.74);
}

.sendSummary span {
  display: block;
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 820;
}

.sendSummary strong {
  display: block;
  margin-top: 4px;
  color: var(--ink);
  font-size: 21px;
}

.sendFormGrid {
  grid-template-columns: 0.9fr 1.1fr;
}

@media (max-width: 1180px) {
  .workbench {
    grid-template-columns: 1fr;
  }

  .campaignList {
    max-height: none;
  }
}

@media (max-width: 760px) {
  .targetPanel {
    order: 1;
  }

  .campaignPanel {
    order: 2;
  }

  .marketingTopbar,
  .campaignHero,
  .customerItem {
    flex-direction: column;
    align-items: stretch;
  }

  .topActions,
  .heroActions,
  .customerActions {
    justify-content: stretch;
  }

  .topActions .btn,
  .heroActions .btn,
  .customerActions .btn {
    flex: 1 1 auto;
  }

  .metricStrip,
  .statusBar,
  .targetToolbar,
  .sendSummary,
  .formGrid {
    grid-template-columns: 1fr 1fr;
  }

  .sendFormGrid {
    grid-template-columns: 1fr;
  }

  .customerItem {
    display: flex;
  }

  .targetCount {
    grid-column: 1 / -1;
  }
}

@media (max-width: 520px) {
  .targetToolbar,
  .crmSignals,
  .sendSummary,
  .formGrid {
    grid-template-columns: 1fr;
  }

  .targetCount {
    white-space: normal;
  }
}
</style>
