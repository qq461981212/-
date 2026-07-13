<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">库存 / 耗材</view>
      <view class="tabs">
        <view class="tab" :class="{ on: type === '' }" @click="switchType('')">全部</view>
        <view class="tab" :class="{ on: type === 'material' }" @click="switchType('material')">耗材</view>
        <view class="tab" :class="{ on: type === 'product' }" @click="switchType('product')">商品</view>
      </view>
      <view class="card filters">
        <input v-model="keyword" class="input" placeholder="搜索名称/条码" />
        <button class="btn-primary btn" @click="load">查询</button>
      </view>
      <view class="actions">
        <button class="btn-primary btn2" @click="goCreate">+ 新增物品</button>
      </view>
    </view>

    <view class="content">
      <view class="card item" v-for="it in list" :key="it.id">
        <view class="row">
          <view class="name">{{ it.name }}</view>
          <view class="qty" :class="{ warn: it.warn_stock_qty > 0 && it.stock_qty <= it.warn_stock_qty }">
            {{ it.stock_qty }} {{ it.unit }}
          </view>
        </view>
        <view class="meta">
          {{ it.type }} · {{ it.category || '未分类' }}
          <text v-if="it.barcode"> · {{ it.barcode }}</text>
        </view>
        <view class="btns">
          <button class="btn-outline" @click="goMovements(it.id)">流水</button>
          <button class="btn-primary btn3" @click="goMove(it.id)">出入库</button>
        </view>
      </view>

      <view v-if="!list.length" class="empty">暂无物品</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return { type: "", keyword: "", list: [] };
  },
  onShow() {
    this.load();
  },
  methods: {
    switchType(t) {
      this.type = t;
      this.load();
    },
    goCreate() {
      uni.navigateTo({ url: "/pages/inventory/item_create" });
    },
    goMovements(id) {
      uni.navigateTo({ url: `/pages/inventory/movements?item_id=${id}` });
    },
    goMove(id) {
      uni.navigateTo({ url: `/pages/inventory/movement_create?item_id=${id}` });
    },
    async load() {
      try {
        const rows = await request({
          url: "/inventory/items",
          method: "GET",
          data: { type: this.type, keyword: this.keyword }
        });
        this.list = rows || [];
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.top { padding: 70rpx 30rpx 30rpx; }
.title { font-size: 44rpx; font-weight: 900; padding: 0 10rpx 10rpx; }
.tabs { display: flex; gap: 12rpx; padding: 0 6rpx 14rpx; }
.tab { flex: 1; height: 70rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; justify-content: center; font-weight: 900; color: rgba(31,31,46,.7); font-size: 24rpx; }
.tab.on { background: linear-gradient(135deg, rgba(255,77,141,.22), rgba(138,108,255,.22)); color: #2a2a3c; }
.filters { padding: 18rpx; display: flex; align-items: center; gap: 14rpx; }
.input { flex: 1; height: 84rpx; padding: 0 22rpx; border-radius: 16rpx; background: #f6f6fb; }
.btn { height: 84rpx; line-height: 84rpx; padding: 0 26rpx; font-weight: 900; }
.actions { margin-top: 14rpx; padding: 0 6rpx; }
.btn2 { height: 84rpx; line-height: 84rpx; font-weight: 900; }
.content { padding: 24rpx 24rpx 60rpx; }
.item { padding: 22rpx; margin-bottom: 18rpx; }
.row { display: flex; align-items: center; }
.name { flex: 1; font-size: 30rpx; font-weight: 900; }
.qty { font-weight: 900; color: #2a2a3c; }
.qty.warn { color: #ff4757; }
.meta { margin-top: 8rpx; color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.btns { margin-top: 14rpx; display: flex; gap: 12rpx; }
.btn-outline { flex: 1; height: 84rpx; line-height: 84rpx; border-radius: 999rpx; background: #fff; border: 2rpx solid rgba(31,31,46,.12); font-weight: 900; }
.btn3 { flex: 1; height: 84rpx; line-height: 84rpx; border-radius: 999rpx; font-weight: 900; }
.empty { text-align: center; margin-top: 40rpx; color: rgba(31,31,46,.55); }
</style>

