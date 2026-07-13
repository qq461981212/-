<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">订单详情</view>
      <view v-if="order" class="subtitle">订单 #{{ order.id }} · ¥ {{ (order.pay_cents || 0) / 100 }}</view>
    </view>

    <view class="content" v-if="order">
      <view class="card block">
        <view class="row"><view class="k">状态</view><view class="v">{{ order.status }}</view></view>
        <view class="row"><view class="k">支付方式</view><view class="v">{{ order.payment_method }}</view></view>
        <view class="row">
          <view class="k">客户</view>
          <view class="v">{{ order.member_id ? ('会员ID ' + order.member_id) : (order.guest_phone + ' ' + order.guest_name) }}</view>
        </view>
        <view class="row"><view class="k">原价合计</view><view class="v">¥ {{ (order.total_cents || 0) / 100 }}</view></view>
        <view class="row"><view class="k">优惠</view><view class="v">¥ {{ (order.discount_cents || 0) / 100 }}</view></view>
        <view class="row"><view class="k">实付</view><view class="v strong">¥ {{ (order.pay_cents || 0) / 100 }}</view></view>
        <view class="row" v-if="order.note"><view class="k">备注</view><view class="v">{{ order.note }}</view></view>
      </view>

      <view class="card block">
        <view class="h2">明细</view>
        <view class="it" v-for="it in items" :key="it.id">
          <view class="itName">{{ serviceItemName(it.service_item_id) }}</view>
          <view class="itMeta">¥ {{ (it.subtotal_cents || 0) / 100 }}</view>
        </view>
      </view>
    </view>
    <view v-else class="content">
      <view class="empty">加载中...</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return { id: "", order: null, items: [], serviceItems: [] };
  },
  onLoad(q) {
    this.id = q.id || "";
    this.load();
  },
  methods: {
    serviceItemName(id) {
      const s = (this.serviceItems || []).find((x) => x.id === id);
      return s ? s.name : `项目ID ${id}`;
    },
    async load() {
      if (!this.id) return;
      try {
        const data = await request({ url: `/orders/${this.id}`, method: "GET" });
        this.order = data.order;
        this.items = data.items || [];
        this.serviceItems = data.service_items || [];
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.top { padding: 70rpx 30rpx 26rpx; }
.title { font-size: 44rpx; font-weight: 900; padding: 0 10rpx 6rpx; }
.subtitle { padding: 0 10rpx; color: rgba(31,31,46,.6); font-weight: 800; }
.content { padding: 24rpx 24rpx 60rpx; }
.block { padding: 22rpx; margin-bottom: 18rpx; }
.h2 { font-size: 28rpx; font-weight: 900; margin-bottom: 12rpx; }
.row { display: flex; padding: 10rpx 0; }
.k { width: 160rpx; color: rgba(31,31,46,.6); font-weight: 800; }
.v { flex: 1; font-weight: 900; }
.v.strong { color: #8a6cff; }
.it { display: flex; padding: 12rpx 0; }
.itName { flex: 1; font-weight: 900; }
.itMeta { color: rgba(31,31,46,.6); font-weight: 900; }
.empty { text-align: center; margin-top: 60rpx; color: rgba(31,31,46,.55); }
</style>

