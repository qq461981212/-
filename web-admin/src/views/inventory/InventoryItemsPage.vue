<template>
  <div class="topbar">
    <div class="h">库存/耗材</div>
    <div class="row">
      <select v-model="type" style="width: 140px">
        <option value="">全部</option>
        <option value="product">商品</option>
        <option value="material">耗材</option>
      </select>
      <input v-model="keyword" class="input" style="width: 220px" placeholder="搜索名称/条码" @keyup.enter="load" />
      <button class="btn" @click="load">查询</button>
      <button class="btn primary" @click="openCreate">新增</button>
    </div>
  </div>

  <div class="card p">
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>类型</th>
            <th>名称</th>
            <th>分类</th>
            <th>单位</th>
            <th>条码</th>
            <th>成本</th>
            <th>售价</th>
            <th>库存</th>
            <th>预警</th>
            <th>启用</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="it in list" :key="it.id">
            <td>{{ it.id }}</td>
            <td>{{ it.type }}</td>
            <td>{{ it.name }}</td>
            <td>{{ it.category || '-' }}</td>
            <td>{{ it.unit || '-' }}</td>
            <td>{{ it.barcode || '-' }}</td>
            <td>¥{{ (it.cost_cents || 0) / 100 }}</td>
            <td>¥{{ (it.sale_price_cents || 0) / 100 }}</td>
            <td :style="{ color: (it.warn_stock_qty || 0) > 0 && (it.stock_qty || 0) <= (it.warn_stock_qty || 0) ? '#ff4757' : '' }">
              {{ it.stock_qty }}
            </td>
            <td>{{ it.warn_stock_qty || 0 }}</td>
            <td>{{ it.is_active ? '是' : '否' }}</td>
            <td class="ops">
              <button class="btn" @click="openEdit(it)">编辑</button>
              <RouterLink class="btn" :to="`/inventory/movements?item_id=${it.id}`">流水</RouterLink>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无数据</div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">{{ editing ? '编辑物品' : '新增物品' }}</div>
      <div class="grid">
        <div>
          <div class="label">类型 *</div>
          <select v-model="form.type" :disabled="editing">
            <option value="product">商品</option>
            <option value="material">耗材</option>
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
          <div class="label">名称 *</div>
          <input v-model="form.name" class="input" />
        </div>
        <div>
          <div class="label">分类</div>
          <input v-model="form.category" class="input" />
        </div>
        <div>
          <div class="label">单位</div>
          <input v-model="form.unit" class="input" placeholder="例如：瓶/支/盒" />
        </div>
        <div>
          <div class="label">条码</div>
          <input v-model="form.barcode" class="input" />
        </div>
        <div>
          <div class="label">成本（元）</div>
          <input v-model="costYuan" class="input" />
        </div>
        <div>
          <div class="label">售价（元）</div>
          <input v-model="saleYuan" class="input" />
        </div>
        <div>
          <div class="label">预警库存</div>
          <input v-model="warnText" class="input" />
        </div>
        <div v-if="!editing">
          <div class="label">初始库存</div>
          <input v-model="stockText" class="input" />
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

const type = ref('')
const keyword = ref('')
const list = ref([])

async function load() {
  const params = {}
  if (type.value) params.type = type.value
  if (keyword.value.trim()) params.keyword = keyword.value.trim()
  list.value = (await api.get('/inventory/items', { params })) || []
}

const dlg = ref(null)
const editing = ref(false)
const editingId = ref(0)
const activeText = ref('1')
const costYuan = ref('0')
const saleYuan = ref('0')
const warnText = ref('0')
const stockText = ref('0')

const form = reactive({
  type: 'product',
  name: '',
  category: '',
  unit: '件',
  barcode: '',
  is_active: true,
})

function open() {
  dlg.value?.showModal()
}
function close() {
  dlg.value?.close()
}
function reset() {
  form.type = 'product'
  form.name = ''
  form.category = ''
  form.unit = '件'
  form.barcode = ''
  form.is_active = true
  activeText.value = '1'
  costYuan.value = '0'
  saleYuan.value = '0'
  warnText.value = '0'
  stockText.value = '0'
}

function openCreate() {
  editing.value = false
  editingId.value = 0
  reset()
  open()
}

function openEdit(it) {
  editing.value = true
  editingId.value = it.id
  reset()
  form.type = it.type
  form.name = it.name || ''
  form.category = it.category || ''
  form.unit = it.unit || '件'
  form.barcode = it.barcode || ''
  activeText.value = it.is_active ? '1' : '0'
  costYuan.value = String((it.cost_cents || 0) / 100)
  saleYuan.value = String((it.sale_price_cents || 0) / 100)
  warnText.value = String(it.warn_stock_qty || 0)
  open()
}

async function save() {
  if (!form.name.trim()) return window.alert('名称不能为空')
  form.is_active = activeText.value === '1'
  const cost_cents = Math.max(0, Math.round(Number(costYuan.value || 0) * 100))
  const sale_price_cents = Math.max(0, Math.round(Number(saleYuan.value || 0) * 100))
  const warn_stock_qty = Math.max(0, parseInt(warnText.value || '0', 10) || 0)
  if (!editing.value) {
    const stock_qty = parseInt(stockText.value || '0', 10) || 0
    await api.post('/inventory/items', {
      type: form.type,
      name: form.name,
      category: form.category,
      unit: form.unit,
      barcode: form.barcode,
      cost_cents,
      sale_price_cents,
      warn_stock_qty,
      stock_qty,
    })
  } else {
    await api.put(`/inventory/items/${editingId.value}`, {
      name: form.name,
      category: form.category,
      unit: form.unit,
      barcode: form.barcode,
      cost_cents,
      sale_price_cents,
      warn_stock_qty,
      is_active: form.is_active,
    })
  }
  close()
  await load()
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
  min-width: 1180px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
  white-space: nowrap;
}
.ops {
  display: flex;
  gap: 8px;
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

