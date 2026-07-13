<template>
  <div class="topbar">
    <div class="h">日结/交班</div>
    <div class="row">
      <input v-model="date" class="input" style="width: 150px" placeholder="YYYY-MM-DD" @keyup.enter="load" />
      <button class="btn" @click="load">查询</button>
      <button v-if="!shift" class="btn primary" @click="openOpen">开班</button>
      <button v-else-if="shift.status === 'open'" class="btn primary" @click="openClose">交班</button>
      <button v-else class="btn" @click="openDetail">差异明细</button>
      <button v-if="shift && shift.status !== 'open'" class="btn" @click="exportDetailXlsx">导出明细</button>
      <button v-if="shift && shift.status === 'closed'" class="btn primary" @click="openConfirm">确认交班</button>
    </div>
  </div>

  <div class="grid2">
    <div class="card p">
      <div class="h2">当班信息</div>
      <div class="kv"><span class="k">日期</span><span class="v">{{ date || '-' }}</span></div>
      <div class="kv"><span class="k">状态</span><span class="v">{{ shift?.status || '未开班' }}</span></div>
      <div class="kv"><span class="k">开班现金</span><span class="v">¥{{ (shift?.opening_cash_cents || 0) / 100 }}</span></div>
      <div class="kv"><span class="k">交班现金</span><span class="v">¥{{ (shift?.closing_cash_cents || 0) / 100 }}</span></div>
      <div class="kv"><span class="k">应有现金</span><span class="v">¥{{ (shift?.expected_cash_cents || 0) / 100 }}</span></div>
      <div class="kv"><span class="k">差额</span><span class="v" :style="{ color: (shift?.cash_diff_cents || 0) !== 0 ? '#ff4757' : '' }">¥{{ (shift?.cash_diff_cents || 0) / 100 }}</span></div>
      <div class="kv"><span class="k">备注</span><span class="v">{{ shift?.note || '-' }}</span></div>
      <div class="kv"><span class="k">确认备注</span><span class="v">{{ shift?.confirm_note || '-' }}</span></div>
    </div>

    <div class="card p">
      <div class="h2">当日汇总</div>
      <div class="kv"><span class="k">订单收入（实收）</span><span class="v">¥{{ (summary.orders_income_cents || 0) / 100 }}</span></div>
      <div class="kv"><span class="k">台账收入</span><span class="v">¥{{ (summary.ledger_income_cents || 0) / 100 }}</span></div>
      <div class="kv"><span class="k">台账支出</span><span class="v">¥{{ (summary.ledger_expense_cents || 0) / 100 }}</span></div>
      <div class="kv"><span class="k">现金订单收入</span><span class="v">¥{{ (summary.cash_orders_income_cents || 0) / 100 }}</span></div>
      <div class="kv"><span class="k">现金台账收入</span><span class="v">¥{{ (summary.cash_ledger_income_cents || 0) / 100 }}</span></div>
      <div class="kv"><span class="k">现金台账支出</span><span class="v">¥{{ (summary.cash_ledger_expense_cents || 0) / 100 }}</span></div>
    </div>
  </div>

  <dialog ref="dlgOpen" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">开班</div>
      <div class="grid">
        <div>
          <div class="label">日期（YYYY-MM-DD）*</div>
          <input v-model="openForm.date" class="input" />
        </div>
        <div>
          <div class="label">开班现金（元）*</div>
          <input v-model="openCashYuan" class="input" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">备注</div>
          <input v-model="openForm.note" class="input" />
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlgOpen.close()">取消</button>
        <button class="btn primary" @click="doOpen">确认</button>
      </div>
    </div>
  </dialog>

  <dialog ref="dlgClose" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">交班</div>
      <div class="grid">
        <div>
          <div class="label">日期（YYYY-MM-DD）*</div>
          <input v-model="closeForm.date" class="input" />
        </div>
        <div>
          <div class="label">交班现金（元）*</div>
          <input v-model="closeCashYuan" class="input" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">备注</div>
          <input v-model="closeForm.note" class="input" />
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlgClose.close()">取消</button>
        <button class="btn primary" @click="doClose">确认</button>
      </div>
    </div>
  </dialog>

  <dialog ref="dlgDetail" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">差异定位明细（现金口径）</div>
      <div class="grid2" style="margin-top: 10px">
        <div>
          <div class="h2">现金订单收入</div>
          <div class="tableWrap">
            <table class="tbl wide">
              <thead><tr><th>时间</th><th>订单</th><th>金额</th></tr></thead>
              <tbody>
                <tr v-for="r in detail.cash_orders" :key="r.order_id + r.occurred_at">
                  <td>{{ fmt(r.occurred_at) }}</td>
                  <td>#{{ r.order_id }}</td>
                  <td>¥{{ (r.amount_cents/100).toFixed(2) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        <div>
          <div class="h2">现金退款</div>
          <div class="tableWrap">
            <table class="tbl wide">
              <thead><tr><th>时间</th><th>订单</th><th>退款</th><th>手续费</th></tr></thead>
              <tbody>
                <tr v-for="r in detail.cash_refunds" :key="r.order_id + r.occurred_at">
                  <td>{{ fmt(r.occurred_at) }}</td>
                  <td>#{{ r.order_id }}</td>
                  <td>¥{{ (r.refund_cents/100).toFixed(2) }}</td>
                  <td>¥{{ (r.fee_cents/100).toFixed(2) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        <div>
          <div class="h2">现金台账收入</div>
          <div class="tableWrap">
            <table class="tbl wide">
              <thead><tr><th>时间</th><th>金额</th><th>备注</th></tr></thead>
              <tbody>
                <tr v-for="r in detail.cash_ledger_in" :key="r.id">
                  <td>{{ fmt(r.occurred_at) }}</td>
                  <td>¥{{ (r.amount_cents/100).toFixed(2) }}</td>
                  <td class="muted">{{ r.note }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        <div>
          <div class="h2">现金台账支出</div>
          <div class="tableWrap">
            <table class="tbl wide">
              <thead><tr><th>时间</th><th>金额</th><th>备注</th></tr></thead>
              <tbody>
                <tr v-for="r in detail.cash_ledger_out" :key="r.id">
                  <td>{{ fmt(r.occurred_at) }}</td>
                  <td>¥{{ (r.amount_cents/100).toFixed(2) }}</td>
                  <td class="muted">{{ r.note }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
      <div class="row" style="justify-content:flex-end; margin-top: 14px">
        <button class="btn" @click="dlgDetail.close()">关闭</button>
      </div>
    </div>
  </dialog>

  <dialog ref="dlgConfirm" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">确认交班</div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">确认备注（可选）</div>
          <input v-model="confirmNote" class="input" placeholder="例如：差额-20为找零备用金" />
        </div>
      </div>
      <div class="row" style="justify-content:flex-end; margin-top: 14px">
        <button class="btn" @click="dlgConfirm.close()">取消</button>
        <button class="btn primary" @click="doConfirm">确认</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { api } from '../../services/api'
import { getToken } from '../../services/auth'

const date = ref('')
const shift = ref(null)
const summary = ref({})
const detail = ref({ cash_orders: [], cash_refunds: [], cash_ledger_in: [], cash_ledger_out: [] })

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function load() {
  const data = await api.get('/shifts/current', { params: { date: date.value.trim() || undefined } })
  shift.value = data.shift
  summary.value = data.summary || {}
}

const dlgOpen = ref(null)
const dlgClose = ref(null)
const dlgDetail = ref(null)
const dlgConfirm = ref(null)
const openCashYuan = ref('0')
const closeCashYuan = ref('0')
const openForm = reactive({ date: '', opening_cash_cents: 0, note: '' })
const closeForm = reactive({ date: '', closing_cash_cents: 0, note: '' })

function openOpen() {
  openForm.date = date.value || new Date().toISOString().slice(0, 10)
  openCashYuan.value = '0'
  openForm.note = ''
  dlgOpen.value?.showModal()
}
function openClose() {
  closeForm.date = date.value || new Date().toISOString().slice(0, 10)
  closeCashYuan.value = '0'
  closeForm.note = ''
  dlgClose.value?.showModal()
}

async function openDetail() {
  detail.value = (await api.get('/shifts/detail', { params: { date: date.value } })) || detail.value
  dlgDetail.value?.showModal()
}

async function exportDetailXlsx() {
  const r = await fetch(`/api/v1/reports/shift_cash_detail.xlsx?date=${encodeURIComponent(date.value)}`, {
    headers: { Authorization: `Bearer ${getToken()}` },
  })
  if (!r.ok) return window.alert('导出失败')
  const blob = await r.blob()
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = `交班差异明细_${date.value}.xlsx`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(a.href)
}

const confirmNote = ref('')
function openConfirm() {
  confirmNote.value = ''
  dlgConfirm.value?.showModal()
}

async function doOpen() {
  openForm.opening_cash_cents = Math.round(Number(openCashYuan.value || 0) * 100)
  await api.post('/shifts/open', openForm)
  dlgOpen.value?.close()
  await load()
}
async function doClose() {
  closeForm.closing_cash_cents = Math.round(Number(closeCashYuan.value || 0) * 100)
  await api.post('/shifts/close', closeForm)
  dlgClose.value?.close()
  await load()
}

async function doConfirm() {
  await api.post('/shifts/confirm', { date: date.value, note: confirmNote.value })
  dlgConfirm.value?.close()
  await load()
}

onMounted(() => {
  date.value = new Date().toISOString().slice(0, 10)
  load()
})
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
.h2 {
  font-weight: 900;
  margin-bottom: 10px;
}
.grid2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.p {
  padding: 16px;
}
.kv {
  display: flex;
  justify-content: space-between;
  padding: 8px 0;
  border-bottom: 1px dashed rgba(31, 31, 46, 0.12);
}
.k {
  color: rgba(31, 31, 46, 0.6);
  font-weight: 800;
}
.v {
  font-weight: 900;
}
.dlg::backdrop {
  background: rgba(0, 0, 0, 0.25);
}
.dlg {
  border: none;
  background: transparent;
}
.dlgBox {
  width: 760px;
  max-width: 94vw;
  background: #fff;
  border-radius: 8px;
  padding: 16px;
  box-shadow: 0 18px 60px rgba(0, 0, 0, 0.18);
}
.dlgTitle {
  font-weight: 900;
  margin-bottom: 10px;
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
  .grid2 {
    grid-template-columns: 1fr;
  }
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
