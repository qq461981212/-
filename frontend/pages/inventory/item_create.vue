<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">新增物品</view>

        <view class="label">类型 *</view>
        <view class="seg">
          <view class="seg-item" :class="{ on: type === 'material' }" @click="type = 'material'">耗材</view>
          <view class="seg-item" :class="{ on: type === 'product' }" @click="type = 'product'">商品</view>
        </view>

        <view class="label mt">名称 *</view>
        <input v-model="name" class="input" placeholder="例如：胶水/卸甲水/睫毛" />

        <view class="label mt">分类</view>
        <input v-model="category" class="input" placeholder="例如：美睫耗材" />

        <view class="label mt">单位</view>
        <input v-model="unit" class="input" placeholder="例如：瓶/支/盒/ml" />

        <view class="label mt">条码（可选）</view>
        <input v-model="barcode" class="input" placeholder="扫码出入库可用" />

        <view class="label mt">成本价（元）</view>
        <input v-model="costYuan" class="input" type="digit" placeholder="例如：20" />

        <view class="label mt">售价（元，仅商品可用）</view>
        <input v-model="saleYuan" class="input" type="digit" placeholder="例如：99" />

        <view class="label mt">预警库存</view>
        <input v-model.number="warnStockQty" class="input" type="number" placeholder="例如：5" />

        <view class="label mt">初始库存</view>
        <input v-model.number="stockQty" class="input" type="number" placeholder="例如：10" />

        <button class="btn-primary btn" @click="submit">创建</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return {
      type: "material",
      name: "",
      category: "",
      unit: "件",
      barcode: "",
      costYuan: "",
      saleYuan: "",
      warnStockQty: 0,
      stockQty: 0
    };
  },
  methods: {
    async submit() {
      if (!this.name.trim()) {
        uni.showToast({ title: "名称不能为空", icon: "none" });
        return;
      }
      try {
        await request({
          url: "/inventory/items",
          method: "POST",
          data: {
            type: this.type,
            name: this.name,
            category: this.category,
            unit: this.unit,
            barcode: this.barcode,
            cost_cents: Math.round(Number(this.costYuan || 0) * 100),
            sale_price_cents: Math.round(Number(this.saleYuan || 0) * 100),
            warn_stock_qty: Number(this.warnStockQty || 0),
            stock_qty: Number(this.stockQty || 0)
          }
        });
        uni.showToast({ title: "创建成功", icon: "success" });
        setTimeout(() => uni.navigateBack(), 400);
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.wrap { padding: 70rpx 30rpx 60rpx; }
.form { padding: 34rpx; }
.h1 { font-size: 38rpx; font-weight: 900; margin-bottom: 18rpx; }
.label { font-size: 26rpx; color: #5b5b6d; }
.mt { margin-top: 22rpx; }
.input { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; }
.btn { margin-top: 30rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
.seg { margin-top: 12rpx; display: flex; gap: 12rpx; }
.seg-item { flex: 1; height: 76rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; justify-content: center; font-weight: 900; color: rgba(31,31,46,.7); }
.seg-item.on { background: linear-gradient(135deg, rgba(255,77,141,.22), rgba(138,108,255,.22)); color: #2a2a3c; }
</style>

