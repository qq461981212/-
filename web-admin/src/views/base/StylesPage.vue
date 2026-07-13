<template>
  <div class="topbar">
    <div class="h">款式库</div>
    <div class="row">
      <select v-model.number="categoryId" style="width: 220px" @change="loadStyles">
        <option :value="0">全部分类</option>
        <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
      </select>
      <input v-model="keyword" class="input" style="width: 220px" placeholder="搜索款式名" @keyup.enter="loadStyles" />
      <button class="btn" @click="loadStyles">查询</button>
      <button class="btn" @click="openCreateCategory">新增分类</button>
      <button class="btn primary" @click="openCreateStyle">新增款式</button>
    </div>
  </div>

  <div class="grid2">
    <div class="card p">
      <div class="h2">分类</div>
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in categories" :key="c.id">
            <td>{{ c.id }}</td>
            <td>{{ c.name }}</td>
          </tr>
        </tbody>
      </table>
      <div v-if="!categories.length" class="muted" style="padding: 10px">暂无分类</div>
    </div>

    <div class="card p">
      <div class="h2">款式</div>
      <div class="tableWrap">
        <table class="tbl wide">
          <thead>
            <tr>
              <th>ID</th>
              <th>分类</th>
              <th>名称</th>
              <th>时长(分钟)</th>
              <th>价格区间</th>
              <th>启用</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="s in styles" :key="s.id">
              <td>{{ s.id }}</td>
              <td>{{ catMap[s.category_id]?.name || ('#' + s.category_id) }}</td>
              <td>{{ s.name }}</td>
              <td>{{ s.duration_minutes }}</td>
              <td>¥{{ (s.min_price_cents || 0) / 100 }} ~ ¥{{ (s.max_price_cents || 0) / 100 }}</td>
              <td>{{ s.is_active ? '是' : '否' }}</td>
              <td><button class="btn" @click="openEditStyle(s.id)">编辑</button></td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="!styles.length" class="muted" style="padding: 10px">暂无款式</div>
    </div>
  </div>

  <dialog ref="dlgCat" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">新增分类</div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">名称 *</div>
          <input v-model="catName" class="input" />
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlgCat.close()">取消</button>
        <button class="btn primary" @click="createCategory">保存</button>
      </div>
    </div>
  </dialog>

  <dialog ref="dlgStyle" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">{{ editing ? '编辑款式' : '新增款式' }}</div>
      <div class="grid">
        <div>
          <div class="label">分类 *</div>
          <select v-model.number="styleForm.category_id">
            <option :value="0">请选择</option>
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
        <div style="grid-column: 1 / -1">
          <div class="label">名称 *</div>
          <input v-model="styleForm.name" class="input" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">描述</div>
          <textarea v-model="styleForm.description" />
        </div>
        <div>
          <div class="label">最低价（元）</div>
          <input v-model="minPriceYuan" class="input" />
        </div>
        <div>
          <div class="label">最高价（元）</div>
          <input v-model="maxPriceYuan" class="input" />
        </div>
        <div>
          <div class="label">时长（分钟）</div>
          <input v-model="durationText" class="input" />
        </div>
        <div>
          <div class="label">关联项目（可选）</div>
          <select v-model.number="serviceId">
            <option :value="0">不关联</option>
            <option v-for="s in serviceItems" :key="s.id" :value="s.id">{{ s.name }}</option>
          </select>
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">图片URL（逗号分隔，可空）</div>
          <input v-model="imagesText" class="input" placeholder="https://.../a.jpg,https://.../b.jpg" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">标签（逗号分隔，可空）</div>
          <input v-model="tagsText" class="input" placeholder="法式,裸色,猫眼" />
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlgStyle.close()">取消</button>
        <button class="btn primary" @click="saveStyle">保存</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../services/api'

const categories = ref([])
const styles = ref([])
const serviceItems = ref([])

const categoryId = ref(0)
const keyword = ref('')

const catMap = computed(() => {
  const m = {}
  categories.value.forEach((c) => (m[c.id] = c))
  return m
})

async function loadCategories() {
  categories.value = (await api.get('/style_categories')) || []
}
async function loadServices() {
  const items = await api.get('/services/items')
  serviceItems.value = (items.list || items || []).filter((x) => x.is_active)
}
async function loadStyles() {
  const params = {}
  if (categoryId.value) params.category_id = categoryId.value
  if (keyword.value.trim()) params.keyword = keyword.value.trim()
  styles.value = (await api.get('/styles', { params })) || []
}

// --- category ---
const dlgCat = ref(null)
const catName = ref('')
function openCreateCategory() {
  catName.value = ''
  dlgCat.value?.showModal()
}
async function createCategory() {
  if (!catName.value.trim()) return window.alert('名称不能为空')
  await api.post('/style_categories', { name: catName.value.trim() })
  dlgCat.value?.close()
  await loadCategories()
}

// --- style ---
const dlgStyle = ref(null)
const editing = ref(false)
const editingId = ref(0)
const activeText = ref('1')
const minPriceYuan = ref('0')
const maxPriceYuan = ref('0')
const durationText = ref('60')
const serviceId = ref(0)
const imagesText = ref('')
const tagsText = ref('')
const styleForm = reactive({
  category_id: 0,
  name: '',
  description: '',
})

function openCreateStyle() {
  editing.value = false
  editingId.value = 0
  activeText.value = '1'
  styleForm.category_id = categories.value[0]?.id || 0
  styleForm.name = ''
  styleForm.description = ''
  minPriceYuan.value = '0'
  maxPriceYuan.value = '0'
  durationText.value = '60'
  serviceId.value = 0
  imagesText.value = ''
  tagsText.value = ''
  dlgStyle.value?.showModal()
}

async function openEditStyle(id) {
  editing.value = true
  editingId.value = id
  const data = await api.get(`/styles/${id}`)
  const st = data.style || {}
  styleForm.category_id = st.category_id || 0
  styleForm.name = st.name || ''
  styleForm.description = st.description || ''
  activeText.value = st.is_active ? '1' : '0'
  minPriceYuan.value = String((st.min_price_cents || 0) / 100)
  maxPriceYuan.value = String((st.max_price_cents || 0) / 100)
  durationText.value = String(st.duration_minutes || 60)
  serviceId.value = Number(st.service_item_id || 0)
  imagesText.value = (data.images || []).map((x) => x.url || '').filter(Boolean).join(',')
  tagsText.value = (data.tags || []).map((x) => x.name || '').filter(Boolean).join(',')
  dlgStyle.value?.showModal()
}

async function saveStyle() {
  if (!styleForm.category_id) return window.alert('请选择分类')
  if (!styleForm.name.trim()) return window.alert('名称不能为空')

  const payload = {
    category_id: styleForm.category_id,
    name: styleForm.name.trim(),
    description: styleForm.description || '',
    min_price_cents: Math.max(0, Math.round(Number(minPriceYuan.value || 0) * 100)),
    max_price_cents: Math.max(0, Math.round(Number(maxPriceYuan.value || 0) * 100)),
    duration_minutes: Math.max(1, parseInt(durationText.value || '60', 10) || 60),
    service_item_id: serviceId.value ? serviceId.value : null,
    images: imagesText.value.split(',').map((s) => s.trim()).filter(Boolean),
    tags: tagsText.value.split(',').map((s) => s.trim()).filter(Boolean),
  }

  if (!editing.value) {
    await api.post('/styles', payload)
  } else {
    await api.put(`/styles/${editingId.value}`, {
      ...payload,
      is_active: activeText.value === '1',
    })
  }
  dlgStyle.value?.close()
  await loadStyles()
}

onMounted(async () => {
  await Promise.all([loadCategories(), loadServices()])
  await loadStyles()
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
  grid-template-columns: 320px 1fr;
  gap: 12px;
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
}
.tbl.wide {
  min-width: 960px;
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
  width: 900px;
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

