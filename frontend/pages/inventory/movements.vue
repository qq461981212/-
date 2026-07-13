<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">库存流水</view>
      <view class="card filters">
        <picker mode="date" :value="date" @change="onDateChange">
          <view class="pick">{{ date }}</view>
        </picker>
        <button class="btn-primary btn" @click="goCreate">+ 记录</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="m in list" :key="m.id">
        <view class="row">
          <view class="name">{{ m.reason }} · {{ m.type }}</view>
          <view class="qty" :class="{ out: m.qty_delta < 0 }">{{ m.qty_delta }}</view>
        </view>
        <view class="meta">
          {{ fmtDT(m.occurred_at) }} · {{ m.before_qty }} → {{ m.after_qty }}
          <text v-if="m.note"> · {{ m.note }}</text>
        </view>
      </view>
      <view v-if="!list.length" class="empty">暂无流水</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    const d = new Date();
    const date = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
    return { itemId: "", date, list: [] };
  },
  onLoad(q) {
    this.itemId = q.item_id || "";
  },
  onShow() {
    this.load();
  },
  methods: {
    onDateChange(e) {
      this.date = e.detail.value;
      this.load();
    },
    goCreate() {
      uni.navigateTo({ url: `/pages/inventory/movement_create?item_id=${this.itemId}` });
    },
    fmtDT(rfc3339) {
      if (!rfc3339) return "";
      return rfc3339.slice(0, 16).replace("T", " ");
    },
    async load() {
      try {
        const rows = await request({
          url: "/inventory/movements",
          method: "GET",
          data: { item_id: this.itemId, date: this.date }
        });
        this.list = rows || [];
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
.name { flex: 1; font-size: 28rpx; font-weight: 900; }
.qty { font-weight: 900; color: #2ed573; }
.qty.out { color: #ff4757; }
.meta { margin-top: 8rpx; color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.empty { text-align: center; margin-top: 40rpx; color: rgba(31,31,46,.55); }
</style>

