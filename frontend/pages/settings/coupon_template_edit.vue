<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">{{ id ? "编辑卡券模板" : "新增卡券模板" }}</view>

        <view class="label">名称 *</view>
        <input v-model="form.name" class="input" placeholder="例如：新客立减20" />

        <view class="label mt">类型</view>
        <view class="seg">
          <view class="seg-item" :class="{ on: form.type === 'amount' }" @click="form.type = 'amount'">立减</view>
          <view class="seg-item" :class="{ on: form.type === 'discount' }" @click="form.type = 'discount'">折扣</view>
        </view>

        <view v-if="form.type === 'amount'">
          <view class="label mt">立减金额（元） *</view>
          <input v-model="amountYuan" class="input" type="digit" placeholder="例如：20" />
        </view>
        <view v-else>
          <view class="label mt">折扣（例如 0.9 表示9折） *</view>
          <input v-model="discountRateText" class="input" type="digit" placeholder="例如：0.9" />
        </view>

        <view class="label mt">最低消费（元，0=不限）</view>
        <input v-model="minSpendYuan" class="input" type="digit" placeholder="例如：100" />

        <view class="label mt">限制服务项目（可选）</view>
        <picker :range="servicePicker" range-key="name" @change="onPickService">
          <view class="pick">{{ serviceLabel }}</view>
        </picker>

        <view class="label mt">有效期天数（0=不限）</view>
        <input v-model.number="form.valid_days" class="input" type="number" placeholder="例如：30" />

        <view class="label mt">启用</view>
        <switch :checked="form.is_active" @change="(e) => (form.is_active = e.detail.value)" />

        <view class="label mt">备注</view>
        <textarea v-model="form.note" class="textarea" placeholder="可不填" />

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
      id: "",
      services: [],
      pickedServiceIndex: 0,
      amountYuan: "0",
      discountRateText: "0.9",
      minSpendYuan: "0",
      form: {
        name: "",
        type: "amount",
        amount_cents: 0,
        discount_rate: 0,
        min_spend_cents: 0,
        service_item_id: null,
        valid_days: 0,
        is_active: true,
        note: ""
      }
    };
  },
  computed: {
    servicePicker() {
      return [{ id: 0, name: "不限制（全店通用）" }].concat(this.services || []);
    },
    serviceLabel() {
      const s = this.servicePicker[this.pickedServiceIndex] || this.servicePicker[0];
      return s ? s.name : "不限制（全店通用）";
    }
  },
  onLoad(q) {
    this.id = q.id || "";
  },
  onShow() {
    this.loadServices().then(() => {
      if (this.id) this.loadDetail();
    });
  },
  methods: {
    async loadServices() {
      try {
        const items = await request({ url: "/services/items", method: "GET" });
        this.services = (items || []).filter((x) => x.is_active);
      } catch (e) {}
    },
    onPickService(e) {
      const idx = Number(e.detail.value);
      this.pickedServiceIndex = idx;
      const s = this.servicePicker[idx];
      this.form.service_item_id = s && s.id ? s.id : null;
    },
    async loadDetail() {
      try {
        const rows = await request({ url: "/coupon_templates", method: "GET" });
        const row = (rows || []).find((x) => String(x.id) === String(this.id));
        if (!row) return;
        this.form = { ...this.form, ...(row || {}) };
        this.amountYuan = String((this.form.amount_cents || 0) / 100);
        this.discountRateText = String(this.form.discount_rate || 0.9);
        this.minSpendYuan = String((this.form.min_spend_cents || 0) / 100);
        const sid = this.form.service_item_id || 0;
        const idx = this.servicePicker.findIndex((x) => x.id === sid);
        this.pickedServiceIndex = idx >= 0 ? idx : 0;
      } catch (e) {}
    },
    async save() {
      if (!this.form.name.trim()) {
        uni.showToast({ title: "名称不能为空", icon: "none" });
        return;
      }
      this.form.min_spend_cents = Math.round(Number(this.minSpendYuan || 0) * 100);
      if (this.form.type === "amount") {
        this.form.amount_cents = Math.round(Number(this.amountYuan || 0) * 100);
        this.form.discount_rate = 0;
        if (this.form.amount_cents <= 0) {
          uni.showToast({ title: "立减金额必须大于0", icon: "none" });
          return;
        }
      } else {
        this.form.discount_rate = Number(this.discountRateText || 0);
        this.form.amount_cents = 0;
        if (!(this.form.discount_rate > 0 && this.form.discount_rate < 1)) {
          uni.showToast({ title: "折扣需在0~1之间", icon: "none" });
          return;
        }
      }
      try {
        if (!this.id) {
          await request({ url: "/coupon_templates", method: "POST", data: this.form });
        } else {
          await request({ url: `/coupon_templates/${this.id}`, method: "PUT", data: this.form });
        }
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
.pick { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; font-weight: 900; }
.textarea { margin-top: 12rpx; padding: 18rpx 22rpx; border-radius: 16rpx; background: #f6f6fb; min-height: 140rpx; }
.btn { margin-top: 26rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
.seg { margin-top: 12rpx; display: flex; gap: 12rpx; }
.seg-item { flex: 1; height: 76rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; justify-content: center; font-weight: 900; color: rgba(31,31,46,.7); }
.seg-item.on { background: linear-gradient(135deg, rgba(255,77,141,.22), rgba(138,108,255,.22)); color: #2a2a3c; }
</style>

