<template>
  <div class="topbar">
    <div class="h">会员等级</div>
    <button class="btn primary" @click="openCreate">新增等级</button>
  </div>

  <div class="card p">
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
            <th>折扣(0~1)</th>
            <th>积分倍率</th>
            <th>启用</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="lv in list" :key="lv.id">
            <td>{{ lv.id }}</td>
            <td>{{ lv.name }}</td>
            <td>{{ lv.discount_rate }}</td>
            <td>{{ lv.points_rate }}</td>
            <td>{{ lv.is_active ? '是' : '否' }}</td>
            <td><button class="btn" @click="openEdit(lv)">编辑</button></td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无等级</div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">{{ editing ? '编辑等级' : '新增等级' }}</div>
      <div class="grid">
        <div>
          <div class="label">名称 *</div>
          <input v-model="form.name" class="input" />
        </div>
        <div>
          <div class="label">启用</div>
          <select v-model="activeText">
            <option value="1">是</option>
            <option value="0">否</option>
          </select>
        </div>
        <div>
          <div class="label">折扣（0~1）</div>
          <input v-model="discountText" class="input" placeholder="例如 0.9" />
        </div>
        <div>
          <div class="label">积分倍率</div>
          <input v-model="pointsRateText" class="input" placeholder="例如 1" />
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
const discountText = ref('1')
const pointsRateText = ref('0')

const form = reactive({ name: '', is_active: true, discount_rate: 1, points_rate: 0 })

function open() {
  dlg.value?.showModal()
}
function close() {
  dlg.value?.close()
}
function reset() {
  form.name = ''
  form.is_active = true
  form.discount_rate = 1
  form.points_rate = 0
  activeText.value = '1'
  discountText.value = '1'
  pointsRateText.value = '0'
}

function openCreate() {
  editing.value = false
  editingId.value = 0
  reset()
  open()
}
function openEdit(lv) {
  editing.value = true
  editingId.value = lv.id
  reset()
  form.name = lv.name || ''
  activeText.value = lv.is_active ? '1' : '0'
  discountText.value = String(lv.discount_rate ?? 1)
  pointsRateText.value = String(lv.points_rate ?? 0)
  open()
}

async function save() {
  if (!form.name.trim()) {
    window.alert('名称不能为空')
    return
  }
  form.is_active = activeText.value === '1'
  form.discount_rate = Number(discountText.value || 1)
  form.points_rate = Number(pointsRateText.value || 0)
  const payload = {
    name: form.name,
    is_active: form.is_active,
    discount_rate: form.discount_rate,
    points_rate: form.points_rate,
  }
  if (editing.value) {
    await api.put(`/member_levels/${editingId.value}`, payload)
  } else {
    await api.post('/member_levels', payload)
  }
  close()
  await load()
}

async function load() {
  const data = await api.get('/member_levels')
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
  min-width: 760px;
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

