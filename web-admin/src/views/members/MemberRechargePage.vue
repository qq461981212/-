<template>
  <div class="card p">
    <div class="row" style="justify-content: space-between">
      <div class="h">会员充值（线下记账）</div>
      <RouterLink class="btn" :to="`/members/${id}`">返回会员</RouterLink>
    </div>
    <div class="muted" style="margin-top: 6px">
      可用余额：¥{{ walletYuan }}（含赠送 ¥{{ walletGiftYuan }}） · 积分：{{ points }}
    </div>

    <div class="grid">
      <div>
        <div class="label">实收金额（元）*</div>
        <input v-model="payYuan" class="input" placeholder="例如 200" />
      </div>
      <div>
        <div class="label">赠送金额（元）</div>
        <input v-model="giftYuan" class="input" placeholder="例如 20" />
      </div>
      <div>
        <div class="label">收款方式</div>
        <select v-model="paymentMethod">
          <option value="cash">现金</option>
          <option value="wechat">微信</option>
          <option value="alipay">支付宝</option>
          <option value="bank">银行卡</option>
          <option value="other">其他</option>
        </select>
      </div>
      <div>
        <div class="label">经手员工（可选）</div>
        <select v-model.number="technicianId">
          <option :value="0">不指定</option>
          <option v-for="t in techs" :key="t.id" :value="t.id">{{ t.name }}</option>
        </select>
      </div>
      <div>
        <div class="label">备注</div>
        <input v-model="note" class="input" placeholder="例如：开卡充值" />
      </div>
    </div>

    <div class="row" style="margin-top: 14px">
      <button class="btn primary" @click="submit">确认充值</button>
    </div>

    <div style="margin-top: 18px">
      <div class="h">充值记录</div>
      <table class="tbl">
        <thead>
          <tr>
            <th>时间</th>
            <th>实收</th>
            <th>赠送</th>
            <th>方式</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in list" :key="r.id">
            <td>{{ fmt(r.paid_at || r.created_at) }}</td>
            <td>¥{{ (r.pay_cents || 0) / 100 }}</td>
            <td>¥{{ (r.gift_cents || 0) / 100 }}</td>
            <td>{{ r.payment_method }}</td>
          </tr>
        </tbody>
      </table>
      <div v-if="!list.length" class="muted" style="padding: 12px">暂无记录</div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../services/api'

const route = useRoute()
const id = computed(() => route.params.id)

const wallet = ref({ balance_cents: 0, gift_cents: 0 })
const points = ref(0)
const list = ref([])

const payYuan = ref('')
const giftYuan = ref('')
const paymentMethod = ref('cash')
const note = ref('')
const techs = ref([])
const technicianId = ref(0)

const walletYuan = computed(() => ((Number(wallet.value.balance_cents || 0) + Number(wallet.value.gift_cents || 0)) / 100).toFixed(2))
const walletGiftYuan = computed(() => (Number(wallet.value.gift_cents || 0) / 100).toFixed(2))

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function load() {
  const [w, p, ro] = await Promise.all([
    api.get(`/members/${id.value}/wallet`),
    api.get(`/members/${id.value}/points`),
    api.get(`/members/${id.value}/recharge_orders`, { params: { page: 1, page_size: 20 } }),
  ])
  wallet.value = w || { balance_cents: 0, gift_cents: 0 }
  points.value = p?.points || 0
  list.value = ro?.list || []
  techs.value = (await api.get('/technicians')).filter((x) => x.is_active)
}

async function submit() {
  const pay = Math.round(Number(payYuan.value || 0) * 100)
  const gift = Math.max(0, Math.round(Number(giftYuan.value || 0) * 100))
  if (!pay || pay <= 0) {
    window.alert('请输入实收金额')
    return
  }
  await api.post(`/members/${id.value}/recharge_orders`, {
    pay_cents: pay,
    gift_cents: gift,
    technician_id: technicianId.value || 0,
    payment_method: paymentMethod.value,
    note: note.value,
  })
  payYuan.value = ''
  giftYuan.value = ''
  note.value = ''
  await load()
}

let quoteTimer = null
watch(
  () => payYuan.value,
  () => {
    if (quoteTimer) clearTimeout(quoteTimer)
    quoteTimer = setTimeout(async () => {
      const pay = Math.max(0, Math.round(Number(payYuan.value || 0) * 100))
      if (pay <= 0) return
      // 仅当赠送为空/0时自动带入活动赠送
      const curGift = Math.max(0, Math.round(Number(giftYuan.value || 0) * 100))
      if (curGift > 0) return
      const q = await api.get('/recharge_campaigns/quote', { params: { pay_cents: pay } })
      const g = Number(q.gift_cents || 0)
      if (g > 0) giftYuan.value = String((g / 100).toFixed(2))
    }, 300)
  }
)

onMounted(load)
</script>

<style scoped>
.p {
  padding: 16px;
}
.h {
  font-weight: 900;
  margin-top: 6px;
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
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
}
@media (max-width: 980px) {
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
