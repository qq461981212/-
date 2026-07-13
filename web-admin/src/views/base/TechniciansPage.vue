<template>
  <div class="topbar">
    <div class="h">技师管理</div>
    <button class="btn primary" @click="openCreate">新增技师</button>
  </div>

  <div class="card p">
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>姓名</th>
            <th>手机号</th>
            <th>等级</th>
            <th>启用</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="t in list" :key="t.id">
            <td>{{ t.id }}</td>
            <td>{{ t.name }}</td>
            <td>{{ t.phone || '-' }}</td>
            <td>{{ t.level || '-' }}</td>
            <td>{{ t.is_active ? '是' : '否' }}</td>
            <td><button class="btn" @click="openEdit(t)">编辑</button></td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无技师</div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">{{ editing ? '编辑技师' : '新增技师' }}</div>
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
          <div class="label">等级</div>
          <input v-model="form.level" class="input" placeholder="例如：初级/中级/高级" />
        </div>
        <div>
          <div class="label">启用</div>
          <select v-model="activeText">
            <option value="1">是</option>
            <option value="0">否</option>
          </select>
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="close">取消</button>
        <button class="btn primary" @click="save">保存</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { api } from '../../services/api'

const list = ref([])
const dlg = ref(null)
const editing = ref(false)
const editingId = ref(0)
const activeText = ref('1')

const form = reactive({
  name: '',
  phone: '',
  level: '',
  is_active: true,
})

function open() {
  dlg.value?.showModal()
}
function close() {
  dlg.value?.close()
}
function reset() {
  form.name = ''
  form.phone = ''
  form.level = ''
  form.is_active = true
  activeText.value = '1'
}

function openCreate() {
  editing.value = false
  editingId.value = 0
  reset()
  open()
}
function openEdit(t) {
  editing.value = true
  editingId.value = t.id
  reset()
  form.name = t.name || ''
  form.phone = t.phone || ''
  form.level = t.level || ''
  activeText.value = t.is_active ? '1' : '0'
  open()
}

async function save() {
  if (!form.name.trim()) {
    window.alert('姓名不能为空')
    return
  }
  form.is_active = activeText.value === '1'
  const payload = { name: form.name, phone: form.phone, level: form.level, is_active: form.is_active }
  if (editing.value) {
    await api.put(`/technicians/${editingId.value}`, payload)
  } else {
    await api.post('/technicians', payload)
  }
  close()
  await load()
}

async function load() {
  const data = await api.get('/technicians')
  list.value = data.list || data || []
}

onMounted(load)
</script>

<style scoped>
.topbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}
.h {
  font-weight: 900;
  font-size: 18px;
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
  min-width: 720px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
  white-space: nowrap;
}
.dlg::backdrop {
  background: rgba(0, 0, 0, 0.25);
}
.dlg {
  border: none;
  background: transparent;
}
.dlgBox {
  width: 640px;
  max-width: 92vw;
  background: #fff;
  border-radius: 8px;
  padding: 16px;
  box-shadow: 0 18px 60px rgba(0, 0, 0, 0.18);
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
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>

