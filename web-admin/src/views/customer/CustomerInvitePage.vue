<template>
  <div class="card p">
    <div class="h">裂变邀请</div>
    <div class="muted">完成手机号验证码校验后生成专属邀请码；分享链接给朋友，朋友预约时带上邀请码会自动记录邀请关系。</div>
    <div class="row" style="margin-top: 10px">
      <input v-model="phone" class="input" placeholder="输入手机号" style="max-width: 240px" />
      <button class="btn primary" @click="load">生成/查询</button>
    </div>
  </div>

  <div v-if="code" class="card p" style="margin-top: 12px">
    <div class="h2">我的邀请码</div>
    <div class="big">{{ code }}</div>
    <div class="muted">已邀请人数：{{ inviteCount }}</div>
    <div class="h2" style="margin-top: 12px">分享链接</div>
    <div class="link">{{ shareUrl }}</div>
    <div class="row" style="justify-content:flex-end; margin-top: 10px">
      <button class="btn" @click="copy">复制链接</button>
      <RouterLink class="btn primary" :to="`/c/book?invite=${code}`">去预约页测试</RouterLink>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { publicApi } from '../../services/publicApi'
import { customerAuthHeaders, ensureCustomerToken, getSavedCustomerPhone, setSavedCustomerPhone } from '../../services/customerAuth'

const phone = ref('')
const code = ref('')
const inviteCount = ref(0)

const shareUrl = computed(() => `${location.origin}/c/book?invite=${code.value}`)

async function load() {
  if (!phone.value.trim()) return window.alert('请输入手机号')
  phone.value = setSavedCustomerPhone(phone.value)
  const token = await ensureCustomerToken(phone.value)
  const data = await publicApi.get('/invite_code', {
    params: { phone: phone.value },
    headers: customerAuthHeaders(token),
  })
  code.value = data.code || ''
  inviteCount.value = data.invite_count || 0
}

async function copy() {
  try {
    await navigator.clipboard.writeText(shareUrl.value)
    window.alert('已复制')
  } catch {
    window.alert('复制失败，请手动复制')
  }
}

onMounted(() => {
  phone.value = getSavedCustomerPhone()
})
</script>

<style scoped>
.card { background: var(--surface); border:1px solid var(--line); border-radius:8px; box-shadow: var(--shadow-card); }
.p { padding: 14px; }
.h { font-weight: 900; font-size: 18px; margin-bottom: 6px; color: var(--ink); }
.h2 { font-weight: 900; margin-bottom: 8px; color: var(--ink); }
.muted { color: var(--ink-soft); font-weight: 700; margin-top: 6px; }
.row { display:flex; gap: 10px; align-items:center; flex-wrap: wrap; }
.big { font-weight: 900; font-size: 22px; letter-spacing: 0; color: var(--forest); }
.link { background:rgba(12,71,61,.055); border:1px dashed rgba(12,71,61,.24); padding: 10px; border-radius: 8px; font-weight: 800; word-break: break-all; color: var(--ink); }
</style>
