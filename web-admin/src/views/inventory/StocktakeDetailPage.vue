<template>
  <div class="topbar">
    <div class="h">盘点单 #{{ id }}</div>
    <div class="row">
      <RouterLink class="btn" to="/inventory/stocktakes">返回列表</RouterLink>
      <button v-if="stocktake?.status === 'draft'" class="btn primary" @click="apply">应用盘点</button>
    </div>
  </div>

  <div class="card p">
    <div class="row" style="justify-content: space-between">
      <div class="muted">盘点时间：{{ fmt(stocktake?.occurred_at) }}</div>
      <div class="muted">状态：<span :style="{ fontWeight: 900, color: stocktake?.status === 'applied' ? '#1e9f56' : '#ff9500' }">{{ stocktake?.status }}</span></div>
    </div>
    <div class="muted" style="margin-top: 8px">备注：{{ stocktake?.note || '-' }}</div>
  </div>

  <div class="card p" style="margin-top: 12px">
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>物品</th>
            <th>系统库存</th>
            <th>盘点库存</th>
            <th>差异</th>
            <th>原因</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="it in items" :key="it.id">
            <td>{{ invMap[it.item_id]?.name || ('#' + it.item_id) }}</td>
            <td>{{ it.system_qty }}</td>
            <td>{{ it.counted_qty }}</td>
            <td :style="{ fontWeight: 900, color: it.diff_qty < 0 ? '#ff4757' : (it.diff_qty > 0 ? '#1e9f56' : '') }">
              {{ it.diff_qty }}
            </td>
            <td>{{ it.reason || '-' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../services/api'

const route = useRoute()
const id = computed(() => route.params.id)

const stocktake = ref(null)
const items = ref([])
const invMap = ref({})

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function load() {
  const data = await api.get(`/inventory/stocktakes/${id.value}`)
  stocktake.value = data.stocktake
  items.value = data.items || []
  invMap.value = data.inventory_items || {}
}

async function apply() {
  if (!window.confirm('确定应用盘点？这会直接修改库存并生成盘点调整流水。')) return
  await api.post(`/inventory/stocktakes/${id.value}/apply`, {})
  await load()
}

onMounted(load)
</script>

<style scoped>
.topbar { display:flex; justify-content:space-between; align-items:center; margin-bottom:12px; }
.h { font-weight:900; font-size:18px; }
.p { padding:16px; }
.tableWrap { overflow:auto; }
.tbl { width:100%; border-collapse:collapse; font-size:14px; min-width:820px; }
.tbl th,.tbl td { border-bottom:1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space:nowrap; }
</style>

