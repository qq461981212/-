<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">预约管理</view>

      <view class="card filters">
        <picker mode="date" :value="date" @change="onDateChange">
          <view class="pick">{{ date }}</view>
        </picker>
        <button class="btn-primary btn" @click="goCreate">+ 创建预约</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="a in list" :key="a.id" @click="goDetail(a.id)">
        <view class="row">
          <view class="name">
            {{ a.member_id ? '会员预约' : '散客预约' }}
            <text class="status">· {{ a.status }}</text>
          </view>
          <view class="time">{{ fmtHM(a.start_at) }}-{{ fmtHM(a.end_at) }}</view>
        </view>
        <view class="meta">
          技师ID {{ a.technician_id }}
          <text v-if="a.deposit_cents > 0"> · 定金 ¥{{ a.deposit_cents / 100 }}</text>
        </view>
      </view>

      <view v-if="!list.length" class="empty">当天暂无预约</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    const d = new Date();
    const date = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
    return { date, list: [] };
  },
  onShow() {
    this.load();
  },
  methods: {
    onDateChange(e) {
      this.date = e.detail.value;
      this.load();
    },
    goCreate() {
      uni.navigateTo({ url: `/pages/appointments/create?date=${this.date}` });
    },
    goDetail(id) {
      uni.navigateTo({ url: `/pages/appointments/detail?id=${id}` });
    },
    fmtHM(rfc3339) {
      // 直接截取 HH:mm（后端存的是 RFC3339 字符串）
      if (!rfc3339) return "";
      const idx = rfc3339.indexOf("T");
      if (idx < 0) return "";
      return rfc3339.slice(idx + 1, idx + 6);
    },
    async load() {
      try {
        const rows = await request({
          url: "/appointments",
          method: "GET",
          data: { date: this.date }
        });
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
.filters {
  padding: 18rpx;
  display: flex;
  align-items: center;
  gap: 14rpx;
}
.pick {
  height: 84rpx;
  padding: 0 22rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
  display: flex;
  align-items: center;
  font-weight: 800;
}
.btn {
  height: 84rpx;
  line-height: 84rpx;
  padding: 0 26rpx;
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
  flex: 1;
  font-size: 30rpx;
  font-weight: 900;
}
.status {
  color: rgba(31, 31, 46, 0.55);
  font-weight: 800;
  margin-left: 8rpx;
  font-size: 24rpx;
}
.time {
  font-weight: 900;
  color: #8a6cff;
}
.meta {
  margin-top: 8rpx;
  color: rgba(31, 31, 46, 0.6);
  font-size: 24rpx;
}
.empty {
  text-align: center;
  margin-top: 40rpx;
  color: rgba(31, 31, 46, 0.55);
}
</style>
