<template>
  <div class="topbar">
    <div class="h">规则配置</div>
    <div class="row">
      <RouterLink class="btn" to="/system/employees">员工档案</RouterLink>
      <RouterLink class="btn" to="/system/recharge_campaigns">充值活动</RouterLink>
      <RouterLink class="btn" to="/system/notifications">通知通道</RouterLink>
      <button class="btn primary" @click="save">保存</button>
    </div>
  </div>

  <section class="guidePanel">
    <div class="guideIcon">
      <Lightbulb :size="20" />
    </div>
    <div class="guideBody">
      <h2 class="guideTitle">这里是门店收银和会员规则的总开关</h2>
      <div class="guideText">
        不确定的项目可以先保持默认。建议由店长或老板修改，保存后会影响之后的新订单、预约和会员消费。
      </div>
      <div class="guideSteps">
        <div class="guideStep">
          <strong>收银规则</strong>
          <span>抹零、手工优惠、退款，会影响顾客最终付款金额。</span>
        </div>
        <div class="guideStep">
          <strong>会员规则</strong>
          <span>定金、积分抵现，会影响预约和会员结账体验。</span>
        </div>
        <div class="guideStep">
          <strong>提成规则</strong>
          <span>商品、充值、套餐相关比例请填小数，0.05 表示 5%。</span>
        </div>
      </div>
    </div>
  </section>

  <div class="card p">
    <div class="grid">
      <div>
        <div class="label">抹零规则</div>
        <select v-model="form.rounding_rule">
          <option value="none">不抹零</option>
          <option value="floor_jiao">向下抹到角（12.95→12.9）</option>
          <option value="floor_yuan">向下抹到元（12.9→12.0）</option>
          <option value="round_yuan">四舍五入到元</option>
        </select>
        <div class="fieldHint">只改变顾客实付金额，不改变项目原价。</div>
      </div>
      <div>
        <div class="label">允许手工优惠</div>
        <select v-model="allowManualText">
          <option value="1">开启</option>
          <option value="0">关闭</option>
        </select>
        <div class="fieldHint">关闭后，开单时不能随手减价。</div>
      </div>
      <div>
        <div class="label">定金功能</div>
        <select v-model="depositEnabledText">
          <option value="1">开启</option>
          <option value="0">关闭</option>
        </select>
        <div class="fieldHint">开启后，顾客预约时会默认带出定金。</div>
      </div>
      <div>
        <div class="label">默认定金（元）</div>
        <input v-model="depositYuan" class="input" placeholder="例如 50" />
        <div class="fieldHint">固定收取多少定金，例如 50 元。</div>
      </div>
      <div>
        <div class="label">默认定金比例（0~1，可选）</div>
        <input v-model="depositRateText" class="input" placeholder="例如 0.2" />
        <div class="fieldHint">0.2 表示订单金额的 20%，不使用可填 0。</div>
      </div>
      <div>
        <div class="label">允许退款</div>
        <select v-model="refundEnabledText">
          <option value="1">开启</option>
          <option value="0">关闭</option>
        </select>
      </div>
      <div>
        <div class="label">退款手续费比例（0~1）</div>
        <input v-model="refundFeeRateText" class="input" placeholder="例如 0.05" />
        <div class="fieldHint">0.05 表示收取 5% 手续费。</div>
      </div>
      <div>
        <div class="label">退款最晚天数（0=不限制）</div>
        <input v-model="refundMaxDaysText" class="input" placeholder="例如 7" />
      </div>
      <div>
        <div class="label">积分抵现</div>
        <select v-model="pointsRedeemEnabledText">
          <option value="1">开启</option>
          <option value="0">关闭</option>
        </select>
      </div>
      <div>
        <div class="label">多少积分抵1元</div>
        <input v-model="pointsPerYuanText" class="input" placeholder="例如 100" />
        <div class="fieldHint">例如填 100，就是 100 积分抵 1 元。</div>
      </div>
      <div>
        <div class="label">单笔最高抵扣比例（0~100）</div>
        <input v-model="pointsMaxPercentText" class="input" placeholder="例如 30" />
        <div class="fieldHint">填 30 表示最多抵订单金额的 30%。</div>
      </div>

      <div>
        <div class="label">商品提成比例（0~1）</div>
        <input v-model="productCommissionRateText" class="input" placeholder="例如 0.05" />
        <div class="fieldHint">0.05 表示商品实收的 5%。</div>
      </div>
      <div>
        <div class="label">充值提成比例（0~1）</div>
        <input v-model="rechargeCommissionRateText" class="input" placeholder="例如 0.02" />
        <div class="fieldHint">0.02 表示充值实收的 2%。</div>
      </div>
      <div>
        <div class="label">套餐售卖提成比例（0~1）</div>
        <input v-model="packageSaleCommissionRateText" class="input" placeholder="例如 0.02" />
        <div class="fieldHint">顾客购买套餐时使用。</div>
      </div>
      <div>
        <div class="label">套餐消耗提成比例（0~1）</div>
        <input v-model="packageConsumeCommissionRateText" class="input" placeholder="例如 0.1" />
        <div class="fieldHint">顾客用套餐次数抵扣服务时使用。</div>
      </div>
      <div>
        <div class="label">协作分佣</div>
        <select v-model="collabText">
          <option value="1">按明细技师计算</option>
          <option value="0">按主技师统一计算</option>
        </select>
      </div>
      <div style="grid-column: 1 / -1" class="muted">
        说明：抹零只影响“实收金额”，不改变项目原价与明细；定金用于预约时默认定金；退款规则用于订单退款（后续配合“退款”功能）。
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { Lightbulb } from '@lucide/vue'
import { api } from '../../services/api'

const form = reactive({
  allow_manual_discount: true,
  rounding_rule: 'none',
  deposit_enabled: false,
  default_deposit_cents: 0,
  default_deposit_rate: 0,
  refund_enabled: false,
  refund_fee_rate: 0,
  refund_max_days: 0,
  points_redeem_enabled: false,
  points_per_yuan: 100,
  points_max_percent: 30,

  product_commission_rate: 0.05,
  recharge_commission_rate: 0.02,
  package_sale_commission_rate: 0.02,
  package_consume_commission_rate: 0.1,
  enable_collaboration: true,
})

const allowManualText = ref('1')
const depositEnabledText = ref('0')
const depositYuan = ref('0')
const depositRateText = ref('0')
const refundEnabledText = ref('0')
const refundFeeRateText = ref('0')
const refundMaxDaysText = ref('0')
const pointsRedeemEnabledText = ref('0')
const pointsPerYuanText = ref('100')
const pointsMaxPercentText = ref('30')
const productCommissionRateText = ref('0.05')
const rechargeCommissionRateText = ref('0.02')
const packageSaleCommissionRateText = ref('0.02')
const packageConsumeCommissionRateText = ref('0.1')
const collabText = ref('1')

async function load() {
  const data = await api.get('/settings/rules')
  const r = data || {}
  form.rounding_rule = r.rounding_rule || 'none'
  form.allow_manual_discount = !!r.allow_manual_discount
  form.deposit_enabled = !!r.deposit_enabled
  form.default_deposit_cents = Number(r.default_deposit_cents || 0)
  form.default_deposit_rate = Number(r.default_deposit_rate || 0)
  form.refund_enabled = !!r.refund_enabled
  form.refund_fee_rate = Number(r.refund_fee_rate || 0)
  form.refund_max_days = Number(r.refund_max_days || 0)
  form.points_redeem_enabled = !!r.points_redeem_enabled
  form.points_per_yuan = Number(r.points_per_yuan || 100)
  form.points_max_percent = Number(r.points_max_percent || 30)
  form.product_commission_rate = Number(r.product_commission_rate ?? 0.05)
  form.recharge_commission_rate = Number(r.recharge_commission_rate ?? 0.02)
  form.package_sale_commission_rate = Number(r.package_sale_commission_rate ?? 0.02)
  form.package_consume_commission_rate = Number(r.package_consume_commission_rate ?? 0.1)
  form.enable_collaboration = r.enable_collaboration !== false

  allowManualText.value = form.allow_manual_discount ? '1' : '0'
  depositEnabledText.value = form.deposit_enabled ? '1' : '0'
  depositYuan.value = String(form.default_deposit_cents / 100)
  depositRateText.value = String(form.default_deposit_rate || 0)
  refundEnabledText.value = form.refund_enabled ? '1' : '0'
  refundFeeRateText.value = String(form.refund_fee_rate || 0)
  refundMaxDaysText.value = String(form.refund_max_days || 0)
  pointsRedeemEnabledText.value = form.points_redeem_enabled ? '1' : '0'
  pointsPerYuanText.value = String(form.points_per_yuan || 100)
  pointsMaxPercentText.value = String(form.points_max_percent || 30)
  productCommissionRateText.value = String(form.product_commission_rate ?? 0.05)
  rechargeCommissionRateText.value = String(form.recharge_commission_rate ?? 0.02)
  packageSaleCommissionRateText.value = String(form.package_sale_commission_rate ?? 0.02)
  packageConsumeCommissionRateText.value = String(form.package_consume_commission_rate ?? 0.1)
  collabText.value = form.enable_collaboration ? '1' : '0'
}

async function save() {
  form.allow_manual_discount = allowManualText.value === '1'
  form.deposit_enabled = depositEnabledText.value === '1'
  form.default_deposit_cents = Math.max(0, Math.round(Number(depositYuan.value || 0) * 100))
  form.default_deposit_rate = Math.max(0, Number(depositRateText.value || 0))
  form.refund_enabled = refundEnabledText.value === '1'
  form.refund_fee_rate = Math.max(0, Number(refundFeeRateText.value || 0))
  form.refund_max_days = Math.max(0, parseInt(refundMaxDaysText.value || '0', 10) || 0)
  form.points_redeem_enabled = pointsRedeemEnabledText.value === '1'
  form.points_per_yuan = Math.max(1, parseInt(pointsPerYuanText.value || '100', 10) || 100)
  form.points_max_percent = Math.min(100, Math.max(0, parseInt(pointsMaxPercentText.value || '30', 10) || 30))

  form.product_commission_rate = Math.max(0, Math.min(1, Number(productCommissionRateText.value || 0)))
  form.recharge_commission_rate = Math.max(0, Math.min(1, Number(rechargeCommissionRateText.value || 0)))
  form.package_sale_commission_rate = Math.max(0, Math.min(1, Number(packageSaleCommissionRateText.value || 0)))
  form.package_consume_commission_rate = Math.max(0, Math.min(1, Number(packageConsumeCommissionRateText.value || 0)))
  form.enable_collaboration = collabText.value === '1'

  await api.put('/settings/rules', { ...form })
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
.row { display:flex; gap: 8px; align-items:center; }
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
