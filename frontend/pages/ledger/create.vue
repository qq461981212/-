<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">录入台账（{{ type === 'income' ? '收入' : '支出' }}）</view>

        <view class="label">分类 *</view>
        <picker :range="categories" range-key="name" @change="onPickCategory">
          <view class="pick">{{ pickedCategory ? pickedCategory.name : "请选择分类" }}</view>
        </picker>

        <view class="label mt">金额（元）*</view>
        <input v-model="amountYuan" class="input" type="digit" placeholder="例如：199" />

        <view class="label mt">支付方式</view>
        <picker :range="payMethods" range-key="label" @change="onPickPayMethod">
          <view class="pick">{{ payMethodLabel }}</view>
        </picker>

        <view class="label mt">发生日期</view>
        <picker mode="date" :value="date" @change="(e) => (date = e.detail.value)">
          <view class="pick">{{ date }}</view>
        </picker>

        <view class="label mt">发生时间</view>
        <picker mode="time" :value="time" @change="(e) => (time = e.detail.value)">
          <view class="pick">{{ time }}</view>
        </picker>

        <view class="label mt">备注</view>
        <textarea v-model="note" class="textarea" placeholder="例如：采购胶水/水电费等" />

        <button class="btn-primary btn" @click="submit">保存</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";
import { parseLocalDateTime, toRFC3339Local } from "../../../utils/datetime";

export default {
  data() {
    const d = new Date();
    const date = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
    const time = `${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;
    return {
      type: "income",
      categories: [],
      pickedCategory: null,
      amountYuan: "",
      payMethods: [
        { label: "现金", value: "cash" },
        { label: "微信", value: "wechat" },
        { label: "支付宝", value: "alipay" },
        { label: "银行卡", value: "bank" },
        { label: "其他", value: "other" }
      ],
      paymentMethod: "cash",
      date,
      time,
      note: ""
    };
  },
  computed: {
    payMethodLabel() {
      const m = this.payMethods.find((x) => x.value === this.paymentMethod);
      return m ? m.label : "现金";
    }
  },
  onLoad(q) {
    if (q.type) this.type = q.type;
    if (q.date) this.date = q.date;
    this.loadCategories();
  },
  methods: {
    async loadCategories() {
      try {
        const rows = await request({ url: "/ledger/categories", method: "GET", data: { type: this.type } });
        this.categories = (rows || []).filter((x) => x.is_active);
        if (this.categories.length) {
          this.pickedCategory = this.categories[0];
        }
      } catch (e) {}
    },
    onPickCategory(e) {
      const idx = Number(e.detail.value);
      this.pickedCategory = this.categories[idx] || null;
    },
    onPickPayMethod(e) {
      const idx = Number(e.detail.value);
      this.paymentMethod = (this.payMethods[idx] || {}).value || "cash";
    },
    async submit() {
      if (!this.pickedCategory) {
        uni.showToast({ title: "请选择分类", icon: "none" });
        return;
      }
      const amountCents = Math.round(Number(this.amountYuan || 0) * 100);
      if (amountCents <= 0) {
        uni.showToast({ title: "金额必须大于 0", icon: "none" });
        return;
      }
      const dt = parseLocalDateTime(this.date, this.time);
      if (!dt) {
        uni.showToast({ title: "时间不正确", icon: "none" });
        return;
      }

      try {
        await request({
          url: "/ledger/entries",
          method: "POST",
          data: {
            type: this.type,
            category_id: this.pickedCategory.id,
            amount_cents: amountCents,
            payment_method: this.paymentMethod,
            occurred_at: toRFC3339Local(dt),
            note: this.note
          }
        });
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
.textarea { margin-top: 12rpx; padding: 18rpx 22rpx; border-radius: 16rpx; background: #f6f6fb; min-height: 160rpx; }
.btn { margin-top: 30rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
</style>

