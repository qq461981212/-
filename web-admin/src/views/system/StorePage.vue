<template>
  <div class="topbar">
    <div class="h">门店信息</div>
    <button class="btn primary" @click="save">保存</button>
  </div>

  <div class="card p">
    <div class="grid">
      <div>
        <div class="label">门店名称</div>
        <input v-model="form.name" class="input" />
      </div>
      <div>
        <div class="label">联系电话</div>
        <input v-model="form.phone" class="input" />
      </div>
      <div>
        <div class="label">营业时间</div>
        <input v-model="form.business_hours" class="input" placeholder="例如：10:00-22:00" />
      </div>
      <div>
        <div class="label">Logo URL</div>
        <input v-model="form.logo_url" class="input" placeholder="https://..." />
      </div>
      <div style="grid-column: 1 / -1">
        <div class="label">地址</div>
        <input v-model="form.address" class="input" />
      </div>
      <div style="grid-column: 1 / -1">
        <div class="label">公告</div>
        <textarea v-model="form.notice" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive } from 'vue'
import { api } from '../../services/api'

const form = reactive({
  name: '',
  phone: '',
  address: '',
  business_hours: '',
  notice: '',
  logo_url: '',
})

async function load() {
  const data = await api.get('/store')
  const s = data.store || data || {}
  form.name = s.name || ''
  form.phone = s.phone || ''
  form.address = s.address || ''
  form.business_hours = s.business_hours || ''
  form.notice = s.notice || ''
  form.logo_url = s.logo_url || ''
}

async function save() {
  await api.put('/store', { ...form })
  window.alert('保存成功')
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
