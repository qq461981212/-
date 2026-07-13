<template>
  <div class="card p">
    <div class="row" style="justify-content: space-between">
      <div class="h">{{ isNew ? '新增次卡/套餐商品' : '编辑商品 #' + id }}</div>
      <RouterLink class="btn" to="/settings/packages">返回列表</RouterLink>
    </div>

    <div class="grid">
      <div style="grid-column: 1 / -1">
        <div class="label">名称 *</div>
        <input v-model="form.name" class="input" placeholder="例如：美睫10次卡" />
      </div>

      <div>
        <div class="label">售价（元）</div>
        <input v-model="priceYuan" class="input" placeholder="例如 999" />
      </div>

      <div>
        <div class="label">次数 *</div>
        <input v-model="totalTimesText" class="input" placeholder="例如 10" />
      </div>

      <div>
        <div class="label">赠送次数</div>
        <input v-model="giftTimesText" class="input" placeholder="例如 1" />
      </div>

      <div>
        <div class="label">有效期（天，0=不限）</div>
        <input v-model="validDaysText" class="input" placeholder="例如 365" />
      </div>

      <div>
        <div class="label">限制项目（可选）</div>
        <select v-model.number="serviceId">
          <option :value="0">不限制</option>
          <option v-for="s in services" :key="s.id" :value="s.id">{{ s.name }}</option>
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
        <div class="label">备注</div>
        <textarea v-model="form.note" />
      </div>
    </div>

    <div class="row" style="margin-top: 14px; justify-content: flex-end">
      <button class="btn primary" @click="save">保存</button>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../services/api'

const route = useRoute()
const router = useRouter()
const id = computed(() => route.params.id)
const isNew = computed(() => !id.value)

const services = ref([])
const serviceId = ref(0)
const activeText = ref('1')

const priceYuan = ref('0')
const totalTimesText = ref('10')
const giftTimesText = ref('0')
const validDaysText = ref('0')

const form = ref({
  name: '',
  service_item_id: null,
  total_times: 10,
  price_cents: 0,
  gift_times: 0,
  valid_days: 0,
  is_active: true,
  note: '',
})

async function loadServices() {
  const items = await api.get('/services/items')
  services.value = (items?.list || items || []).filter((x) => x.is_active)
}

async function loadDetail() {
  if (isNew.value) return
  const rows = (await api.get('/package_products')) || []
  const row = rows.find((x) => String(x.id) === String(id.value))
  if (!row) return
  form.value = { ...form.value, ...row }
  activeText.value = row.is_active ? '1' : '0'
  priceYuan.value = String((row.price_cents || 0) / 100)
  totalTimesText.value = String(row.total_times || 10)
  giftTimesText.value = String(row.gift_times || 0)
  validDaysText.value = String(row.valid_days || 0)
  serviceId.value = Number(row.service_item_id || 0)
}

async function save() {
  if (!form.value.name.trim()) {
    window.alert('名称不能为空')
    return
  }
  const total = parseInt(totalTimesText.value || '0', 10)
  if (!total || total <= 0) {
    window.alert('次数必须大于0')
    return
  }
  form.value.total_times = total
  form.value.gift_times = Math.max(0, parseInt(giftTimesText.value || '0', 10) || 0)
  form.value.valid_days = Math.max(0, parseInt(validDaysText.value || '0', 10) || 0)
  form.value.price_cents = Math.max(0, Math.round(Number(priceYuan.value || 0) * 100))
  form.value.is_active = activeText.value === '1'
  form.value.service_item_id = serviceId.value ? serviceId.value : null

  if (isNew.value) {
    await api.post('/package_products', form.value)
    router.replace('/settings/packages')
  } else {
    await api.put(`/package_products/${id.value}`, form.value)
    window.alert('保存成功')
  }
}

onMounted(async () => {
  await loadServices()
  await loadDetail()
})
</script>

<style scoped>
.p {
  padding: 16px;
}
.h {
  font-weight: 900;
  font-size: 18px;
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
  margin-top: 14px;
}
@media (max-width: 980px) {
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>

