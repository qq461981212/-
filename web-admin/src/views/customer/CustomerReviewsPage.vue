<template>
  <div class="card p">
    <div class="h">评价晒单</div>
    <div class="muted">展示最近评价；提交评价需该手机号有消费记录并完成验证码校验。</div>
  </div>

  <div class="card p" style="margin-top: 12px">
    <div class="h2">提交评价</div>
    <div class="grid">
      <div>
        <div class="label">手机号 *</div>
        <input v-model="phone" class="input" placeholder="用于校验消费记录" />
      </div>
      <div>
        <div class="label">星级（1~5）</div>
        <select v-model.number="rating">
          <option :value="5">5</option>
          <option :value="4">4</option>
          <option :value="3">3</option>
          <option :value="2">2</option>
          <option :value="1">1</option>
        </select>
      </div>
      <div style="grid-column: 1 / -1">
        <div class="label">内容 *</div>
        <textarea v-model="content" class="ta" rows="4" placeholder="说说你的体验吧"></textarea>
      </div>
    </div>
    <div class="row" style="justify-content:flex-end; margin-top: 10px">
      <button class="btn primary" @click="submit">提交</button>
    </div>
  </div>

  <div class="card p" style="margin-top: 12px">
    <div class="row" style="justify-content: space-between; align-items:center">
      <div class="h2">最近评价</div>
      <button class="btn" @click="load">刷新</button>
    </div>
    <div v-for="r in list" :key="r.id" class="rev">
      <div class="row" style="justify-content: space-between">
        <div class="name">{{ r.name }}</div>
        <div class="muted">{{ r.created_at?.slice?.(0, 10) || '' }}</div>
      </div>
      <div class="stars">星级：{{ r.rating }}</div>
      <div class="txt">{{ r.content }}</div>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 10px">暂无</div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { publicApi } from '../../services/publicApi'
import { customerAuthHeaders, ensureCustomerToken, getSavedCustomerPhone, setSavedCustomerPhone } from '../../services/customerAuth'

const list = ref([])
const phone = ref('')
const rating = ref(5)
const content = ref('')

async function load() {
  const data = await publicApi.get('/reviews')
  list.value = data.list || []
}

async function submit() {
  if (!phone.value.trim()) return window.alert('请输入手机号')
  if (!content.value.trim()) return window.alert('请输入内容')
  phone.value = setSavedCustomerPhone(phone.value)
  const token = await ensureCustomerToken(phone.value)
  await publicApi.post('/reviews', { phone: phone.value, rating: rating.value, content: content.value.trim() }, { headers: customerAuthHeaders(token) })
  content.value = ''
  await load()
  window.alert('已提交')
}

onMounted(() => {
  phone.value = getSavedCustomerPhone()
  load()
})
</script>

<style scoped>
.card { background: var(--surface); border:1px solid var(--line); border-radius:8px; box-shadow: var(--shadow-card); }
.p { padding: 14px; }
.h { font-weight: 900; font-size: 18px; margin-bottom: 6px; color: var(--ink); }
.h2 { font-weight: 900; margin-bottom: 10px; color: var(--ink); }
.muted { color: var(--ink-soft); font-weight: 700; margin-top: 6px; }
.row { display:flex; gap: 10px; align-items:center; flex-wrap: wrap; }
.grid { display:grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-top: 10px; }
.label { font-weight:800; font-size: 13px; margin-bottom:6px; color: var(--ink); }
.ta { width: 100%; border: 1px solid var(--line); border-radius: 8px; padding: 10px; font-weight: 800; background: rgba(255,255,252,.92); color: var(--ink); outline: none; }
.ta:focus { border-color: rgba(22, 116, 103, 0.64); box-shadow: 0 0 0 3px rgba(22, 116, 103, 0.12); }
.rev { border-top: 1px solid var(--line); padding-top: 10px; margin-top: 10px; }
.name { font-weight: 900; color: var(--ink); }
.stars { font-weight: 900; margin-top: 4px; color: var(--forest); }
.txt { font-weight: 800; margin-top: 6px; white-space: pre-wrap; color: var(--ink); }
@media (max-width: 980px) { .grid { grid-template-columns: 1fr; } }
</style>
