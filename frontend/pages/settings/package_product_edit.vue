<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">{{ id ? "编辑商品" : "新增商品" }}</view>

        <view class="label">名称 *</view>
        <input v-model="form.name" class="input" placeholder="例如：美睫10次卡" />

        <view class="label mt">售价（元）</view>
        <input v-model="priceYuan" class="input" type="digit" placeholder="例如：999" />

        <view class="label mt">次数 *</view>
        <input v-model.number="form.total_times" class="input" type="number" placeholder="例如：10" />

        <view class="label mt">赠送次数</view>
        <input v-model.number="form.gift_times" class="input" type="number" placeholder="例如：1" />

        <view class="label mt">有效期天数（0=不限）</view>
        <input v-model.number="form.valid_days" class="input" type="number" placeholder="例如：365" />

        <view class="label mt">限制服务项目（可选）</view>
        <picker :range="servicePicker" range-key="name" @change="onPickService">
          <view class="pick">{{ serviceLabel }}</view>
        </picker>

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
      priceYuan: "0",
      services: [],
      pickedServiceIndex: 0,
      form: {
        name: "",
        service_item_id: null,
        total_times: 10,
        price_cents: 0,
        gift_times: 0,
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
        const rows = await request({ url: "/package_products", method: "GET" });
        const row = (rows || []).find((x) => String(x.id) === String(this.id));
        if (!row) return;
        this.form = { ...this.form, ...(row || {}) };
        this.priceYuan = String((this.form.price_cents || 0) / 100);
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
      if (!this.form.total_times || this.form.total_times <= 0) {
        uni.showToast({ title: "次数必须大于0", icon: "none" });
        return;
      }
      this.form.price_cents = Math.round(Number(this.priceYuan || 0) * 100);
      try {
        if (!this.id) {
          await request({ url: "/package_products", method: "POST", data: this.form });
        } else {
          await request({ url: `/package_products/${this.id}`, method: "PUT", data: this.form });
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
</style>

