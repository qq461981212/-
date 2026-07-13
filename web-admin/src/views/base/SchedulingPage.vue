<template>
  <div class="topbar">
    <div class="h">排班与工位</div>
    <div class="row">
      <button class="btn" :class="{ primary: tab === 'schedule' }" @click="tab = 'schedule'">排班</button>
      <button class="btn" :class="{ primary: tab === 'leave' }" @click="tab = 'leave'">请假</button>
      <button class="btn" :class="{ primary: tab === 'workstation' }" @click="tab = 'workstation'">工位</button>
      <button class="btn" :class="{ primary: tab === 'template' }" @click="tab = 'template'">班次模板</button>
    </div>
  </div>

  <!-- 排班 -->
  <div v-if="tab === 'schedule'" class="card p">
    <div class="row" style="justify-content: space-between; margin-bottom: 10px">
      <div class="row">
        <input v-model="date" class="input" type="date" style="width: 150px" @change="loadSchedules" @keyup.enter="loadSchedules" />
        <button class="btn" @click="loadSchedules">查询</button>
      </div>
      <button class="btn primary" @click="openCreateSchedule">新增排班</button>
    </div>
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>技师</th>
            <th>开始</th>
            <th>结束</th>
            <th>工位</th>
            <th>备注</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in schedules" :key="s.id">
            <td>{{ s.id }}</td>
            <td>{{ techMap[s.technician_id]?.name || ('#' + s.technician_id) }}</td>
            <td>{{ fmt(s.start_at) }}</td>
            <td>{{ fmt(s.end_at) }}</td>
            <td>{{ wsMap[s.workstation_id]?.name || '-' }}</td>
            <td>{{ s.note || '-' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div class="mobileList">
      <article v-for="s in schedules" :key="`schedule-${s.id}`" class="schedulePanel">
        <div class="timeRail">
          <strong>{{ timeOnly(s.start_at) }}</strong>
          <span>{{ durationLabel(s.start_at, s.end_at) }}</span>
        </div>
        <div class="scheduleBody">
          <div class="scheduleTitle">{{ techName(s.technician_id) }}</div>
          <div class="scheduleMeta">
            <span>{{ dateOnly(s.start_at) }}</span>
            <span>{{ timeOnly(s.start_at) }}-{{ timeOnly(s.end_at) }}</span>
            <span>{{ workstationName(s.workstation_id) }}</span>
          </div>
          <p v-if="s.note">{{ s.note }}</p>
        </div>
      </article>
    </div>
    <div v-if="!schedules.length" class="muted" style="padding: 12px">暂无排班</div>
  </div>

  <!-- 请假 -->
  <div v-else-if="tab === 'leave'" class="card p">
    <div class="row" style="justify-content: space-between; margin-bottom: 10px">
      <div class="row">
        <input v-model="date" class="input" type="date" style="width: 150px" @change="loadLeaves" @keyup.enter="loadLeaves" />
        <button class="btn" @click="loadLeaves">查询</button>
      </div>
      <button class="btn primary" @click="openCreateLeave">新增请假</button>
    </div>
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>技师</th>
            <th>开始</th>
            <th>结束</th>
            <th>原因</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="l in leaves" :key="l.id">
            <td>{{ l.id }}</td>
            <td>{{ techMap[l.technician_id]?.name || ('#' + l.technician_id) }}</td>
            <td>{{ fmt(l.start_at) }}</td>
            <td>{{ fmt(l.end_at) }}</td>
            <td>{{ l.reason || '-' }}</td>
            <td><button class="btn" @click="cancelLeave(l)">取消</button></td>
          </tr>
        </tbody>
      </table>
    </div>
    <div class="mobileList">
      <article v-for="l in leaves" :key="`leave-${l.id}`" class="schedulePanel leavePanel">
        <div class="timeRail">
          <strong>{{ timeOnly(l.start_at) }}</strong>
          <span>{{ durationLabel(l.start_at, l.end_at) }}</span>
        </div>
        <div class="scheduleBody">
          <div class="scheduleTitle">{{ techName(l.technician_id) }}</div>
          <div class="scheduleMeta">
            <span>{{ dateOnly(l.start_at) }}</span>
            <span>{{ timeOnly(l.start_at) }}-{{ timeOnly(l.end_at) }}</span>
            <span>{{ l.reason || '请假' }}</span>
          </div>
          <div class="panelActions">
            <button class="btn" @click="cancelLeave(l)">取消请假</button>
          </div>
        </div>
      </article>
    </div>
    <div v-if="!leaves.length" class="muted" style="padding: 12px">暂无请假</div>
  </div>

  <!-- 工位 -->
  <div v-else-if="tab === 'workstation'" class="card p">
    <div class="row" style="justify-content: space-between; margin-bottom: 10px">
      <div class="h2">工位/房间</div>
      <button class="btn primary" @click="openCreateWorkstation">新增工位</button>
    </div>
    <div class="tableWrap">
    <table class="tbl">
      <thead>
        <tr>
          <th>ID</th>
          <th>名称</th>
          <th>房间</th>
          <th>启用</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="w in workstations" :key="w.id">
          <td>{{ w.id }}</td>
          <td>{{ w.name }}</td>
          <td>{{ w.room || '-' }}</td>
          <td>{{ w.is_active ? '是' : '否' }}</td>
        </tr>
      </tbody>
    </table>
    </div>
    <div class="mobileList compactList">
      <article v-for="w in workstations" :key="`ws-${w.id}`" class="miniPanel">
        <div>
          <strong>{{ w.name }}</strong>
          <span>{{ w.room || '未填写房间' }}</span>
        </div>
        <em>{{ w.is_active ? '启用' : '停用' }}</em>
      </article>
    </div>
  </div>

  <!-- 班次模板 -->
  <div v-else class="card p">
    <div class="row" style="justify-content: space-between; margin-bottom: 10px">
      <div class="h2">班次模板</div>
      <button class="btn primary" @click="openCreateTemplate">新增模板</button>
    </div>
    <div class="tableWrap">
    <table class="tbl">
      <thead>
        <tr>
          <th>ID</th>
          <th>名称</th>
          <th>开始</th>
          <th>结束</th>
          <th>启用</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="t in templates" :key="t.id">
          <td>{{ t.id }}</td>
          <td>{{ t.name }}</td>
          <td>{{ t.start_time }}</td>
          <td>{{ t.end_time }}</td>
          <td>{{ t.is_active ? '是' : '否' }}</td>
        </tr>
      </tbody>
    </table>
    </div>
    <div class="mobileList compactList">
      <article v-for="t in templates" :key="`tp-${t.id}`" class="miniPanel">
        <div>
          <strong>{{ t.name }}</strong>
          <span>{{ t.start_time }}-{{ t.end_time }}</span>
        </div>
        <em>{{ t.is_active ? '启用' : '停用' }}</em>
      </article>
    </div>
  </div>

  <!-- dialogs -->
  <dialog ref="dlgSchedule" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">新增排班</div>
      <div class="grid">
        <div>
          <div class="label">技师 *</div>
          <select v-model.number="scForm.technician_id">
            <option :value="0">请选择</option>
            <option v-for="t in techs" :key="t.id" :value="t.id">{{ t.name }}</option>
          </select>
        </div>
        <div>
          <div class="label">工位</div>
          <select v-model.number="scWorkstationId">
            <option :value="0">不指定</option>
            <option v-for="w in workstations" :key="w.id" :value="w.id">{{ w.name }}</option>
          </select>
        </div>
        <div>
          <div class="label">模板</div>
          <select v-model.number="scTemplateId" @change="applyTemplate">
            <option :value="0">不使用</option>
            <option v-for="t in templates" :key="t.id" :value="t.id">{{ t.name }}（{{ t.start_time }}-{{ t.end_time }}）</option>
          </select>
        </div>
        <div>
          <div class="label">日期</div>
          <input v-model="date" class="input" type="date" />
        </div>
        <div>
          <div class="label">开始时间 *</div>
          <input v-model="scStartTime" class="input" type="time" />
        </div>
        <div>
          <div class="label">结束时间 *</div>
          <input v-model="scEndTime" class="input" type="time" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">备注</div>
          <input v-model="scForm.note" class="input" />
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlgSchedule.close()">取消</button>
        <button class="btn primary" @click="createSchedule">保存</button>
      </div>
    </div>
  </dialog>

  <dialog ref="dlgLeave" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">新增请假</div>
      <div class="grid">
        <div>
          <div class="label">技师 *</div>
          <select v-model.number="lvForm.technician_id">
            <option :value="0">请选择</option>
            <option v-for="t in techs" :key="t.id" :value="t.id">{{ t.name }}</option>
          </select>
        </div>
        <div>
          <div class="label">日期</div>
          <input v-model="date" class="input" type="date" />
        </div>
        <div>
          <div class="label">开始时间 *</div>
          <input v-model="lvStartTime" class="input" type="time" />
        </div>
        <div>
          <div class="label">结束时间 *</div>
          <input v-model="lvEndTime" class="input" type="time" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">原因</div>
          <input v-model="lvForm.reason" class="input" placeholder="例如：请假/休息" />
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlgLeave.close()">取消</button>
        <button class="btn primary" @click="createLeave">保存</button>
      </div>
    </div>
  </dialog>

  <dialog ref="dlgWorkstation" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">新增工位</div>
      <div class="grid">
        <div>
          <div class="label">名称 *</div>
          <input v-model="wsForm.name" class="input" />
        </div>
        <div>
          <div class="label">房间</div>
          <input v-model="wsForm.room" class="input" />
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlgWorkstation.close()">取消</button>
        <button class="btn primary" @click="createWorkstation">保存</button>
      </div>
    </div>
  </dialog>

  <dialog ref="dlgTemplate" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">新增班次模板</div>
      <div class="grid">
        <div>
          <div class="label">名称 *</div>
          <input v-model="tpForm.name" class="input" placeholder="例如：早班" />
        </div>
        <div>
          <div class="label">开始（HH:MM）</div>
          <input v-model="tpForm.start_time" class="input" placeholder="10:00" />
        </div>
        <div>
          <div class="label">结束（HH:MM）</div>
          <input v-model="tpForm.end_time" class="input" placeholder="22:00" />
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlgTemplate.close()">取消</button>
        <button class="btn primary" @click="createTemplate">保存</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../services/api'

const tab = ref('schedule')
const date = ref(new Date().toISOString().slice(0, 10))

const techs = ref([])
const workstations = ref([])
const templates = ref([])

const techMap = computed(() => {
  const m = {}
  ;(techs.value || []).forEach((t) => (m[t.id] = t))
  return m
})
const wsMap = computed(() => {
  const m = {}
  ;(workstations.value || []).forEach((w) => (m[w.id] = w))
  return m
})

function fmt(s) {
  if (!s) return '-'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return String(s).replace('T', ' ').slice(0, 19)
  return d.toLocaleString('zh-CN', {
    hour12: false,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function dateOnly(s) {
  if (!s) return '-'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return String(s).slice(0, 10)
  return d.toLocaleDateString('zh-CN', { month: '2-digit', day: '2-digit' })
}

function timeOnly(s) {
  if (!s) return '--:--'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return String(s).slice(11, 16) || '--:--'
  return d.toLocaleTimeString('zh-CN', { hour12: false, hour: '2-digit', minute: '2-digit' })
}

function durationLabel(start, end) {
  const a = new Date(start)
  const b = new Date(end)
  if (Number.isNaN(a.getTime()) || Number.isNaN(b.getTime())) return '时长待定'
  const mins = Math.max(0, Math.round((b.getTime() - a.getTime()) / 60000))
  if (!mins) return '时长待定'
  const h = Math.floor(mins / 60)
  const m = mins % 60
  if (!h) return `${m} 分钟`
  if (!m) return `${h} 小时`
  return `${h} 小时 ${m} 分钟`
}

function techName(id) {
  return techMap.value[id]?.name || `#${id}`
}

function workstationName(id) {
  if (!id) return '未指定工位'
  return wsMap.value[id]?.name || `工位 #${id}`
}

function dateTimeToISO(day, time) {
  if (!day || !time) return ''
  const d = new Date(`${day}T${time}:00`)
  if (Number.isNaN(d.getTime())) return ''
  return d.toISOString()
}

function validRange(startAt, endAt) {
  if (!startAt || !endAt) return false
  return new Date(endAt).getTime() > new Date(startAt).getTime()
}

async function loadBase() {
  const [t, ws, tp] = await Promise.all([api.get('/technicians'), api.get('/scheduling/workstations'), api.get('/scheduling/shift_templates')])
  techs.value = t.list || t || []
  workstations.value = ws.list || []
  templates.value = tp.list || []
}

// schedules
const schedules = ref([])
async function loadSchedules() {
  const data = await api.get('/scheduling/schedules', { params: { date: date.value } })
  schedules.value = data.list || []
}
const dlgSchedule = ref(null)
const scWorkstationId = ref(0)
const scTemplateId = ref(0)
const scStartTime = ref('10:00')
const scEndTime = ref('22:00')
const scForm = reactive({ technician_id: 0, note: '' })
function openCreateSchedule() {
  scForm.technician_id = 0
  scForm.note = ''
  scWorkstationId.value = 0
  scTemplateId.value = 0
  scStartTime.value = '10:00'
  scEndTime.value = '22:00'
  dlgSchedule.value?.showModal()
}
function applyTemplate() {
  const t = templates.value.find((x) => x.id === scTemplateId.value)
  if (!t) return
  scStartTime.value = String(t.start_time || '10:00').slice(0, 5)
  scEndTime.value = String(t.end_time || '22:00').slice(0, 5)
}
async function createSchedule() {
  if (!scForm.technician_id) return window.alert('请选择技师')
  const startAt = dateTimeToISO(date.value, scStartTime.value)
  const endAt = dateTimeToISO(date.value, scEndTime.value)
  if (!validRange(startAt, endAt)) return window.alert('结束时间必须晚于开始时间')
  await api.post('/scheduling/schedules', {
    technician_id: scForm.technician_id,
    workstation_id: scWorkstationId.value ? scWorkstationId.value : null,
    shift_template_id: scTemplateId.value ? scTemplateId.value : null,
    start_at: startAt,
    end_at: endAt,
    note: scForm.note,
  })
  dlgSchedule.value?.close()
  await loadSchedules()
}

// leaves
const leaves = ref([])
async function loadLeaves() {
  const data = await api.get('/scheduling/leaves', { params: { date: date.value } })
  leaves.value = data.list || []
}
const dlgLeave = ref(null)
const lvStartTime = ref('10:00')
const lvEndTime = ref('22:00')
const lvForm = reactive({ technician_id: 0, reason: '' })
function openCreateLeave() {
  lvForm.technician_id = 0
  lvForm.reason = ''
  lvStartTime.value = '10:00'
  lvEndTime.value = '22:00'
  dlgLeave.value?.showModal()
}
async function createLeave() {
  if (!lvForm.technician_id) return window.alert('请选择技师')
  const startAt = dateTimeToISO(date.value, lvStartTime.value)
  const endAt = dateTimeToISO(date.value, lvEndTime.value)
  if (!validRange(startAt, endAt)) return window.alert('结束时间必须晚于开始时间')
  await api.post('/scheduling/leaves', {
    technician_id: lvForm.technician_id,
    start_at: startAt,
    end_at: endAt,
    reason: lvForm.reason,
  })
  dlgLeave.value?.close()
  await loadLeaves()
}
async function cancelLeave(l) {
  if (!window.confirm('确定取消该请假？')) return
  await api.put(`/scheduling/leaves/${l.id}/cancel`, {})
  await loadLeaves()
}

// workstations
const dlgWorkstation = ref(null)
const wsForm = reactive({ name: '', room: '' })
function openCreateWorkstation() {
  wsForm.name = ''
  wsForm.room = ''
  dlgWorkstation.value?.showModal()
}
async function createWorkstation() {
  if (!wsForm.name.trim()) return window.alert('名称不能为空')
  await api.post('/scheduling/workstations', { name: wsForm.name, room: wsForm.room })
  dlgWorkstation.value?.close()
  await loadBase()
}

// templates
const dlgTemplate = ref(null)
const tpForm = reactive({ name: '', start_time: '10:00', end_time: '22:00' })
function openCreateTemplate() {
  tpForm.name = ''
  tpForm.start_time = '10:00'
  tpForm.end_time = '22:00'
  dlgTemplate.value?.showModal()
}
async function createTemplate() {
  if (!tpForm.name.trim()) return window.alert('名称不能为空')
  await api.post('/scheduling/shift_templates', { ...tpForm })
  dlgTemplate.value?.close()
  await loadBase()
}

onMounted(async () => {
  await loadBase()
  await Promise.all([loadSchedules(), loadLeaves()])
})
</script>

<style scoped>
.topbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.h {
  font-weight: 900;
  font-size: 18px;
}
.h2 {
  font-weight: 900;
}
.p {
  padding: 16px;
}
.tableWrap {
  overflow: auto;
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
  min-width: 820px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
  white-space: nowrap;
}
.mobileList {
  display: none;
}
.dlg::backdrop {
  background: rgba(42, 32, 36, 0.34);
  backdrop-filter: blur(4px);
}
.dlg {
  border: none;
  background: transparent;
}
.dlgBox {
  width: 720px;
  max-width: 96vw;
  background: #fff;
  border-radius: 8px;
  padding: 16px;
  box-shadow: var(--shadow-float);
}
.dlgTitle {
  font-weight: 900;
  margin-bottom: 10px;
}
.label {
  font-weight: 800;
  font-size: 13px;
  margin-bottom: 6px;
}
.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
@media (max-width: 980px) {
  .topbar,
  .topbar > .row {
    align-items: stretch;
    flex-direction: column;
  }
  .topbar .btn {
    width: 100%;
  }
  .grid {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 720px) {
  .p {
    padding: 0;
    border: none;
    background: transparent;
    box-shadow: none;
  }
  .p::before {
    display: none;
  }
  .p > .row {
    align-items: stretch;
    flex-direction: column;
    gap: 10px;
  }
  .p > .row > .row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 8px;
  }
  .p > .row > .btn,
  .p > .row > .row .input {
    width: 100% !important;
  }
  .tableWrap {
    display: none;
  }
  .mobileList {
    display: grid;
    gap: 10px;
    margin-top: 10px;
  }
  .schedulePanel {
    min-width: 0;
    display: grid;
    grid-template-columns: 78px minmax(0, 1fr);
    gap: 12px;
    padding: 13px;
    border: 1px solid rgba(91, 37, 53, 0.12);
    border-radius: 8px;
    background: rgba(255, 251, 252, 0.95);
    box-shadow: 0 12px 28px rgba(76, 38, 49, 0.08);
  }
  .leavePanel {
    border-color: rgba(195, 161, 91, 0.24);
  }
  .timeRail {
    min-width: 0;
    display: grid;
    align-content: start;
    gap: 5px;
    padding-right: 12px;
    border-right: 1px solid rgba(91, 37, 53, 0.12);
  }
  .timeRail strong {
    color: var(--rose-deep);
    font-size: 18px;
    line-height: 1;
    font-family: var(--font-display);
  }
  .timeRail span {
    color: var(--muted-text);
    font-size: 11px;
    font-weight: 820;
    line-height: 1.25;
  }
  .scheduleBody {
    min-width: 0;
    display: grid;
    gap: 8px;
  }
  .scheduleTitle {
    color: var(--ink);
    font-size: 16px;
    font-weight: 900;
    line-height: 1.2;
    overflow-wrap: anywhere;
  }
  .scheduleMeta {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  .scheduleMeta span,
  .miniPanel em {
    min-height: 26px;
    display: inline-flex;
    align-items: center;
    padding: 0 8px;
    border-radius: 999px;
    background: rgba(107, 143, 130, 0.12);
    color: #31584d;
    font-size: 12px;
    font-style: normal;
    font-weight: 880;
  }
  .scheduleBody p {
    margin: 0;
    color: var(--ink-soft);
    font-size: 13px;
    font-weight: 760;
    overflow-wrap: anywhere;
  }
  .panelActions {
    display: flex;
    justify-content: flex-end;
  }
  .compactList {
    margin-top: 10px;
  }
  .miniPanel {
    min-width: 0;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    padding: 13px;
    border: 1px solid rgba(91, 37, 53, 0.12);
    border-radius: 8px;
    background: rgba(255, 251, 252, 0.95);
    box-shadow: 0 12px 28px rgba(76, 38, 49, 0.08);
  }
  .miniPanel div {
    min-width: 0;
    display: grid;
    gap: 2px;
  }
  .miniPanel strong {
    color: var(--ink);
    font-size: 15px;
    font-weight: 900;
    overflow-wrap: anywhere;
  }
  .miniPanel span {
    color: var(--muted-text);
    font-size: 12px;
    font-weight: 780;
  }
  .dlgBox {
    width: calc(100vw - 16px);
    max-width: calc(100vw - 16px);
    padding: 14px;
  }
}
</style>
