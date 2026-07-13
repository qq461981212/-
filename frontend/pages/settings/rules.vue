<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">规则配置</view>
        <view class="hint">用于门店端统一行为（折扣/抹零/定金/退款）。</view>

        <view class="label mt">折扣/改价</view>
        <view class="row">
          <view class="k">允许手动优惠</view>
          <switch :checked="form.allow_manual_discount" @change="(e) => (form.allow_manual_discount = e.detail.value)" />
        </view>

        <view class="label mt">抹零规则</view>
        <view class="seg">
          <view class="seg-item" :class="{ on: form.rounding_rule === 'none' }" @click="form.rounding_rule = 'none'">不抹零</view>
          <view class="seg-item" :class="{ on: form.rounding_rule === 'floor_jiao' }" @click="form.rounding_rule = 'floor_jiao'">抹到角</view>
          <view class="seg-item" :class="{ on: form.rounding_rule === 'floor_yuan' }" @click="form.rounding_rule = 'floor_yuan'">抹到元</view>
        </view>
        <view class="seg2">
          <view class="seg-item" :class="{ on: form.rounding_rule === 'round_yuan' }" @click="form.rounding_rule = 'round_yuan'">四舍五入到元</view>
        </view>

        <view class="label mt">定金规则</view>
        <view class="row">
          <view class="k">启用定金</view>
          <switch :checked="form.deposit_enabled" @change="(e) => (form.deposit_enabled = e.detail.value)" />
        </view>
        <view class="label">默认定金（元）</view>
        <input v-model="depositYuan" class="input" type="digit" placeholder="例如：50" />

        <view class="label mt">退款规则（占位）</view>
        <view class="row">
          <view class="k">启用退款</view>
          <switch :checked="form.refund_enabled" @change="(e) => (form.refund_enabled = e.detail.value)" />
        </view>
        <view class="label">退款手续费比例（%）</view>
        <input v-model="refundFeePercent" class="input" type="digit" placeholder="例如：5（表示 5%）" />
        <view class="label">退款最大天数（0=不限）</view>
        <input v-model.number="form.refund_max_days" class="input" type="number" placeholder="例如：7" />

        <button class="btn-primary btn" @click="save">保存</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../utils/request";

export default {
  data() {
    return {
      form: {
        allow_manual_discount: true,
        rounding_rule: "none",
        deposit_enabled: false,
        default_deposit_cents: 0,
        default_deposit_rate: 0,
        refund_enabled: false,
        refund_fee_rate: 0,
        refund_max_days: 0
      },
      depositYuan: "0",
      refundFeePercent: "0"
    };
  },
  onShow() {
    this.load();
  },
  methods: {
    async load() {
      try {
        const data = await request({ url: "/settings/rules", method: "GET" });
        this.form = { ...this.form, ...(data || {}) };
        this.depositYuan = String((this.form.default_deposit_cents || 0) / 100);
        this.refundFeePercent = String(((this.form.refund_fee_rate || 0) * 100).toFixed(2)).replace(/\.00$/, "");
      } catch (e) {}
    },
    async save() {
      this.form.default_deposit_cents = Math.round(Number(this.depositYuan || 0) * 100);
      this.form.refund_fee_rate = Number(this.refundFeePercent || 0) / 100;
      try {
        await request({ url: "/settings/rules", method: "PUT", data: this.form });
        uni.showToast({ title: "保存成功", icon: "success" });
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.wrap { padding: 70rpx 30rpx 60rpx; }
.form { padding: 34rpx; }
.h1 { font-size: 38rpx; font-weight: 900; margin-bottom: 10rpx; }
.hint { color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.label { margin-top: 18rpx; font-size: 26rpx; color: #5b5b6d; }
.mt { margin-top: 24rpx; }
.input { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; }
.row { margin-top: 12rpx; display: flex; align-items: center; justify-content: space-between; }
.k { font-weight: 900; color: rgba(31,31,46,.75); }
.seg { margin-top: 12rpx; display: flex; gap: 12rpx; }
.seg2 { margin-top: 12rpx; }
.seg-item { flex: 1; height: 76rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; justify-content: center; font-weight: 900; color: rgba(31,31,46,.7); font-size: 24rpx; }
.seg-item.on { background: linear-gradient(135deg, rgba(255,77,141,.22), rgba(138,108,255,.22)); color: #2a2a3c; }
.btn { margin-top: 30rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
</style>

