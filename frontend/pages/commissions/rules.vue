<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">提成规则</view>
      <view class="subtitle">阶梯可随时调整（按月业绩 · 实付口径）</view>
    </view>

    <view class="content">
      <view class="card item" v-for="r in list" :key="r.id">
        <view class="row">
          <view class="name">{{ r.name }}</view>
          <view class="tag" v-if="r.is_active">启用中</view>
          <view class="tag off" v-else>未启用</view>
        </view>
        <view class="meta">类型：{{ r.type }}</view>
        <view class="btns">
          <button class="btn-outline" @click="goEdit(r.id)">编辑</button>
          <button class="btn-primary btn2" v-if="!r.is_active" @click="activate(r.id)">启用</button>
        </view>
      </view>

      <view class="card create">
        <view class="h2">新增规则（可选）</view>
        <input v-model="newName" class="input" placeholder="规则名称，例如：2026 春季方案" />
        <button class="btn-primary btnCreate" @click="create">新增</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return { list: [], newName: "" };
  },
  onShow() {
    this.load();
  },
  methods: {
    async load() {
      try {
        const rows = await request({ url: "/commission_rules", method: "GET" });
        this.list = rows || [];
      } catch (e) {}
    },
    goEdit(id) {
      uni.navigateTo({ url: `/pages/commissions/rule_edit?id=${id}` });
    },
    async activate(id) {
      try {
        await request({ url: `/commission_rules/${id}/activate`, method: "PUT", data: {} });
        uni.showToast({ title: "已启用", icon: "success" });
        this.load();
      } catch (e) {}
    },
    async create() {
      const name = (this.newName || "").trim();
      if (!name) {
        uni.showToast({ title: "名称不能为空", icon: "none" });
        return;
      }
      // 给一个默认阶梯模板，后续可编辑
      const tiers = [
        { min_amount_cents: 0, rate: 0.2 },
        { min_amount_cents: 10000 * 100, rate: 0.25 },
        { min_amount_cents: 30000 * 100, rate: 0.3 }
      ];
      try {
        const rule = await request({
          url: "/commission_rules",
          method: "POST",
          data: { name, tiers }
        });
        this.newName = "";
        uni.showToast({ title: "已新增", icon: "success" });
        setTimeout(() => this.goEdit(rule.id), 300);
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
.item { padding: 22rpx; margin-bottom: 18rpx; }
.row { display: flex; align-items: center; }
.name { flex: 1; font-size: 30rpx; font-weight: 900; }
.meta { margin-top: 8rpx; color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.tag { font-size: 22rpx; padding: 8rpx 14rpx; border-radius: 999rpx; background: rgba(46,213,115,.14); color: #1e9f56; font-weight: 900; }
.off { background: rgba(255,71,87,.12); color: #ff4757; }
.btns { margin-top: 14rpx; display: flex; gap: 12rpx; }
.btn-outline { flex: 1; height: 84rpx; line-height: 84rpx; border-radius: 999rpx; background: #fff; border: 2rpx solid rgba(31,31,46,.12); font-weight: 900; }
.btn2 { flex: 1; height: 84rpx; line-height: 84rpx; border-radius: 999rpx; font-weight: 900; }
.create { padding: 22rpx; }
.h2 { font-size: 28rpx; font-weight: 900; margin-bottom: 12rpx; }
.input { height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; }
.btnCreate { margin-top: 12rpx; height: 84rpx; line-height: 84rpx; font-weight: 900; }
</style>

