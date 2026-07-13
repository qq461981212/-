<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">次卡/套餐商品</view>
      <view class="subtitle">门店配置 · 线下售卖记账</view>
    </view>

    <view class="content">
      <view class="card block">
        <view class="h2">商品列表</view>
        <view class="row" v-for="p in list" :key="p.id" @click="goEdit(p.id)">
          <view class="left">
            <view class="name">{{ p.name }}</view>
            <view class="meta">¥{{ (p.price_cents || 0) / 100 }} · {{ p.total_times + (p.gift_times || 0) }}次 · {{ p.is_active ? "启用" : "停用" }}</view>
          </view>
          <view class="go">编辑</view>
        </view>
        <view v-if="!list.length" class="empty">暂无商品</view>
        <button class="btn-primary btn" @click="goEdit('')">+ 新增商品</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../utils/request";

export default {
  data() {
    return { list: [] };
  },
  onShow() {
    this.load();
  },
  methods: {
    async load() {
      try {
        const rows = await request({ url: "/package_products", method: "GET" });
        this.list = rows || [];
      } catch (e) {}
    },
    goEdit(id) {
      uni.navigateTo({ url: `/pages/settings/package_product_edit?id=${id || ""}` });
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
.row { display: flex; align-items: center; justify-content: space-between; padding: 14rpx 0; }
.left { flex: 1; }
.name { font-weight: 900; }
.meta { margin-top: 6rpx; color: rgba(31,31,46,.6); font-size: 22rpx; font-weight: 800; }
.go { font-weight: 900; color: #8a6cff; }
.btn { margin-top: 18rpx; height: 86rpx; line-height: 86rpx; font-weight: 900; }
.empty { text-align: center; color: rgba(31,31,46,.55); font-weight: 800; margin-top: 10rpx; }
</style>

