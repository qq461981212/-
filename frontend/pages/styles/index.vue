<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">款式库</view>
      <view class="card filters">
        <picker :range="categories" range-key="name" @change="onPickCategory">
          <view class="pick">{{ pickedCategory ? pickedCategory.name : "全部分类" }}</view>
        </picker>
        <button class="btn-primary btn" @click="goCreate">+ 新增款式</button>
      </view>
      <view class="card filters2">
        <input v-model="keyword" class="input" placeholder="搜索款式名称" />
        <button class="btn-primary btn" @click="loadStyles">查询</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="s in list" :key="s.id" @click="onPick(s)">
        <view class="row">
          <view class="name">{{ s.name }}</view>
          <view class="price">¥ {{ (s.min_price_cents || 0) / 100 }}-{{ (s.max_price_cents || 0) / 100 }}</view>
        </view>
        <view class="meta">
          分类ID {{ s.category_id }} · {{ s.duration_minutes }} 分钟
          <text v-if="!s.is_active" class="off">（停用）</text>
        </view>
      </view>
      <view v-if="!list.length" class="empty">暂无款式</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return {
      pickMode: false,
      categories: [],
      pickedCategory: null,
      keyword: "",
      list: []
    };
  },
  onLoad(q) {
    this.pickMode = q.pick === "1";
  },
  onShow() {
    this.load();
  },
  methods: {
    async load() {
      await this.loadCategories();
      await this.loadStyles();
    },
    async loadCategories() {
      try {
        const rows = await request({ url: "/style_categories", method: "GET" });
        this.categories = (rows || []).filter((x) => x.is_active);
        if (!this.pickedCategory && this.categories.length) this.pickedCategory = this.categories[0];
      } catch (e) {}
    },
    onPickCategory(e) {
      const idx = Number(e.detail.value);
      this.pickedCategory = this.categories[idx] || null;
      this.loadStyles();
    },
    async loadStyles() {
      try {
        const rows = await request({
          url: "/styles",
          method: "GET",
          data: {
            category_id: this.pickedCategory ? this.pickedCategory.id : "",
            keyword: this.keyword
          }
        });
        this.list = rows || [];
      } catch (e) {}
    },
    goCreate() {
      uni.navigateTo({ url: "/pages/styles/edit" });
    },
    goDetail(id) {
      uni.navigateTo({ url: `/pages/styles/detail?id=${id}` });
    },
    onPick(s) {
      if (!this.pickMode) {
        this.goDetail(s.id);
        return;
      }
      const channel = this.getOpenerEventChannel && this.getOpenerEventChannel();
      if (channel && channel.emit) {
        channel.emit("pickStyle", { id: s.id, name: s.name });
      }
      uni.navigateBack();
    }
  }
};
</script>

<style lang="scss" scoped>
.top { padding: 70rpx 30rpx 30rpx; }
.title { font-size: 44rpx; font-weight: 900; padding: 0 10rpx 10rpx; }
.filters, .filters2 { padding: 18rpx; display: flex; align-items: center; gap: 14rpx; margin-bottom: 14rpx; }
.pick { height: 84rpx; padding: 0 22rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; font-weight: 900; flex: 1; }
.input { flex: 1; height: 84rpx; padding: 0 22rpx; border-radius: 16rpx; background: #f6f6fb; }
.btn { height: 84rpx; line-height: 84rpx; padding: 0 22rpx; font-weight: 900; }
.content { padding: 24rpx 24rpx 60rpx; }
.item { padding: 22rpx; margin-bottom: 18rpx; }
.row { display: flex; align-items: center; }
.name { flex: 1; font-size: 30rpx; font-weight: 900; }
.price { font-weight: 900; color: #ff4d8d; }
.meta { margin-top: 8rpx; color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.off { color: #ff4757; }
.empty { text-align: center; margin-top: 40rpx; color: rgba(31,31,46,.55); }
</style>
