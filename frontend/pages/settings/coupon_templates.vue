<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">卡券模板</view>
      <view class="subtitle">门店配置 · 发券后会员可在开单抵扣</view>
    </view>

    <view class="content">
      <view class="card block">
        <view class="h2">模板列表</view>
        <view class="row" v-for="t in list" :key="t.id" @click="goEdit(t.id)">
          <view class="left">
            <view class="name">{{ t.name }}</view>
            <view class="meta">{{ desc(t) }} · {{ t.is_active ? "启用" : "停用" }}</view>
          </view>
          <view class="go">编辑</view>
        </view>
        <view v-if="!list.length" class="empty">暂无模板</view>
        <button class="btn-primary btn" @click="goEdit('')">+ 新增模板</button>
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
    desc(t) {
      if (!t) return "";
      if (t.type === "amount") return `立减¥${(t.amount_cents || 0) / 100}`;
      if (t.type === "discount") return `${Math.round((t.discount_rate || 0) * 100)}折`;
      return t.type || "";
    },
    async load() {
      try {
        const rows = await request({ url: "/coupon_templates", method: "GET" });
        this.list = rows || [];
      } catch (e) {}
    },
    goEdit(id) {
      uni.navigateTo({ url: `/pages/settings/coupon_template_edit?id=${id || ""}` });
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

