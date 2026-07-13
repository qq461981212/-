<template>
  <div class="topbar">
    <div class="filterBar">
      <input v-model="keyword" class="input" placeholder="搜索：姓名/手机号" @keyup.enter="load" />
      <select v-model="tag" style="width: 160px">
        <option value="">全部标签</option>
        <option v-for="t in tags" :key="t.id" :value="t.name">{{ t.name }}</option>
      </select>
      <select v-model="segmentId" style="width: 180px">
        <option value="">全部分组</option>
        <option v-for="s in segments" :key="s.id" :value="String(s.id)">{{ s.name }}</option>
      </select>
      <input v-model="minServiceCount" class="input narrowInput" inputmode="numeric" placeholder="服务≥次" @keyup.enter="load" />
      <input v-model="minSpendYuan" class="input narrowInput" inputmode="decimal" placeholder="消费≥元" @keyup.enter="load" />
      <input v-model="dormantDays" class="input narrowInput" inputmode="numeric" placeholder="沉睡≥天" @keyup.enter="load" />
      <button class="btn" @click="load">搜索</button>
      <button class="btn" @click="resetFilters">重置</button>
    </div>
    <div class="row topActions">
      <button class="btn" :disabled="!selectedIds.length" @click="openBatch">批量打标</button>
      <button class="btn" @click="openSaveSegment">保存分组</button>
      <button class="btn" @click="openCreateCampaign">
        <Megaphone :size="16" />
        生成活动
      </button>
      <RouterLink class="btn primary" to="/members/new">新增会员</RouterLink>
    </div>
  </div>

  <div class="card p">
    <div class="listHead">
      <div class="h">会员列表</div>
      <div class="muted">共 {{ total }} 位</div>
    </div>
    <div class="tableWrap memberTableWrap">
      <table class="tbl">
        <thead>
          <tr>
            <th style="width: 40px"><input type="checkbox" v-model="checkedAll" /></th>
            <th>ID</th>
            <th>姓名</th>
            <th>手机号</th>
            <th>等级</th>
            <th>服务</th>
            <th>累计实收</th>
            <th>上次到店</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="m in list" :key="m.id">
            <td><input type="checkbox" :value="m.id" v-model="selectedIds" /></td>
            <td>{{ m.id }}</td>
            <td>{{ m.name || '-' }}</td>
            <td>{{ m.phone }}</td>
            <td>{{ levelName(m.member_level_id) }}</td>
            <td>{{ m.service_count || 0 }} 次</td>
            <td>¥{{ ((m.total_spend_cents || 0) / 100).toFixed(2) }}</td>
            <td>{{ shortDate(m.last_visit_at) }}</td>
            <td class="ops memberOps">
              <button class="btn" @click="openMember(m.id)">查看</button>
              <RouterLink class="btn" :to="`/members/${m.id}/recharge`">充值</RouterLink>
              <RouterLink class="btn" :to="`/members/${m.id}/assets`">资产</RouterLink>
              <RouterLink class="btn" :to="`/members/${m.id}/records`">记录</RouterLink>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div class="memberMobileList" aria-label="会员手机列表">
      <article v-for="m in list" :key="`mobile-${m.id}`" class="memberPanel" :class="{ 'memberPanel--selected': selectedIds.includes(m.id) }">
        <div class="memberPanelHead">
          <label class="memberCheck">
            <input type="checkbox" :value="m.id" v-model="selectedIds" />
            <span>
              <strong>{{ m.name || '未填写姓名' }}</strong>
              <small>#{{ m.id }} · {{ levelName(m.member_level_id) }}</small>
            </span>
          </label>
          <a class="phonePill" :href="telHref(m.phone)">{{ m.phone }}</a>
        </div>
        <div class="memberStats">
          <div>
            <span>服务</span>
            <strong>{{ m.service_count || 0 }} 次</strong>
          </div>
          <div>
            <span>累计实收</span>
            <strong>¥{{ spendYuan(m) }}</strong>
          </div>
          <div>
            <span>上次到店</span>
            <strong>{{ shortDate(m.last_visit_at) }}</strong>
          </div>
        </div>
        <div v-if="m.preferences || m.contraindications || m.source" class="memberNotes">
          <span v-if="m.preferences">偏好：{{ m.preferences }}</span>
          <span v-if="m.contraindications">注意：{{ m.contraindications }}</span>
          <span v-if="m.source">来源：{{ m.source }}</span>
        </div>
        <div class="memberPanelActions">
          <button class="btn primary" @click="openMember(m.id)">查看</button>
          <RouterLink class="btn" :to="`/members/${m.id}/assets`">资产</RouterLink>
          <RouterLink class="btn" :to="`/members/${m.id}/records`">记录</RouterLink>
          <RouterLink class="btn" :to="`/members/${m.id}/recharge`">充值</RouterLink>
        </div>
      </article>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无数据</div>
  </div>

  <dialog ref="memberDlg" class="dlg memberDlg" @close="resetMemberDialog">
    <div class="memberBox">
      <div class="memberHero">
        <div class="avatar">{{ memberInitial }}</div>
        <div class="memberTitle">
          <div class="eyebrow">CUSTOMER PROFILE</div>
          <h2>{{ form.name || '未填写姓名' }}</h2>
          <div class="memberMeta">
            <span>#{{ activeMemberId || '-' }}</span>
            <span>{{ form.phone || '-' }}</span>
            <span>{{ levelName(form.member_level_id) }}</span>
          </div>
        </div>
      </div>

      <div class="assetStrip">
        <div>
          <span>可用余额</span>
          <strong>¥{{ walletYuan }}</strong>
        </div>
        <div>
          <span>赠送余额</span>
          <strong>¥{{ walletGiftYuan }}</strong>
        </div>
        <div>
          <span>积分</span>
          <strong>{{ points }}</strong>
        </div>
        <div>
          <span>状态</span>
          <strong>{{ form.is_active === false ? '停用' : '正常' }}</strong>
        </div>
      </div>

      <div class="dialogToolbar">
        <div class="modeHint">{{ editingMember ? '正在编辑客户资料，保存后会刷新列表。' : '当前为查看模式，点击“编辑”后可修改资料。' }}</div>
        <div class="row">
          <button v-if="!editingMember" class="btn primary" @click="editingMember = true">编辑</button>
          <button v-else class="btn primary" @click="saveMember">保存</button>
          <button class="btn" @click="closeMemberDialog">关闭</button>
        </div>
      </div>

      <div class="profileGrid">
        <div>
          <div class="label">姓名</div>
          <input v-model="form.name" class="input" placeholder="可不填" :disabled="!editingMember" />
        </div>
        <div>
          <div class="label">手机号 *</div>
          <input v-model="form.phone" class="input" placeholder="必填" :disabled="!editingMember" />
        </div>
        <div>
          <div class="label">性别</div>
          <select v-model="form.gender" :disabled="!editingMember">
            <option value="unknown">未知</option>
            <option value="female">女</option>
            <option value="male">男</option>
          </select>
        </div>
        <div>
          <div class="label">会员等级</div>
          <select v-model.number="form.member_level_id" :disabled="!editingMember">
            <option :value="0">-</option>
            <option v-for="lv in levels" :key="lv.id" :value="lv.id">{{ lv.name }}</option>
          </select>
        </div>
        <div>
          <div class="label">生日</div>
          <input v-model="birthdayText" class="input" placeholder="YYYY-MM-DD" :disabled="!editingMember" />
        </div>
        <div>
          <div class="label">来源</div>
          <input v-model="form.source" class="input" placeholder="例如：朋友推荐/大众点评" :disabled="!editingMember" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">标签（逗号分隔）</div>
          <input v-model="tagsText" class="input" placeholder="例如：高客单,爱法式,敏感肌" :disabled="!editingMember" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">偏好</div>
          <textarea v-model="form.preferences" placeholder="例如：喜欢裸色、自然款、下睫毛少" :disabled="!editingMember" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">禁忌/注意事项</div>
          <textarea v-model="form.contraindications" placeholder="例如：对胶水过敏、眼睛容易流泪" :disabled="!editingMember" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">备注</div>
          <textarea v-model="form.note" placeholder="可不填" :disabled="!editingMember" />
        </div>
      </div>
    </div>
  </dialog>

  <dialog ref="dlg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">批量打标（已选 {{ selectedIds.length }} 人）</div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">新增标签（逗号分隔）</div>
          <input v-model="addTagsText" class="input" placeholder="例如：高客单,爱法式" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">移除标签（逗号分隔）</div>
          <input v-model="removeTagsText" class="input" placeholder="例如：新客" />
        </div>
      </div>
      <div class="row" style="justify-content:flex-end; margin-top: 14px">
        <button class="btn" @click="dlg.close()">取消</button>
        <button class="btn primary" @click="doBatch">执行</button>
      </div>
    </div>
  </dialog>

  <dialog ref="dlgSeg" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">保存分组</div>
      <div class="muted" style="margin-bottom: 10px">将当前筛选条件保存为一个可复用分组。</div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">分组名称 *</div>
          <input v-model="segmentName" class="input" placeholder="例如：高客单+爱法式" />
        </div>
      </div>
      <div class="row" style="justify-content:flex-end; margin-top: 14px">
        <button class="btn" @click="dlgSeg.close()">取消</button>
        <button class="btn primary" @click="saveSegment">保存</button>
      </div>
    </div>
  </dialog>

  <dialog ref="dlgCampaign" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">生成活动</div>
      <div class="grid">
        <div style="grid-column: 1 / -1">
          <div class="label">活动名称 *</div>
          <input v-model="campaignForm.name" class="input" placeholder="例如：沉睡客户唤醒" />
        </div>
        <div>
          <div class="label">活动目标</div>
          <select v-model="campaignForm.goal">
            <option value="wake_dormant">唤醒沉睡客户</option>
            <option value="retain_high_value">维护高价值客户</option>
            <option value="birthday">生日月关怀</option>
            <option value="item_recall">项目复购提醒</option>
            <option value="custom">自定义</option>
          </select>
        </div>
        <div>
          <div class="label">状态</div>
          <select v-model="campaignForm.status">
            <option value="draft">草稿</option>
            <option value="active">进行中</option>
          </select>
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">活动权益</div>
          <textarea v-model="campaignForm.offer_text" rows="3" placeholder="例如：护理项目立减 50 元，可微信私聊预约"></textarea>
        </div>
      </div>
      <div class="campaignPreview">
        <span v-for="chip in campaignFilterChips" :key="chip">{{ chip }}</span>
        <span v-if="!campaignFilterChips.length">全部活跃客户</span>
      </div>
      <div class="row" style="justify-content:flex-end; margin-top: 14px">
        <button class="btn" @click="dlgCampaign.close()">取消</button>
        <button class="btn primary" :disabled="creatingCampaign" @click="createCampaignFromFilters">创建并生成名单</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Megaphone } from '@lucide/vue'
import { api } from '../../services/api'

const router = useRouter()
const keyword = ref('')
const tag = ref('')
const minServiceCount = ref('')
const minSpendYuan = ref('')
const dormantDays = ref('')
const tags = ref([])
const segmentId = ref('')
const segments = ref([])
const list = ref([])
const total = ref(0)
const selectedIds = ref([])
const checkedAll = computed({
  get() {
    return list.value.length > 0 && selectedIds.value.length === list.value.length
  },
  set(v) {
    selectedIds.value = v ? (list.value || []).map((x) => x.id) : []
  },
})

const levels = ref([])
const levelMap = computed(() => Object.fromEntries((levels.value || []).map((x) => [Number(x.id), x.name])))

function levelName(id) {
  return levelMap.value[Number(id)] || id || '-'
}

function shortDate(v) {
  if (!v) return '-'
  return String(v).slice(0, 10)
}

function spendYuan(m) {
  return ((Number(m?.total_spend_cents || 0)) / 100).toFixed(2)
}

function telHref(phone) {
  const text = String(phone || '').replace(/[^\d+]/g, '')
  return text ? `tel:${text}` : 'javascript:void(0)'
}

async function load() {
  const params = { keyword: keyword.value, tag: tag.value }
  if (segmentId.value) params.segment_id = segmentId.value
  if (minServiceCount.value) params.min_service_count = Math.max(0, parseInt(minServiceCount.value || '0', 10) || 0)
  if (minSpendYuan.value) params.min_spend_cents = Math.max(0, Math.round(Number(minSpendYuan.value || 0) * 100))
  if (dormantDays.value) params.dormant_days = Math.max(0, parseInt(dormantDays.value || '0', 10) || 0)
  const data = await api.get('/members', { params })
  list.value = data.list || []
  total.value = data.total || list.value.length
  selectedIds.value = []
}

async function resetFilters() {
  keyword.value = ''
  tag.value = ''
  segmentId.value = ''
  minServiceCount.value = ''
  minSpendYuan.value = ''
  dormantDays.value = ''
  await load()
}

async function loadTags() {
  const data = await api.get('/customer_tags')
  tags.value = data.list || []
}

async function loadSegments() {
  const data = await api.get('/member_segments')
  segments.value = data.list || []
}

async function loadLevels() {
  const data = await api.get('/member_levels')
  levels.value = data.list || data || []
}

const emptyForm = () => ({
  name: '',
  phone: '',
  gender: 'unknown',
  birthday: '',
  member_level_id: 0,
  source: '',
  preferences: '',
  contraindications: '',
  note: '',
  is_active: true,
})

const memberDlg = ref(null)
const activeMemberId = ref(0)
const editingMember = ref(false)
const form = ref(emptyForm())
const tagsText = ref('')
const birthdayText = ref('')
const wallet = ref({ balance_cents: 0, gift_cents: 0 })
const points = ref(0)

const walletYuan = computed(() => ((Number(wallet.value.balance_cents || 0) + Number(wallet.value.gift_cents || 0)) / 100).toFixed(2))
const walletGiftYuan = computed(() => (Number(wallet.value.gift_cents || 0) / 100).toFixed(2))
const memberInitial = computed(() => {
  const text = form.value.name || form.value.phone || '客'
  return String(text).slice(0, 1)
})

function normalizeBirthday(v) {
  if (!v) return ''
  return String(v).slice(0, 10)
}

async function openMember(id) {
  activeMemberId.value = Number(id || 0)
  editingMember.value = false
  memberDlg.value?.showModal()
  await loadMemberDetail(activeMemberId.value)
}

async function loadMemberDetail(id) {
  if (!id) return
  const data = await api.get(`/members/${id}`)
  form.value = { ...emptyForm(), ...(data.member || {}) }
  birthdayText.value = normalizeBirthday(form.value.birthday)
  tagsText.value = (data.tags || []).join(',')
  const [w, p] = await Promise.all([api.get(`/members/${id}/wallet`), api.get(`/members/${id}/points`)])
  wallet.value = w || { balance_cents: 0, gift_cents: 0 }
  points.value = p?.points || 0
}

async function saveMember() {
  if (!form.value.phone?.trim()) {
    window.alert('手机号不能为空')
    return
  }
  const tagsPayload = tagsText.value
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
  const payload = {
    ...form.value,
    birthday: birthdayText.value.trim(),
    tags: tagsPayload,
  }
  await api.put(`/members/${activeMemberId.value}`, payload)
  editingMember.value = false
  await Promise.all([loadMemberDetail(activeMemberId.value), loadTags(), load()])
}

function closeMemberDialog() {
  memberDlg.value?.close()
}

function resetMemberDialog() {
  editingMember.value = false
  activeMemberId.value = 0
  form.value = emptyForm()
  tagsText.value = ''
  birthdayText.value = ''
  wallet.value = { balance_cents: 0, gift_cents: 0 }
  points.value = 0
}

const dlg = ref(null)
const addTagsText = ref('')
const removeTagsText = ref('')
function openBatch() {
  addTagsText.value = ''
  removeTagsText.value = ''
  dlg.value?.showModal()
}
async function doBatch() {
  const add_tags = addTagsText.value
    .split(',')
    .map((x) => x.trim())
    .filter(Boolean)
  const remove_tags = removeTagsText.value
    .split(',')
    .map((x) => x.trim())
    .filter(Boolean)
  if (!add_tags.length && !remove_tags.length) return window.alert('请至少填写新增或移除标签')
  await api.post('/members/batch_tags', { member_ids: selectedIds.value, add_tags, remove_tags })
  dlg.value?.close()
  await loadTags()
  await load()
}

const dlgSeg = ref(null)
const segmentName = ref('')
function openSaveSegment() {
  segmentName.value = ''
  dlgSeg.value?.showModal()
}
async function saveSegment() {
  if (!segmentName.value.trim()) return window.alert('请输入分组名称')
  const tags_csv = (tag.value || '').trim()
  await api.post('/member_segments', {
    name: segmentName.value.trim(),
    keyword: keyword.value.trim(),
    tags_csv,
    dormant_days: Math.max(0, parseInt(dormantDays.value || '0', 10) || 0),
    min_service_count: Math.max(0, parseInt(minServiceCount.value || '0', 10) || 0),
    min_spend_cents: Math.max(0, Math.round(Number(minSpendYuan.value || 0) * 100)),
  })
  dlgSeg.value?.close()
  await loadSegments()
}

const dlgCampaign = ref(null)
const creatingCampaign = ref(false)
const campaignForm = reactive({
  name: '',
  goal: 'wake_dormant',
  status: 'draft',
  offer_text: '',
})

const campaignFilterChips = computed(() => {
  const filters = currentCampaignFilters()
  const chips = []
  if (filters.keyword) chips.push(`关键词：${filters.keyword}`)
  if (filters.tags_csv) chips.push(`标签：${filters.tags_csv}`)
  if (filters.dormant_days) chips.push(`${filters.dormant_days} 天未到店`)
  if (filters.min_service_count) chips.push(`服务 ≥ ${filters.min_service_count} 次`)
  if (filters.min_spend_cents) chips.push(`消费 ≥ ¥${(filters.min_spend_cents / 100).toFixed(0)}`)
  return chips
})

function currentCampaignFilters() {
  const seg = segments.value.find((x) => String(x.id) === String(segmentId.value))
  return {
    keyword: keyword.value.trim(),
    tags_csv: (seg?.tags_csv || tag.value || '').trim(),
    dormant_days: Math.max(0, parseInt(dormantDays.value || '0', 10) || 0),
    min_service_count: Math.max(0, parseInt(minServiceCount.value || '0', 10) || 0),
    min_spend_cents: Math.max(0, Math.round(Number(minSpendYuan.value || 0) * 100)),
  }
}

function defaultCampaignName(filters) {
  const now = new Date()
  const stamp = `${now.getMonth() + 1}.${now.getDate()}`
  if (filters.dormant_days) return `${stamp} 沉睡客户唤醒`
  if (filters.min_spend_cents) return `${stamp} 高价值客户维护`
  if (filters.tags_csv) return `${stamp} ${filters.tags_csv.split(',')[0]}客户活动`
  return `${stamp} 客户活动`
}

function openCreateCampaign() {
  const filters = currentCampaignFilters()
  campaignForm.name = defaultCampaignName(filters)
  campaignForm.goal = filters.dormant_days ? 'wake_dormant' : filters.min_spend_cents ? 'retain_high_value' : 'custom'
  campaignForm.status = 'draft'
  campaignForm.offer_text = ''
  dlgCampaign.value?.showModal()
}

async function createCampaignFromFilters() {
  if (!campaignForm.name.trim()) return window.alert('请输入活动名称')
  creatingCampaign.value = true
  try {
    const row = await api.post('/marketing_campaigns', {
      name: campaignForm.name.trim(),
      goal: campaignForm.goal || 'custom',
      status: campaignForm.status || 'draft',
      offer_text: campaignForm.offer_text.trim(),
      ...currentCampaignFilters(),
    })
    if (row?.id) {
      await api.post(`/marketing_campaigns/${row.id}/refresh_customers`)
      dlgCampaign.value?.close()
      router.push(`/crm/marketing_campaigns?campaign_id=${row.id}`)
    }
  } finally {
    creatingCampaign.value = false
  }
}

onMounted(async () => {
  await loadLevels()
  await loadTags()
  await loadSegments()
  await load()
})

watch(segmentId, async () => {
  const seg = segments.value.find((x) => String(x.id) === String(segmentId.value))
  if (seg) {
    keyword.value = seg.keyword || ''
    tag.value = seg.tags_csv && !String(seg.tags_csv).includes(',') ? seg.tags_csv : ''
    minServiceCount.value = seg.min_service_count ? String(seg.min_service_count) : ''
    minSpendYuan.value = seg.min_spend_cents ? String(Number(seg.min_spend_cents) / 100) : ''
    dormantDays.value = seg.dormant_days ? String(seg.dormant_days) : ''
  }
  await load()
})
</script>

<style scoped>
.topbar {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-bottom: 12px;
}
.filterBar {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.filterBar .input {
  width: 220px;
}
.filterBar .narrowInput {
  width: 116px;
}
.topActions {
  justify-content: flex-end;
  flex-wrap: wrap;
}
.p {
  padding: 16px;
}
.h {
  font-weight: 900;
  margin-bottom: 12px;
}
.listHead {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
  min-width: 860px;
}
.memberTableWrap {
  margin-top: 10px;
}
.memberMobileList {
  display: none;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
}
.memberOps {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: nowrap;
}
.dlg::backdrop {
  background: rgba(42, 32, 36, 0.34);
  backdrop-filter: blur(4px);
}
.dlg {
  border: none;
  background: transparent;
}
.dlgBox {
  width: 720px;
  max-width: 94vw;
  background: #fff;
  border-radius: 8px;
  padding: 16px;
  box-shadow: var(--shadow-float);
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
.campaignPreview {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
}
.campaignPreview span {
  min-height: 28px;
  display: inline-flex;
  align-items: center;
  padding: 0 10px;
  border-radius: 999px;
  background: rgba(107, 143, 130, 0.12);
  color: #31584d;
  font-size: 13px;
  font-weight: 820;
}
.memberDlg {
  width: min(980px, 96vw);
  max-height: 92vh;
  padding: 0;
}
.memberBox {
  overflow: hidden;
  border-radius: 8px;
  background: linear-gradient(180deg, rgba(255, 251, 252, 0.98), rgba(255, 248, 250, 0.96));
  box-shadow: var(--shadow-float);
}
.memberHero {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  gap: 16px;
  align-items: center;
  padding: 22px;
  color: #fff;
  background:
    linear-gradient(45deg, transparent 0 64%, rgba(255, 255, 255, 0.14) 64% 65%, transparent 65%),
    linear-gradient(135deg, #2f2028 0%, #7c3045 58%, #bf526d 132%);
}
.avatar {
  width: 62px;
  height: 62px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  background: rgba(255, 255, 255, 0.16);
  border: 1px solid rgba(255, 255, 255, 0.2);
  font-family: var(--font-display);
  font-size: 28px;
  font-weight: 700;
}
.eyebrow {
  color: rgba(195, 161, 91, 0.94);
  font-size: 12px;
  font-weight: 850;
}
.memberTitle {
  min-width: 0;
}
.memberTitle h2 {
  margin: 4px 0 6px;
  font-family: var(--font-display);
  font-size: 30px;
  line-height: 1.08;
  font-weight: 700;
}
.memberMeta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  color: rgba(255, 255, 255, 0.74);
  font-weight: 800;
}
.memberMeta span {
  padding: 3px 8px;
  border: 1px solid rgba(255, 255, 255, 0.16);
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.08);
}
.assetStrip {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 10px;
  padding: 14px 18px;
  border-bottom: 1px solid var(--line);
}
.assetStrip div {
  padding: 12px;
  border: 1px solid rgba(91, 37, 53, 0.11);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.72);
}
.assetStrip span {
  display: block;
  color: var(--muted-text);
  font-size: 12px;
  font-weight: 760;
}
.assetStrip strong {
  display: block;
  margin-top: 4px;
  color: var(--rose-deep);
  font-family: var(--font-display);
  font-size: 22px;
}
.dialogToolbar {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: center;
  padding: 14px 18px;
  border-bottom: 1px solid var(--line);
}
.modeHint {
  color: var(--ink-soft);
  font-weight: 760;
}
.profileGrid {
  max-height: min(48vh, 520px);
  overflow: auto;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  padding: 18px;
}
.profileGrid textarea {
  min-height: 82px;
}
.profileGrid input:disabled,
.profileGrid textarea:disabled,
.profileGrid select:disabled {
  opacity: 1;
  color: var(--ink);
  background: rgba(249, 239, 242, 0.62);
  cursor: default;
}
@media (max-width: 980px) {
  .topbar,
  .topActions,
  .dialogToolbar {
    align-items: stretch;
    flex-direction: column;
  }
  .filterBar .input,
  .filterBar .narrowInput,
  .filterBar select,
  .filterBar .btn,
  .topActions .btn {
    width: 100%;
  }
  .memberHero {
    grid-template-columns: 1fr;
  }
  .memberActions {
    justify-content: flex-start;
  }
  .assetStrip,
  .profileGrid {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 720px) {
  .p {
    padding: 0;
    border: none;
    background: transparent;
    box-shadow: none;
  }
  .p::before {
    display: none;
  }
  .listHead {
    padding: 0 2px;
  }
  .memberTableWrap {
    display: none;
  }
  .memberMobileList {
    display: grid;
    gap: 10px;
    margin-top: 10px;
  }
  .memberPanel {
    min-width: 0;
    display: grid;
    gap: 11px;
    padding: 13px;
    border: 1px solid rgba(91, 37, 53, 0.12);
    border-radius: 8px;
    background: rgba(255, 251, 252, 0.95);
    box-shadow: 0 12px 28px rgba(76, 38, 49, 0.08);
  }
  .memberPanel--selected {
    border-color: rgba(191, 82, 109, 0.52);
    box-shadow: 0 16px 34px rgba(124, 48, 69, 0.13);
  }
  .memberPanelHead,
  .memberCheck,
  .memberPanelActions {
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .memberPanelHead {
    justify-content: space-between;
    align-items: flex-start;
  }
  .memberCheck {
    flex: 1;
    align-items: flex-start;
  }
  .memberCheck input {
    margin-top: 4px;
  }
  .memberCheck span {
    min-width: 0;
    display: grid;
    gap: 2px;
  }
  .memberCheck strong {
    min-width: 0;
    color: var(--ink);
    font-size: 16px;
    line-height: 1.25;
    overflow-wrap: anywhere;
  }
  .memberCheck small {
    color: var(--muted-text);
    font-size: 12px;
    font-weight: 800;
  }
  .phonePill {
    flex: 0 0 auto;
    min-height: 30px;
    display: inline-flex;
    align-items: center;
    padding: 0 9px;
    border-radius: 999px;
    background: rgba(107, 143, 130, 0.12);
    color: #31584d;
    font-size: 12px;
    font-weight: 900;
    white-space: nowrap;
  }
  .memberStats {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
  }
  .memberStats div {
    min-width: 0;
    padding: 9px 8px;
    border-radius: 8px;
    background: rgba(249, 239, 242, 0.64);
  }
  .memberStats span {
    display: block;
    color: var(--muted-text);
    font-size: 11px;
    font-weight: 800;
  }
  .memberStats strong {
    display: block;
    margin-top: 2px;
    color: var(--rose-deep);
    font-size: 13px;
    line-height: 1.25;
    overflow-wrap: anywhere;
  }
  .memberNotes {
    display: grid;
    gap: 4px;
    color: var(--ink-soft);
    font-size: 12px;
    font-weight: 760;
    line-height: 1.45;
  }
  .memberNotes span {
    overflow-wrap: anywhere;
  }
  .memberPanelActions {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 8px;
  }
  .memberPanelActions .btn {
    min-width: 0;
    width: 100%;
    padding: 0 8px;
    font-size: 13px;
  }
  .memberDlg {
    width: min(100vw - 16px, 980px);
  }
  .memberHero,
  .assetStrip,
  .dialogToolbar,
  .profileGrid {
    padding-left: 14px;
    padding-right: 14px;
  }
}
</style>
