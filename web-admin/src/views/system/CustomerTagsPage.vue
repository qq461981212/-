<template>
  <div class="topbar">
    <div class="h">客户标签</div>
    <div class="row">
      <input v-model="keyword" class="input" style="width: 220px" placeholder="搜索标签" @keyup.enter="load" />
      <button class="btn" @click="load">查询</button>
      <button class="btn primary" @click="openCreate">新增标签</button>
    </div>
  </div>

  <div class="card p">
    <table class="tbl">
      <thead>
        <tr>
          <th>ID</th>
          <th>名称</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="t in list" :key="t.id">
          <td>{{ t.id }}</td>
          <td>{{ t.name }}</td>
          <td class="ops">
            <button class="btn" @click="openEdit(t)">编辑</button>
            <button class="btn" style="color:#ff4757" @click="del(t)">删除</button>
          </td>
        </tr>
      </tbody>
    </table>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无标签</div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">{{ editing ? '编辑标签' : '新增标签' }}</div>
      <div class="label">名称 *</div>
      <input v-model="name" class="input" placeholder="例如：高客单" />
      <div class="row" style="justify-content:flex-end; margin-top:14px">
        <button class="btn" @click="dlg.close()">取消</button>
        <button class="btn primary" @click="save">保存</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../../services/api'

const keyword = ref('')
const list = ref([])

async function load() {
  const data = await api.get('/customer_tags', { params: { keyword: keyword.value.trim() } })
  list.value = data.list || []
}

const dlg = ref(null)
const editing = ref(false)
const editingId = ref(0)
const name = ref('')

function openCreate() {
  editing.value = false
  editingId.value = 0
  name.value = ''
  dlg.value?.showModal()
}
function openEdit(t) {
  editing.value = true
  editingId.value = t.id
  name.value = t.name
  dlg.value?.showModal()
}

async function save() {
  if (!name.value.trim()) return window.alert('名称不能为空')
  if (!editing.value) {
    await api.post('/customer_tags', { name: name.value.trim() })
  } else {
    await api.put(`/customer_tags/${editingId.value}`, { name: name.value.trim() })
  }
  dlg.value?.close()
  await load()
}

async function del(t) {
  if (!window.confirm(`确定删除标签「${t.name}」？（会同时解除会员关联）`)) return
  await api.delete(`/customer_tags/${t.id}`)
  await load()
}

onMounted(load)
</script>

<style scoped>
.topbar { display:flex; justify-content:space-between; align-items:center; margin-bottom:12px; }
.h { font-weight:900; font-size:18px; }
.p { padding:16px; }
.tbl { width:100%; border-collapse:collapse; font-size:14px; }
.tbl th,.tbl td { border-bottom:1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; }
.ops { display:flex; gap:8px; }
.dlg::backdrop { background: rgba(0,0,0,.25); }
.dlg { border:none; background:transparent; }
.dlgBox { width:520px; max-width:92vw; background:#fff; border-radius: 8px; padding:16px; box-shadow:0 18px 60px rgba(0,0,0,.18); }
.dlgTitle { font-weight:900; margin-bottom:10px; }
.label { font-weight:800; font-size:13px; margin-bottom:6px; }
</style>

