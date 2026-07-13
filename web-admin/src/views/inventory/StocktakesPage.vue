<template>
  <div class="topbar">
    <div class="h">盘点单</div>
    <div class="row">
      <input v-model="date" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="load" />
      <button class="btn" @click="load">查询</button>
      <button class="btn primary" @click="openCreate">新建盘点单</button>
    </div>
  </div>

  <div class="card p">
    <table class="tbl">
      <thead>
        <tr>
          <th>ID</th>
          <th>盘点时间</th>
          <th>状态</th>
          <th>备注</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="s in list" :key="s.id">
          <td>{{ s.id }}</td>
          <td>{{ fmt(s.occurred_at) }}</td>
          <td>
            <span :style="{ fontWeight: 900, color: s.status === 'applied' ? '#1e9f56' : '#ff9500' }">{{ s.status }}</span>
          </td>
          <td>{{ s.note || '-' }}</td>
          <td><RouterLink class="btn" :to="`/inventory/stocktakes/${s.id}`">详情</RouterLink></td>
        </tr>
      </tbody>
    </table>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无盘点单</div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">新建盘点单</div>
      <div class="grid">
        <div>
          <div class="label">盘点时间（RFC3339）*</div>
          <input v-model="occurredAt" class="input" />
        </div>
        <div>
          <div class="label">备注</div>
          <input v-model="note" class="input" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">盘点明细（至少1条）*</div>
          <div class="tableWrap">
            <table class="tbl wide">
              <thead>
                <tr>
                  <th>物品</th>
                  <th style="width: 140px">盘点数量</th>
                  <th style="width: 160px">原因</th>
                  <th style="width: 90px">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(r, idx) in items" :key="idx">
                  <td>
                    <select v-model.number="r.item_id" style="width: 420px">
                      <option :value="0">请选择</option>
                      <option v-for="it in invItems" :key="it.id" :value="it.id">
                        {{ it.name }}（系统{{ it.stock_qty }} {{ it.unit || '' }}）
                      </option>
                    </select>
                  </td>
                  <td><input v-model="r.counted_qty" class="input" placeholder="例如 10" /></td>
                  <td>
                    <select v-model="r.reason">
                      <option value="">-</option>
                      <option value="shortage">盘亏</option>
                      <option value="overage">盘盈</option>
                      <option value="damage">报损</option>
                      <option value="expire">过期</option>
                      <option value="other">其他</option>
                    </select>
                  </td>
                  <td><button class="btn" @click="items.splice(idx, 1)">删除</button></td>
                </tr>
              </tbody>
            </table>
          </div>
          <div class="row" style="margin-top: 10px">
            <button class="btn" @click="items.push({ item_id: 0, counted_qty: '', reason: '' })">+ 添加</button>
          </div>
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlg.close()">取消</button>
        <button class="btn primary" @click="create">创建</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../../services/api'

const date = ref(new Date().toISOString().slice(0, 10))
const list = ref([])

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function load() {
  const data = await api.get('/inventory/stocktakes', { params: { date: date.value.trim() } })
  list.value = data.list || []
}

const invItems = ref([])
async function loadInvItems() {
  invItems.value = (await api.get('/inventory/items')) || []
}

const dlg = ref(null)
const occurredAt = ref(new Date().toISOString())
const note = ref('')
const items = ref([{ item_id: 0, counted_qty: '', reason: '' }])

function openCreate() {
  occurredAt.value = new Date().toISOString()
  note.value = ''
  items.value = [{ item_id: 0, counted_qty: '', reason: '' }]
  dlg.value?.showModal()
}

async function create() {
  const payloadItems = (items.value || [])
    .filter((x) => Number(x.item_id) > 0)
    .map((x) => ({
      item_id: Number(x.item_id),
      counted_qty: Number(x.counted_qty || 0),
      reason: x.reason || '',
    }))
  if (!payloadItems.length) return window.alert('请至少添加一条明细')
  const st = await api.post('/inventory/stocktakes', { occurred_at: occurredAt.value.trim(), note: note.value, items: payloadItems })
  dlg.value?.close()
  await load()
  location.href = `/inventory/stocktakes/${st.id}`
}

onMounted(async () => {
  await Promise.all([load(), loadInvItems()])
})
</script>

<style scoped>
.topbar { display:flex; justify-content:space-between; align-items:center; margin-bottom:12px; }
.h { font-weight:900; font-size:18px; }
.p { padding:16px; }
.tableWrap { overflow:auto; }
.tbl { width:100%; border-collapse:collapse; font-size:14px; }
.tbl.wide { min-width: 960px; }
.tbl th,.tbl td { border-bottom:1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space:nowrap; }
.dlg::backdrop { background: rgba(0,0,0,.25); }
.dlg { border:none; background:transparent; }
.dlgBox { width: 980px; max-width: 96vw; background:#fff; border-radius: 8px; padding:16px; box-shadow:0 18px 60px rgba(0,0,0,.18); }
.dlgTitle { font-weight:900; margin-bottom:10px; }
.label { font-weight:800; font-size:13px; margin-bottom:6px; }
.grid { display:grid; grid-template-columns:1fr 1fr; gap:12px; }
@media (max-width: 980px) { .grid { grid-template-columns: 1fr; } }
</style>

