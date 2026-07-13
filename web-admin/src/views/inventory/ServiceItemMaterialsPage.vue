<template>
  <div class="topbar">
    <div class="h">项目耗材配置</div>
    <div class="row">
      <select v-model.number="serviceItemId" style="width: 260px" @change="loadConfig">
        <option :value="0">请选择项目</option>
        <option v-for="s in serviceItems" :key="s.id" :value="s.id">{{ s.name }}</option>
      </select>
      <button class="btn primary" :disabled="!serviceItemId" @click="save">保存配置</button>
    </div>
  </div>

  <div v-if="!serviceItemId" class="card p muted">请选择一个服务项目，然后配置其耗材清单（开单后可自动扣减）。</div>

  <div v-else class="card p">
    <div class="muted" style="margin-bottom: 10px">说明：数量为“每次服务消耗的库存数量”（整数）。</div>
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>耗材/商品</th>
            <th style="width: 160px">数量</th>
            <th style="width: 120px">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(r, idx) in rows" :key="idx">
            <td>
              <select v-model.number="r.inventory_item_id" style="width: 420px">
                <option :value="0">请选择</option>
                <option v-for="it in inventoryItems" :key="it.id" :value="it.id">
                  {{ it.name }}（库存{{ it.stock_qty }} {{ it.unit || '' }}）
                </option>
              </select>
            </td>
            <td><input v-model="r.qty" class="input" placeholder="1" /></td>
            <td><button class="btn" @click="rows.splice(idx, 1)">删除</button></td>
          </tr>
        </tbody>
      </table>
    </div>
    <div class="row" style="margin-top: 12px">
      <button class="btn" @click="rows.push({ inventory_item_id: 0, qty: '1' })">+ 添加耗材</button>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../../services/api'

const serviceItems = ref([])
const inventoryItems = ref([])
const serviceItemId = ref(0)
const rows = ref([])

async function loadBase() {
  const [items, inv] = await Promise.all([
    api.get('/services/items'),
    api.get('/inventory/items', { params: { page: 1, page_size: 500 } }),
  ])
  serviceItems.value = (items.list || items || []).filter((x) => x.is_active)
  inventoryItems.value = inv || []
}

async function loadConfig() {
  if (!serviceItemId.value) return
  const data = await api.get('/inventory/service_item_materials', { params: { service_item_id: serviceItemId.value } })
  rows.value = (data || []).map((x) => ({
    inventory_item_id: x.inventory_item_id,
    qty: String(x.qty || 1),
  }))
  if (!rows.value.length) rows.value = [{ inventory_item_id: 0, qty: '1' }]
}

async function save() {
  const payload = (rows.value || [])
    .filter((r) => Number(r.inventory_item_id) > 0)
    .map((r) => ({
      inventory_item_id: Number(r.inventory_item_id),
      qty: Math.max(1, parseInt(r.qty || '1', 10) || 1),
    }))
  await api.put(`/inventory/service_item_materials/${serviceItemId.value}`, payload)
  window.alert('保存成功')
}

onMounted(async () => {
  await loadBase()
})
</script>

<style scoped>
.topbar { display:flex; justify-content:space-between; align-items:center; margin-bottom:12px; }
.h { font-weight:900; font-size:18px; }
.p { padding:16px; }
.tableWrap { overflow:auto; }
.tbl { width:100%; border-collapse:collapse; font-size:14px; min-width:780px; }
.tbl th,.tbl td { border-bottom:1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space:nowrap; }
</style>

