<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">操作日志</view>
      <view class="card filters">
        <picker mode="date" :value="date" @change="onDateChange">
          <view class="pick">{{ date }}</view>
        </picker>
        <input v-model="keyword" class="input" placeholder="搜索 path / 内容" />
        <button class="btn-primary btn" @click="load">查询</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="l in list" :key="l.id">
        <view class="row">
          <view class="name">{{ l.method }} {{ l.path }}</view>
          <view class="code" :class="{ bad: l.status_code >= 400 }">{{ l.status_code }}</view>
        </view>
        <view class="meta">用户 {{ l.user_id }} · {{ l.role_code }} · {{ fmtDT(l.occurred_at) }}</view>
        <view v-if="l.request_body" class="body">{{ l.request_body }}</view>
      </view>

      <view v-if="!list.length" class="empty">暂无日志</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../utils/request";

export default {
  data() {
    const d = new Date();
    const date = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
    return { date, keyword: "", list: [] };
  },
  onShow() {
    this.load();
  },
  methods: {
    onDateChange(e) {
      this.date = e.detail.value;
      this.load();
    },
    fmtDT(rfc3339) {
      if (!rfc3339) return "";
      return rfc3339.slice(0, 19).replace("T", " ");
    },
    async load() {
      try {
        const data = await request({
          url: "/operation_logs",
          method: "GET",
          data: { date: this.date, keyword: this.keyword, page: 1, page_size: 100 }
        });
        this.list = data.list || [];
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.top { padding: 70rpx 30rpx 30rpx; }
.title { font-size: 44rpx; font-weight: 900; padding: 0 10rpx 10rpx; }
.filters { padding: 18rpx; display: flex; align-items: center; gap: 12rpx; }
.pick { height: 84rpx; padding: 0 22rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; font-weight: 900; }
.input { flex: 1; height: 84rpx; padding: 0 22rpx; border-radius: 16rpx; background: #f6f6fb; }
.btn { height: 84rpx; line-height: 84rpx; padding: 0 22rpx; font-weight: 900; }
.content { padding: 24rpx 24rpx 60rpx; }
.item { padding: 22rpx; margin-bottom: 18rpx; }
.row { display: flex; align-items: center; }
.name { flex: 1; font-weight: 900; }
.code { font-weight: 900; color: #2ed573; }
.code.bad { color: #ff4757; }
.meta { margin-top: 8rpx; color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.body { margin-top: 10rpx; color: rgba(31,31,46,.8); font-size: 22rpx; font-weight: 800; white-space: pre-wrap; word-break: break-all; }
.empty { text-align: center; margin-top: 40rpx; color: rgba(31,31,46,.55); }
</style>

