<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">门店看板</view>
      <view class="subtitle">今天也要美美哒</view>
    </view>

    <view class="content">
      <view class="card quick">
        <view class="q-title">快捷入口</view>
        <view class="grid">
          <view class="item" @click="go('/pages/members/list')">
            <view class="icon">会</view>
            <view class="text">会员</view>
          </view>
          <view class="item" @click="go('/pages/services/list')">
            <view class="icon">项</view>
            <view class="text">项目</view>
          </view>
          <view class="item" @click="go('/pages/technicians/list')">
            <view class="icon">师</view>
            <view class="text">技师</view>
          </view>
          <view class="item" @click="go('/pages/appointments/list')">
            <view class="icon">约</view>
            <view class="text">预约</view>
          </view>
          <view class="item" @click="go('/pages/orders/list')">
            <view class="icon">收</view>
            <view class="text">收银</view>
          </view>
          <view class="item" @click="go('/pages/reports/technician_commissions')">
            <view class="icon">报</view>
            <view class="text">报表</view>
          </view>
          <view class="item" @click="go('/pages/commissions/rules')">
            <view class="icon">提</view>
            <view class="text">提成</view>
          </view>
          <view class="item" @click="go('/pages/ledger/list')">
            <view class="icon">账</view>
            <view class="text">台账</view>
          </view>
          <view class="item" @click="go('/pages/shifts/index')">
            <view class="icon">结</view>
            <view class="text">日结</view>
          </view>
          <view class="item" @click="go('/pages/inventory/items')">
            <view class="icon">库</view>
            <view class="text">库存</view>
          </view>
          <view class="item" @click="go('/pages/styles/index')">
            <view class="icon">款</view>
            <view class="text">款式</view>
          </view>
          <view class="item" @click="go('/pages/settings/store')">
            <view class="icon">设</view>
            <view class="text">设置</view>
          </view>
          <view class="item" @click="go('/pages/settings/package_products')">
            <view class="icon">套</view>
            <view class="text">套餐</view>
          </view>
          <view class="item" @click="go('/pages/settings/coupon_templates')">
            <view class="icon">券</view>
            <view class="text">卡券</view>
          </view>
          <view class="item" @click="go('/pages/settings/rules')">
            <view class="icon">规</view>
            <view class="text">规则</view>
          </view>
          <view class="item" @click="go('/pages/settings/rbac')">
            <view class="icon">权</view>
            <view class="text">权限</view>
          </view>
          <view class="item" @click="go('/pages/settings/operation_logs')">
            <view class="icon">志</view>
            <view class="text">日志</view>
          </view>
        </view>
      </view>

      <view class="card stats">
        <view class="q-title">今日经营指标</view>
        <view class="row">
          <view class="s">
            <view class="num">¥{{ cents(overview.orders_income_cents) }}</view>
            <view class="lbl">今日营收</view>
          </view>
          <view class="s">
            <view class="num">{{ overview.orders_count || 0 }}</view>
            <view class="lbl">订单数</view>
          </view>
          <view class="s">
            <view class="num">{{ overview.appointments_count || 0 }}</view>
            <view class="lbl">预约数</view>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../utils/request";

export default {
  data() {
    return {
      overview: {}
    };
  },
  onShow() {
    this.loadOverview();
  },
  methods: {
    go(url) {
      uni.navigateTo({ url });
    },
    cents(v) {
      return ((Number(v || 0)) / 100).toFixed(2);
    },
    async loadOverview() {
      try {
        const today = new Date().toISOString().slice(0, 10);
        this.overview = await request({ url: "/dashboard/overview", data: { date: today } });
      } catch (e) {
        this.overview = {};
      }
    }
  }
};
</script>

<style lang="scss" scoped>
.top {
  padding: 80rpx 40rpx 40rpx;
}
.title {
  font-size: 44rpx;
  font-weight: 800;
}
.subtitle {
  margin-top: 8rpx;
  color: #5b5b6d;
}
.content {
  padding: 30rpx 30rpx 60rpx;
}
.quick,
.stats {
  padding: 30rpx;
  margin-bottom: 24rpx;
}
.q-title {
  font-size: 28rpx;
  font-weight: 700;
  margin-bottom: 20rpx;
}
.grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}
.item {
  width: calc(50% - 8rpx);
  background: #f6f6fb;
  border-radius: 18rpx;
  padding: 22rpx;
}
.icon {
  width: 68rpx;
  height: 68rpx;
  border-radius: 18rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 30rpx;
  font-weight: 900;
  color: #2a2a3c;
  background: linear-gradient(135deg, rgba(255, 77, 141, 0.22), rgba(138, 108, 255, 0.22));
}
.text {
  margin-top: 8rpx;
  font-weight: 700;
  color: #2a2a3c;
}
.row {
  display: flex;
  gap: 16rpx;
}
.s {
  flex: 1;
  background: #f6f6fb;
  border-radius: 18rpx;
  padding: 18rpx;
}
.num {
  font-size: 34rpx;
  font-weight: 800;
}
.lbl {
  margin-top: 6rpx;
  font-size: 24rpx;
  color: rgba(31, 31, 46, 0.6);
}
</style>
