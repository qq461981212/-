<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card box">
        <view class="h1">会员资产</view>
        <view v-if="member" class="meta">
          <view class="mname">{{ member.name || "未命名" }} · {{ member.phone }}</view>
          <view class="mline">可用余额：¥ {{ availableYuan }}（含赠送 ¥ {{ giftYuan }}）</view>
          <view class="mline">积分：{{ points }}</view>
        </view>
      </view>

      <view class="card box mt2">
        <view class="h2">卡券</view>
        <view class="actions">
          <button class="btn-primary btnSm" @click="issueCoupon">发放卡券</button>
        </view>
        <view v-if="coupons.length">
          <view class="row" v-for="c in coupons" :key="c.id">
            <view class="left">
              <view class="t">
                {{ (templates[c.template_id] || {}).name || ("券#" + c.id) }}
                <text class="tag" :class="{ used: c.status !== 'unused' }">{{ c.status }}</text>
              </view>
              <view class="s">
                {{ couponDesc(templates[c.template_id]) }}
                <text v-if="c.expires_at"> · 到期 {{ (c.expires_at || '').slice(0, 10) }}</text>
              </view>
            </view>
            <view class="right">
              <button v-if="c.status === 'unused'" class="btn-outline btnXs" @click="voidCoupon(c)">作废</button>
            </view>
          </view>
        </view>
        <view v-else class="empty">暂无卡券</view>
      </view>

      <view class="card box mt2">
        <view class="h2">次卡/套餐</view>
        <view class="actions">
          <button class="btn-primary btnSm" @click="buyPackage">购买次卡/套餐</button>
        </view>
        <view v-if="packages.length">
          <view class="row" v-for="p in packages" :key="p.id">
            <view class="left">
              <view class="t">
                {{ (products[p.product_id] || {}).name || ("套餐#" + p.id) }}
                <text class="tag" :class="{ used: p.status !== 'active' }">{{ p.status }}</text>
              </view>
              <view class="s">
                剩余 {{ p.remaining_times }}/{{ p.total_times }} 次
                <text v-if="p.expires_at"> · 到期 {{ (p.expires_at || '').slice(0, 10) }}</text>
              </view>
            </view>
            <view class="right">
              <button v-if="p.status === 'active' && (p.remaining_times || 0) > 0" class="btn-outline btnXs" @click="consumeOnce(p)">消耗1次</button>
            </view>
          </view>
        </view>
        <view v-else class="empty">暂无次卡/套餐</view>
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
      coupons: [],
      templates: {},
      packages: [],
      products: {}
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
    }
  },
  onShow() {
    if (!this.id) return;
    this.loadAll();
  },
  methods: {
    couponDesc(tpl) {
      if (!tpl) return "";
      if (tpl.type === "amount") return `立减 ¥${(tpl.amount_cents || 0) / 100}`;
      if (tpl.type === "discount") return `折扣 ${(tpl.discount_rate || 0) * 10} 折`;
      return "";
    },
    async loadAll() {
      try {
        const [memberRes, walletRes, pointsRes, couponsRes, packagesRes] = await Promise.all([
          request({ url: `/members/${this.id}`, method: "GET" }),
          request({ url: `/members/${this.id}/wallet`, method: "GET" }),
          request({ url: `/members/${this.id}/points`, method: "GET" }),
          request({ url: `/members/${this.id}/coupons`, method: "GET" }),
          request({ url: `/members/${this.id}/packages`, method: "GET" })
        ]);
        this.member = memberRes.member || null;
        this.wallet = walletRes || { balance_cents: 0, gift_cents: 0 };
        this.points = (pointsRes && pointsRes.points) || 0;
        this.coupons = (couponsRes && couponsRes.list) || [];
        this.templates = (couponsRes && couponsRes.templates) || {};
        this.packages = (packagesRes && packagesRes.list) || [];
        this.products = (packagesRes && packagesRes.products) || {};
      } catch (e) {}
    },
    async issueCoupon() {
      try {
        const templates = await request({ url: "/coupon_templates", method: "GET" });
        const list = (templates || []).filter((x) => x.is_active);
        if (!list.length) {
          uni.showToast({ title: "暂无可用卡券模板", icon: "none" });
          return;
        }
        uni.showActionSheet({
          itemList: list.map((t) => `${t.name}（${this.couponDesc(t)}）`),
          success: async (res) => {
            const idx = Number(res.tapIndex || 0);
            const tpl = list[idx];
            if (!tpl) return;
            await request({ url: `/members/${this.id}/coupons/issue`, method: "POST", data: { template_id: tpl.id } });
            uni.showToast({ title: "已发放", icon: "success" });
            setTimeout(() => this.loadAll(), 350);
          }
        });
      } catch (e) {}
    },
    async voidCoupon(c) {
      if (!c) return;
      uni.showModal({
        title: "确认",
        content: "确定作废该卡券？",
        success: async (res) => {
          if (!res.confirm) return;
          try {
            await request({ url: `/members/${this.id}/coupons/${c.id}/void`, method: "POST" });
            uni.showToast({ title: "已作废", icon: "success" });
            setTimeout(() => this.loadAll(), 350);
          } catch (e) {}
        }
      });
    },
    async buyPackage() {
      try {
        const products = await request({ url: "/package_products", method: "GET" });
        const list = (products || []).filter((x) => x.is_active);
        if (!list.length) {
          uni.showToast({ title: "暂无可用次卡/套餐商品", icon: "none" });
          return;
        }
        uni.showActionSheet({
          itemList: list.map((p) => `${p.name}（${p.total_times + (p.gift_times || 0)}次 ¥${(p.price_cents || 0) / 100}）`),
          success: async (res) => {
            const idx = Number(res.tapIndex || 0);
            const prod = list[idx];
            if (!prod) return;
            await request({
              url: `/members/${this.id}/package_orders`,
              method: "POST",
              data: { product_id: prod.id, payment_method: "cash" }
            });
            uni.showToast({ title: "购买成功", icon: "success" });
            setTimeout(() => this.loadAll(), 350);
          }
        });
      } catch (e) {}
    },
    async consumeOnce(p) {
      if (!p) return;
      try {
        await request({
          url: `/members/${this.id}/packages/${p.id}/consume`,
          method: "POST",
          data: { consume_times: 1, note: "手工消耗" }
        });
        uni.showToast({ title: "已消耗", icon: "success" });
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
.mt2 { margin-top: 18rpx; }
.actions { margin-top: 12rpx; display: flex; justify-content: flex-end; }
.btnSm { height: 76rpx; line-height: 76rpx; padding: 0 24rpx; font-weight: 900; border-radius: 999rpx; }
.btnXs { height: 64rpx; line-height: 64rpx; padding: 0 20rpx; font-weight: 900; border-radius: 999rpx; font-size: 24rpx; }
.row { padding: 18rpx 0; display: flex; justify-content: space-between; border-bottom: 2rpx solid rgba(31,31,46,.06); }
.left { flex: 1; }
.t { font-weight: 900; }
.s { margin-top: 6rpx; color: rgba(31,31,46,.55); font-size: 22rpx; font-weight: 800; }
.right { width: 170rpx; display: flex; justify-content: flex-end; }
.tag { margin-left: 10rpx; font-size: 20rpx; padding: 4rpx 10rpx; border-radius: 999rpx; background: rgba(46,213,115,.14); color: #1e9f56; font-weight: 900; }
.tag.used { background: rgba(255,71,87,.12); color: #ff4757; }
.empty { margin-top: 14rpx; color: rgba(31,31,46,.55); font-weight: 800; text-align: center; }
</style>

