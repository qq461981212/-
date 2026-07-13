<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">出入库 / 盘点</view>

        <view class="label">操作类型</view>
        <view class="seg">
          <view class="seg-item" :class="{ on: type === 'in' }" @click="type = 'in'">入库</view>
          <view class="seg-item" :class="{ on: type === 'out' }" @click="type = 'out'">领用/出库</view>
          <view class="seg-item" :class="{ on: type === 'adjust' }" @click="type = 'adjust'">盘点调整</view>
        </view>

        <view class="label mt">原因</view>
        <picker :range="reasons" range-key="label" @change="onPickReason">
          <view class="pick">{{ reasonLabel }}</view>
        </picker>

        <view class="label mt">数量（{{ type === 'out' ? '填写正数，系统会出库' : '正数入库/负数调整' }}）</view>
        <input v-model.number="qty" class="input" type="number" placeholder="例如：5" />

        <view class="label mt">备注</view>
        <input v-model="note" class="input" placeholder="例如：采购入库/服务领用" />

        <button class="btn-primary btn" @click="submit">提交</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";
import { toRFC3339Local } from "../../../utils/datetime";

export default {
  data() {
    return {
      itemId: "",
      type: "in",
      reasons: [
        { label: "采购入库", value: "purchase" },
        { label: "服务领用", value: "consume" },
        { label: "盘点调整", value: "adjust" }
      ],
      reason: "purchase",
      qty: 0,
      note: ""
    };
  },
  computed: {
    reasonLabel() {
      const r = this.reasons.find((x) => x.value === this.reason);
      return r ? r.label : "采购入库";
    }
  },
  onLoad(q) {
    this.itemId = q.item_id || "";
  },
  methods: {
    onPickReason(e) {
      const idx = Number(e.detail.value);
      this.reason = (this.reasons[idx] || {}).value || "purchase";
    },
    async submit() {
      if (!this.itemId) {
        uni.showToast({ title: "缺少 item_id", icon: "none" });
        return;
      }
      const qty = Number(this.qty || 0);
      if (!qty) {
        uni.showToast({ title: "数量不能为 0", icon: "none" });
        return;
      }

      // 约定：出库输入正数，后端需要负数 qty_delta
      let delta = qty;
      if (this.type === "out") delta = -Math.abs(qty);
      if (this.type === "in") delta = Math.abs(qty);
      if (this.type === "adjust") delta = qty; // 可正可负

      try {
        await request({
          url: "/inventory/movements",
          method: "POST",
          data: {
            item_id: Number(this.itemId),
            type: this.type,
            reason: this.reason,
            qty_delta: delta,
            occurred_at: toRFC3339Local(new Date()),
            note: this.note
          }
        });
        uni.showToast({ title: "操作成功", icon: "success" });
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
.pick { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; font-weight: 900; }
.btn { margin-top: 30rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
.seg { margin-top: 12rpx; display: flex; gap: 12rpx; }
.seg-item { flex: 1; height: 76rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; justify-content: center; font-weight: 900; color: rgba(31,31,46,.7); font-size: 24rpx; }
.seg-item.on { background: linear-gradient(135deg, rgba(255,77,141,.22), rgba(138,108,255,.22)); color: #2a2a3c; }
</style>

