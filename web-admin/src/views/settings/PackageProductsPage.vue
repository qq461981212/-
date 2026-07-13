<template>
  <div class="topbar">
    <div class="h">次卡/套餐商品</div>
    <RouterLink class="btn primary" to="/settings/packages/new">新增商品</RouterLink>
  </div>

  <div class="card p">
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
            <th>售价</th>
            <th>次数</th>
            <th>赠送</th>
            <th>有效期(天)</th>
            <th>限制项目</th>
            <th>启用</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in list" :key="p.id">
            <td>{{ p.id }}</td>
            <td>{{ p.name }}</td>
            <td>¥{{ (p.price_cents || 0) / 100 }}</td>
            <td>{{ p.total_times }}</td>
            <td>{{ p.gift_times || 0 }}</td>
            <td>{{ p.valid_days || 0 }}</td>
            <td>{{ serviceMap[p.service_item_id]?.name || (p.service_item_id ? '#' + p.service_item_id : '不限制') }}</td>
            <td>{{ p.is_active ? '是' : '否' }}</td>
            <td><RouterLink class="btn" :to="`/settings/packages/${p.id}`">编辑</RouterLink></td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无商品</div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../../services/api'

const list = ref([])
const serviceMap = ref({})

async function load() {
  const [rows, items] = await Promise.all([api.get('/package_products'), api.get('/services/items')])
  list.value = rows || []
  const sm = {}
  ;(items?.list || items || []).forEach((s) => (sm[s.id] = s))
  serviceMap.value = sm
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
  min-width: 980px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
  white-space: nowrap;
}
</style>

