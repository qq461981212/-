<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card box">
        <view class="h1">会员充值（线下记账）</view>

        <view class="meta" v-if="member">
          <view class="mname">{{ member.name || "未命名" }} · {{ member.phone }}</view>
          <view class="mline">
            可用余额：<text class="strong">¥ {{ availableYuan }}</text>
            （含赠送 ¥ {{ giftYuan }}）
          </view>
          <view class="mline">积分：{{ points }}</view>
        </view>

        <view class="label mt">实收金额（元） *</view>
        <input v-model="payYuan" class="input" type="digit" placeholder="例如 200" />

        <view class="label mt">赠送金额（元）</view>
        <input v-model="giftYuanInput" class="input" type="digit" placeholder="例如 20（可不填）" />

        <view class="label mt">收款方式</view>
        <picker :range="payMethods" range-key="label" @change="onPickPayMethod">
          <view class="pick">{{ payMethodLabel }}</view>
        </picker>

        <view class="label mt">备注</view>
        <textarea v-model="note" class="textarea" placeholder="例如：开卡充值/活动赠送" />

        <button class="btn-primary btn" @click="submit">确认充值</button>
      </view>

      <view class="card box mt2">
        <view class="h2">充值记录</view>
        <view v-if="rechargeList.length">
          <view class="row" v-for="r in rechargeList" :key="r.id">
            <view class="left">
              <view class="t">¥{{ (r.pay_cents || 0) / 100 }} <text class="sub" v-if="(r.gift_cents||0)>0">+赠送¥{{ r.gift_cents/100 }}</text></view>
              <view class="s">{{ (r.paid_at || r.created_at || '').slice(0, 19).replace('T', ' ') }}</view>
            </view>
            <view class="right">{{ methodLabel(r.payment_method) }}</view>
          </view>
        </view>
        <view v-else class="empty">暂无充值记录</view>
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
      member: null,
      wallet: { balance_cents: 0, gift_cents: 0 },
      points: 0,

      payYuan: "",
      giftYuanInput: "",
      note: "",

      payMethods: [
        { label: "现金", value: "cash" },
        { label: "微信", value: "wechat" },
        { label: "支付宝", value: "alipay" },
        { label: "银行卡", value: "bank" },
        { label: "其他", value: "other" }
      ],
      paymentMethod: "cash",

      rechargeList: []
    };
  },
  onLoad(query) {
    this.id = query.id || "";
  },
  computed: {
    availableCents() {
      const w = this.wallet || {};
      return Number(w.balance_cents || 0) + Number(w.gift_cents || 0);
    },
    availableYuan() {
      return (this.availableCents / 100).toFixed(2);
    },
    giftYuan() {
      return ((this.wallet.gift_cents || 0) / 100).toFixed(2);
    },
    payMethodLabel() {
      const m = this.payMethods.find((x) => x.value === this.paymentMethod);
      return m ? m.label : "现金";
    }
  },
  onShow() {
    if (!this.id) return;
    this.loadAll();
  },
  methods: {
    methodLabel(v) {
      const m = (this.payMethods || []).find((x) => x.value === v);
      return m ? m.label : v || "-";
    },
    onPickPayMethod(e) {
      const idx = Number(e.detail.value);
      this.paymentMethod = (this.payMethods[idx] || {}).value || "cash";
    },
    async loadAll() {
      try {
        const [memberRes, walletRes, pointsRes, rechargeRes] = await Promise.all([
          request({ url: `/members/${this.id}`, method: "GET" }),
          request({ url: `/members/${this.id}/wallet`, method: "GET" }),
          request({ url: `/members/${this.id}/points`, method: "GET" }),
          request({ url: `/members/${this.id}/recharge_orders`, method: "GET", data: { page: 1, page_size: 20 } })
        ]);
        this.member = memberRes.member || null;
        this.wallet = walletRes || { balance_cents: 0, gift_cents: 0 };
        this.points = (pointsRes && pointsRes.points) || 0;
        this.rechargeList = (rechargeRes && rechargeRes.list) || [];
      } catch (e) {}
    },
    async submit() {
      const pay = Number(this.payYuan || 0);
      if (!pay || pay <= 0) {
        uni.showToast({ title: "请输入实收金额", icon: "none" });
        return;
      }
      const gift = Number(this.giftYuanInput || 0);
      const payCents = Math.round(pay * 100);
      const giftCents = Math.max(0, Math.round(gift * 100));

      try {
        await request({
          url: `/members/${this.id}/recharge_orders`,
          method: "POST",
          data: {
            pay_cents: payCents,
            gift_cents: giftCents,
            payment_method: this.paymentMethod,
            note: this.note
          }
        });
        uni.showToast({ title: "充值成功", icon: "success" });
        this.payYuan = "";
        this.giftYuanInput = "";
        this.note = "";
        // 刷新余额与记录
        setTimeout(() => this.loadAll(), 350);
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.wrap { padding: 70rpx 30rpx 60rpx; }
.box { padding: 34rpx; }
.h1 { font-size: 38rpx; font-weight: 900; }
.h2 { font-size: 30rpx; font-weight: 900; }
.meta { margin-top: 14rpx; color: rgba(31,31,46,.75); }
.mname { font-weight: 900; }
.mline { margin-top: 8rpx; font-weight: 800; font-size: 24rpx; }
.strong { color: #8a6cff; }

.label { font-size: 26rpx; color: #5b5b6d; }
.mt { margin-top: 22rpx; }
.mt2 { margin-top: 18rpx; }
.input { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; }
.pick { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; font-weight: 900; }
.textarea { margin-top: 12rpx; padding: 18rpx 22rpx; border-radius: 16rpx; background: #f6f6fb; min-height: 140rpx; }
.btn { margin-top: 26rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }

.row { padding: 18rpx 0; display: flex; justify-content: space-between; border-bottom: 2rpx solid rgba(31,31,46,.06); }
.left { flex: 1; }
.t { font-weight: 900; }
.sub { margin-left: 10rpx; color: rgba(31,31,46,.55); font-weight: 800; font-size: 22rpx; }
.s { margin-top: 6rpx; color: rgba(31,31,46,.55); font-size: 22rpx; font-weight: 800; }
.right { width: 120rpx; text-align: right; font-weight: 900; color: rgba(31,31,46,.7); }
.empty { margin-top: 14rpx; color: rgba(31,31,46,.55); font-weight: 800; text-align: center; }
</style>

