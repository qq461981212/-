<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">台账</view>
      <view class="tabs">
        <view class="tab" :class="{ on: type === 'income' }" @click="switchType('income')">收入</view>
        <view class="tab" :class="{ on: type === 'expense' }" @click="switchType('expense')">支出</view>
      </view>
      <view class="card filters">
        <picker mode="date" :value="date" @change="onDateChange">
          <view class="pick">{{ date }}</view>
        </picker>
        <button class="btn-primary btn" @click="goCreate">+ 录入</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="e in list" :key="e.id">
        <view class="row">
          <view class="name">{{ categoryName(e.category_id) }}</view>
          <view class="money" :class="{ exp: type === 'expense' }">
            {{ type === 'expense' ? '-' : '+' }}¥ {{ (e.amount_cents || 0) / 100 }}
          </view>
        </view>
        <view class="meta">
          {{ fmtHM(e.occurred_at) }} · {{ e.payment_method }} <text v-if="e.note">· {{ e.note }}</text>
        </view>
      </view>

      <view v-if="!list.length" class="empty">暂无记录</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    const d = new Date();
    const date = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
    return { type: "income", date, list: [], categories: [] };
  },
  onShow() {
    this.loadAll();
  },
  methods: {
    switchType(t) {
      this.type = t;
      this.loadAll();
    },
    onDateChange(e) {
      this.date = e.detail.value;
      this.loadAll();
    },
    goCreate() {
      uni.navigateTo({ url: `/pages/ledger/create?type=${this.type}&date=${this.date}` });
    },
    fmtHM(rfc3339) {
      if (!rfc3339) return "";
      const idx = rfc3339.indexOf("T");
      if (idx < 0) return "";
      return rfc3339.slice(idx + 1, idx + 6);
    },
    categoryName(id) {
      const c = (this.categories || []).find((x) => x.id === id);
      return c ? c.name : `分类ID ${id}`;
    },
    async loadAll() {
      try {
        const [cats, res] = await Promise.all([
          request({ url: "/ledger/categories", method: "GET", data: { type: this.type } }),
          request({ url: "/ledger/entries", method: "GET", data: { type: this.type, date: this.date, page: 1, page_size: 100 } })
        ]);
        this.categories = cats || [];
        this.list = (res.list || []);
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.top { padding: 70rpx 30rpx 30rpx; }
.title { font-size: 44rpx; font-weight: 900; padding: 0 10rpx 10rpx; }
.tabs { display: flex; gap: 12rpx; padding: 0 6rpx 14rpx; }
.tab { flex: 1; height: 76rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; justify-content: center; font-weight: 900; color: rgba(31,31,46,.7); }
.tab.on { background: linear-gradient(135deg, rgba(255,77,141,.22), rgba(138,108,255,.22)); color: #2a2a3c; }
.filters { padding: 18rpx; display: flex; align-items: center; gap: 14rpx; }
.pick { height: 84rpx; padding: 0 22rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; font-weight: 900; }
.btn { height: 84rpx; line-height: 84rpx; padding: 0 26rpx; font-weight: 900; }
.content { padding: 24rpx 24rpx 60rpx; }
.item { padding: 22rpx; margin-bottom: 18rpx; }
.row { display: flex; align-items: center; }
.name { flex: 1; font-size: 30rpx; font-weight: 900; }
.money { font-weight: 900; color: #2ed573; }
.money.exp { color: #ff4757; }
.meta { margin-top: 8rpx; color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.empty { text-align: center; margin-top: 40rpx; color: rgba(31,31,46,.55); }
</style>

