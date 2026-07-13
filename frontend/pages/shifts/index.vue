<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">日结 / 交班</view>
      <view class="card filters">
        <picker mode="date" :value="date" @change="onDateChange">
          <view class="pick">{{ date }}</view>
        </picker>
        <button class="btn-primary btn" @click="load">刷新</button>
      </view>
    </view>

    <view class="content">
      <view class="card block" v-if="summary">
        <view class="h2">当日汇总</view>
        <view class="row"><view class="k">订单实付合计</view><view class="v">¥ {{ (summary.orders_income_cents || 0) / 100 }}</view></view>
        <view class="row"><view class="k">台账收入</view><view class="v">¥ {{ (summary.ledger_income_cents || 0) / 100 }}</view></view>
        <view class="row"><view class="k">台账支出</view><view class="v">¥ {{ (summary.ledger_expense_cents || 0) / 100 }}</view></view>
        <view class="row"><view class="k">现金订单收入</view><view class="v">¥ {{ (summary.cash_orders_income_cents || 0) / 100 }}</view></view>
        <view class="row"><view class="k">现金台账收入</view><view class="v">¥ {{ (summary.cash_ledger_income_cents || 0) / 100 }}</view></view>
        <view class="row"><view class="k">现金台账支出</view><view class="v">¥ {{ (summary.cash_ledger_expense_cents || 0) / 100 }}</view></view>
      </view>

      <view class="card block" v-if="shift">
        <view class="h2">交班状态</view>
        <view class="row"><view class="k">状态</view><view class="v">{{ shift.status }}</view></view>
        <view class="row"><view class="k">开班现金</view><view class="v">¥ {{ (shift.opening_cash_cents || 0) / 100 }}</view></view>
        <view class="row" v-if="shift.status === 'closed'">
          <view class="k">应有现金</view><view class="v">¥ {{ (shift.expected_cash_cents || 0) / 100 }}</view>
        </view>
        <view class="row" v-if="shift.status === 'closed'">
          <view class="k">实盘现金</view><view class="v">¥ {{ (shift.closing_cash_cents || 0) / 100 }}</view>
        </view>
        <view class="row" v-if="shift.status === 'closed'">
          <view class="k">差额</view>
          <view class="v" :class="{ diff: shift.cash_diff_cents !== 0 }">¥ {{ (shift.cash_diff_cents || 0) / 100 }}</view>
        </view>
      </view>

      <view class="card block" v-else>
        <view class="h2">开班</view>
        <view class="label">开班现金（元）</view>
        <input v-model="openingYuan" class="input" type="digit" placeholder="例如：500" />
        <view class="label mt">备注</view>
        <input v-model="note" class="input" placeholder="可不填" />
        <button class="btn-primary btnBig" @click="openShift">确认开班</button>
      </view>

      <view class="card block" v-if="shift && shift.status === 'open'">
        <view class="h2">交班</view>
        <view class="label">实盘现金（元）</view>
        <input v-model="closingYuan" class="input" type="digit" placeholder="例如：800" />
        <view class="hint">
          应有现金 = 开班现金 + 现金订单收入 + 现金台账收入 - 现金台账支出
        </view>
        <button class="btn-danger btnBig" @click="closeShift">确认交班</button>
      </view>

      <view v-if="!summary" class="empty">加载中...</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    const d = new Date();
    const date = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
    return {
      date,
      shift: null,
      summary: null,
      openingYuan: "",
      closingYuan: "",
      note: ""
    };
  },
  onShow() {
    this.load();
  },
  methods: {
    onDateChange(e) {
      this.date = e.detail.value;
      this.shift = null;
      this.summary = null;
      this.load();
    },
    async load() {
      try {
        const data = await request({ url: "/shifts/current", method: "GET", data: { date: this.date } });
        this.shift = data.shift || null;
        this.summary = data.summary || null;
      } catch (e) {}
    },
    async openShift() {
      const openingCashCents = Math.round(Number(this.openingYuan || 0) * 100);
      if (openingCashCents < 0) {
        uni.showToast({ title: "金额不正确", icon: "none" });
        return;
      }
      try {
        await request({
          url: "/shifts/open",
          method: "POST",
          data: { date: this.date, opening_cash_cents: openingCashCents, note: this.note }
        });
        uni.showToast({ title: "开班成功", icon: "success" });
        this.openingYuan = "";
        this.load();
      } catch (e) {}
    },
    async closeShift() {
      const closingCashCents = Math.round(Number(this.closingYuan || 0) * 100);
      if (closingCashCents < 0) {
        uni.showToast({ title: "金额不正确", icon: "none" });
        return;
      }
      try {
        await request({
          url: "/shifts/close",
          method: "POST",
          data: { date: this.date, closing_cash_cents: closingCashCents, note: this.note }
        });
        uni.showToast({ title: "交班成功", icon: "success" });
        this.closingYuan = "";
        this.load();
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.top { padding: 70rpx 30rpx 30rpx; }
.title { font-size: 44rpx; font-weight: 900; padding: 0 10rpx 10rpx; }
.filters { padding: 18rpx; display: flex; align-items: center; gap: 14rpx; }
.pick { height: 84rpx; padding: 0 22rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; font-weight: 900; }
.btn { height: 84rpx; line-height: 84rpx; padding: 0 26rpx; font-weight: 900; }
.content { padding: 24rpx 24rpx 60rpx; }
.block { padding: 22rpx; margin-bottom: 18rpx; }
.h2 { font-size: 28rpx; font-weight: 900; margin-bottom: 12rpx; }
.row { display: flex; padding: 10rpx 0; }
.k { width: 220rpx; color: rgba(31,31,46,.6); font-weight: 800; }
.v { flex: 1; text-align: right; font-weight: 900; }
.v.diff { color: #ff4757; }
.label { font-size: 26rpx; color: #5b5b6d; }
.mt { margin-top: 22rpx; }
.input { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; }
.btnBig { margin-top: 14rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
.btn-danger { background: rgba(255,71,87,.12); color: #ff4757; border-radius: 999rpx; }
.hint { margin-top: 12rpx; color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.empty { text-align: center; margin-top: 40rpx; color: rgba(31,31,46,.55); }
</style>

