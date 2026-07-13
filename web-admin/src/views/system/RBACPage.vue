<template>
  <div class="topbar">
    <div class="h">权限与角色</div>
    <button class="btn primary" @click="openCreateRole">新增角色</button>
  </div>

  <div class="grid2">
    <div class="card p">
      <div class="h2">角色</div>
      <table class="tbl">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
            <th>Code</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="r in roles"
            :key="r.id"
            :style="{ background: selectedRoleId === r.id ? 'rgba(138,108,255,0.08)' : '' }"
            @click="selectRole(r.id)"
          >
            <td>{{ r.id }}</td>
            <td>{{ r.name }}</td>
            <td>{{ r.code }}</td>
          </tr>
        </tbody>
      </table>
      <div v-if="!roles.length" class="muted" style="padding: 10px">暂无角色</div>
    </div>

    <div class="card p">
      <div class="h2">权限点</div>
      <div class="muted" style="margin-bottom: 8px">选择左侧角色后勾选权限并保存</div>
      <div v-if="!selectedRoleId" class="muted">请先选择角色</div>
      <div v-else class="permWrap">
        <div v-for="(group, g) in groupedPerms" :key="g" class="permGroup">
          <div class="pgTitle">{{ g }}</div>
          <label v-for="p in group" :key="p.code" class="permItem">
            <input type="checkbox" :value="p.code" v-model="selectedPermCodes" />
            <span class="code">{{ p.code }}</span>
            <span class="muted">{{ p.name }}</span>
          </label>
        </div>
        <div class="row" style="justify-content: flex-end; margin-top: 12px">
          <button class="btn primary" @click="savePerms">保存权限</button>
        </div>
      </div>
    </div>
  </div>

  <div class="card p" style="margin-top: 12px">
    <div class="h2">用户角色分配</div>
    <div class="tableWrap">
      <table class="tbl wide">
        <thead>
          <tr>
            <th>ID</th>
            <th>用户名</th>
            <th>角色</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.id">
            <td>{{ u.id }}</td>
            <td>{{ u.username }}</td>
            <td>{{ roleMap[u.role_id]?.name || '-' }}</td>
            <td>
              <select v-model.number="userRoleEdits[u.id]" style="width: 200px">
                <option :value="0">请选择</option>
                <option v-for="r in roles" :key="r.id" :value="r.id">{{ r.name }}</option>
              </select>
              <button class="btn" style="margin-left: 8px" @click="saveUserRole(u.id)">保存</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>

  <dialog ref="dlgRole" class="dlg">
    <div class="dlgBox">
      <div class="dlgTitle">新增角色</div>
      <div class="grid">
        <div>
          <div class="label">名称 *</div>
          <input v-model="newRole.name" class="input" />
        </div>
        <div>
          <div class="label">Code *</div>
          <input v-model="newRole.code" class="input" placeholder="例如 manager" />
        </div>
        <div style="grid-column: 1 / -1">
          <div class="label">描述</div>
          <input v-model="newRole.description" class="input" />
        </div>
      </div>
      <div class="row" style="justify-content: flex-end; margin-top: 14px">
        <button class="btn" @click="dlgRole.close()">取消</button>
        <button class="btn primary" @click="createRole">保存</button>
      </div>
    </div>
  </dialog>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../services/api'

const roles = ref([])
const perms = ref([])
const users = ref([])
const selectedRoleId = ref(0)
const selectedPermCodes = ref([])
const userRoleEdits = reactive({})

const roleMap = computed(() => {
  const m = {}
  roles.value.forEach((r) => (m[r.id] = r))
  return m
})

const groupedPerms = computed(() => {
  const out = {}
  for (const p of perms.value) {
    const g = p.group || 'default'
    out[g] = out[g] || []
    out[g].push(p)
  }
  return out
})

async function loadAll() {
  const [rs, ps, us] = await Promise.all([api.get('/rbac/roles'), api.get('/rbac/permissions'), api.get('/rbac/users')])
  roles.value = rs || []
  perms.value = ps || []
  users.value = us || []
  users.value.forEach((u) => (userRoleEdits[u.id] = u.role_id || 0))
}

async function selectRole(id) {
  selectedRoleId.value = id
  const codes = await api.get(`/rbac/roles/${id}/permissions`)
  selectedPermCodes.value = codes || []
}

async function savePerms() {
  if (!selectedRoleId.value) return
  await api.put(`/rbac/roles/${selectedRoleId.value}/permissions`, selectedPermCodes.value || [])
  window.alert('保存成功')
}

async function saveUserRole(uid) {
  const role_id = Number(userRoleEdits[uid] || 0)
  if (!role_id) return window.alert('请选择角色')
  await api.put(`/rbac/users/${uid}/role`, { role_id })
  window.alert('保存成功')
  await loadAll()
}

const dlgRole = ref(null)
const newRole = reactive({ name: '', code: '', description: '' })

function openCreateRole() {
  newRole.name = ''
  newRole.code = ''
  newRole.description = ''
  dlgRole.value?.showModal()
}

async function createRole() {
  if (!newRole.name.trim() || !newRole.code.trim()) return window.alert('name/code 不能为空')
  await api.post('/rbac/roles', { ...newRole })
  dlgRole.value?.close()
  await loadAll()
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
.h2 {
  font-weight: 900;
  margin-bottom: 10px;
}
.grid2 {
  display: grid;
  grid-template-columns: 360px 1fr;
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
  min-width: 820px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
  white-space: nowrap;
}
.permWrap {
  max-height: 520px;
  overflow: auto;
  border: 1px dashed rgba(31, 31, 46, 0.16);
  border-radius: 8px;
  padding: 10px;
  background: rgba(255, 255, 255, 0.6);
}
.permGroup {
  margin-bottom: 12px;
}
.pgTitle {
  font-weight: 900;
  margin: 8px 0;
}
.permItem {
  display: flex;
  gap: 10px;
  align-items: center;
  padding: 6px 0;
  border-bottom: 1px dashed rgba(31, 31, 46, 0.08);
}
.code {
  font-weight: 900;
  min-width: 260px;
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
  .grid2 {
    grid-template-columns: 1fr;
  }
  .grid {
    grid-template-columns: 1fr;
  }
  .code {
    min-width: 140px;
  }
}
</style>

