<template>
  <div class="assetsPage">
    <section class="assetHero">
      <div>
        <div class="eyebrow">MEMBER ASSETS</div>
        <h2>会员资产</h2>
        <p>这里集中查看会员余额、积分、卡券和次卡/套餐。状态已转换为门店员工能直接理解的说法。</p>
      </div>
      <RouterLink class="btn" :to="`/members`">返回会员列表</RouterLink>
    </section>

    <section class="summaryGrid">
      <div class="summaryCard primary">
        <span>可用余额</span>
        <strong>¥{{ walletYuan }}</strong>
        <small>含赠送 ¥{{ walletGiftYuan }}</small>
      </div>
      <div class="summaryCard">
        <span>积分</span>
        <strong>{{ points }}</strong>
        <small>可在开单时抵扣</small>
      </div>
      <div class="summaryCard">
        <span>可用卡券</span>
        <strong>{{ usableCoupons }}</strong>
        <small>未使用且未过期</small>
      </div>
      <div class="summaryCard">
        <span>可用套餐</span>
        <strong>{{ usablePackages }}</strong>
        <small>仍有剩余次数</small>
      </div>
    </section>

    <section class="assetSection">
      <div class="sectionHead">
        <div>
          <div class="sectionKicker">COUPONS</div>
          <div class="h2">卡券列表</div>
        </div>
        <button class="btn primary" @click="openIssueCoupon">发券</button>
      </div>
      <div class="tableWrap">
        <table class="tbl assetTable">
          <thead>
            <tr>
              <th>ID</th>
              <th>卡券名称</th>
              <th>类型/面额</th>
              <th>状态</th>
              <th>券码</th>
              <th>发放日期</th>
              <th>到期日期</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in coupons" :key="c.id">
              <td>#{{ c.id }}</td>
              <td class="strong">{{ couponTemplate(c)?.name || '-' }}</td>
              <td>{{ couponValueText(couponTemplate(c)) }}</td>
              <td>
                <span class="statusPill" :class="couponStatusMeta(c).tone">{{ couponStatusMeta(c).text }}</span>
              </td>
              <td class="codeCell">{{ c.code || '-' }}</td>
              <td>{{ dateOnly(c.issued_at) }}</td>
              <td>{{ dateOnly(c.expires_at) }}</td>
              <td class="ops">
                <button v-if="c.status === 'unused'" class="btn" @click="voidCoupon(c)">作废</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="!coupons.length" class="emptyState">暂无卡券</div>
    </section>

    <section class="assetSection">
      <div class="sectionHead">
        <div>
          <div class="sectionKicker">PACKAGES</div>
          <div class="h2">次卡/套餐列表</div>
        </div>
        <button class="btn primary" @click="openBuyPackage">购买</button>
      </div>
      <div class="tableWrap">
        <table class="tbl assetTable packageTable">
          <thead>
            <tr>
              <th>ID</th>
              <th>商品</th>
              <th>剩余次数</th>
              <th>进度</th>
              <th>状态</th>
              <th>购买日期</th>
              <th>到期日期</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in packages" :key="p.id">
              <td>#{{ p.id }}</td>
              <td class="strong">{{ products[p.product_id]?.name || '-' }}</td>
              <td>{{ p.remaining_times }}/{{ p.total_times }}</td>
              <td>
                <div class="usageBar">
                  <span :style="{ width: packageUsageWidth(p) }"></span>
                </div>
              </td>
              <td>
                <span class="statusPill" :class="packageStatusMeta(p).tone">{{ packageStatusMeta(p).text }}</span>
              </td>
              <td>{{ dateOnly(p.bought_at) }}</td>
              <td>{{ dateOnly(p.expires_at) }}</td>
              <td class="ops">
                <button v-if="p.status === 'active' && (p.remaining_times || 0) > 0" class="btn" @click="consumeOnce(p)">
                  消耗1次
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="!packages.length" class="emptyState">暂无次卡/套餐</div>
    </section>

    <dialog ref="couponDlg" class="dlg" @click.self="closeIssueCoupon">
      <div class="dlgBox">
        <div class="dialogHead">
          <div>
            <div class="dlgTitle">发放卡券</div>
            <div class="dialogMeta">选择一个启用中的卡券模板</div>
          </div>
          <button class="btn iconOnly" title="关闭" @click="closeIssueCoupon">×</button>
        </div>
        <div class="formGrid">
          <label class="field">
            <span>卡券模板</span>
            <select v-model="selectedCouponTemplateId">
              <option value="">请选择</option>
              <option v-for="tpl in availableCouponTemplates" :key="tpl.id" :value="String(tpl.id)">
                {{ tpl.name }} · {{ couponValueText(tpl) }}
              </option>
            </select>
          </label>
        </div>
        <div v-if="selectedCouponTemplate" class="choicePreview">
          <span>有效期</span>
          <strong>{{ selectedCouponTemplate.valid_days || 0 }} 天</strong>
          <span>门槛</span>
          <strong>{{ selectedCouponTemplate.min_spend_cents ? `满 ¥${(selectedCouponTemplate.min_spend_cents / 100).toFixed(2)}` : '无门槛' }}</strong>
        </div>
        <div class="dialogActions">
          <button class="btn" @click="closeIssueCoupon">取消</button>
          <button class="btn primary" :disabled="issuingCoupon || !selectedCouponTemplateId" @click="confirmIssueCoupon">
            {{ issuingCoupon ? '发放中' : '确认发券' }}
          </button>
        </div>
      </div>
    </dialog>

    <dialog ref="packageDlg" class="dlg" @click.self="closeBuyPackage">
      <div class="dlgBox">
        <div class="dialogHead">
          <div>
            <div class="dlgTitle">购买次卡/套餐</div>
            <div class="dialogMeta">为该会员添加一个套餐资产，并记录本次收款方式</div>
          </div>
          <button class="btn iconOnly" title="关闭" @click="closeBuyPackage">×</button>
        </div>
        <div class="formGrid">
          <label class="field wide">
            <span>套餐商品</span>
            <select v-model="selectedPackageProductId">
              <option value="">请选择</option>
              <option v-for="p in availablePackageProducts" :key="p.id" :value="String(p.id)">
                {{ p.name }} · {{ p.total_times + (p.gift_times || 0) }} 次 · ¥{{ ((p.price_cents || 0) / 100).toFixed(2) }}
              </option>
            </select>
          </label>
          <label class="field">
            <span>经手员工</span>
            <select v-model="selectedPackageTechnicianId">
              <option value="">不指定</option>
              <option v-for="t in techs" :key="t.id" :value="String(t.id)">{{ t.name }}</option>
            </select>
          </label>
          <label class="field">
            <span>支付方式</span>
            <select v-model="packagePaymentMethod">
              <option value="cash">现金</option>
              <option value="wechat">微信</option>
              <option value="alipay">支付宝</option>
              <option value="bank">银行卡</option>
              <option value="other">其他</option>
            </select>
          </label>
        </div>
        <div v-if="selectedPackageProduct" class="choicePreview packagePreview">
          <span>售价</span>
          <strong>¥{{ ((selectedPackageProduct.price_cents || 0) / 100).toFixed(2) }}</strong>
          <span>次数</span>
          <strong>{{ selectedPackageProduct.total_times }} + 赠 {{ selectedPackageProduct.gift_times || 0 }}</strong>
          <span>有效期</span>
          <strong>{{ selectedPackageProduct.valid_days || 0 }} 天</strong>
        </div>
        <div class="dialogActions">
          <button class="btn" @click="closeBuyPackage">取消</button>
          <button class="btn primary" :disabled="buyingPackage || !selectedPackageProductId" @click="confirmBuyPackage">
            {{ buyingPackage ? '购买中' : '确认购买' }}
          </button>
        </div>
      </div>
    </dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../services/api'

const route = useRoute()
const id = computed(() => route.params.id)

const wallet = ref({ balance_cents: 0, gift_cents: 0 })
const points = ref(0)
const coupons = ref([])
const templates = ref({})
const packages = ref([])
const products = ref({})
const techs = ref([])
const couponDlg = ref(null)
const packageDlg = ref(null)
const availableCouponTemplates = ref([])
const availablePackageProducts = ref([])
const selectedCouponTemplateId = ref('')
const selectedPackageProductId = ref('')
const selectedPackageTechnicianId = ref('')
const packagePaymentMethod = ref('cash')
const issuingCoupon = ref(false)
const buyingPackage = ref(false)

const walletYuan = computed(() => ((Number(wallet.value.balance_cents || 0) + Number(wallet.value.gift_cents || 0)) / 100).toFixed(2))
const walletGiftYuan = computed(() => (Number(wallet.value.gift_cents || 0) / 100).toFixed(2))
const usableCoupons = computed(() => coupons.value.filter((c) => couponStatusMeta(c).text === '未使用').length)
const usablePackages = computed(() => packages.value.filter((p) => packageStatusMeta(p).text === '可用').length)
const selectedCouponTemplate = computed(() => availableCouponTemplates.value.find((tpl) => Number(tpl.id) === Number(selectedCouponTemplateId.value)))
const selectedPackageProduct = computed(() => availablePackageProducts.value.find((p) => Number(p.id) === Number(selectedPackageProductId.value)))

function dateOnly(v) {
  return (v || '').slice(0, 10) || '-'
}

function isExpired(v) {
  if (!v) return false
  return new Date(v).getTime() < Date.now()
}

function couponTemplate(c) {
  return templates.value?.[c.template_id] || null
}

function couponValueText(tpl) {
  if (!tpl) return '-'
  if (tpl.type === 'amount') return `立减 ¥${((tpl.amount_cents || 0) / 100).toFixed(2)}`
  if (tpl.type === 'discount') return `${Math.round((tpl.discount_rate || 0) * 100)} 折`
  return '-'
}

function couponStatusMeta(c) {
  if (c.status === 'unused' && isExpired(c.expires_at)) return { text: '已过期', tone: 'warn' }
  const map = {
    unused: { text: '未使用', tone: 'ok' },
    used: { text: '已使用', tone: 'neutral' },
    expired: { text: '已过期', tone: 'warn' },
    voided: { text: '已作废', tone: 'danger' },
  }
  return map[c.status] || { text: c.status || '-', tone: 'neutral' }
}

function packageStatusMeta(p) {
  if (p.status === 'active' && isExpired(p.expires_at)) return { text: '已过期', tone: 'warn' }
  if (p.status === 'active' && Number(p.remaining_times || 0) <= 0) return { text: '已用完', tone: 'neutral' }
  const map = {
    active: { text: '可用', tone: 'ok' },
    usedup: { text: '已用完', tone: 'neutral' },
    expired: { text: '已过期', tone: 'warn' },
  }
  return map[p.status] || { text: p.status || '-', tone: 'neutral' }
}

function packageUsageWidth(p) {
  const total = Number(p.total_times || 0)
  const remaining = Number(p.remaining_times || 0)
  if (!total) return '0%'
  return `${Math.max(0, Math.min(100, (remaining / total) * 100))}%`
}

async function load() {
  const [w, p, c, pk] = await Promise.all([
    api.get(`/members/${id.value}/wallet`),
    api.get(`/members/${id.value}/points`),
    api.get(`/members/${id.value}/coupons`),
    api.get(`/members/${id.value}/packages`),
  ])
  wallet.value = w || { balance_cents: 0, gift_cents: 0 }
  points.value = p?.points || 0
  coupons.value = c?.list || []
  templates.value = c?.templates || {}
  packages.value = pk?.list || []
  products.value = pk?.products || {}
  techs.value = (await api.get('/technicians')).filter((x) => x.is_active)
}

async function openIssueCoupon() {
  const tpls = await api.get('/coupon_templates')
  const list = (tpls || []).filter((x) => x.is_active)
  if (!list.length) {
    window.alert('暂无可用卡券模板')
    return
  }
  availableCouponTemplates.value = list
  selectedCouponTemplateId.value = String(list[0]?.id || '')
  couponDlg.value?.showModal()
}

function closeIssueCoupon() {
  couponDlg.value?.close()
}

async function confirmIssueCoupon() {
  const tid = Number(selectedCouponTemplateId.value || 0)
  if (!tid) return
  issuingCoupon.value = true
  try {
    await api.post(`/members/${id.value}/coupons/issue`, { template_id: tid })
    closeIssueCoupon()
    await load()
  } finally {
    issuingCoupon.value = false
  }
}

async function voidCoupon(c) {
  if (!window.confirm('确定作废该卡券？')) return
  await api.post(`/members/${id.value}/coupons/${c.id}/void`)
  await load()
}

async function openBuyPackage() {
  const prods = await api.get('/package_products')
  const list = (prods || []).filter((x) => x.is_active)
  if (!list.length) {
    window.alert('暂无可用次卡/套餐商品')
    return
  }
  availablePackageProducts.value = list
  selectedPackageProductId.value = String(list[0]?.id || '')
  selectedPackageTechnicianId.value = ''
  packagePaymentMethod.value = 'cash'
  packageDlg.value?.showModal()
}

function closeBuyPackage() {
  packageDlg.value?.close()
}

async function confirmBuyPackage() {
  const pid = Number(selectedPackageProductId.value || 0)
  if (!pid) return
  const tid = Number(selectedPackageTechnicianId.value || 0) || 0
  buyingPackage.value = true
  try {
    await api.post(`/members/${id.value}/package_orders`, {
      product_id: pid,
      technician_id: tid,
      payment_method: packagePaymentMethod.value || 'cash',
    })
    closeBuyPackage()
    await load()
  } finally {
    buyingPackage.value = false
  }
}

async function consumeOnce(p) {
  await api.post(`/members/${id.value}/packages/${p.id}/consume`, { consume_times: 1, note: '手工消耗' })
  await load()
}

onMounted(load)
</script>

<style scoped>
.assetsPage {
  display: grid;
  gap: 16px;
  animation: riseIn 360ms ease both;
}

.assetHero,
.summaryCard,
.assetSection {
  border: 1px solid var(--line);
  border-radius: 8px;
  box-shadow: var(--shadow-card);
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.95), rgba(255, 248, 250, 0.9));
}

.assetHero {
  min-height: 148px;
  padding: 22px;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 18px;
  color: #fff;
  background:
    linear-gradient(45deg, transparent 0 64%, rgba(255, 255, 255, 0.14) 64% 65%, transparent 65%),
    linear-gradient(135deg, #2f2028 0%, #7c3045 58%, #bf526d 132%);
}

.eyebrow,
.sectionKicker {
  color: rgba(195, 161, 91, 0.94);
  font-size: 12px;
  font-weight: 850;
}

.assetHero h2 {
  margin: 5px 0 8px;
  font-family: var(--font-display);
  font-size: 34px;
  line-height: 1.08;
  font-weight: 700;
}

.assetHero p {
  max-width: 620px;
  margin: 0;
  color: rgba(255, 255, 255, 0.74);
  font-weight: 700;
}

.summaryGrid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.summaryCard {
  min-height: 118px;
  padding: 16px;
}

.summaryCard.primary {
  color: #fff;
  border-color: rgba(124, 48, 69, 0.42);
  background: linear-gradient(145deg, #7c3045 0%, #bf526d 82%, #c3a15b 148%);
}

.summaryCard span,
.summaryCard small {
  display: block;
  color: var(--muted-text);
  font-weight: 760;
}

.summaryCard.primary span,
.summaryCard.primary small {
  color: rgba(255, 255, 255, 0.74);
}

.summaryCard strong {
  display: block;
  margin: 8px 0;
  font-family: var(--font-display);
  font-size: 30px;
  line-height: 1;
  color: var(--plum);
}

.summaryCard.primary strong {
  color: #fff;
}

.assetSection {
  padding: 16px;
  overflow: hidden;
}

.sectionHead {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.h2 {
  margin-top: 4px;
  font-family: var(--font-display);
  font-size: 22px;
  font-weight: 700;
  color: var(--plum);
}

.assetTable {
  min-width: 980px;
}

.packageTable {
  min-width: 1040px;
}

.assetTable th,
.assetTable td {
  vertical-align: middle;
}

.strong {
  font-weight: 900;
  color: var(--ink);
}

.codeCell {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  color: var(--ink-soft);
}

.statusPill {
  display: inline-flex;
  align-items: center;
  min-height: 26px;
  padding: 0 9px;
  border-radius: 999px;
  border: 1px solid rgba(91, 37, 53, 0.12);
  background: rgba(255, 255, 255, 0.72);
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 850;
  white-space: nowrap;
}

.statusPill.ok {
  border-color: rgba(111, 144, 132, 0.28);
  background: rgba(111, 144, 132, 0.12);
  color: #456d61;
}

.statusPill.warn {
  border-color: rgba(195, 161, 91, 0.3);
  background: rgba(195, 161, 91, 0.13);
  color: #8a6730;
}

.statusPill.danger {
  border-color: rgba(191, 82, 109, 0.28);
  background: rgba(191, 82, 109, 0.12);
  color: var(--rose-deep);
}

.usageBar {
  width: 120px;
  height: 8px;
  border-radius: 999px;
  background: rgba(91, 37, 53, 0.08);
  overflow: hidden;
}

.usageBar span {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, var(--rose), var(--champagne));
}

.ops {
  display: flex;
  gap: 8px;
  align-items: center;
}

.emptyState {
  padding: 14px;
  color: var(--muted-text);
  font-weight: 760;
}

.dlg::backdrop {
  background: rgba(42, 32, 36, 0.28);
  backdrop-filter: blur(3px);
}

.dlg {
  border: 0;
  padding: 0;
  background: transparent;
}

.dlgBox {
  width: 680px;
  max-width: min(94vw, 680px);
  max-height: 90vh;
  overflow: auto;
  padding: 18px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: #fffafb;
  box-shadow: var(--shadow-float);
}

.dialogHead,
.dialogActions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.dlgTitle {
  font-family: var(--font-display);
  font-size: 20px;
  font-weight: 900;
  color: var(--ink);
}

.dialogMeta {
  margin-top: 3px;
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 800;
}

.iconOnly {
  width: 38px;
  padding: 0;
}

.formGrid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  margin-top: 14px;
}

.field {
  min-width: 0;
  display: grid;
  gap: 6px;
  color: var(--ink);
  font-size: 13px;
  font-weight: 850;
}

.wide {
  grid-column: 1 / -1;
}

.choicePreview {
  display: grid;
  grid-template-columns: repeat(2, auto minmax(0, 1fr));
  gap: 8px 10px;
  margin-top: 12px;
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.72);
}

.packagePreview {
  grid-template-columns: repeat(3, auto minmax(0, 1fr));
}

.choicePreview span {
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 850;
}

.choicePreview strong {
  min-width: 0;
  color: var(--ink);
  font-size: 13px;
  line-height: 1.45;
  overflow-wrap: anywhere;
}

.dialogActions {
  justify-content: flex-end;
  margin-top: 14px;
}

@keyframes riseIn {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (max-width: 980px) {
  .assetHero,
  .sectionHead {
    align-items: stretch;
    flex-direction: column;
  }

  .summaryGrid {
    grid-template-columns: 1fr 1fr;
  }
}

@media (max-width: 620px) {
  .summaryGrid {
    grid-template-columns: 1fr;
  }

  .formGrid,
  .choicePreview,
  .packagePreview {
    grid-template-columns: 1fr;
  }

  .dialogHead {
    align-items: flex-start;
  }
}
</style>
