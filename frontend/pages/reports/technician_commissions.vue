<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">技师业绩/提成</view>
      <view class="card filters">
        <picker mode="date" :value="datePick" fields="month" @change="onMonthChange">
          <view class="pick">{{ month }}</view>
        </picker>
        <button class="btn-primary btn" @click="load">刷新</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="r in list" :key="r.technician_id">
        <view class="row">
          <view class="name">{{ r.technician_name }}</view>
          <view class="money">¥ {{ (r.pay_cents || 0) / 100 }}</view>
        </view>
        <view class="meta">
          订单数 {{ r.order_count }} · 提成 ¥ {{ (r.commission_cents || 0) / 100 }}
        </view>
      </view>
      <view v-if="!list.length" class="empty">暂无数据</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    const d = new Date();
    const month = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`;
    return {
      month,
      datePick: `${month}-01`,
      list: []
    };
  },
  onShow() {
    this.load();
  },
  methods: {
    onMonthChange(e) {
      const v = e.detail.value; // YYYY-MM
      this.month = v;
      this.datePick = `${v}-01`;
      this.load();
    },
    async load() {
      try {
        const data = await request({
          url: "/reports/technician_commissions",
          method: "GET",
          data: { month: this.month }
        });
        this.list = (data.list || []).sort((a, b) => (b.pay_cents || 0) - (a.pay_cents || 0));
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.top { padding: 70rpx 30rpx 30rpx; }
.title { font-size: 44rpx; font-weight: 900; padding: 0 10rpx 10rpx; }
.filters { padding: 18rpx; display: flex; align-items: center; gap: 14rpx; }
.pick { height: 84rpx; padding: 0 22rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; font-weight: 900; }
.btn { height: 84rpx; line-height: 84rpx; padding: 0 26rpx; font-weight: 900; }
.content { padding: 24rpx 24rpx 60rpx; }
.item { padding: 22rpx; margin-bottom: 18rpx; }
.row { display: flex; align-items: center; }
.name { flex: 1; font-size: 30rpx; font-weight: 900; }
.money { font-weight: 900; color: #8a6cff; }
.meta { margin-top: 8rpx; color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.empty { text-align: center; margin-top: 40rpx; color: rgba(31,31,46,.55); }
</style>

