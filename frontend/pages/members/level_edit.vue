<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">{{ id ? "编辑等级" : "新增等级" }}</view>

        <view class="label">名称 *</view>
        <input v-model="form.name" class="input" placeholder="例如：VIP" />

        <view class="label mt">折扣（%）</view>
        <input v-model="discountPercent" class="input" type="digit" placeholder="例如：90（表示9折）" />

        <view class="label mt">积分倍率</view>
        <input v-model="pointsRate" class="input" type="digit" placeholder="例如：1" />

        <view class="label mt">设为默认</view>
        <switch :checked="form.is_default" @change="(e) => (form.is_default = e.detail.value)" />

        <view class="label mt">启用</view>
        <switch :checked="form.is_active" @change="(e) => (form.is_active = e.detail.value)" />

        <button class="btn-primary btn" @click="save">{{ id ? "保存" : "创建" }}</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return {
      id: "",
      form: { name: "", discount_rate: 1, points_rate: 0, is_default: false, is_active: true },
      discountPercent: "100",
      pointsRate: "0"
    };
  },
  onLoad(q) {
    this.id = q.id || "";
    if (this.id) this.load();
  },
  methods: {
    async load() {
      const rows = await request({ url: "/member_levels", method: "GET" });
      const m = (rows || []).find((x) => String(x.id) === String(this.id));
      if (!m) return;
      this.form = { ...this.form, ...m };
      this.discountPercent = String((this.form.discount_rate || 1) * 100);
      this.pointsRate = String(this.form.points_rate || 0);
    },
    async save() {
      if (!this.form.name.trim()) {
        uni.showToast({ title: "名称不能为空", icon: "none" });
        return;
      }
      this.form.discount_rate = Math.max(0.01, Math.min(1, Number(this.discountPercent || 100) / 100));
      this.form.points_rate = Number(this.pointsRate || 0);
      try {
        if (!this.id) {
          await request({ url: "/member_levels", method: "POST", data: this.form });
          uni.showToast({ title: "创建成功", icon: "success" });
          setTimeout(() => uni.navigateBack(), 400);
          return;
        }
        await request({ url: `/member_levels/${this.id}`, method: "PUT", data: this.form });
        uni.showToast({ title: "保存成功", icon: "success" });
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
</style>

