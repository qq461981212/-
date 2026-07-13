<template>
  <div class="topbar">
    <div class="h">操作日志</div>
    <div class="row">
      <input v-model="date" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="load" />
      <input v-model="keyword" class="input" style="width: 260px" placeholder="关键字：/orders、member_id..." @keyup.enter="load" />
      <button class="btn" @click="load">查询</button>
    </div>
  </div>

  <div class="card p">
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>时间</th>
            <th>用户</th>
            <th>角色</th>
            <th>方法</th>
            <th>路径</th>
            <th>状态</th>
            <th>备注</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="l in list" :key="l.id">
            <td>{{ fmt(l.occurred_at) }}</td>
            <td>#{{ l.user_id }}</td>
            <td>{{ l.role_code }}</td>
            <td>{{ l.method }}</td>
            <td class="path">{{ l.path }}</td>
            <td :style="{ color: (l.status_code || 0) >= 400 ? '#ff4757' : '#1e9f56', fontWeight: 900 }">{{ l.status_code }}</td>
            <td>{{ l.note || '-' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无数据</div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../../services/api'

const date = ref(new Date().toISOString().slice(0, 10))
const keyword = ref('')
const list = ref([])

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function load() {
  const params = { page: 1, page_size: 100 }
  if (date.value.trim()) params.date = date.value.trim()
  if (keyword.value.trim()) params.keyword = keyword.value.trim()
  const data = await api.get('/operation_logs', { params })
  list.value = data.list || []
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
.path {
  max-width: 520px;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>

