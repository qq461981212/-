<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">会员管理</view>
      <view class="search card">
        <input v-model="keyword" class="input" placeholder="搜索手机号/姓名" />
        <button class="btn-primary btn" @click="load">查询</button>
      </view>
      <view class="actions">
        <button class="btn-primary btn2" @click="goAdd">+ 新增会员</button>
        <button class="btn-outline btn2" @click="goLevels">会员等级</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="m in list" :key="m.id" @click="goEdit(m.id)">
        <view class="row">
          <view class="avatar">{{ (m.name || m.phone).slice(0, 1) }}</view>
          <view class="info">
            <view class="name">{{ m.name || "未命名" }}</view>
            <view class="meta">{{ m.phone }} · {{ m.gender || "unknown" }}</view>
          </view>
          <view class="tag" v-if="m.is_active">正常</view>
          <view class="tag off" v-else>停用</view>
        </view>
      </view>

      <view v-if="!list.length" class="empty">暂无数据</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return {
      keyword: "",
      list: []
    };
  },
  onShow() {
    this.load();
  },
  methods: {
    goAdd() {
      uni.navigateTo({ url: "/pages/members/edit" });
    },
    goEdit(id) {
      uni.navigateTo({ url: `/pages/members/edit?id=${id}` });
    },
    goLevels() {
      uni.navigateTo({ url: "/pages/members/levels" });
    },
    async load() {
      try {
        const res = await request({
          url: "/members",
          method: "GET",
          data: { page: 1, page_size: 50, keyword: this.keyword }
        });
        this.list = res.list || [];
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
  font-weight: 800;
  padding: 0 10rpx 18rpx;
}
.search {
  padding: 18rpx;
  display: flex;
  gap: 14rpx;
  align-items: center;
}
.actions {
  margin-top: 16rpx;
  padding: 0 6rpx;
}
.input {
  flex: 1;
  height: 84rpx;
  padding: 0 22rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
}
.btn {
  height: 84rpx;
  line-height: 84rpx;
  padding: 0 30rpx;
  font-weight: 700;
}
.btn2 {
  height: 84rpx;
  line-height: 84rpx;
  font-weight: 800;
}
.btn-outline {
  background: #fff;
  border: 2rpx solid rgba(31, 31, 46, 0.12);
  border-radius: 999rpx;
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
  font-weight: 800;
  color: #2a2a3c;
}
.info {
  margin-left: 18rpx;
  flex: 1;
}
.name {
  font-size: 30rpx;
  font-weight: 800;
}
.meta {
  margin-top: 6rpx;
  color: rgba(31, 31, 46, 0.6);
  font-size: 24rpx;
}
.tag {
  font-size: 22rpx;
  padding: 8rpx 14rpx;
  border-radius: 999rpx;
  background: rgba(46, 213, 115, 0.14);
  color: #1e9f56;
  font-weight: 700;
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
