<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">{{ id ? "编辑会员" : "新增会员" }}</view>

        <view v-if="id" class="walletBox">
          <view class="wbRow">
            可用余额：<text class="wbStrong">¥ {{ walletAvailableYuan }}</text>
            <text class="wbSub">（含赠送 ¥ {{ walletGiftYuan }}）</text>
          </view>
          <view class="wbRow">积分：<text class="wbStrong">{{ points }}</text></view>
          <view class="wbBtns">
            <button class="btn-outline btnSm" @click="goRecharge">去充值</button>
            <button class="btn-outline btnSm" style="margin-left:12rpx;" @click="goAssets">会员资产</button>
          </view>
        </view>

        <view class="label">姓名</view>
        <input v-model="form.name" class="input" placeholder="可不填" />

        <view class="label mt">手机号 *</view>
        <input v-model="form.phone" class="input" placeholder="必填" :disabled="!!id" />

        <view class="label mt">性别</view>
        <view class="seg">
          <view class="seg-item" :class="{ on: form.gender === 'female' }" @click="form.gender = 'female'">女</view>
          <view class="seg-item" :class="{ on: form.gender === 'male' }" @click="form.gender = 'male'">男</view>
          <view class="seg-item" :class="{ on: form.gender === 'unknown' }" @click="form.gender = 'unknown'">未知</view>
        </view>

        <view class="label mt">生日（YYYY-MM-DD）</view>
        <input v-model="form.birthday" class="input" placeholder="例如 1998-01-01" />

        <view class="label mt">会员等级</view>
        <picker :range="levels" range-key="name" @change="onPickLevel">
          <view class="pick">
            {{ pickedLevel ? pickedLevel.name : "请选择会员等级" }}
          </view>
        </picker>

        <view class="label mt">来源</view>
        <input v-model="form.source" class="input" placeholder="例如 小红书/朋友推荐" />

        <view class="label mt">偏好</view>
        <textarea v-model="form.preferences" class="textarea" placeholder="例如：喜欢短甲/显白色系" />

        <view class="label mt">禁忌/敏感提醒</view>
        <textarea v-model="form.contraindications" class="textarea" placeholder="例如：对胶水过敏" />

        <view class="label mt">客户标签（逗号分隔）</view>
        <input v-model="tagsText" class="input" placeholder="例如：高客单,常客,爱猫眼" />

        <view class="label mt">备注</view>
        <textarea v-model="form.note" class="textarea" placeholder="其他备注" />

        <button class="btn-primary btn" @click="onSubmit">{{ id ? "保存" : "创建" }}</button>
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
      levels: [],
      pickedLevel: null,
      tagsText: "",
      wallet: { balance_cents: 0, gift_cents: 0 },
      points: 0,
      form: {
        name: "",
        phone: "",
        gender: "unknown",
        birthday: "",
        member_level_id: 0,
        source: "",
        preferences: "",
        contraindications: "",
        note: ""
      }
    };
  },
  onLoad(query) {
    this.id = query.id || "";
  },
  onShow() {
    this.loadLevels().then(() => {
      if (this.id) this.loadDetail();
    });
  },
  computed: {
    walletAvailableCents() {
      const w = this.wallet || {};
      return Number(w.balance_cents || 0) + Number(w.gift_cents || 0);
    },
    walletAvailableYuan() {
      return (this.walletAvailableCents / 100).toFixed(2);
    },
    walletGiftYuan() {
      return ((this.wallet.gift_cents || 0) / 100).toFixed(2);
    }
  },
  methods: {
    async loadLevels() {
      try {
        const rows = await request({ url: "/member_levels", method: "GET" });
        this.levels = (rows || []).filter((x) => x.is_active);
        if (!this.pickedLevel && this.levels.length) {
          // 默认选中默认等级（is_default=1），否则第一条
          this.pickedLevel = this.levels.find((x) => x.is_default) || this.levels[0];
          this.form.member_level_id = this.pickedLevel.id;
        }
      } catch (e) {}
    },
    onPickLevel(e) {
      const idx = Number(e.detail.value);
      this.pickedLevel = this.levels[idx] || null;
      this.form.member_level_id = this.pickedLevel ? this.pickedLevel.id : 0;
    },
    async loadDetail() {
      try {
        const data = await request({ url: `/members/${this.id}`, method: "GET" });
        const m = data.member || {};
        this.form.name = m.name || "";
        this.form.phone = m.phone || "";
        this.form.gender = m.gender || "unknown";
        this.form.birthday = (m.birthday || "").slice(0, 10);
        this.form.member_level_id = m.member_level_id || 0;
        this.pickedLevel = this.levels.find((x) => x.id === this.form.member_level_id) || this.pickedLevel;
        this.form.source = m.source || "";
        this.form.preferences = m.preferences || "";
        this.form.contraindications = m.contraindications || "";
        this.form.note = m.note || "";
        this.tagsText = (data.tags || []).join(",");
        this.loadWalletPoints();
      } catch (e) {}
    },
    async loadWalletPoints() {
      try {
        const [w, p] = await Promise.all([
          request({ url: `/members/${this.id}/wallet`, method: "GET" }),
          request({ url: `/members/${this.id}/points`, method: "GET" })
        ]);
        this.wallet = w || { balance_cents: 0, gift_cents: 0 };
        this.points = (p && p.points) || 0;
      } catch (e) {}
    },
    goRecharge() {
      uni.navigateTo({ url: `/pages/members/recharge?id=${this.id}` });
    },
    goAssets() {
      uni.navigateTo({ url: `/pages/members/assets?id=${this.id}` });
    },
    async onSubmit() {
      if (!this.form.phone && !this.id) {
        uni.showToast({ title: "手机号不能为空", icon: "none" });
        return;
      }
      try {
        const tags = (this.tagsText || "")
          .split(/[，,]/)
          .map((x) => x.trim())
          .filter(Boolean);
        if (!this.id) {
          await request({
            url: "/members",
            method: "POST",
            data: { ...this.form, tags }
          });
          uni.showToast({ title: "创建成功", icon: "success" });
          setTimeout(() => uni.navigateBack(), 400);
          return;
        }

        await request({
          url: `/members/${this.id}`,
          method: "PUT",
          data: {
            name: this.form.name,
            gender: this.form.gender,
            birthday: this.form.birthday,
            member_level_id: this.form.member_level_id,
            source: this.form.source,
            preferences: this.form.preferences,
            contraindications: this.form.contraindications,
            note: this.form.note,
            tags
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
.wrap {
  padding: 70rpx 30rpx 60rpx;
}
.form {
  padding: 34rpx;
}
.h1 {
  font-size: 38rpx;
  font-weight: 900;
  margin-bottom: 18rpx;
}
.label {
  font-size: 26rpx;
  color: #5b5b6d;
}
.mt {
  margin-top: 22rpx;
}
.input {
  margin-top: 12rpx;
  height: 88rpx;
  padding: 0 26rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
}
.pick {
  margin-top: 12rpx;
  height: 88rpx;
  padding: 0 26rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
  display: flex;
  align-items: center;
  font-weight: 900;
}
.textarea {
  margin-top: 12rpx;
  padding: 18rpx 22rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
  min-height: 160rpx;
}
.btn {
  margin-top: 30rpx;
  height: 92rpx;
  line-height: 92rpx;
  font-weight: 800;
}
.seg {
  margin-top: 12rpx;
  display: flex;
  gap: 12rpx;
}
.seg-item {
  flex: 1;
  height: 76rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 800;
  color: rgba(31, 31, 46, 0.7);
}
.seg-item.on {
  background: linear-gradient(135deg, rgba(255, 77, 141, 0.22), rgba(138, 108, 255, 0.22));
  color: #2a2a3c;
}

.walletBox {
  margin: 10rpx 0 18rpx;
  padding: 18rpx 18rpx;
  border-radius: 18rpx;
  background: rgba(138, 108, 255, 0.08);
}
.wbRow {
  font-weight: 900;
  color: rgba(31, 31, 46, 0.78);
  font-size: 24rpx;
  margin-top: 6rpx;
}
.wbRow:first-child {
  margin-top: 0;
}
.wbStrong {
  color: #8a6cff;
}
.wbSub {
  margin-left: 10rpx;
  color: rgba(31, 31, 46, 0.55);
  font-weight: 800;
}
.wbBtns {
  margin-top: 12rpx;
  display: flex;
  justify-content: flex-end;
}
.btnSm {
  height: 72rpx;
  line-height: 72rpx;
  padding: 0 26rpx;
  font-weight: 900;
  border-radius: 999rpx;
}
</style>
