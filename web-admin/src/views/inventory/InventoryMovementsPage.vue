<template>
  <div class="topbar">
    <div class="h">库存流水</div>
    <div class="row">
      <input v-model="date" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="load" />
      <input v-model="itemIdText" class="input" style="width: 130px" placeholder="物品ID" @keyup.enter="load" />
      <button class="btn" @click="load">筛选</button>
      <button class="btn primary" @click="openCreate">新增流水</button>
      <RouterLink class="btn" to="/inventory/items">返回物品</RouterLink>
    </div>
  </div>

  <div class="card p">
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>时间</th>
            <th>物品ID</th>
            <th>类型</th>
            <th>原因</th>
            <th>变动</th>
            <th>变动前</th>
            <th>变动后</th>
            <th>备注</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="m in list" :key="m.id">
            <td>{{ m.id }}</td>
            <td>{{ fmt(m.occurred_at) }}</td>
            <td>{{ m.item_id }}</td>
            <td>{{ m.type }}</td>
            <td>{{ m.reason }}</td>
            <td :style="{ color: (m.qty_delta || 0) < 0 ? '#ff4757' : '#1e9f56', fontWeight: 900 }">{{ m.qty_delta }}</td>
            <td>{{ m.before_qty }}</td>
            <td>{{ m.after_qty }}</td>
            <td>{{ m.note || '-' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无数据</div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">新增库存流水</div>
      <div class="grid">
        <div>
          <div class="label">物品ID *</div>
          <input v-model="create.item_id" class="input" placeholder="例如 1" />
        </div>
        <div>
          <div class="label">发生时间（RFC3339）*</div>
          <input v-model="create.occurred_at" class="input" placeholder="例如 2026-04-21T10:00:00+08:00" />
        </div>
        <div>
          <div class="label">类型 *</div>
          <select v-model="create.type">
            <option value="in">入库</option>
            <option value="out">出库</option>
            <option value="adjust">调整</option>
          </select>
        </div>
        <div>
          <div class="label">原因 *</div>
          <select v-model="create.reason">
            <option value="purchase">采购入库</option>
            <option value="consume">消耗出库</option>
            <option value="adjust">盘点调整</option>
            <option value="other">其他</option>
          </select>
        </div>
        <div>
          <div class="label">数量变动（入库为正，出库为负）*</div>
          <input v-model="create.qty_delta" class="input" placeholder="例如 10 或 -2" />
        </div>
        <div>
          <div class="label">备注</div>
          <input v-model="create.note" class="input" />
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
import { useRoute } from 'vue-router'
import { api } from '../../services/api'

const route = useRoute()
const date = ref('')
const itemIdText = ref('')
const list = ref([])

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function load() {
  const params = {}
  if (date.value.trim()) params.date = date.value.trim()
  const id = parseInt(itemIdText.value || '0', 10)
  if (id) params.item_id = id
  list.value = (await api.get('/inventory/movements', { params })) || []
}

const dlg = ref(null)
const create = reactive({
  item_id: '',
  type: 'in',
  reason: 'purchase',
  qty_delta: '',
  occurred_at: '',
  note: '',
})

function openCreate() {
  create.item_id = itemIdText.value || ''
  create.type = 'in'
  create.reason = 'purchase'
  create.qty_delta = ''
  create.note = ''
  create.occurred_at = new Date().toISOString()
  dlg.value?.showModal()
}
function close() {
  dlg.value?.close()
}

async function save() {
  const item_id = Number(create.item_id || 0)
  const qty_delta = parseInt(create.qty_delta || '0', 10)
  if (!item_id) return window.alert('物品ID不能为空')
  if (!qty_delta) return window.alert('数量变动不能为空')
  if (!create.occurred_at.trim()) return window.alert('发生时间不能为空')
  await api.post('/inventory/movements', {
    item_id,
    type: create.type,
    reason: create.reason,
    qty_delta,
    occurred_at: create.occurred_at.trim(),
    note: create.note,
  })
  close()
  await load()
}

onMounted(() => {
  const q = route.query || {}
  if (q.item_id) itemIdText.value = String(q.item_id)
  load()
})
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
  min-width: 980px;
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
  width: 860px;
  max-width: 94vw;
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

