<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">项目管理</view>
      <view class="actions">
        <button class="btn-primary btn" @click="goAdd">+ 新增项目</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="s in list" :key="s.id">
        <view class="row">
          <view class="name">{{ s.name }}</view>
          <view class="price">¥ {{ (s.price_cents || 0) / 100 }}</view>
        </view>
        <view class="meta">
          {{ s.duration_minutes }} 分钟 · 分类ID {{ s.category_id }}
          <text v-if="!s.is_active" class="off">（停用）</text>
        </view>
        <view class="btns">
          <button class="btn-outline" @click="goMaterials(s.id)">耗材配置</button>
        </view>
      </view>

      <view v-if="!list.length" class="empty">暂无项目，请先新增</view>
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
    goAdd() {
      uni.navigateTo({ url: "/pages/services/edit" });
    },
    goMaterials(id) {
      uni.navigateTo({ url: `/pages/services/materials?service_item_id=${id}` });
    },
    async load() {
      try {
        const rows = await request({ url: "/services/items", method: "GET" });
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
  font-size: 30rpx;
  font-weight: 900;
  flex: 1;
}
.price {
  font-weight: 900;
  color: #ff4d8d;
}
.meta {
  margin-top: 8rpx;
  color: rgba(31, 31, 46, 0.6);
  font-size: 24rpx;
}
.btns {
  margin-top: 14rpx;
}
.btn-outline {
  height: 76rpx;
  line-height: 76rpx;
  border-radius: 999rpx;
  background: #fff;
  border: 2rpx solid rgba(31, 31, 46, 0.12);
  font-weight: 900;
  font-size: 26rpx;
}
.off {
  color: #ff4757;
}
.empty {
  text-align: center;
  margin-top: 40rpx;
  color: rgba(31, 31, 46, 0.55);
}
</style>
