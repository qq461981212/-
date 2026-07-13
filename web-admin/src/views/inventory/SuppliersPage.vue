<template>
  <div class="topbar">
    <div class="h">供应商</div>
    <div class="row">
      <input v-model="keyword" class="input" style="width:240px" placeholder="名称/联系人/电话" @keyup.enter="load" />
      <button class="btn" @click="load">查询</button>
      <button class="btn primary" @click="openCreate">新增供应商</button>
    </div>
  </div>

  <div class="card p">
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
            <th>联系人</th>
            <th>电话</th>
            <th>地址</th>
            <th>启用</th>
            <th>备注</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in list" :key="s.id">
            <td>{{ s.id }}</td>
            <td>{{ s.name }}</td>
            <td>{{ s.contact || '-' }}</td>
            <td>{{ s.phone || '-' }}</td>
            <td class="addr">{{ s.address || '-' }}</td>
            <td>{{ s.is_active ? '是' : '否' }}</td>
            <td>{{ s.note || '-' }}</td>
            <td><button class="btn" @click="openEdit(s)">编辑</button></td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding:12px">暂无数据</div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">{{ editing ? '编辑供应商' : '新增供应商' }}</div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">名称 *</div>
          <input v-model="form.name" class="input" />
        </div>
        <div>
          <div class="label">联系人</div>
          <input v-model="form.contact" class="input" />
        </div>
        <div>
          <div class="label">电话</div>
          <input v-model="form.phone" class="input" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">地址</div>
          <input v-model="form.address" class="input" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">备注</div>
          <input v-model="form.note" class="input" />
        </div>
        <div v-if="editing">
          <div class="label">启用</div>
          <select v-model="form.is_active">
            <option :value="true">是</option>
            <option :value="false">否</option>
          </select>
        </div>
      </div>
      <div class="row" style="justify-content:flex-end; margin-top:14px">
        <button class="btn" @click="dlg.close()">取消</button>
        <button class="btn primary" @click="save">保存</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { api } from '../../services/api'

const keyword = ref('')
const list = ref([])

async function load() {
  const data = await api.get('/inventory/suppliers', { params: { keyword: keyword.value.trim() || undefined } })
  list.value = data.list || []
}

const dlg = ref(null)
const editing = ref(false)
const editingId = ref(0)
const form = reactive({ name: '', contact: '', phone: '', address: '', note: '', is_active: true })

function openCreate() {
  editing.value = false
  editingId.value = 0
  Object.assign(form, { name: '', contact: '', phone: '', address: '', note: '', is_active: true })
  dlg.value?.showModal()
}
function openEdit(s) {
  editing.value = true
  editingId.value = s.id
  Object.assign(form, { name: s.name || '', contact: s.contact || '', phone: s.phone || '', address: s.address || '', note: s.note || '', is_active: !!s.is_active })
  dlg.value?.showModal()
}

async function save() {
  if (!form.name.trim()) return window.alert('名称不能为空')
  if (!editing.value) {
    await api.post('/inventory/suppliers', { name: form.name, contact: form.contact, phone: form.phone, address: form.address, note: form.note })
  } else {
    await api.put(`/inventory/suppliers/${editingId.value}`, { name: form.name, contact: form.contact, phone: form.phone, address: form.address, note: form.note, is_active: form.is_active })
  }
  dlg.value?.close()
  await load()
}

onMounted(load)
</script>

<style scoped>
.topbar { display:flex; justify-content: space-between; align-items:center; margin-bottom:12px; }
.h { font-weight: 900; font-size:18px; }
.p { padding:16px; }
.tableWrap { overflow:auto; }
.tbl { width:100%; border-collapse: collapse; font-size:14px; min-width: 980px; }
.tbl th,.tbl td { border-bottom: 1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space: nowrap; }
.addr { max-width: 260px; overflow:hidden; text-overflow: ellipsis; }
.dlg::backdrop { background: rgba(0,0,0,.25); }
.dlg { border:none; background: transparent; }
.dlgBox { width: 760px; max-width:94vw; background:#fff; border-radius: 8px; padding:16px; box-shadow: 0 18px 60px rgba(0,0,0,.18); }
.dlgTitle { font-weight:900; margin-bottom:10px; }
.label { font-weight:800; font-size:13px; margin-bottom:6px; }
.grid { display:grid; grid-template-columns: 1fr 1fr; gap:12px; }
@media (max-width: 980px) { .grid { grid-template-columns: 1fr; } }
</style>

