<template>
  <div class="topbar">
    <div class="h">提成规则</div>
    <button class="btn primary" @click="openCreate">新增规则</button>
  </div>

  <section class="guidePanel">
    <div class="guideIcon">
      <BadgePercent :size="20" />
    </div>
    <div class="guideBody">
      <h2 class="guideTitle">这页用来设置“技师做多少业绩，按多少比例拿提成”</h2>
      <div class="guideText">
        先建一套规则，再点“启用”。系统开单收款时，会按技师当月累计实收金额，自动套用对应档位。
      </div>
      <div class="guideSteps">
        <div class="guideStep">
          <strong>1. 新增规则</strong>
          <span>给规则取一个容易看懂的名字，例如“2026 门店提成”。</span>
        </div>
        <div class="guideStep">
          <strong>2. 填阶梯</strong>
          <span>例：0 元填 0.2 表示 20%；10000 元填 0.25 表示 25%。</span>
        </div>
        <div class="guideStep">
          <strong>3. 启用规则</strong>
          <span>同一时间只有一套规则生效，启用新规则后后续订单按新规则算。</span>
        </div>
      </div>
    </div>
  </section>

  <div class="card p">
    <div class="tableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
            <th>类型</th>
            <th>启用</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in list" :key="r.id">
            <td>{{ r.id }}</td>
            <td>{{ r.name }}</td>
            <td>{{ typeText(r.type) }}</td>
            <td>
              <span class="statusPill" :class="{ active: r.is_active }">{{ r.is_active ? '正在使用' : '未启用' }}</span>
            </td>
            <td class="ops">
              <button class="btn" @click="openEdit(r.id)">编辑</button>
              <button class="btn" :disabled="r.is_active" @click="activate(r.id)">启用</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无规则</div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">{{ editing ? '编辑规则' : '新增规则' }}</div>
      <div class="dialogTip">
        <Info :size="16" />
        <span>比例请填小数：0.2 表示 20%，0.25 表示 25%。阶梯会自动按“起始金额”从低到高生效。</span>
      </div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">名称 *</div>
          <input v-model="name" class="input" placeholder="例如：2026 门店提成规则" />
          <div class="fieldHint">名字只给后台识别用，建议写清年份或适用范围。</div>
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">阶梯（按“技师月实收”）</div>
          <div class="tiers">
            <div class="trow" v-for="(t, idx) in tiers" :key="idx">
              <input v-model="t.minYuan" class="input" style="width: 160px" placeholder="起始金额(元)" />
              <input v-model="t.rateText" class="input" style="width: 160px" placeholder="提成比例(0~1)" />
              <button class="btn" @click="tiers.splice(idx, 1)">删除</button>
            </div>
            <button class="btn" @click="tiers.push({ minYuan: '0', rateText: '0.1' })">+ 添加阶梯</button>
          </div>
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlg.close()">取消</button>
        <button class="btn primary" @click="save">保存</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { BadgePercent, Info } from '@lucide/vue'
import { api } from '../../services/api'

const list = ref([])
async function load() {
  list.value = (await api.get('/commission_rules')) || []
}

const dlg = ref(null)
const editing = ref(false)
const editingId = ref(0)
const name = ref('')
const tiers = ref([])

function openCreate() {
  editing.value = false
  editingId.value = 0
  name.value = ''
  tiers.value = [{ minYuan: '0', rateText: '0.1' }]
  dlg.value?.showModal()
}

async function openEdit(id) {
  editing.value = true
  editingId.value = id
  const data = await api.get(`/commission_rules/${id}`)
  name.value = data.rule?.name || ''
  tiers.value = (data.tiers || []).map((t) => ({
    minYuan: String((t.min_amount_cents || 0) / 100),
    rateText: String(t.rate ?? 0),
  }))
  dlg.value?.showModal()
}

async function save() {
  if (!name.value.trim()) return window.alert('名称不能为空')
  const payloadTiers = (tiers.value || [])
    .map((t) => ({
      min_amount_cents: Math.max(0, Math.round(Number(t.minYuan || 0) * 100)),
      rate: Number(t.rateText || 0),
    }))
    .filter((t) => t.rate > 0)

  if (!editing.value) {
    await api.post('/commission_rules', { name: name.value.trim(), tiers: payloadTiers })
  } else {
    await api.put(`/commission_rules/${editingId.value}`, { name: name.value.trim(), tiers: payloadTiers })
  }
  dlg.value?.close()
  await load()
}

async function activate(id) {
  await api.put(`/commission_rules/${id}/activate`, {})
  await load()
}

function typeText(type) {
  if (type === 'technician_monthly') return '技师月业绩阶梯'
  return type || '-'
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
.h {
  font-weight: 900;
  font-size: 18px;
}
.p {
  padding: 16px;
}
.tableWrap {
  overflow: auto;
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
  min-width: 820px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
  white-space: nowrap;
}
.ops {
  display: flex;
  gap: 8px;
}
.statusPill {
  display: inline-flex;
  align-items: center;
  min-height: 26px;
  padding: 0 9px;
  border-radius: 999px;
  border: 1px solid rgba(91, 37, 53, 0.12);
  background: rgba(255, 255, 255, 0.7);
  color: var(--muted-text);
  font-weight: 800;
  font-size: 12px;
}
.statusPill.active {
  border-color: rgba(111, 144, 132, 0.28);
  background: rgba(111, 144, 132, 0.12);
  color: #456d61;
}
.dialogTip {
  display: flex;
  gap: 8px;
  align-items: flex-start;
  margin-bottom: 12px;
  padding: 10px;
  border: 1px solid rgba(191, 82, 109, 0.14);
  border-radius: 8px;
  background: rgba(249, 229, 235, 0.42);
  color: var(--ink-soft);
  font-weight: 760;
}
.tiers {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 10px;
  border: 1px dashed rgba(31, 31, 46, 0.16);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.6);
}
.trow {
  display: flex;
  gap: 10px;
  align-items: center;
}
.dlg::backdrop {
  background: rgba(0, 0, 0, 0.25);
}
.dlg {
  border: none;
  background: transparent;
}
.dlgBox {
  width: 860px;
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
  .grid {
    grid-template-columns: 1fr;
  }
  .trow {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
