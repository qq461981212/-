<template>
  <div class="topbar">
    <div class="h">充值活动</div>
    <button class="btn primary" @click="openNew">新增活动</button>
  </div>

  <section class="guidePanel">
    <div class="guideIcon">
      <Gift :size="20" />
    </div>
    <div class="guideBody">
      <h2 class="guideTitle">这里用来设置“充多少送多少”的会员充值活动</h2>
      <div class="guideText">
        活动可以长期启用，也可以只在某段时间、某几天或会员日生效。顾客充值时，系统会自动匹配最高可赠送档位。
      </div>
      <div class="guideSteps">
        <div class="guideStep">
          <strong>活动时间</strong>
          <span>不填开始/结束时间，就是长期有效。</span>
        </div>
        <div class="guideStep">
          <strong>指定日期</strong>
          <span>周几和每月几号都可不填；需要会员日时填每月几号。</span>
        </div>
        <div class="guideStep">
          <strong>阶梯赠送</strong>
          <span>例：充 1000 送 100、充 3000 送 500，会自动取符合条件的最大档。</span>
        </div>
      </div>
    </div>
  </section>

  <div class="card p">
    <table class="tbl">
      <thead>
        <tr>
          <th>ID</th>
          <th>名称</th>
          <th>时间</th>
          <th>周几</th>
          <th>每月几号</th>
          <th>启用</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="c in list" :key="c.id">
          <td>{{ c.id }}</td>
          <td class="strong">{{ c.name }}</td>
          <td class="muted">{{ fmt(c.start_at) }} ~ {{ fmt(c.end_at) }}</td>
          <td class="muted">{{ c.weekdays_csv || '-' }}</td>
          <td class="muted">{{ c.day_of_month || '-' }}</td>
          <td>{{ c.is_active ? '是' : '否' }}</td>
          <td class="row">
            <button class="btn" @click="openEdit(c)">编辑</button>
            <button class="btn" style="background:#ff4757;color:#fff" @click="del(c)">删除</button>
          </td>
        </tr>
      </tbody>
    </table>
    <div v-if="!list.length" class="muted" style="padding:12px">暂无活动</div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">{{ editing?.id ? '编辑活动' : '新增活动' }}</div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">名称 *</div>
          <input v-model="form.name" class="input" />
        </div>
        <div>
          <div class="label">开始时间（RFC3339，可空）</div>
          <input v-model="form.start_at" class="input" placeholder="2026-05-01T00:00:00+08:00" />
          <div class="fieldHint">可不填；填写后活动从这个时间开始。</div>
        </div>
        <div>
          <div class="label">结束时间（RFC3339，可空）</div>
          <input v-model="form.end_at" class="input" placeholder="2026-05-31T23:59:59+08:00" />
          <div class="fieldHint">可不填；填写后活动到这个时间结束。</div>
        </div>
        <div>
          <div class="label">周几（0=周日..6=周六，逗号，可空）</div>
          <input v-model="form.weekdays_csv" class="input" placeholder="例如 2,5" />
          <div class="fieldHint">例如 2,5 表示每周二、周五可用；不限制就留空。</div>
        </div>
        <div>
          <div class="label">每月几号（会员日，可空）</div>
          <input v-model="form.day_of_month" class="input" placeholder="例如 8" />
          <div class="fieldHint">例如填 8，表示每月 8 号可用。</div>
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
          <input v-model="form.note" class="input" />
        </div>
      </div>

      <div class="h2">阶梯赠送</div>
      <div class="muted">规则：按“实收金额 ≥ 门槛”取最大命中赠送金额。比如充 3000 同时满足 1000 档和 3000 档，会按 3000 档赠送。</div>
      <table class="tbl" style="margin-top: 8px">
        <thead>
          <tr>
            <th>门槛（元）</th>
            <th>赠送（元）</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(t, idx) in tiers" :key="idx">
            <td><input v-model="t.payYuan" class="input" style="width:120px" /></td>
            <td><input v-model="t.giftYuan" class="input" style="width:120px" /></td>
            <td><button class="btn" @click="tiers.splice(idx,1)">删除</button></td>
          </tr>
        </tbody>
      </table>
      <div class="row" style="margin-top:8px">
        <button class="btn" @click="tiers.push({ payYuan:'100', giftYuan:'10' })">新增一行</button>
      </div>

      <div class="row" style="justify-content:flex-end; margin-top: 14px">
        <button class="btn" @click="dlg.close()">取消</button>
        <button class="btn primary" @click="save">保存</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { Gift } from '@lucide/vue'
import { api } from '../../services/api'

const list = ref([])
const dlg = ref(null)
const editing = ref(null)
const activeText = ref('1')
const form = reactive({ name: '', start_at: '', end_at: '', weekdays_csv: '', day_of_month: '', note: '' })
const tiers = ref([])

function fmt(s) {
  if (!s) return '-'
  return String(s).replace('T', ' ').slice(0, 19)
}

async function load() {
  const data = await api.get('/recharge_campaigns')
  list.value = data.list || []
}

function openNew() {
  editing.value = null
  form.name = ''
  form.start_at = ''
  form.end_at = ''
  form.weekdays_csv = ''
  form.day_of_month = ''
  form.note = ''
  activeText.value = '1'
  tiers.value = [{ payYuan: '100', giftYuan: '10' }]
  dlg.value?.showModal()
}

function openEdit(c) {
  editing.value = c
  form.name = c.name || ''
  form.start_at = c.start_at || ''
  form.end_at = c.end_at || ''
  form.weekdays_csv = c.weekdays_csv || ''
  form.day_of_month = String(c.day_of_month || '')
  form.note = c.note || ''
  activeText.value = c.is_active ? '1' : '0'
  // tiers：暂时不拉历史，默认一行，保存时覆盖
  tiers.value = [{ payYuan: '100', giftYuan: '10' }]
  dlg.value?.showModal()
}

async function save() {
  if (!form.name.trim()) return window.alert('请输入名称')
  const payload = {
    name: form.name.trim(),
    start_at: form.start_at.trim(),
    end_at: form.end_at.trim(),
    weekdays_csv: form.weekdays_csv.trim(),
    day_of_month: parseInt(form.day_of_month || '0', 10) || 0,
    is_active: activeText.value === '1',
    note: form.note.trim(),
  }
  let id = editing.value?.id
  if (id) {
    await api.put(`/recharge_campaigns/${id}`, payload)
  } else {
    const row = await api.post('/recharge_campaigns', payload)
    id = row.id
  }
  const ts = (tiers.value || [])
    .map((t) => ({
      pay_cents_threshold: Math.max(0, Math.round(Number(t.payYuan || 0) * 100)),
      gift_cents: Math.max(0, Math.round(Number(t.giftYuan || 0) * 100)),
    }))
    .filter((t) => t.pay_cents_threshold > 0)
  await api.put(`/recharge_campaigns/${id}/tiers`, ts)
  dlg.value?.close()
  await load()
}

async function del(c) {
  if (!window.confirm('确认删除该活动？')) return
  await api.delete(`/recharge_campaigns/${c.id}`)
  await load()
}

onMounted(load)
</script>

<style scoped>
.topbar { display:flex; justify-content: space-between; align-items:center; margin-bottom:12px; }
.h { font-weight:900; font-size:18px; }
.h2 { font-weight:900; margin-top: 12px; }
.p { padding:16px; }
.tbl { width:100%; border-collapse: collapse; font-size:14px; }
.tbl th,.tbl td { border-bottom: 1px solid rgba(31,31,46,.08); padding:10px 8px; text-align:left; white-space: nowrap; }
.strong { font-weight: 900; }
.muted { color: rgba(31,31,46,.6); font-weight: 700; }
.dlg::backdrop { background: rgba(0,0,0,.25); }
.dlg { border:none; background: transparent; }
.dlgBox { width: 920px; max-width:94vw; background:#fff; border-radius: 8px; padding:16px; box-shadow: 0 18px 60px rgba(0,0,0,.18); }
.dlgTitle { font-weight:900; margin-bottom:10px; }
.label { font-weight:800; font-size:13px; margin-bottom:6px; }
.grid { display:grid; grid-template-columns: 1fr 1fr; gap:12px; margin-top: 10px; }
@media (max-width: 980px) { .grid { grid-template-columns: 1fr; } }
</style>
