<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">款式详情</view>
      <view v-if="style" class="subtitle">{{ style.name }}</view>
    </view>

    <view class="content" v-if="style">
      <view class="card block">
        <view class="row"><view class="k">分类ID</view><view class="v">{{ style.category_id }}</view></view>
        <view class="row"><view class="k">价格区间</view><view class="v">¥ {{ (style.min_price_cents||0)/100 }}-{{ (style.max_price_cents||0)/100 }}</view></view>
        <view class="row"><view class="k">时长</view><view class="v">{{ style.duration_minutes }} 分钟</view></view>
        <view class="row" v-if="style.description"><view class="k">描述</view><view class="v">{{ style.description }}</view></view>
      </view>

      <view class="card block">
        <view class="h2">图片</view>
        <view class="grid">
          <image
            v-for="img in images"
            :key="img.id"
            class="thumb"
            :src="img.url"
            mode="aspectFill"
            @click="preview(img.url)"
          ></image>
        </view>
        <view v-if="!images.length" class="empty2">暂无图片</view>
      </view>

      <view class="card block">
        <view class="h2">标签</view>
        <view class="tags">
          <view class="tag" v-for="t in tags" :key="t.id">{{ t.name }}</view>
        </view>
        <view v-if="!tags.length" class="empty2">暂无标签</view>
      </view>

      <view class="btns">
        <button class="btn-primary btn" @click="goEdit">编辑</button>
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
    return { id: "", style: null, images: [], tags: [] };
  },
  onLoad(q) {
    this.id = q.id || "";
    this.load();
  },
  methods: {
    preview(url) {
      const urls = (this.images || []).map((x) => x.url).filter(Boolean);
      uni.previewImage({ urls, current: url });
    },
    goEdit() {
      uni.navigateTo({ url: `/pages/styles/edit?id=${this.id}` });
    },
    async load() {
      if (!this.id) return;
      try {
        const data = await request({ url: `/styles/${this.id}`, method: "GET" });
        this.style = data.style;
        this.images = data.images || [];
        this.tags = data.tags || [];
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
.grid { display: flex; flex-wrap: wrap; gap: 12rpx; }
.thumb { width: 210rpx; height: 210rpx; border-radius: 18rpx; background: #f6f6fb; }
.tags { display: flex; flex-wrap: wrap; gap: 10rpx; }
.tag { padding: 10rpx 14rpx; border-radius: 999rpx; background: rgba(138,108,255,.14); color: #6f55ff; font-weight: 900; font-size: 22rpx; }
.btns { margin-top: 12rpx; }
.btn { height: 92rpx; line-height: 92rpx; font-weight: 900; }
.empty { text-align: center; margin-top: 60rpx; color: rgba(31,31,46,.55); }
.empty2 { color: rgba(31,31,46,.55); }
</style>
