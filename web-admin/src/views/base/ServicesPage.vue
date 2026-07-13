<template>
  <div class="topbar">
    <div class="h">项目管理</div>
    <div class="row">
      <button class="btn" :class="{ primary: tab === 'items' }" @click="tab = 'items'">项目</button>
      <button class="btn" :class="{ primary: tab === 'cats' }" @click="tab = 'cats'">分类</button>
      <button class="btn primary" @click="openCreate">新增</button>
    </div>
  </div>

  <div class="card p">
    <div class="tableWrap" v-if="tab === 'items'">
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
            <th>分类</th>
            <th>原价</th>
            <th>会员价</th>
            <th>成本</th>
            <th>手工费</th>
            <th>启用</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in items" :key="s.id">
            <td>{{ s.id }}</td>
            <td>{{ s.name }}</td>
            <td>{{ catMap[s.category_id]?.name || '-' }}</td>
            <td>¥{{ (s.price_cents || 0) / 100 }}</td>
            <td>¥{{ (s.member_price_cents || 0) / 100 }}</td>
            <td>¥{{ (s.cost_cents || 0) / 100 }}</td>
            <td>¥{{ (s.manual_fee_cents || 0) / 100 }}</td>
            <td>{{ s.is_active ? '是' : '否' }}</td>
            <td><button class="btn" @click="openEditItem(s)">编辑</button></td>
          </tr>
        </tbody>
      </table>
      <div v-if="!items.length" class="muted" style="padding: 12px">暂无项目</div>
    </div>

    <div class="tableWrap" v-else>
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
            <th>排序</th>
            <th>启用</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in categories" :key="c.id">
            <td>{{ c.id }}</td>
            <td>{{ c.name }}</td>
            <td>{{ c.sort || 0 }}</td>
            <td>{{ c.is_active ? '是' : '否' }}</td>
            <td><button class="btn" @click="openEditCat(c)">编辑</button></td>
          </tr>
        </tbody>
      </table>
      <div v-if="!categories.length" class="muted" style="padding: 12px">暂无分类</div>
    </div>
  </div>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">{{ editing ? '编辑' : '新增' }}{{ tab === 'items' ? '项目' : '分类' }}</div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">名称 *</div>
          <input v-model="form.name" class="input" />
        </div>
        <template v-if="tab === 'items'">
          <div>
            <div class="label">分类</div>
            <select v-model.number="form.category_id">
              <option :value="0">-</option>
              <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select>
          </div>
          <div>
            <div class="label">启用</div>
            <select v-model="activeText">
              <option value="1">是</option>
              <option value="0">否</option>
            </select>
          </div>
          <div>
            <div class="label">原价（元）</div>
            <input v-model="priceYuan" class="input" />
          </div>
          <div>
            <div class="label">会员价（元）</div>
            <input v-model="memberPriceYuan" class="input" />
          </div>
          <div>
            <div class="label">手工费（元）</div>
            <input v-model="manualFeeYuan" class="input" />
          </div>
          <div>
            <div class="label">成本（元）</div>
            <input v-model="costYuan" class="input" />
          </div>
        </template>
        <template v-else>
          <div>
            <div class="label">排序</div>
            <input v-model="sortText" class="input" />
          </div>
          <div>
            <div class="label">启用</div>
            <select v-model="activeText">
              <option value="1">是</option>
              <option value="0">否</option>
            </select>
          </div>
        </template>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="close">取消</button>
        <button class="btn primary" @click="save">保存</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../services/api'

const tab = ref('items') // items | cats
const categories = ref([])
const items = ref([])

const catMap = computed(() => {
  const m = {}
  categories.value.forEach((c) => (m[c.id] = c))
  return m
})

const dlg = ref(null)
const editing = ref(false)
const editingId = ref(0)
const activeText = ref('1')
const priceYuan = ref('0')
const memberPriceYuan = ref('0')
const manualFeeYuan = ref('0')
const costYuan = ref('0')
const sortText = ref('0')

const form = reactive({
  name: '',
  category_id: 0,
  is_active: true,
  price_cents: 0,
  member_price_cents: 0,
  cost_cents: 0,
  manual_fee_cents: 0,
  sort: 0,
})

function open() {
  dlg.value?.showModal()
}
function close() {
  dlg.value?.close()
}

function resetForm() {
  form.name = ''
  form.category_id = 0
  form.is_active = true
  form.price_cents = 0
  form.member_price_cents = 0
  form.cost_cents = 0
  form.manual_fee_cents = 0
  form.sort = 0
  activeText.value = '1'
  priceYuan.value = '0'
  memberPriceYuan.value = '0'
  manualFeeYuan.value = '0'
  costYuan.value = '0'
  sortText.value = '0'
}

function openCreate() {
  editing.value = false
  editingId.value = 0
  resetForm()
  open()
}

function openEditItem(s) {
  tab.value = 'items'
  editing.value = true
  editingId.value = s.id
  resetForm()
  form.name = s.name
  form.category_id = s.category_id || 0
  activeText.value = s.is_active ? '1' : '0'
  priceYuan.value = String((s.price_cents || 0) / 100)
  memberPriceYuan.value = String((s.member_price_cents || 0) / 100)
  manualFeeYuan.value = String((s.manual_fee_cents || 0) / 100)
  costYuan.value = String((s.cost_cents || 0) / 100)
  open()
}

function openEditCat(c) {
  tab.value = 'cats'
  editing.value = true
  editingId.value = c.id
  resetForm()
  form.name = c.name
  activeText.value = c.is_active ? '1' : '0'
  sortText.value = String(c.sort || 0)
  open()
}

async function save() {
  if (!form.name.trim()) {
    window.alert('名称不能为空')
    return
  }
  form.is_active = activeText.value === '1'

  if (tab.value === 'items') {
    form.price_cents = Math.max(0, Math.round(Number(priceYuan.value || 0) * 100))
    form.member_price_cents = Math.max(0, Math.round(Number(memberPriceYuan.value || 0) * 100))
    form.manual_fee_cents = Math.max(0, Math.round(Number(manualFeeYuan.value || 0) * 100))
    form.cost_cents = Math.max(0, Math.round(Number(costYuan.value || 0) * 100))
    const payload = {
      name: form.name,
      category_id: form.category_id || null,
      is_active: form.is_active,
      price_cents: form.price_cents,
      member_price_cents: form.member_price_cents,
      cost_cents: form.cost_cents,
      manual_fee_cents: form.manual_fee_cents,
    }
    if (editing.value) {
      await api.put(`/services/items/${editingId.value}`, payload)
    } else {
      await api.post('/services/items', payload)
    }
  } else {
    form.sort = parseInt(sortText.value || '0', 10) || 0
    const payload = { name: form.name, sort: form.sort, is_active: form.is_active }
    if (editing.value) {
      await api.put(`/services/categories/${editingId.value}`, payload)
    } else {
      await api.post('/services/categories', payload)
    }
  }

  close()
  await loadAll()
}

async function loadAll() {
  const [cats, its] = await Promise.all([api.get('/services/categories'), api.get('/services/items')])
  categories.value = cats?.list || cats || []
  items.value = its?.list || its || []
}

onMounted(loadAll)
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
  min-width: 980px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
  white-space: nowrap;
}
.dlg::backdrop {
  background: rgba(0, 0, 0, 0.25);
}
.dlg {
  border: none;
  background: transparent;
}
.dlgBox {
  width: 720px;
  max-width: 92vw;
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
}
</style>
