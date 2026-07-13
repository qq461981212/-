<template>
  <div class="notificationsPage">
    <div class="topbar">
      <div class="titleBlock">
        <div class="h">通知中控</div>
      </div>
      <div class="topActions">
        <button class="btn" :disabled="loading" title="刷新" @click="load">
          <RefreshCw :size="16" />
          刷新
        </button>
        <button class="btn primary" @click="openNew">
          <Plus :size="16" />
          新增通道
        </button>
      </div>
    </div>

    <div class="metricGrid">
      <div class="metricBox pending">
        <div class="metricIcon"><Clock3 :size="18" /></div>
        <div>
          <div class="metricLabel">待发送</div>
          <div class="metricValue">{{ metrics.pending }}</div>
        </div>
      </div>
      <div class="metricBox sent">
        <div class="metricIcon"><CheckCircle2 :size="18" /></div>
        <div>
          <div class="metricLabel">已送达</div>
          <div class="metricValue">{{ metrics.sent }}</div>
        </div>
      </div>
      <div class="metricBox failed">
        <div class="metricIcon"><XCircle :size="18" /></div>
        <div>
          <div class="metricLabel">失败</div>
          <div class="metricValue">{{ metrics.failed }}</div>
        </div>
      </div>
      <div class="metricBox active">
        <div class="metricIcon"><RadioTower :size="18" /></div>
        <div>
          <div class="metricLabel">启用通道</div>
          <div class="metricValue">{{ metrics.activeChannels }}</div>
        </div>
      </div>
    </div>

    <div class="workGrid">
      <section class="panel outboxPanel">
        <div class="panelHead">
          <div>
            <div class="sectionTitle">发件箱</div>
            <div class="countLine">显示 {{ outbox.length }} 条 · 最近 {{ allOutbox.length }} 条</div>
          </div>
          <button class="iconBtn" :disabled="loading" title="刷新发件箱" @click="load">
            <RefreshCw :size="16" />
          </button>
        </div>

        <div class="filterBar">
          <label class="field">
            <span>状态</span>
            <select v-model="filters.status" @change="load">
              <option value="">全部状态</option>
              <option value="pending">待发送</option>
              <option value="sent">已送达</option>
              <option value="failed">失败</option>
            </select>
          </label>
          <label class="field">
            <span>类型</span>
            <select v-model="filters.kind" @change="load">
              <option value="">全部类型</option>
              <option v-for="kind in kindOptions" :key="kind" :value="kind">{{ kindLabel(kind) }}</option>
            </select>
          </label>
          <label class="field">
            <span>通道</span>
            <select v-model="filters.channel_id" @change="load">
              <option value="">全部通道</option>
              <option v-for="c in channels" :key="c.id" :value="String(c.id)">{{ c.name }}</option>
            </select>
          </label>
          <label class="field targetField">
            <span>目标</span>
            <input v-model="filters.target" class="input" placeholder="手机号/关键词" @keyup.enter="load" />
          </label>
          <div class="filterActions">
            <button class="btn primary" :disabled="loading" @click="load">
              <SlidersHorizontal :size="16" />
              筛选
            </button>
            <button class="btn" :disabled="loading || !hasFilter" @click="resetFilters">清空</button>
          </div>
        </div>

        <div class="outboxList">
          <article v-for="o in outbox" :key="o.id" class="outboxItem" :class="`is-${o.status || 'pending'}`">
            <div class="outboxMain">
              <div class="itemHead">
                <span class="statusPill" :class="`status-${o.status || 'pending'}`">
                  <component :is="statusIcon(o.status)" :size="14" />
                  {{ statusText(o.status) }}
                </span>
                <strong>{{ o.title || kindLabel(o.kind) || '未命名通知' }}</strong>
              </div>
              <div class="metaGrid">
                <span>{{ channelName(o.channel_id) }}</span>
                <span>{{ kindLabel(o.kind) }}</span>
                <span>{{ o.target || '无目标' }}</span>
                <span>{{ fmt(o.created_at) }}</span>
                <span v-if="o.sent_at">送达 {{ fmt(o.sent_at) }}</span>
              </div>
              <div v-if="o.last_error" class="errorLine">{{ o.last_error }}</div>
            </div>
            <div class="itemActions">
              <button class="iconBtn" title="查看详情" @click="openDetail(o)">
                <Eye :size="16" />
              </button>
              <button class="iconBtn retryBtn" :disabled="!canRetry(o) || loading" title="重试发送" @click="retry(o)">
                <RotateCcw :size="16" />
              </button>
            </div>
          </article>
        </div>

        <div v-if="!outbox.length" class="emptyState">
          <BellRing :size="22" />
          <span>暂无记录</span>
        </div>
      </section>

      <aside class="panel channelPanel">
        <div class="panelHead">
          <div>
            <div class="sectionTitle">通道配置</div>
            <div class="countLine">{{ channels.length }} 个通道</div>
          </div>
          <button class="iconBtn primaryIcon" title="新增通道" @click="openNew">
            <Plus :size="16" />
          </button>
        </div>

        <div class="channelList">
          <article v-for="c in channels" :key="c.id" class="channelItem" :class="{ inactive: !c.is_active }">
            <div class="channelTop">
              <div class="channelMark">
                <Webhook v-if="c.type === 'webhook'" :size="17" />
                <MessageSquare v-else :size="17" />
              </div>
              <div class="channelBody">
                <div class="channelName">{{ c.name }}</div>
                <div class="channelMeta">
                  <span>{{ channelTypeText(c.type) }}</span>
                  <span :class="c.is_active ? 'activeText' : 'offText'">{{ c.is_active ? '启用' : '停用' }}</span>
                </div>
              </div>
            </div>
            <div class="endpointText" :title="c.endpoint_url">{{ c.endpoint_url || '未配置 Endpoint' }}</div>
            <div v-if="c.note" class="noteText">{{ c.note }}</div>
            <div class="channelActions">
              <button class="iconBtn" title="编辑" @click="openEdit(c)">
                <Pencil :size="15" />
              </button>
              <button class="iconBtn" title="测试发送" @click="openTestSend(c)">
                <Send :size="15" />
              </button>
              <button class="iconBtn dangerIcon" title="删除" @click="del(c)">
                <Trash2 :size="15" />
              </button>
            </div>
          </article>
        </div>

        <div v-if="!channels.length" class="emptyState compact">
          <Webhook :size="20" />
          <span>暂无通道</span>
        </div>
      </aside>
    </div>

    <dialog ref="dlg" class="dlg" @click.self="closeChannelDialog">
      <div class="dlgBox">
        <div class="dialogHead">
          <div class="dlgTitle">{{ editing?.id ? '编辑通道' : '新增通道' }}</div>
          <button class="iconBtn" title="关闭" @click="closeChannelDialog">×</button>
        </div>
        <div class="formGrid">
          <label class="formField wide">
            <span>名称 *</span>
            <input v-model="form.name" class="input" />
          </label>
          <label class="formField">
            <span>类型</span>
            <select v-model="form.type">
              <option value="webhook">Webhook</option>
              <option value="sms_http">短信 HTTP</option>
            </select>
          </label>
          <label class="formField">
            <span>状态</span>
            <select v-model="activeText">
              <option value="1">启用</option>
              <option value="0">停用</option>
            </select>
          </label>
          <label class="formField wide">
            <span>Endpoint URL *</span>
            <input v-model="form.endpoint_url" class="input" placeholder="https://example.com/webhook" />
          </label>
          <label class="formField wide">
            <span>备注</span>
            <input v-model="form.note" class="input" />
          </label>
        </div>
        <div class="dialogActions">
          <button class="btn" @click="closeChannelDialog">取消</button>
          <button class="btn primary" @click="save">保存</button>
        </div>
      </div>
    </dialog>

    <dialog ref="detailDlg" class="dlg detailDlg" @click.self="closeDetail">
      <div class="dlgBox detailBox">
        <div class="dialogHead">
          <div class="dlgTitle">通知详情</div>
          <button class="iconBtn" title="关闭" @click="closeDetail">×</button>
        </div>
        <div v-if="selectedOutbox" class="detailGrid">
          <div class="detailCell">
            <span>状态</span>
            <strong>{{ statusText(selectedOutbox.status) }}</strong>
          </div>
          <div class="detailCell">
            <span>通道</span>
            <strong>{{ channelName(selectedOutbox.channel_id) }}</strong>
          </div>
          <div class="detailCell">
            <span>类型</span>
            <strong>{{ kindLabel(selectedOutbox.kind) }}</strong>
          </div>
          <div class="detailCell">
            <span>目标</span>
            <strong>{{ selectedOutbox.target || '-' }}</strong>
          </div>
          <div class="detailCell wide">
            <span>标题</span>
            <strong>{{ selectedOutbox.title || '-' }}</strong>
          </div>
          <div v-if="selectedOutbox.last_error" class="detailCell wide errorDetail">
            <span>错误</span>
            <strong>{{ selectedOutbox.last_error }}</strong>
          </div>
        </div>
        <pre class="payloadBox">{{ detailPayload }}</pre>
        <div class="dialogActions">
          <button class="btn" @click="closeDetail">关闭</button>
          <button v-if="selectedOutbox && canRetry(selectedOutbox)" class="btn primary" @click="retryFromDetail">
            <RotateCcw :size="16" />
            重试
          </button>
        </div>
      </div>
    </dialog>

    <dialog ref="testDlg" class="dlg" @click.self="closeTestDialog">
      <div class="dlgBox testBox">
        <div class="dialogHead">
          <div>
            <div class="dlgTitle">测试发送</div>
            <div class="dialogMeta">{{ testingChannel?.name || '-' }}</div>
          </div>
          <button class="iconBtn" title="关闭" @click="closeTestDialog">×</button>
        </div>
        <div class="formGrid">
          <label class="formField wide">
            <span>目标手机号</span>
            <input v-model="testTarget" class="input" inputmode="tel" placeholder="可留空，用于测试通道连通性" />
          </label>
        </div>
        <div class="testPreview">
          <span>标题</span>
          <strong>测试通知</strong>
          <span>内容</span>
          <strong>系统会向当前通道发送一条 test payload，并写入发件箱。</strong>
        </div>
        <div class="dialogActions">
          <button class="btn" @click="closeTestDialog">取消</button>
          <button class="btn primary" :disabled="sendingTest" @click="sendTestNotification">
            <Send :size="16" />
            {{ sendingTest ? '发送中' : '发送测试' }}
          </button>
        </div>
      </div>
    </dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import {
  BellRing,
  CheckCircle2,
  Clock3,
  Eye,
  MessageSquare,
  Pencil,
  Plus,
  RadioTower,
  RefreshCw,
  RotateCcw,
  Send,
  SlidersHorizontal,
  Trash2,
  Webhook,
  XCircle,
} from '@lucide/vue'
import { api } from '../../services/api'

const channels = ref([])
const outbox = ref([])
const allOutbox = ref([])
const dlg = ref(null)
const detailDlg = ref(null)
const testDlg = ref(null)
const editing = ref(null)
const selectedOutbox = ref(null)
const testingChannel = ref(null)
const testTarget = ref('')
const activeText = ref('1')
const loading = ref(false)
const sendingTest = ref(false)

const filters = reactive({
  status: '',
  kind: '',
  target: '',
  channel_id: '',
})

const form = reactive({ name: '', type: 'webhook', endpoint_url: '', note: '' })

const kindText = {
  appointment_pending_staff: '新预约待确认',
  appointment_confirmed_customer: '预约确认通知',
  appointment_remind: '预约提醒',
  customer_auth_code: '客户验证码',
  birthday: '生日关怀',
  dormant: '沉睡唤醒',
  expiring: '到期提醒',
  test: '测试通知',
  custom: '自定义通知',
}

const hasFilter = computed(() => Boolean(filters.status || filters.kind || filters.target.trim() || filters.channel_id))

const channelMap = computed(() => {
  const map = new Map()
  for (const c of channels.value) map.set(Number(c.id), c)
  return map
})

const kindOptions = computed(() => {
  const seen = new Set()
  for (const row of [...allOutbox.value, ...outbox.value]) {
    if (row.kind) seen.add(row.kind)
  }
  return [...seen].sort((a, b) => kindLabel(a).localeCompare(kindLabel(b), 'zh-CN'))
})

const metrics = computed(() => {
  const rows = allOutbox.value || []
  return {
    pending: rows.filter((o) => o.status === 'pending').length,
    sent: rows.filter((o) => o.status === 'sent').length,
    failed: rows.filter((o) => o.status === 'failed').length,
    activeChannels: channels.value.filter((c) => c.is_active).length,
  }
})

const detailPayload = computed(() => {
  const raw = selectedOutbox.value?.payload_json || ''
  if (!raw) return '{}'
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
})

function outboxParams() {
  const params = {}
  if (filters.status) params.status = filters.status
  if (filters.kind) params.kind = filters.kind
  if (filters.target.trim()) params.target = filters.target.trim()
  if (filters.channel_id) params.channel_id = filters.channel_id
  return params
}

async function load() {
  loading.value = true
  try {
    const [channelResp, allResp, listResp] = await Promise.all([
      api.get('/notifications/channels'),
      api.get('/notifications/outbox'),
      api.get('/notifications/outbox', { params: outboxParams() }),
    ])
    channels.value = channelResp.list || []
    allOutbox.value = allResp.list || []
    outbox.value = listResp.list || []
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.name = ''
  form.type = 'webhook'
  form.endpoint_url = ''
  form.note = ''
  activeText.value = '1'
}

function openNew() {
  editing.value = null
  resetForm()
  dlg.value?.showModal()
}

function openEdit(c) {
  editing.value = c
  form.name = c.name || ''
  form.type = c.type || 'webhook'
  form.endpoint_url = c.endpoint_url || ''
  form.note = c.note || ''
  activeText.value = c.is_active ? '1' : '0'
  dlg.value?.showModal()
}

function closeChannelDialog() {
  dlg.value?.close()
}

async function save() {
  if (!form.name.trim()) return window.alert('请输入名称')
  if (!form.endpoint_url.trim()) return window.alert('请输入 Endpoint URL')
  const payload = {
    ...form,
    name: form.name.trim(),
    endpoint_url: form.endpoint_url.trim(),
    note: form.note.trim(),
    is_active: activeText.value === '1',
  }
  if (editing.value?.id) {
    await api.put(`/notifications/channels/${editing.value.id}`, payload)
  } else {
    await api.post('/notifications/channels', payload)
  }
  closeChannelDialog()
  await load()
}

async function del(c) {
  if (!window.confirm(`确认删除「${c.name}」？`)) return
  await api.delete(`/notifications/channels/${c.id}`)
  await load()
}

async function retry(o) {
  await api.post(`/notifications/outbox/${o.id}/retry`)
  await load()
}

async function retryFromDetail() {
  if (!selectedOutbox.value) return
  await retry(selectedOutbox.value)
  selectedOutbox.value = outbox.value.find((o) => o.id === selectedOutbox.value?.id) || null
}

function openTestSend(c) {
  testingChannel.value = c
  testTarget.value = ''
  testDlg.value?.showModal()
}

function closeTestDialog() {
  testDlg.value?.close()
}

async function sendTestNotification() {
  if (!testingChannel.value) return
  sendingTest.value = true
  try {
    await api.post('/notifications/send', {
      channel_id: testingChannel.value.id,
      kind: 'test',
      target: testTarget.value.trim(),
      title: '测试通知',
      payload: { msg: 'test', at: new Date().toISOString() },
    })
    closeTestDialog()
    await load()
  } finally {
    sendingTest.value = false
  }
}

function resetFilters() {
  filters.status = ''
  filters.kind = ''
  filters.target = ''
  filters.channel_id = ''
  load()
}

function openDetail(o) {
  selectedOutbox.value = o
  detailDlg.value?.showModal()
}

function closeDetail() {
  detailDlg.value?.close()
}

function canRetry(o) {
  return ['failed', 'pending'].includes(o?.status)
}

function statusText(status) {
  return ({ pending: '待发送', sent: '已送达', failed: '失败' })[status] || status || '-'
}

function statusIcon(status) {
  return ({ pending: Clock3, sent: CheckCircle2, failed: XCircle })[status] || BellRing
}

function kindLabel(kind) {
  return kindText[kind] || kind || '-'
}

function channelName(id) {
  const channel = channelMap.value.get(Number(id))
  return channel?.name || `#${id || '-'}`
}

function channelTypeText(type) {
  return ({ webhook: 'Webhook', sms_http: '短信 HTTP' })[type] || type || '-'
}

function fmt(value) {
  if (!value) return '-'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return String(value).replace('T', ' ').slice(0, 16)
  return d.toLocaleString('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}

onMounted(load)
</script>

<style scoped>
.notificationsPage {
  display: grid;
  gap: 16px;
}

.titleBlock {
  min-width: 0;
}

.topActions,
.filterActions,
.dialogActions,
.channelActions,
.itemActions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.metricGrid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.metricBox {
  min-height: 92px;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.82);
  box-shadow: var(--shadow-card);
}

.metricIcon {
  width: 38px;
  height: 38px;
  flex: 0 0 38px;
  display: grid;
  place-items: center;
  border-radius: 8px;
  color: #fff;
  background: var(--rose-deep);
}

.metricBox.sent .metricIcon,
.metricBox.active .metricIcon {
  background: var(--sage);
}

.metricBox.failed .metricIcon {
  background: #a44343;
}

.metricBox.pending .metricIcon {
  background: var(--champagne);
}

.metricLabel {
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 850;
}

.metricValue {
  color: var(--ink);
  font-family: var(--font-display);
  font-size: 30px;
  line-height: 1.1;
  font-weight: 900;
}

.workGrid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(300px, 360px);
  align-items: start;
  gap: 16px;
}

.panel {
  min-width: 0;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 251, 252, 0.9);
  box-shadow: var(--shadow-card);
}

.panelHead,
.dialogHead,
.itemHead,
.channelTop {
  display: flex;
  align-items: center;
  gap: 10px;
}

.panelHead,
.dialogHead {
  justify-content: space-between;
  margin-bottom: 12px;
}

.sectionTitle {
  font-family: var(--font-display);
  font-size: 18px;
  font-weight: 900;
  color: var(--ink);
}

.countLine {
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 800;
  margin-top: 2px;
}

.filterBar {
  display: grid;
  grid-template-columns: minmax(120px, 0.8fr) minmax(150px, 1fr) minmax(150px, 1fr) minmax(180px, 1.2fr) auto;
  align-items: end;
  gap: 10px;
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.72);
}

.field,
.formField {
  display: grid;
  gap: 6px;
  min-width: 0;
  color: var(--ink);
  font-size: 12px;
  font-weight: 850;
}

.targetField {
  min-width: 0;
}

.outboxList,
.channelList {
  display: grid;
  gap: 10px;
}

.outboxList {
  margin-top: 12px;
}

.outboxItem,
.channelItem {
  position: relative;
  min-width: 0;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.76);
}

.outboxItem {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 12px;
  padding: 13px;
}

.outboxItem::before {
  content: "";
  position: absolute;
  left: 0;
  top: 10px;
  bottom: 10px;
  width: 3px;
  border-radius: 0 999px 999px 0;
  background: var(--champagne);
}

.outboxItem.is-sent::before {
  background: var(--sage);
}

.outboxItem.is-failed::before {
  background: #a44343;
}

.outboxMain {
  min-width: 0;
  display: grid;
  gap: 8px;
}

.itemHead {
  min-width: 0;
  flex-wrap: wrap;
}

.itemHead strong {
  min-width: 0;
  color: var(--ink);
  font-size: 15px;
  overflow-wrap: anywhere;
}

.statusPill {
  min-height: 26px;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 0 9px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 900;
}

.status-pending {
  color: #8a651f;
  background: rgba(195, 161, 91, 0.22);
}

.status-sent {
  color: #315d51;
  background: rgba(107, 143, 130, 0.17);
}

.status-failed {
  color: #8e3030;
  background: rgba(164, 67, 67, 0.12);
}

.metaGrid {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 760;
}

.metaGrid span {
  min-height: 24px;
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  padding: 0 8px;
  border: 1px solid rgba(91, 37, 53, 0.11);
  border-radius: 999px;
  background: rgba(255, 251, 252, 0.84);
  overflow-wrap: anywhere;
}

.errorLine {
  color: #8e3030;
  font-size: 12px;
  font-weight: 800;
  line-height: 1.5;
  padding: 8px 10px;
  border-radius: var(--radius);
  background: rgba(164, 67, 67, 0.08);
  overflow-wrap: anywhere;
}

.itemActions {
  align-self: center;
}

.iconBtn {
  width: 38px;
  height: 38px;
  padding: 0;
  border-radius: var(--radius);
  border: 1px solid rgba(91, 37, 53, 0.15);
  background: rgba(255, 255, 255, 0.86);
  color: var(--ink);
  display: inline-grid;
  place-items: center;
  cursor: pointer;
  transition: transform 160ms ease, border-color 160ms ease, color 160ms ease, background 160ms ease;
}

.iconBtn:hover:not(:disabled) {
  color: var(--rose-deep);
  border-color: rgba(191, 82, 109, 0.36);
  background: #fff;
  transform: translateY(-1px);
}

.iconBtn:disabled,
.btn:disabled {
  cursor: not-allowed;
  opacity: 0.45;
  transform: none;
}

.primaryIcon {
  color: #fff;
  border-color: rgba(124, 48, 69, 0.72);
  background: var(--rose-deep);
}

.dangerIcon:hover:not(:disabled) {
  color: #fff;
  border-color: rgba(164, 67, 67, 0.6);
  background: #a44343;
}

.retryBtn:not(:disabled) {
  color: var(--rose-deep);
}

.channelList {
  margin-top: 8px;
}

.channelItem {
  padding: 12px;
}

.channelItem.inactive {
  opacity: 0.68;
}

.channelMark {
  width: 34px;
  height: 34px;
  flex: 0 0 34px;
  display: grid;
  place-items: center;
  border-radius: 8px;
  color: var(--rose-deep);
  background: rgba(191, 82, 109, 0.1);
}

.channelBody {
  min-width: 0;
  flex: 1;
}

.channelName {
  color: var(--ink);
  font-weight: 900;
  overflow-wrap: anywhere;
}

.channelMeta {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 800;
}

.activeText {
  color: #315d51;
}

.offText {
  color: rgba(42, 32, 36, 0.48);
}

.endpointText,
.noteText {
  margin-top: 8px;
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 760;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.noteText {
  color: var(--ink-soft);
}

.channelActions {
  margin-top: 10px;
  justify-content: flex-end;
}

.emptyState {
  min-height: 128px;
  display: grid;
  place-items: center;
  align-content: center;
  gap: 8px;
  color: var(--muted-text);
  font-weight: 850;
}

.emptyState.compact {
  min-height: 96px;
}

.dlg::backdrop {
  background: rgba(42, 32, 36, 0.28);
  backdrop-filter: blur(3px);
}

.dlg {
  border: 0;
  padding: 0;
  background: transparent;
}

.dlgBox {
  width: 760px;
  max-width: min(94vw, 760px);
  padding: 18px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: #fffafb;
  box-shadow: var(--shadow-float);
}

.detailBox {
  width: 860px;
  max-width: min(94vw, 860px);
}

.dlgTitle {
  font-family: var(--font-display);
  font-size: 18px;
  font-weight: 900;
}

.dialogMeta {
  margin-top: 2px;
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 820;
}

.formGrid,
.detailGrid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.wide {
  grid-column: 1 / -1;
}

.dialogActions {
  justify-content: flex-end;
  margin-top: 14px;
}

.testBox {
  width: 560px;
  max-width: min(94vw, 560px);
}

.testPreview {
  display: grid;
  grid-template-columns: 70px minmax(0, 1fr);
  gap: 8px 10px;
  margin-top: 12px;
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.72);
}

.testPreview span {
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 850;
}

.testPreview strong {
  min-width: 0;
  color: var(--ink);
  font-size: 13px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.detailCell {
  min-width: 0;
  display: grid;
  gap: 4px;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.72);
}

.detailCell span {
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 850;
}

.detailCell strong {
  color: var(--ink);
  font-size: 14px;
  overflow-wrap: anywhere;
}

.errorDetail strong {
  color: #8e3030;
}

.payloadBox {
  max-height: 360px;
  overflow: auto;
  margin: 12px 0 0;
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: #2f2028;
  color: #fff4f7;
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

@media (max-width: 1180px) {
  .workGrid {
    grid-template-columns: 1fr;
  }

  .filterBar {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .filterActions {
    align-self: stretch;
  }
}

@media (max-width: 760px) {
  .notificationsPage {
    gap: 12px;
  }

  .topbar,
  .topActions,
  .filterActions,
  .dialogActions {
    align-items: stretch;
    flex-direction: column;
  }

  .topActions .btn,
  .filterActions .btn,
  .dialogActions .btn {
    width: 100%;
  }

  .metricGrid,
  .filterBar,
  .formGrid,
  .detailGrid {
    grid-template-columns: 1fr;
  }

  .outboxItem {
    grid-template-columns: 1fr;
  }

  .itemActions {
    justify-content: flex-end;
  }

  .panel,
  .dlgBox {
    padding: 14px;
  }
}
</style>
