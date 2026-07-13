<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">收银订单</view>
      <view class="actions">
        <button class="btn-primary btn" @click="goCreate">+ 开单</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="o in list" :key="o.id" @click="goDetail(o.id)">
        <view class="row">
          <view class="name">订单 #{{ o.id }}</view>
          <view class="money">¥ {{ (o.pay_cents || 0) / 100 }}</view>
        </view>
        <view class="meta">
          {{ o.member_id ? ('会员ID ' + o.member_id) : ('散客 ' + o.guest_phone) }}
          · {{ o.payment_method }} · {{ o.status }}
        </view>
      </view>
      <view v-if="!list.length" class="empty">暂无订单</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return { list: [] };
  },
  onShow() {
    this.load();
  },
  methods: {
    goCreate() {
      uni.navigateTo({ url: "/pages/orders/create" });
    },
    goDetail(id) {
      uni.navigateTo({ url: `/pages/orders/detail?id=${id}` });
    },
    async load() {
      try {
        const rows = await request({ url: "/orders", method: "GET" });
        this.list = rows || [];
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.top {
  padding: 70rpx 30rpx 30rpx;
}
.title {
  font-size: 44rpx;
  font-weight: 900;
  padding: 0 10rpx 10rpx;
}
.actions {
  padding: 0 6rpx;
}
.btn {
  height: 84rpx;
  line-height: 84rpx;
  font-weight: 800;
}
.content {
  padding: 24rpx 24rpx 60rpx;
}
.item {
  padding: 22rpx;
  margin-bottom: 18rpx;
}
.row {
  display: flex;
  align-items: center;
}
.name {
  flex: 1;
  font-size: 30rpx;
  font-weight: 900;
}
.money {
  font-weight: 900;
  color: #ff4d8d;
}
.meta {
  margin-top: 8rpx;
  color: rgba(31, 31, 46, 0.6);
  font-size: 24rpx;
  font-weight: 800;
}
.empty {
  text-align: center;
  margin-top: 40rpx;
  color: rgba(31, 31, 46, 0.55);
}
</style>

