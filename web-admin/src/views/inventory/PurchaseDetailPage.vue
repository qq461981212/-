<template>
  <div class="topbar">
    <div class="h">采购单 #{{ id }}</div>
    <div class="row">
      <button v-if="purchase && purchase.status === 'draft'" class="btn primary" @click="receive">确认入库</button>
      <RouterLink class="btn" to="/inventory/purchases">返回列表</RouterLink>
    </div>
  </div>

  <div v-if="purchase" class="card p">
    <div class="kv"><span class="k">状态</span><span class="v">{{ purchase.status }}</span></div>
    <div class="kv"><span class="k">时间</span><span class="v">{{ fmt(purchase.occurred_at) }}</span></div>
    <div class="kv"><span class="k">供应商</span><span class="v">{{ supplier?.name || '-' }}</span></div>
    <div class="kv"><span class="k">金额</span><span class="v">¥{{ (purchase.total_cost_cents || 0) / 100 }}</span></div>
    <div class="kv"><span class="k">备注</span><span class="v">{{ purchase.note || '-' }}</span></div>
  </div>

  <div class="card p" style="margin-top:12px">
    <div class="h2">明细</div>
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>物品</th>
            <th>数量</th>
            <th>单价</th>
            <th>小计</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="it in items" :key="it.id">
            <td>{{ invMap[it.inventory_item_id]?.name || ('#' + it.inventory_item_id) }}</td>
            <td>{{ it.quantity }}</td>
            <td>¥{{ (it.unit_cost_cents || 0) / 100 }}</td>
            <td>¥{{ (it.subtotal_cents || 0) / 100 }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!items.length" class="muted" style="padding:12px">暂无明细</div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../services/api'

const route = useRoute()
const id = computed(() => route.params.id)

const purchase = ref(null)
const supplier = ref(null)
const items = ref([])
const invMap = ref({})

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function load() {
  const data = await api.get(`/inventory/purchases/${id.value}`)
  purchase.value = data.purchase
  supplier.value = data.supplier
  items.value = data.items || []
  const m = {}
  ;(data.inventory_items || []).forEach((x) => (m[x.id] = x))
  invMap.value = m
}

async function receive() {
  if (!window.confirm('确认入库？该操作会增加库存并生成采购入库流水。')) return
  await api.post(`/inventory/purchases/${id.value}/receive`, {})
  await load()
}

onMounted(load)
</script>

<style scoped>
.topbar { display:flex; justify-content: space-between; align-items:center; margin-bottom:12px; }
.h { font-weight: 900; font-size:18px; }
.h2 { font-weight: 900; margin-bottom: 10px; }
.p { padding:16px; }
.kv { display:flex; justify-content: space-between; padding:8px 0; border-bottom: 1px dashed rgba(31,31,46,.12); }
.k { color: rgba(31,31,46,.6); font-weight: 800; }
.v { font-weight: 900; }
.tableWrap { overflow:auto; }
.tbl { width:100%; border-collapse: collapse; font-size:14px; min-width: 720px; }
.tbl th,.tbl td { border-bottom: 1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space: nowrap; }
</style>

