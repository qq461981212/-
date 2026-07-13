<template>
  <div class="topbar">
    <div class="h">员工档案</div>
    <button class="btn primary" @click="openNew">新增员工</button>
  </div>

  <div class="card p">
    <table class="tbl">
      <thead>
        <tr>
          <th>ID</th>
          <th>姓名</th>
          <th>手机号</th>
          <th>岗位</th>
          <th>入职</th>
          <th>账号</th>
          <th>技师</th>
          <th>启用</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="e in list" :key="e.id">
          <td>{{ e.id }}</td>
          <td class="strong">{{ e.name }}</td>
          <td>{{ e.phone || '-' }}</td>
          <td>{{ e.position || '-' }}</td>
          <td class="muted">{{ fmt(e.joined_at) }}</td>
          <td class="muted">{{ e.user_id || '-' }}</td>
          <td class="muted">{{ e.technician_id || '-' }}</td>
          <td>{{ e.is_active ? '是' : '否' }}</td>
          <td><button class="btn" @click="openEdit(e)">编辑</button></td>
        </tr>
      </tbody>
    </table>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无员工</div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">{{ editing?.id ? '编辑员工' : '新增员工' }}</div>
      <div class="grid">
        <div>
          <div class="label">姓名 *</div>
          <input v-model="form.name" class="input" />
        </div>
        <div>
          <div class="label">手机号</div>
          <input v-model="form.phone" class="input" />
        </div>
        <div>
          <div class="label">岗位/职位</div>
          <input v-model="form.position" class="input" placeholder="例如：前台/店长/技师" />
        </div>
        <div>
          <div class="label">入职时间（RFC3339，可空）</div>
          <input v-model="form.joined_at" class="input" placeholder="2026-05-01T00:00:00+08:00" />
        </div>
        <div>
          <div class="label">关联账号（可选）</div>
          <select v-model.number="userId">
            <option :value="0">不关联</option>
            <option v-for="u in users" :key="u.id" :value="u.id">#{{ u.id }} {{ u.username }}（{{ u.role_code }}）</option>
          </select>
        </div>
        <div>
          <div class="label">关联技师（可选）</div>
          <select v-model.number="techId">
            <option :value="0">不关联</option>
            <option v-for="t in techs" :key="t.id" :value="t.id">#{{ t.id }} {{ t.name }}</option>
          </select>
        </div>
        <div>
          <div class="label">启用</div>
          <select v-model="activeText">
            <option value="1">是</option>
            <option value="0">否</option>
          </select>
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">备注</div>
          <input v-model="form.note" class="input" />
        </div>
      </div>
      <div class="row" style="justify-content:flex-end; margin-top: 14px">
        <button class="btn" @click="dlg.close()">取消</button>
        <button class="btn primary" @click="save">保存</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { api } from '../../services/api'

const list = ref([])
const users = ref([])
const techs = ref([])
const dlg = ref(null)
const editing = ref(null)
const activeText = ref('1')
const userId = ref(0)
const techId = ref(0)
const form = reactive({ name: '', phone: '', position: '', joined_at: '', note: '' })

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function load() {
  list.value = (await api.get('/employees')).list || []
  techs.value = (await api.get('/technicians')).filter((x) => x.is_active)
  users.value = (await api.get('/rbac/users')).list || []
}

function openNew() {
  editing.value = null
  form.name = ''
  form.phone = ''
  form.position = ''
  form.joined_at = ''
  form.note = ''
  userId.value = 0
  techId.value = 0
  activeText.value = '1'
  dlg.value?.showModal()
}

function openEdit(e) {
  editing.value = e
  form.name = e.name || ''
  form.phone = e.phone || ''
  form.position = e.position || ''
  form.joined_at = e.joined_at || ''
  form.note = e.note || ''
  userId.value = Number(e.user_id || 0)
  techId.value = Number(e.technician_id || 0)
  activeText.value = e.is_active ? '1' : '0'
  dlg.value?.showModal()
}

async function save() {
  if (!form.name.trim()) return window.alert('请输入姓名')
  const payload = {
    name: form.name.trim(),
    phone: form.phone.trim(),
    position: form.position.trim(),
    joined_at: form.joined_at.trim(),
    user_id: userId.value ? userId.value : null,
    technician_id: techId.value ? techId.value : null,
    is_active: activeText.value === '1',
    note: form.note.trim(),
  }
  if (editing.value?.id) {
    await api.put(`/employees/${editing.value.id}`, payload)
  } else {
    await api.post('/employees', payload)
  }
  dlg.value?.close()
  await load()
}

onMounted(load)
</script>

<style scoped>
.topbar { display:flex; justify-content: space-between; align-items:center; margin-bottom:12px; }
.h { font-weight:900; font-size:18px; }
.p { padding:16px; }
.tbl { width:100%; border-collapse: collapse; font-size:14px; min-width: 1000px; }
.tbl th,.tbl td { border-bottom: 1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space: nowrap; }
.strong { font-weight: 900; }
.muted { color: rgba(31,31,46,.6); font-weight: 700; }
.dlg::backdrop { background: rgba(0,0,0,.25); }
.dlg { border:none; background: transparent; }
.dlgBox { width: 920px; max-width:94vw; background:#fff; border-radius: 8px; padding:16px; box-shadow: 0 18px 60px rgba(0,0,0,.18); }
.dlgTitle { font-weight:900; margin-bottom:10px; }
.label { font-weight:800; font-size:13px; margin-bottom:6px; }
.grid { display:grid; grid-template-columns: 1fr 1fr; gap:12px; margin-top: 10px; }
.row { display:flex; gap:8px; align-items:center; }
@media (max-width: 980px) { .grid { grid-template-columns: 1fr; } }
</style>

