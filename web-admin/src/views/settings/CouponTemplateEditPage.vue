<template>
  <div class="card p">
    <div class="row" style="justify-content: space-between">
      <div class="h">{{ isNew ? '新增卡券模板' : '编辑卡券模板 #' + id }}</div>
      <RouterLink class="btn" to="/settings/coupons">返回列表</RouterLink>
    </div>

    <section class="guidePanel inlineGuide">
      <div class="guideIcon">
        <TicketPercent :size="20" />
      </div>
      <div class="guideBody">
        <h2 class="guideTitle">按顾客能听懂的方式设置这张券</h2>
        <div class="guideText">
          立减券填金额，折扣券填小数；如果不限制项目，范围留空即可。保存后，这个模板就可以用于后续发券。
        </div>
        <ul class="guideList">
          <li>9 折请填 0.9，8.5 折请填 0.85。</li>
          <li>白名单表示“只有这些项目能用”，黑名单表示“除了这些项目都能用”。</li>
          <li>不确定叠加规则时，建议先不要和手工优惠、套餐、积分同时使用。</li>
        </ul>
      </div>
    </section>

    <div class="grid">
      <div style="grid-column: 1 / -1">
        <div class="label">名称 *</div>
        <input v-model="form.name" class="input" placeholder="例如：新客立减20" />
      </div>

      <div>
        <div class="label">类型</div>
        <select v-model="form.type">
          <option value="amount">立减</option>
          <option value="discount">折扣</option>
        </select>
      </div>

      <div v-if="form.type === 'amount'">
        <div class="label">立减金额（元）*</div>
        <input v-model="amountYuan" class="input" placeholder="例如 20" />
      </div>
      <div v-else>
        <div class="label">折扣（0~1，例如0.9=9折）*</div>
        <input v-model="discountRateText" class="input" placeholder="例如 0.9" />
        <div class="fieldHint">0.9 表示 9 折，不是减 9 元。</div>
      </div>

      <div>
        <div class="label">最低消费（元）</div>
        <input v-model="minSpendYuan" class="input" placeholder="例如 100" />
        <div class="fieldHint">填 0 表示没有最低消费限制。</div>
      </div>

      <div>
        <div class="label">有效期（天，0=不限）</div>
        <input v-model.number="form.valid_days" class="input" placeholder="例如 30" />
        <div class="fieldHint">发给顾客后多少天内可用。</div>
      </div>

      <div>
        <div class="label">限制项目（可选）</div>
        <select v-model.number="serviceId">
          <option :value="0">不限制</option>
          <option v-for="s in services" :key="s.id" :value="s.id">{{ s.name }}</option>
        </select>
      </div>

      <div style="grid-column: 1 / -1">
        <div class="label">适用范围（白名单/黑名单，可选）</div>
        <div class="muted">白名单优先：填写白名单则仅白名单项目可用；否则使用黑名单排除不可用项目。</div>
        <div class="row" style="gap:10px; flex-wrap: wrap; margin-top: 6px">
          <label v-for="s in services" :key="s.id" class="chk">
            <input type="checkbox" :value="s.id" v-model="includeServiceIds" />
            <span>白：{{ s.name }}</span>
          </label>
        </div>
        <div class="row" style="gap:10px; flex-wrap: wrap; margin-top: 6px">
          <label v-for="s in services" :key="'ex-' + s.id" class="chk">
            <input type="checkbox" :value="s.id" v-model="excludeServiceIds" />
            <span>黑：{{ s.name }}</span>
          </label>
        </div>
      </div>

      <div style="grid-column: 1 / -1">
        <div class="label">叠加规则</div>
        <div class="row" style="gap:12px; flex-wrap: wrap">
          <label class="chk"><input type="checkbox" v-model="allowManual" /> 允许叠加手工优惠</label>
          <label class="chk"><input type="checkbox" v-model="allowPackage" /> 允许叠加套餐抵扣</label>
          <label class="chk"><input type="checkbox" v-model="allowPoints" /> 允许叠加积分抵现</label>
        </div>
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
import { TicketPercent } from '@lucide/vue'
import { api } from '../../services/api'

const route = useRoute()
const router = useRouter()
const id = computed(() => route.params.id)
const isNew = computed(() => !id.value)

const services = ref([])
const serviceId = ref(0)
const activeText = ref('1')
const amountYuan = ref('0')
const minSpendYuan = ref('0')
const discountRateText = ref('0.9')
const includeServiceIds = ref([])
const excludeServiceIds = ref([])
const allowManual = ref(true)
const allowPackage = ref(true)
const allowPoints = ref(true)

const form = ref({
  name: '',
  type: 'amount',
  amount_cents: 0,
  discount_rate: 0,
  min_spend_cents: 0,
  service_item_id: null,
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
  const rows = (await api.get('/coupon_templates')) || []
  const row = rows.find((x) => String(x.id) === String(id.value))
  if (!row) return
  form.value = { ...form.value, ...row }
  activeText.value = row.is_active ? '1' : '0'
  amountYuan.value = String((row.amount_cents || 0) / 100)
  minSpendYuan.value = String((row.min_spend_cents || 0) / 100)
  discountRateText.value = String(row.discount_rate || 0.9)
  serviceId.value = Number(row.service_item_id || 0)
  includeServiceIds.value = String(row.include_service_item_ids || '')
    .split(',')
    .map((x) => Number(x.trim()))
    .filter((x) => x > 0)
  excludeServiceIds.value = String(row.exclude_service_item_ids || '')
    .split(',')
    .map((x) => Number(x.trim()))
    .filter((x) => x > 0)
  allowManual.value = row.allow_stack_manual_discount !== false
  allowPackage.value = row.allow_stack_package !== false
  allowPoints.value = row.allow_stack_points !== false
}

async function save() {
  if (!form.value.name.trim()) {
    window.alert('名称不能为空')
    return
  }
  form.value.is_active = activeText.value === '1'
  form.value.service_item_id = serviceId.value ? serviceId.value : null
  form.value.include_service_item_ids = (includeServiceIds.value || []).join(',')
  form.value.exclude_service_item_ids = (excludeServiceIds.value || []).join(',')
  form.value.allow_stack_manual_discount = !!allowManual.value
  form.value.allow_stack_package = !!allowPackage.value
  form.value.allow_stack_points = !!allowPoints.value
  form.value.min_spend_cents = Math.max(0, Math.round(Number(minSpendYuan.value || 0) * 100))
  form.value.valid_days = Math.max(0, Number(form.value.valid_days || 0))
  if (form.value.type === 'amount') {
    const cents = Math.round(Number(amountYuan.value || 0) * 100)
    if (cents <= 0) {
      window.alert('立减金额必须大于0')
      return
    }
    form.value.amount_cents = cents
    form.value.discount_rate = 0
  } else {
    const rate = Number(discountRateText.value || 0)
    if (!(rate > 0 && rate < 1)) {
      window.alert('折扣需在 0~1 之间')
      return
    }
    form.value.discount_rate = rate
    form.value.amount_cents = 0
  }

  if (isNew.value) {
    await api.post('/coupon_templates', form.value)
    router.replace('/settings/coupons')
  } else {
    await api.put(`/coupon_templates/${id.value}`, form.value)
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
.inlineGuide {
  margin-top: 14px;
  margin-bottom: 0;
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
.chk { display:flex; gap:6px; align-items:center; font-weight: 700; }
.muted { color: rgba(31,31,46,.6); font-weight: 700; }
@media (max-width: 980px) {
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
