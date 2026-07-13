<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">技师管理</view>
      <view class="actions">
        <button class="btn-primary btn" @click="goAdd">+ 新增技师</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="t in list" :key="t.id">
        <view class="row">
          <view class="avatar">{{ (t.name || '?').slice(0, 1) }}</view>
          <view class="info">
            <view class="name">{{ t.name }}</view>
            <view class="meta">{{ t.phone || '未填写手机号' }}</view>
          </view>
          <view class="tag" v-if="t.is_active">在职</view>
          <view class="tag off" v-else>停用</view>
        </view>
        <view v-if="t.skills" class="skills">技能：{{ t.skills }}</view>
      </view>

      <view v-if="!list.length" class="empty">暂无技师，请先新增</view>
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
      uni.navigateTo({ url: "/pages/technicians/edit" });
    },
    async load() {
      try {
        const rows = await request({ url: "/technicians", method: "GET" });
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
.avatar {
  width: 86rpx;
  height: 86rpx;
  border-radius: 999rpx;
  background: linear-gradient(135deg, rgba(255, 77, 141, 0.25), rgba(138, 108, 255, 0.25));
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 900;
  color: #2a2a3c;
}
.info {
  margin-left: 18rpx;
  flex: 1;
}
.name {
  font-size: 30rpx;
  font-weight: 900;
}
.meta {
  margin-top: 6rpx;
  color: rgba(31, 31, 46, 0.6);
  font-size: 24rpx;
}
.skills {
  margin-top: 10rpx;
  color: rgba(31, 31, 46, 0.65);
  font-size: 24rpx;
}
.tag {
  font-size: 22rpx;
  padding: 8rpx 14rpx;
  border-radius: 999rpx;
  background: rgba(46, 213, 115, 0.14);
  color: #1e9f56;
  font-weight: 800;
}
.off {
  background: rgba(255, 71, 87, 0.12);
  color: #ff4757;
}
.empty {
  text-align: center;
  margin-top: 40rpx;
  color: rgba(31, 31, 46, 0.55);
}
</style>

