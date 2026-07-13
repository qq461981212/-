<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form" v-if="rule">
        <view class="h1">编辑提成规则</view>
        <view class="label">规则名称</view>
        <input v-model="ruleName" class="input" placeholder="请输入规则名称" />

        <view class="label mt">阶梯（按月业绩实付金额）</view>
        <view class="tiers card2">
          <view class="tier" v-for="(t, idx) in tiers" :key="idx">
            <view class="tierRow">
              <view class="k">起始(元)</view>
              <input v-model="t.minYuan" class="tinput" type="digit" placeholder="0" />
              <view class="k">比例(%)</view>
              <input v-model="t.ratePercent" class="tinput" type="digit" placeholder="20" />
              <button class="del" @click="removeTier(idx)">删</button>
            </view>
          </view>
          <button class="btn-outline add" @click="addTier">+ 新增档位</button>
        </view>

        <button class="btn-primary btn" @click="save">保存</button>
      </view>
      <view v-else class="card form">
        <view class="empty">加载中...</view>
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
      rule: null,
      ruleName: "",
      tiers: [] // { minYuan, ratePercent }
    };
  },
  onLoad(q) {
    this.id = q.id || "";
    this.load();
  },
  methods: {
    async load() {
      if (!this.id) return;
      try {
        const data = await request({ url: `/commission_rules/${this.id}`, method: "GET" });
        this.rule = data.rule;
        this.ruleName = this.rule.name;
        const rows = data.tiers || [];
        this.tiers = rows.map((x) => ({
          minYuan: String((x.min_amount_cents || 0) / 100),
          ratePercent: String(((x.rate || 0) * 100).toFixed(2)).replace(/\.00$/, "")
        }));
        if (!this.tiers.length) this.addTier();
      } catch (e) {}
    },
    addTier() {
      this.tiers.push({ minYuan: "0", ratePercent: "0" });
    },
    removeTier(idx) {
      this.tiers.splice(idx, 1);
      if (!this.tiers.length) this.addTier();
    },
    async save() {
      const name = (this.ruleName || "").trim();
      if (!name) {
        uni.showToast({ title: "名称不能为空", icon: "none" });
        return;
      }
      // 组装 tiers：min 元 -> 分，percent -> rate
      const tiers = this.tiers
        .map((t) => ({
          min_amount_cents: Math.round(Number(t.minYuan || 0) * 100),
          rate: Number(t.ratePercent || 0) / 100
        }))
        .sort((a, b) => a.min_amount_cents - b.min_amount_cents);

      try {
        await request({
          url: `/commission_rules/${this.id}`,
          method: "PUT",
          data: { name, tiers }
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
.card2 { margin-top: 12rpx; background: #fff; border-radius: 20rpx; padding: 12rpx; box-shadow: 0 12rpx 36rpx rgba(31,31,46,.06); }
.tier { padding: 12rpx 0; }
.tierRow { display: flex; align-items: center; gap: 10rpx; }
.k { font-size: 22rpx; color: rgba(31,31,46,.6); font-weight: 900; }
.tinput { width: 140rpx; height: 70rpx; border-radius: 14rpx; background: #f6f6fb; padding: 0 16rpx; font-weight: 900; }
.del { height: 70rpx; line-height: 70rpx; padding: 0 18rpx; border-radius: 14rpx; background: rgba(255,71,87,.12); color: #ff4757; font-weight: 900; }
.add { margin-top: 12rpx; height: 78rpx; line-height: 78rpx; border-radius: 999rpx; background: #fff; border: 2rpx solid rgba(31,31,46,.12); font-weight: 900; }
.btn { margin-top: 20rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
.empty { text-align: center; color: rgba(31,31,46,.55); }
</style>

