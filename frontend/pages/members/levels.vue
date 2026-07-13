<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">会员等级</view>
      <view class="actions">
        <button class="btn-primary btn" @click="goCreate">+ 新增等级</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="l in list" :key="l.id" @click="goEdit(l.id)">
        <view class="row">
          <view class="name">{{ l.name }}</view>
          <view class="tag" v-if="l.is_default">默认</view>
        </view>
        <view class="meta">折扣 {{ (l.discount_rate * 100).toFixed(0) }}% · 积分倍率 {{ l.points_rate }}</view>
      </view>
      <view v-if="!list.length" class="empty">暂无等级</view>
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
      uni.navigateTo({ url: "/pages/members/level_edit" });
    },
    goEdit(id) {
      uni.navigateTo({ url: `/pages/members/level_edit?id=${id}` });
    },
    async load() {
      try {
        const rows = await request({ url: "/member_levels", method: "GET" });
        this.list = rows || [];
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.top { padding: 70rpx 30rpx 30rpx; }
.title { font-size: 44rpx; font-weight: 900; padding: 0 10rpx 10rpx; }
.actions { padding: 0 6rpx; }
.btn { height: 84rpx; line-height: 84rpx; font-weight: 900; }
.content { padding: 24rpx 24rpx 60rpx; }
.item { padding: 22rpx; margin-bottom: 18rpx; }
.row { display: flex; align-items: center; }
.name { flex: 1; font-size: 30rpx; font-weight: 900; }
.tag { font-size: 22rpx; padding: 8rpx 14rpx; border-radius: 999rpx; background: rgba(138,108,255,.14); color: #6f55ff; font-weight: 900; }
.meta { margin-top: 8rpx; color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.empty { text-align: center; margin-top: 40rpx; color: rgba(31,31,46,.55); }
</style>

