<template>
  <div class="card p">
    <div class="row" style="justify-content: space-between">
      <div class="h">{{ isNew ? '新增会员' : '编辑会员 #' + id }}</div>
      <div class="row" v-if="!isNew">
        <RouterLink class="btn" :to="`/members/${id}/recharge`">充值</RouterLink>
        <RouterLink class="btn" :to="`/members/${id}/assets`">会员资产</RouterLink>
        <RouterLink class="btn" :to="`/members/${id}/records`">客户记录</RouterLink>
      </div>
    </div>

    <div v-if="!isNew" class="muted" style="margin-top: 6px">
      可用余额：¥{{ walletYuan }}（含赠送 ¥{{ walletGiftYuan }}） · 积分：{{ points }}
    </div>

    <div class="grid">
      <div>
        <div class="label">姓名</div>
        <input v-model="form.name" class="input" placeholder="可不填" />
      </div>
      <div>
        <div class="label">手机号 *</div>
        <input v-model="form.phone" class="input" placeholder="必填" />
      </div>
      <div>
        <div class="label">性别</div>
        <select v-model="form.gender">
          <option value="unknown">未知</option>
          <option value="female">女</option>
          <option value="male">男</option>
        </select>
      </div>
      <div>
        <div class="label">会员等级</div>
        <select v-model.number="form.member_level_id">
          <option :value="0">-</option>
          <option v-for="lv in levels" :key="lv.id" :value="lv.id">{{ lv.name }}</option>
        </select>
      </div>
      <div style="grid-column: 1 / -1">
        <div class="label">标签（逗号分隔）</div>
        <input v-model="tagsText" class="input" placeholder="例如：高客单,爱法式,敏感肌" />
      </div>
      <div style="grid-column: 1 / -1">
        <div class="label">偏好</div>
        <textarea v-model="form.preferences" placeholder="例如：喜欢裸色、杏仁甲" />
      </div>
      <div style="grid-column: 1 / -1">
        <div class="label">禁忌/注意事项</div>
        <textarea v-model="form.contraindications" placeholder="例如：对胶水过敏" />
      </div>
      <div style="grid-column: 1 / -1">
        <div class="label">备注</div>
        <textarea v-model="form.note" placeholder="可不填" />
      </div>
    </div>

    <div class="row" style="margin-top: 14px">
      <button class="btn primary" @click="save">保存</button>
      <RouterLink class="btn" to="/members">返回列表</RouterLink>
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

const levels = ref([])
const tagsText = ref('')
const wallet = ref({ balance_cents: 0, gift_cents: 0 })
const points = ref(0)

const form = ref({
  name: '',
  phone: '',
  gender: 'unknown',
  birthday: '',
  member_level_id: 0,
  preferences: '',
  contraindications: '',
  note: '',
})

const walletYuan = computed(() => ((Number(wallet.value.balance_cents || 0) + Number(wallet.value.gift_cents || 0)) / 100).toFixed(2))
const walletGiftYuan = computed(() => (Number(wallet.value.gift_cents || 0) / 100).toFixed(2))

async function loadLevels() {
  const data = await api.get('/member_levels')
  levels.value = data.list || data || []
}

async function loadDetail() {
  if (isNew.value) return
  const data = await api.get(`/members/${id.value}`)
  form.value = { ...form.value, ...(data.member || {}) }
  tagsText.value = (data.tags || []).join(',')
  const [w, p] = await Promise.all([api.get(`/members/${id.value}/wallet`), api.get(`/members/${id.value}/points`)])
  wallet.value = w || { balance_cents: 0, gift_cents: 0 }
  points.value = p?.points || 0
}

async function save() {
  if (!form.value.phone?.trim()) {
    window.alert('手机号不能为空')
    return
  }
  const tags = tagsText.value
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
  const payload = { ...form.value, tags }
  if (isNew.value) {
    const created = await api.post('/members', payload)
    router.replace(`/members/${created.id}`)
  } else {
    await api.put(`/members/${id.value}`, payload)
    window.alert('保存成功')
    await loadDetail()
  }
}

onMounted(async () => {
  await loadLevels()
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
