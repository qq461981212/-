<template>
  <div class="topbar">
    <div class="h">卡券模板</div>
    <RouterLink class="btn primary" to="/settings/coupons/new">新增模板</RouterLink>
  </div>

  <section class="guidePanel">
    <div class="guideIcon">
      <TicketPercent :size="20" />
    </div>
    <div class="guideBody">
      <h2 class="guideTitle">这里管理“卡券长什么样、能怎么用”</h2>
      <div class="guideText">
        模板不是顾客已经领到的券，而是发券时使用的规则。先建模板，之后才能给会员发放或在活动中使用。
      </div>
      <div class="guideSteps">
        <div class="guideStep">
          <strong>立减券</strong>
          <span>直接减金额，例如满 100 减 20。</span>
        </div>
        <div class="guideStep">
          <strong>折扣券</strong>
          <span>按比例打折，例如 0.9 表示 9 折。</span>
        </div>
        <div class="guideStep">
          <strong>适用范围</strong>
          <span>可以全店可用，也可以只限制某些项目。</span>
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
            <th>面额/折扣</th>
            <th>最低消费</th>
            <th>范围</th>
            <th>有效期(天)</th>
            <th>启用</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="t in list" :key="t.id">
            <td>{{ t.id }}</td>
            <td>{{ t.name }}</td>
            <td>{{ t.type }}</td>
            <td>
              <span v-if="t.type === 'amount'">¥{{ (t.amount_cents || 0) / 100 }}</span>
              <span v-else>{{ Math.round((t.discount_rate || 0) * 100) }}折</span>
            </td>
            <td>¥{{ (t.min_spend_cents || 0) / 100 }}</td>
            <td>
              <span v-if="t.service_item_id">单项目</span>
              <span v-else-if="t.include_service_item_ids">白名单</span>
              <span v-else-if="t.exclude_service_item_ids">黑名单</span>
              <span v-else>全店</span>
            </td>
            <td>{{ t.valid_days || 0 }}</td>
            <td>{{ t.is_active ? '是' : '否' }}</td>
            <td><RouterLink class="btn" :to="`/settings/coupons/${t.id}`">编辑</RouterLink></td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!list.length" class="muted" style="padding: 12px">暂无模板</div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { TicketPercent } from '@lucide/vue'
import { api } from '../../services/api'

const list = ref([])
async function load() {
  list.value = (await api.get('/coupon_templates')) || []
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
  min-width: 920px;
}
.tbl th,
.tbl td {
  border-bottom: 1px solid rgba(31, 31, 46, 0.08);
  padding: 10px 8px;
  text-align: left;
  white-space: nowrap;
}
</style>
